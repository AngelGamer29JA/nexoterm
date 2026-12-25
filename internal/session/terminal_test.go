package session

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"

	"nexoterm.local/nexoterm/internal/config"
)

func TestLocalPTY(t *testing.T) {
	t.Setenv("SHELL", "/bin/sh")
	redraw := make(chan struct{}, 1)
	tab, err := Open("Local", config.Profile{}, false, 80, 24, func() {
		select {
		case redraw <- struct{}{}:
		default:
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tab.Close()
	tab.Resize(91, 31)
	if !tab.Send(Input{Text: "printf '\\033[32m%s\\033[0m\\n' NX_$$; stty size; exit\r"}) {
		t.Fatal("terminal rejected input")
	}
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	for !tab.Finished.Load() {
		select {
		case <-redraw:
		case <-timeout.C:
			t.Fatal("local shell did not exit after receiving input")
		}
	}
	view := tab.Snapshot()
	if view.Cols != 91 || view.Rows != 31 {
		t.Fatalf("terminal size: %dx%d", view.Cols, view.Rows)
	}
	var output strings.Builder
	colored := false
	for i, cell := range view.Cells {
		output.WriteString(cell.Content)
		if (i+1)%view.Cols == 0 {
			output.WriteByte('\n')
		}
		colored = colored || (cell.Content == "N" && cell.Style.Fg != nil)
	}
	if !strings.Contains(output.String(), "31 91") || !colored {
		t.Fatalf("missing PTY dimensions or colored output: %q", output.String())
	}
}

func TestOpenSSHArguments(t *testing.T) {
	p := config.Profile{Host: "2001:db8::1", User: "dev", Port: "2222"}
	if err := p.Validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		mode, program string
		args          []string
	}{
		{"SSH", "ssh", []string{"-tt", "-p", "2222", "--", "dev@2001:db8::1"}},
		{"SFTP", "sftp", []string{"-P", "2222", "--", "dev@[2001:db8::1]"}},
	} {
		program, args := command(p, tc.mode)
		if program != tc.program || !reflect.DeepEqual(args, tc.args) {
			t.Fatalf("%s command: %q %q", tc.mode, program, args)
		}
	}
	for _, invalid := range []config.Profile{{Host: "-F"}, {Host: "ssh://host"}, {Host: "host", User: "-o"}, {Host: "host", Port: "65536"}} {
		if invalid.Validate() == nil {
			t.Fatalf("accepted invalid connection: %+v", invalid)
		}
	}
}

// A program that does not read its input must not block the terminal when it
// asks for something the emulator answers, such as the cursor position.
func TestUnreadInputDoesNotBlockTheScreen(t *testing.T) {
	dir := t.TempDir()
	tab, err := StartProgram("Local", config.Profile{}, "/bin/sh", []string{"-c",
		`stty raw -echo; echo ready; while [ ! -e "$1/go" ]; do sleep 0.05; done
		 printf '\033[6n\033[6n\033[6nafter'; while [ ! -e "$1/read" ]; do sleep 0.05; done
		 head -c 300000 | wc -c; sleep 30`, "sh", dir}, 80, 24, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer tab.Close()
	waitForScreen(t, tab, "ready")
	if !tab.Send(Input{Text: strings.Repeat("x", 300000), Paste: true}) {
		t.Fatal("terminal rejected the paste")
	}
	time.Sleep(200 * time.Millisecond) // let the paste fill the PTY
	touch(t, dir+"/go")
	waitForScreen(t, tab, "after")
	touch(t, dir+"/read")
	waitForScreen(t, tab, "300000") // nothing pasted was lost
}

func touch(t *testing.T, path string) {
	t.Helper()
	if err := os.WriteFile(path, nil, 0600); err != nil {
		t.Fatal(err)
	}
}

// waitForScreen fails if the text does not appear or if reading the screen
// blocks, which is what freezes the window.
func waitForScreen(t *testing.T, tab *Terminal, text string) {
	t.Helper()
	found := make(chan struct{})
	stop := make(chan struct{})
	defer close(stop)
	go func() {
		for !screenContains(tab, text) {
			select {
			case <-stop:
				return
			case <-time.After(20 * time.Millisecond):
			}
		}
		close(found)
	}()
	select {
	case <-found:
	case <-time.After(5 * time.Second):
		t.Fatalf("%q did not appear: the terminal is blocked", text)
	}
}
