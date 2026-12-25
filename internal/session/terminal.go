// Package session runs shells, OpenSSH, SFTP and tunnels in pseudoterminals.
// It knows nothing about how they are drawn.
package session

import (
	"fmt"
	"image/color"
	"io"
	"os"
	"os/exec"
	"sync"
	"sync/atomic"
	"syscall"

	"charm.land/cvt"
	uv "github.com/charmbracelet/ultraviolet"
	"github.com/creack/pty"

	"nexoterm.local/nexoterm/internal/config"
)

// Terminal is a program and the screen it writes to.
type Terminal struct {
	Mode, Title string
	Profile     config.Profile
	Browser     *FileBrowser
	Tunnel      *Tunnel
	file        *os.File
	cmd         *exec.Cmd
	emulator    *cvt.SafeEmulator
	mu          sync.Mutex
	done        chan struct{}
	closeOnce   sync.Once
	Finished    atomic.Bool
	input       chan Input
	mouse       atomic.Uint32 // enabled mouse modes

	// These view properties are owned by the UI thread.
	Offset, SelStart, SelEnd int
	Selecting                bool
}

// Input is text, a paste, a key or a mouse event for the program.
type Input struct {
	Text  string
	Key   uv.Key
	Mouse uv.MouseEvent
	Paste bool
}

// View is a copy of what the terminal shows.
type View struct {
	Cells                          []uv.Cell
	Cols, Rows, Scrollback, Offset int
	Cursor                         uv.Position
	ShowCursor                     bool
}

// Open starts what a mode needs: a shell, OpenSSH, the file browser or an
// optional program. x11 only applies to SSH.
func Open(mode string, p config.Profile, x11 bool, cols, rows int, redraw func()) (*Terminal, error) {
	switch mode {
	case "Archivos":
		return openFileBrowser(p, cols, rows, redraw)
	case "RDP", "Serial":
		return startExternal(mode, p, cols, rows, redraw)
	}
	if mode != "Local" {
		if err := p.Validate(); err != nil {
			return nil, err
		}
	}
	program, args := command(p, mode)
	if mode == "SSH" {
		option := "-x"
		if x11 {
			option = "-X"
		}
		args = append([]string{option}, args...)
	}
	return StartProgram(mode, p, program, args, cols, rows, redraw)
}

// StartProgram runs a program in a new terminal.
func StartProgram(mode string, p config.Profile, program string, args []string, cols, rows int, redraw func()) (*Terminal, error) {
	cmd := exec.Command(program, args...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
	file, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		return nil, err
	}
	return attachTerminal(mode, p, cmd, file, cols, rows, redraw), nil
}

func attachTerminal(mode string, p config.Profile, cmd *exec.Cmd, file *os.File, cols, rows int, redraw func()) *Terminal {
	title := "Terminal local"
	if mode != "Local" {
		title = p.Name
		if title == "" {
			title = p.Host
		}
	}
	t := &Terminal{
		Mode: mode, Title: title, Profile: p, file: file, cmd: cmd,
		emulator: cvt.NewSafeEmulator(cols, rows), done: make(chan struct{}),
		input: make(chan Input, 64), SelStart: -1, SelEnd: -1,
	}
	t.watchMouse()
	t.emulator.SetScrollbackSize(3000)
	t.emulator.SetDefaultForegroundColor(color.NRGBA{R: 244, G: 244, B: 245, A: 255})
	t.emulator.SetDefaultBackgroundColor(color.NRGBA{R: 12, G: 12, B: 14, A: 255})
	go forwardInput(file, t.emulator)
	go t.handleInput()
	go func() {
		buffer := make([]byte, 32*1024)
		for {
			n, err := file.Read(buffer)
			if n != 0 {
				t.mu.Lock()
				_, _ = t.emulator.Write(buffer[:n])
				t.mu.Unlock()
				redraw()
			}
			if err != nil {
				break
			}
		}
		status := cmd.Wait()
		t.mu.Lock()
		message := "\r\n[Sesión finalizada]"
		if status != nil {
			message = fmt.Sprintf("\r\n[Sesión finalizada: %v]", status)
		}
		_, _ = t.emulator.Write([]byte(message))
		t.mu.Unlock()
		t.Finished.Store(true)
		t.Close()
		redraw()
	}()
	return t
}

// maxPendingInput bounds what is kept for a program that does not read.
const maxPendingInput = 64 << 20

// forwardInput copies src to dst without ever making src wait for dst. The
// emulator answers queries while the terminal is locked, so a program that does
// not read its input would otherwise block the window. Input beyond
// maxPendingInput is discarded.
func forwardInput(dst io.Writer, src io.Reader) {
	var mu sync.Mutex
	var pending []byte
	ready := make(chan struct{}, 1)
	go func() {
		for range ready {
			mu.Lock()
			data := pending
			pending = nil
			mu.Unlock()
			if _, err := dst.Write(data); err != nil {
				return
			}
		}
	}()
	defer close(ready)
	buffer := make([]byte, 32*1024)
	for {
		n, err := src.Read(buffer)
		mu.Lock()
		if len(pending)+n <= maxPendingInput {
			pending = append(pending, buffer[:n]...)
		}
		mu.Unlock()
		select {
		case ready <- struct{}{}:
		default:
		}
		if err != nil {
			return
		}
	}
}

func (t *Terminal) handleInput() {
	for {
		select {
		case <-t.done:
			return
		case input := <-t.input:
			switch {
			case input.Mouse != nil:
				t.emulator.SendMouse(input.Mouse)
			case input.Paste:
				t.emulator.Paste(input.Text)
			case input.Text != "":
				t.emulator.SendText(input.Text)
			default:
				t.emulator.SendKey(uv.KeyPressEvent(input.Key))
			}
		}
	}
}

// Send reports whether the terminal had room for the input.
func (t *Terminal) Send(input Input) bool {
	if t.Finished.Load() {
		return false
	}
	t.Offset, t.SelStart, t.SelEnd = 0, -1, -1
	select {
	case t.input <- input:
		return true
	case <-t.done:
		return false
	default:
		return false
	}
}

func (t *Terminal) Close() {
	t.closeOnce.Do(func() {
		close(t.done)
		_ = t.file.Close()
		_ = t.emulator.Close()
		if !t.Finished.Load() {
			_ = t.cmd.Process.Signal(syscall.SIGHUP)
		}
	})
}

func (t *Terminal) Resize(cols, rows int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.emulator.Width() == cols && t.emulator.Height() == rows {
		return
	}
	t.SelStart, t.SelEnd = -1, -1
	t.emulator.Resize(cols, rows)
	if !t.Finished.Load() {
		_ = pty.Setsize(t.file, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	}
}

func (t *Terminal) Snapshot() View {
	t.mu.Lock()
	defer t.mu.Unlock()
	e := t.emulator.Emulator
	view := View{Cols: e.Width(), Rows: e.Height(), Cursor: e.CursorPosition()}
	if !e.IsAltScreen() {
		view.Scrollback = e.ScrollbackLen()
	}
	view.Offset = min(t.Offset, view.Scrollback)
	view.ShowCursor = view.Offset == 0 && !e.CursorHidden() && !t.Finished.Load()
	view.Cells = make([]uv.Cell, view.Cols*view.Rows)
	for y := range view.Rows {
		for x := range view.Cols {
			row := y - view.Offset
			var cell *uv.Cell
			if row < 0 {
				cell = e.ScrollbackCellAt(x, view.Scrollback+row)
			} else {
				cell = e.CellAt(x, row)
			}
			if cell != nil {
				view.Cells[y*view.Cols+x] = *cell
			}
		}
	}
	return view
}
