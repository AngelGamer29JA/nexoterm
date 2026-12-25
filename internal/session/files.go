package session

import (
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"syscall"
	"unicode"

	"github.com/creack/pty"
	"github.com/pkg/sftp"

	"nexoterm.local/nexoterm/internal/config"
)

type FileBrowser struct {
	mu     sync.Mutex
	client *sftp.Client
	state  FileView
	redraw func()

	Selection string
	Offset    int
}

type FileView struct {
	Dir    string
	Files  []os.FileInfo
	Busy   bool
	Status string
}

func openFileBrowser(p config.Profile, cols, rows int, redraw func()) (*Terminal, error) {
	if err := p.Validate(); err != nil {
		return nil, err
	}
	program, args := command(p, "SSH")
	args = append([]string{"-T", "-s", "-o", "ClearAllForwardings=yes"}, args[1:]...)
	cmd := exec.Command(program, append(args, "sftp")...)
	// The SSH subsystem speaks binary SFTP on stdin/stdout. A separate
	// controlling PTY exposes OpenSSH's password and host-key prompts.
	input, err := cmd.StdinPipe()
	if err != nil {
		return nil, err
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		input.Close()
		return nil, err
	}
	master, tty, err := pty.Open()
	if err != nil {
		input.Close()
		output.Close()
		return nil, err
	}
	defer tty.Close()
	_ = pty.Setsize(master, &pty.Winsize{Cols: uint16(cols), Rows: uint16(rows)})
	cmd.Stderr = tty
	cmd.SysProcAttr = &syscall.SysProcAttr{Setsid: true, Setctty: true, Ctty: 2}
	if err := cmd.Start(); err != nil {
		master.Close()
		input.Close()
		output.Close()
		return nil, err
	}
	t := attachTerminal("Archivos", p, cmd, master, cols, rows, redraw)
	b := &FileBrowser{redraw: redraw, state: FileView{Busy: true}}
	t.Browser = b
	go func() {
		client, err := sftp.NewClientPipe(output, input)
		if err != nil {
			input.Close()
			output.Close()
			b.finish("", nil, "", err)
			return
		}
		b.mu.Lock()
		b.client = client
		b.mu.Unlock()
		dir, err := client.Getwd()
		if err != nil {
			b.finish("", nil, "", err)
			return
		}
		b.list(client, dir)
	}()
	return t, nil
}

func (b *FileBrowser) Snapshot() FileView {
	b.mu.Lock()
	defer b.mu.Unlock()
	return b.state
}

func (b *FileBrowser) finish(dir string, files []os.FileInfo, status string, err error) {
	b.mu.Lock()
	if err != nil {
		status = err.Error()
	} else if dir != "" {
		b.state.Dir, b.state.Files = dir, files
	}
	b.state.Status = status
	b.state.Busy = false
	b.mu.Unlock()
	b.redraw()
}

func (b *FileBrowser) list(client *sftp.Client, dir string) {
	files, err := client.ReadDir(dir)
	if err != nil {
		b.finish("", nil, "", err)
		return
	}
	// The server controls names. Never interpret a listing as commands or
	// let names containing path separators escape the displayed directory.
	files = slices.DeleteFunc(files, func(f os.FileInfo) bool {
		name := f.Name()
		return name == "" || name == "." || name == ".." ||
			strings.ContainsAny(name, "/\\") || strings.IndexFunc(name, unicode.IsControl) >= 0
	})
	slices.SortFunc(files, func(a, z os.FileInfo) int {
		switch {
		case a.IsDir() && !z.IsDir():
			return -1
		case z.IsDir() && !a.IsDir():
			return 1
		default:
			return strings.Compare(strings.ToLower(a.Name()), strings.ToLower(z.Name()))
		}
	})
	b.finish(dir, files, "", nil)
}

func (b *FileBrowser) start(task func(*sftp.Client)) {
	b.mu.Lock()
	if b.state.Busy || b.client == nil {
		b.mu.Unlock()
		return
	}
	b.state.Busy = true
	b.state.Status = ""
	client := b.client
	b.mu.Unlock()
	go task(client)
}

func (b *FileBrowser) ChangeDir(dir string) {
	b.Selection, b.Offset = "", 0
	b.start(func(client *sftp.Client) { b.list(client, dir) })
}

func (b *FileBrowser) Download(remote, local string) {
	b.start(func(client *sftp.Client) {
		src, err := client.Open(remote)
		if err != nil {
			b.finish("", nil, "", err)
			return
		}
		defer src.Close()
		dst, err := os.OpenFile(local, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0600)
		if err != nil {
			b.finish("", nil, "", fmt.Errorf("no se pudo crear el archivo (no se sobrescribe): %w", err))
			return
		}
		_, copyErr := io.Copy(dst, src)
		if err := errors.Join(copyErr, dst.Close()); err != nil {
			_ = os.Remove(local)
			b.finish("", nil, "", err)
			return
		}
		b.finish("", nil, "Descargado: "+filepath.Base(local), nil)
	})
}

func (b *FileBrowser) Upload(local, dir string) {
	b.start(func(client *sftp.Client) {
		src, err := os.Open(local)
		if err != nil {
			b.finish("", nil, "", err)
			return
		}
		defer src.Close()
		if info, err := src.Stat(); err != nil || !info.Mode().IsRegular() {
			b.finish("", nil, "", errors.New("selecciona un archivo local regular"))
			return
		}
		remote := path.Join(dir, filepath.Base(local))
		dst, err := client.OpenFile(remote, os.O_CREATE|os.O_EXCL|os.O_WRONLY)
		if err != nil {
			b.finish("", nil, "", fmt.Errorf("no se pudo crear el archivo remoto (no se sobrescribe): %w", err))
			return
		}
		_, copyErr := io.Copy(dst, src)
		if err := errors.Join(copyErr, dst.Close()); err != nil {
			_ = client.Remove(remote)
			b.finish("", nil, "", err)
			return
		}
		b.list(client, dir)
	})
}

// ShowingFiles is false while the browser still shows OpenSSH prompts.
func (t *Terminal) ShowingFiles() bool {
	return t.Browser != nil && t.Browser.Snapshot().Dir != ""
}
