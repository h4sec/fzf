package fzf

import (
	"io"
	"net"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestParseListenAddress(t *testing.T) {
	valid := []struct {
		input string
		want  listenAddress
	}{
		{"6266", listenAddress{"localhost", 6266, ""}},
		{"0", listenAddress{"localhost", 0, ""}},
		{":6266", listenAddress{"localhost", 6266, ""}},
		{"localhost:6266", listenAddress{"localhost", 6266, ""}},
		{"127.0.0.1:6266", listenAddress{"127.0.0.1", 6266, ""}},
		{"0.0.0.0:6266", listenAddress{"0.0.0.0", 6266, ""}},
		{"*:6266", listenAddress{"*", 6266, ""}},
		{"[::1]:6266", listenAddress{"::1", 6266, ""}},
		{"[::]:6266", listenAddress{"::", 6266, ""}},
		{"[::1]:0", listenAddress{"::1", 0, ""}},
		{"/tmp/fzf.sock", listenAddress{"", 0, "/tmp/fzf.sock"}},
	}
	for _, tc := range valid {
		got, err := parseListenAddress(tc.input)
		if err != nil {
			t.Errorf("parseListenAddress(%q) returned unexpected error: %v", tc.input, err)
			continue
		}
		if got != tc.want {
			t.Errorf("parseListenAddress(%q) = %+v, want %+v", tc.input, got, tc.want)
		}
	}

	invalid := []string{
		"::1:6266",
		"foo:bar:6266",
		"[]:6266",
		"localhost:70000",
		"localhost:-1",
		"abc",
		"",
	}
	for _, input := range invalid {
		if got, err := parseListenAddress(input); err == nil {
			t.Errorf("parseListenAddress(%q) = %+v, want error", input, got)
		}
	}
}

func TestListenAddressIsLocal(t *testing.T) {
	cases := []struct {
		addr listenAddress
		want bool
	}{
		{listenAddress{host: "localhost", port: 6266}, true},
		{listenAddress{host: "127.0.0.1", port: 6266}, true},
		{listenAddress{host: "127.0.0.2", port: 6266}, true},
		{listenAddress{host: "::1", port: 6266}, true},
		{listenAddress{sock: "/tmp/fzf.sock"}, true},
		{listenAddress{host: "0.0.0.0", port: 6266}, false},
		{listenAddress{host: "::", port: 6266}, false},
		{listenAddress{host: "192.0.2.1", port: 6266}, false},
		{listenAddress{host: "2001:db8::1", port: 6266}, false},
		{listenAddress{host: "example.com", port: 6266}, false},
		{listenAddress{host: "*", port: 6266}, false},
	}
	for _, tc := range cases {
		if got := tc.addr.IsLocal(); got != tc.want {
			t.Errorf("%+v.IsLocal() = %v, want %v", tc.addr, got, tc.want)
		}
	}
}

func TestStartHttpServerIPv6Loopback(t *testing.T) {
	probe, err := net.Listen("tcp", "[::1]:0")
	if err != nil {
		t.Skipf("IPv6 loopback unavailable: %v", err)
	}
	probe.Close()

	t.Setenv("FZF_API_KEY", "")

	actionCh := make(chan []*action, 1)
	listener, port, err := startHttpServer(
		listenAddress{host: "::1", port: 0},
		actionCh,
		func(getParams) string { return `{"ok":true}` },
	)
	if err != nil {
		t.Fatalf("startHttpServer failed: %v", err)
	}
	defer listener.Close()

	if port <= 0 {
		t.Fatalf("expected assigned port > 0, got %d", port)
	}

	conn, err := net.DialTimeout("tcp", net.JoinHostPort("::1", strconv.Itoa(port)), 2*time.Second)
	if err != nil {
		t.Fatalf("failed to dial IPv6 loopback listener: %v", err)
	}
	defer conn.Close()

	if _, err := io.WriteString(conn, "GET / HTTP/1.1\r\nHost: [::1]\r\n\r\n"); err != nil {
		t.Fatalf("failed to write request: %v", err)
	}

	resp, err := io.ReadAll(conn)
	if err != nil {
		t.Fatalf("failed to read response: %v", err)
	}
	body := string(resp)
	if !strings.Contains(body, "HTTP/1.1 200 OK") {
		t.Fatalf("expected 200 OK response, got %q", body)
	}
	if !strings.Contains(body, `{"ok":true}`) {
		t.Fatalf("expected JSON payload in response, got %q", body)
	}
}
