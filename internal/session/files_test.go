package session

import (
	"crypto/ed25519"
	"crypto/rand"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/pkg/sftp"
	"golang.org/x/crypto/ssh"

	"nexoterm.local/nexoterm/internal/config"
)

// Opt in where loopback sockets and PTYs can be opened.
func TestOpenSSHFileBrowser(t *testing.T) {
	if os.Getenv("NEXOTERM_TEST_SFTP") != "1" {
		t.Skip("set NEXOTERM_TEST_SFTP=1 to test a loopback SSH/SFTP server")
	}
	server, serverConfig, destination := localSSHFixture(t)
	root := t.TempDir()
	dir := t.TempDir()
	failures := make(chan error, 1)
	go func() { failures <- serveTestSFTP(server, serverConfig, root) }()
	tab, err := openFileBrowser(destination, 100, 22, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer tab.Close()

	wait := func(condition func() bool) {
		t.Helper()
		timeout := time.NewTimer(5 * time.Second)
		defer timeout.Stop()
		tick := time.NewTicker(10 * time.Millisecond)
		defer tick.Stop()
		for !condition() {
			select {
			case err := <-failures:
				t.Fatalf("SFTP server stopped early: %v", err)
			case <-timeout.C:
				t.Fatalf("timeout; browser state: %+v", tab.Browser.Snapshot())
			case <-tick.C:
			}
		}
	}
	wait(func() bool {
		var screen strings.Builder
		for _, cell := range tab.Snapshot().Cells {
			screen.WriteString(cell.Content)
		}
		return strings.Contains(screen.String(), "password:")
	})
	if !tab.Send(Input{Text: "fixture-password\r"}) {
		t.Fatal("could not send password to SSH PTY")
	}
	wait(func() bool { return tab.Browser.Snapshot().Dir != "" })
	local := filepath.Join(dir, "prueba.txt")
	if err := os.WriteFile(local, []byte("NexoTerm SFTP"), 0600); err != nil {
		t.Fatal(err)
	}
	tab.Browser.Upload(local, tab.Browser.Snapshot().Dir)
	wait(func() bool { return !tab.Browser.Snapshot().Busy })
	remote := filepath.Join(root, "prueba.txt")
	if data, err := os.ReadFile(remote); err != nil || string(data) != "NexoTerm SFTP" {
		t.Fatalf("upload = %q; %v", data, err)
	}
	copyPath := filepath.Join(dir, "descarga.txt")
	tab.Browser.Download(remote, copyPath)
	wait(func() bool { return !tab.Browser.Snapshot().Busy })
	if data, err := os.ReadFile(copyPath); err != nil || string(data) != "NexoTerm SFTP" {
		t.Fatalf("download = %q; %v", data, err)
	}
}

func localSSHFixture(t *testing.T) (net.Listener, *ssh.ServerConfig, config.Profile) {
	t.Helper()
	_, private, err := ed25519.GenerateKey(rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	hostKey, err := ssh.NewSignerFromKey(private)
	if err != nil {
		t.Fatal(err)
	}
	serverConfig := &ssh.ServerConfig{PasswordCallback: func(_ ssh.ConnMetadata, password []byte) (*ssh.Permissions, error) {
		if string(password) != "fixture-password" {
			return nil, fmt.Errorf("unexpected password")
		}
		return nil, nil
	}}
	serverConfig.AddHostKey(hostKey)
	server, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { server.Close() })
	dir := t.TempDir()
	port := strconv.Itoa(server.Addr().(*net.TCPAddr).Port)
	known := filepath.Join(dir, "known_hosts")
	line := "[127.0.0.1]:" + port + " " + string(ssh.MarshalAuthorizedKey(hostKey.PublicKey()))
	if err := os.WriteFile(known, []byte(line), 0600); err != nil {
		t.Fatal(err)
	}
	wrapper := fmt.Sprintf("#!/bin/sh\nexec /usr/bin/ssh -F /dev/null -o StrictHostKeyChecking=yes -o UserKnownHostsFile=%q -o PreferredAuthentications=password \"$@\"\n", known)
	if err := os.WriteFile(filepath.Join(dir, "ssh"), []byte(wrapper), 0700); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+":"+os.Getenv("PATH"))
	t.Setenv("SSH_ASKPASS_REQUIRE", "never")
	return server, serverConfig, config.Profile{Host: "127.0.0.1", Port: port, User: "tester"}
}

func serveTestSFTP(listener net.Listener, serverConfig *ssh.ServerConfig, root string) error {
	conn, err := listener.Accept()
	if err != nil {
		return err
	}
	defer conn.Close()
	server, channels, requests, err := ssh.NewServerConn(conn, serverConfig)
	if err != nil {
		return err
	}
	defer server.Close()
	go ssh.DiscardRequests(requests)
	for channel := range channels {
		if channel.ChannelType() != "session" {
			_ = channel.Reject(ssh.UnknownChannelType, "session only")
			continue
		}
		session, requests, err := channel.Accept()
		if err != nil {
			return err
		}
		defer session.Close()
		for req := range requests {
			if req.Type != "subsystem" || !strings.HasSuffix(string(req.Payload), "sftp") {
				_ = req.Reply(false, nil)
				continue
			}
			_ = req.Reply(true, nil)
			files, err := sftp.NewServer(session, sftp.WithServerWorkingDirectory(root))
			if err != nil {
				return err
			}
			defer files.Close()
			if err := files.Serve(); err != nil && err != io.EOF {
				return err
			}
			return nil
		}
	}
	return io.ErrUnexpectedEOF
}
