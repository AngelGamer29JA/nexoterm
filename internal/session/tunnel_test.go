package session

import (
	"fmt"
	"io"
	"net"
	"os"
	"reflect"
	"strconv"
	"strings"
	"testing"
	"time"

	"golang.org/x/crypto/ssh"

	"nexoterm.local/nexoterm/internal/config"
)

func TestTunnelArguments(t *testing.T) {
	for _, test := range []struct {
		kind    TunnelKind
		forward string
	}{
		{ForwardLocal, "127.0.0.1:5400:[2001:db8::1]:5432"},
		{ForwardRemote, "127.0.0.1:5400:[2001:db8::1]:5432"},
		{ForwardDynamic, "127.0.0.1:5400"},
	} {
		s := Tunnel{Kind: test.kind, Port: "5400", Destination: "[2001:db8::1]:5432", Bastion: config.Profile{Host: "example.test", User: "ops", Port: "2222"}}
		args, err := s.arguments()
		want := []string{string(test.kind), test.forward, "-p", "2222", "--", "ops@example.test"}
		if err != nil || !reflect.DeepEqual(args[len(args)-len(want):], want) {
			t.Fatalf("%s: %q %v", test.kind, args, err)
		}
	}
	for _, spec := range []Tunnel{
		{Kind: ForwardLocal, Port: "1234", Destination: "-o:5432", Bastion: config.Profile{Host: "server"}},
		{Kind: ForwardDynamic, Port: "0", Bastion: config.Profile{Host: "server"}},
		{Kind: ForwardDynamic, Port: "1234", Bastion: config.Profile{Host: "-F"}},
	} {
		if _, err := spec.arguments(); err == nil {
			t.Fatalf("accepted invalid tunnel: %+v", spec)
		}
	}
}

func TestOptionalProtocolArguments(t *testing.T) {
	serial := config.Profile{Host: "/dev/ttyUSB0", Mode: "Serial"}
	if err := serial.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := serialArguments(serial); !reflect.DeepEqual(got, []string{"--baud", "115200", "--", "/dev/ttyUSB0"}) {
		t.Fatal(got)
	}
	serial.Host = "/dev/../../etc/passwd"
	if serial.Validate() == nil {
		t.Fatal("accepted non-device path")
	}
	rdp := config.Profile{Mode: "RDP", Host: "2001:db8::3", User: "AD\\alice"}
	if err := rdp.Validate(); err != nil {
		t.Fatal(err)
	}
	if got := rdpArguments(rdp); !reflect.DeepEqual(got, []string{"/v:[2001:db8::3]:3389", "/from-stdin", "/u:AD\\alice"}) {
		t.Fatal(got)
	}
}

func screenContains(t *Terminal, value string) bool {
	var screen strings.Builder
	for _, cell := range t.Snapshot().Cells {
		screen.WriteString(cell.Content)
	}
	return strings.Contains(screen.String(), value)
}

func TestOpenSSHLocalTunnel(t *testing.T) {
	if os.Getenv("NEXOTERM_TEST_SFTP") != "1" {
		t.Skip("enable loopback SSH tests with NEXOTERM_TEST_SFTP=1")
	}
	listener, serverConfig, bastion := localSSHFixture(t)
	reservation, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	port := strconv.Itoa(reservation.Addr().(*net.TCPAddr).Port)
	if err := reservation.Close(); err != nil {
		t.Fatal(err)
	}
	serverError := make(chan error, 1)
	go func() { serverError <- serveTunnelEcho(listener, serverConfig) }()
	spec := Tunnel{Kind: ForwardLocal, Port: port, Destination: "127.0.0.1:9001", Bastion: bastion}
	args, err := spec.arguments()
	if err != nil {
		t.Fatal(err)
	}
	tab, err := StartProgram("Túnel", bastion, "ssh", args, 100, 20, func() {})
	if err != nil {
		t.Fatal(err)
	}
	defer tab.Close()
	deadline := time.Now().Add(5 * time.Second)
	for !screenContains(tab, "password:") {
		if time.Now().After(deadline) {
			t.Fatal("no SSH password prompt on tunnel PTY")
		}
		time.Sleep(10 * time.Millisecond)
	}
	tab.Send(Input{Text: "fixture-password\r"})
	var conn net.Conn
	for {
		conn, err = net.DialTimeout("tcp", net.JoinHostPort("127.0.0.1", port), 100*time.Millisecond)
		if err == nil {
			break
		}
		if time.Now().After(deadline) {
			t.Fatalf("local listener never started: %v", err)
		}
		time.Sleep(10 * time.Millisecond)
	}
	defer conn.Close()
	conn.SetDeadline(deadline)
	if _, err := io.WriteString(conn, "hello"); err != nil {
		t.Fatal(err)
	}
	data, err := io.ReadAll(conn)
	if err != nil || string(data) != "HELLO" {
		t.Fatalf("response through OpenSSH tunnel = %q, %v", data, err)
	}
	if err := <-serverError; err != nil {
		t.Fatal(err)
	}
}

func serveTunnelEcho(l net.Listener, serverConfig *ssh.ServerConfig) error {
	c, err := l.Accept()
	if err != nil {
		return err
	}
	defer c.Close()
	server, channels, requests, err := ssh.NewServerConn(c, serverConfig)
	if err != nil {
		return err
	}
	defer server.Close()
	go ssh.DiscardRequests(requests)
	for ch := range channels {
		var dest struct {
			Host       string
			Port       uint32
			Origin     string
			OriginPort uint32
		}
		if ch.ChannelType() != "direct-tcpip" || ssh.Unmarshal(ch.ExtraData(), &dest) != nil || dest.Host != "127.0.0.1" || dest.Port != 9001 {
			_ = ch.Reject(ssh.Prohibited, "not the loopback test destination")
			continue
		}
		channel, requests, err := ch.Accept()
		if err != nil {
			return err
		}
		defer channel.Close()
		go ssh.DiscardRequests(requests)
		data := make([]byte, 5)
		if _, err := io.ReadFull(channel, data); err != nil {
			return err
		}
		_, err = io.WriteString(channel, strings.ToUpper(string(data)))
		return err
	}
	return fmt.Errorf("no direct-tcpip request")
}
