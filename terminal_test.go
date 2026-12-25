package main

import (
	"os"
	"reflect"
	"strings"
	"testing"
	"time"
)

func TestLocalPTY(t *testing.T) {
	t.Setenv("SHELL", "/bin/sh")
	redraw := make(chan struct{}, 1)
	tab, err := startTerminal("Local", profile{}, 80, 24, func() {
		select {
		case redraw <- struct{}{}:
		default:
		}
	})
	if err != nil {
		t.Fatal(err)
	}
	defer tab.close()
	tab.resize(91, 31)
	if !tab.send(terminalInput{text: "printf '\\033[32m%s\\033[0m\\n' NX_$$; stty size; exit\r"}) {
		t.Fatal("terminal rejected input")
	}
	timeout := time.NewTimer(5 * time.Second)
	defer timeout.Stop()
	for !tab.finished.Load() {
		select {
		case <-redraw:
		case <-timeout.C:
			t.Fatal("local shell did not exit after receiving input")
		}
	}
	view := tab.snapshot()
	if view.cols != 91 || view.rows != 31 {
		t.Fatalf("terminal size: %dx%d", view.cols, view.rows)
	}
	var output strings.Builder
	colored := false
	for i, cell := range view.cells {
		output.WriteString(cell.Content)
		if (i+1)%view.cols == 0 {
			output.WriteByte('\n')
		}
		colored = colored || (cell.Content == "N" && cell.Style.Fg != nil)
	}
	if !strings.Contains(output.String(), "31 91") || !colored {
		t.Fatalf("missing PTY dimensions or colored output: %q", output.String())
	}
}

func TestOpenSSHArguments(t *testing.T) {
	p := profile{Host: "2001:db8::1", User: "dev", Port: "2222"}
	if err := p.validate(); err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct {
		mode, program string
		args          []string
	}{
		{"SSH", "ssh", []string{"-tt", "-p", "2222", "--", "dev@2001:db8::1"}},
		{"SFTP", "sftp", []string{"-P", "2222", "--", "dev@[2001:db8::1]"}},
	} {
		program, args := p.command(tc.mode)
		if program != tc.program || !reflect.DeepEqual(args, tc.args) {
			t.Fatalf("%s command: %q %q", tc.mode, program, args)
		}
	}
	for _, invalid := range []profile{{Host: "-F"}, {Host: "ssh://host"}, {Host: "host", User: "-o"}, {Host: "host", Port: "65536"}} {
		if invalid.validate() == nil {
			t.Fatalf("accepted invalid connection: %+v", invalid)
		}
	}
}

func TestProfileRoundTrip(t *testing.T) {
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	want := []profile{{Name: "Desarrollo", Host: "dev.example", User: "dev", Port: "2222"}}
	if err := writeProfiles(want); err != nil {
		t.Fatal(err)
	}
	got, err := loadProfiles()
	if err != nil || !reflect.DeepEqual(got, want) {
		t.Fatalf("profiles = %+v, err = %v", got, err)
	}
}

// A program that does not read its input must not block the terminal when it
// asks for something the emulator answers, such as the cursor position.
func TestUnreadInputDoesNotBlockTheScreen(t *testing.T) {
	dir := t.TempDir()
	tab, err := startProgram("Local", profile{}, "/bin/sh", []string{"-c",
		`stty raw -echo; echo ready; while [ ! -e "$1/go" ]; do sleep 0.05; done
		 printf '\033[6n\033[6n\033[6nafter'; while [ ! -e "$1/read" ]; do sleep 0.05; done
		 head -c 300000 | wc -c; sleep 30`, "sh", dir}, 80, 24, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer tab.close()
	waitForScreen(t, tab, "ready")
	if !tab.send(terminalInput{text: strings.Repeat("x", 300000), paste: true}) {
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
func waitForScreen(t *testing.T, tab *terminal, text string) {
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
