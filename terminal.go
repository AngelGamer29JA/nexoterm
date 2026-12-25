package main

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
)

type terminal struct {
	mode, title string
	profile     profile
	browser     *fileBrowser
	tunnel      *tunnelSpec
	file        *os.File
	cmd         *exec.Cmd
	emulator    *cvt.SafeEmulator
	mu          sync.Mutex
	done        chan struct{}
	closeOnce   sync.Once
	finished    atomic.Bool
	input       chan terminalInput

	// These view properties are owned by the UI thread.
	offset, selStart, selEnd int
	selecting                bool
}

type terminalInput struct {
	text  string
	key   uv.Key
	paste bool
}

type terminalView struct {
	cells                          []uv.Cell
	cols, rows, scrollback, offset int
	cursor                         uv.Position
	showCursor                     bool
}

func startTerminal(mode string, p profile, cols, rows int, redraw func()) (*terminal, error) {
	if mode != "Local" {
		if err := p.validate(); err != nil {
			return nil, err
		}
	}
	program, args := p.command(mode)
	return startProgram(mode, p, program, args, cols, rows, redraw)
}

func startProgram(mode string, p profile, program string, args []string, cols, rows int, redraw func()) (*terminal, error) {
	cmd := exec.Command(program, args...)
	cmd.Env = append(os.Environ(), "TERM=xterm-256color", "COLORTERM=truecolor")
	file, err := pty.StartWithSize(cmd, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	if err != nil {
		return nil, err
	}
	return attachTerminal(mode, p, cmd, file, cols, rows, redraw), nil
}

func attachTerminal(mode string, p profile, cmd *exec.Cmd, file *os.File, cols, rows int, redraw func()) *terminal {
	title := "Terminal local"
	if mode != "Local" {
		title = p.Name
		if title == "" {
			title = p.Host
		}
	}
	t := &terminal{
		mode: mode, title: title, profile: p, file: file, cmd: cmd,
		emulator: cvt.NewSafeEmulator(cols, rows), done: make(chan struct{}),
		input: make(chan terminalInput, 64), selStart: -1, selEnd: -1,
	}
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
		t.finished.Store(true)
		t.close()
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

func (t *terminal) handleInput() {
	for {
		select {
		case <-t.done:
			return
		case input := <-t.input:
			switch {
			case input.paste:
				t.emulator.Paste(input.text)
			case input.text != "":
				t.emulator.SendText(input.text)
			default:
				t.emulator.SendKey(uv.KeyPressEvent(input.key))
			}
		}
	}
}

func (t *terminal) send(input terminalInput) bool {
	if t.finished.Load() {
		return false
	}
	t.offset, t.selStart, t.selEnd = 0, -1, -1
	select {
	case t.input <- input:
		return true
	case <-t.done:
		return false
	default:
		return false
	}
}

func (t *terminal) close() {
	t.closeOnce.Do(func() {
		close(t.done)
		_ = t.file.Close()
		_ = t.emulator.Close()
		if !t.finished.Load() {
			_ = t.cmd.Process.Signal(syscall.SIGHUP)
		}
	})
}

func (t *terminal) resize(cols, rows int) {
	t.mu.Lock()
	defer t.mu.Unlock()
	if t.emulator.Width() == cols && t.emulator.Height() == rows {
		return
	}
	t.selStart, t.selEnd = -1, -1
	t.emulator.Resize(cols, rows)
	if !t.finished.Load() {
		_ = pty.Setsize(t.file, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	}
}

func (t *terminal) snapshot() terminalView {
	t.mu.Lock()
	defer t.mu.Unlock()
	e := t.emulator.Emulator
	view := terminalView{cols: e.Width(), rows: e.Height(), cursor: e.CursorPosition()}
	if !e.IsAltScreen() {
		view.scrollback = e.ScrollbackLen()
	}
	view.offset = min(t.offset, view.scrollback)
	view.showCursor = view.offset == 0 && !e.CursorHidden() && !t.finished.Load()
	view.cells = make([]uv.Cell, view.cols*view.rows)
	for y := range view.rows {
		for x := range view.cols {
			row := y - view.offset
			var cell *uv.Cell
			if row < 0 {
				cell = e.ScrollbackCellAt(x, view.scrollback+row)
			} else {
				cell = e.CellAt(x, row)
			}
			if cell != nil {
				view.cells[y*view.cols+x] = *cell
			}
		}
	}
	return view
}
