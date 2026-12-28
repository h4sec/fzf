package fzf

import (
	"net"
	"strings"
	"testing"
	"time"
)

func TestHandleHttpRequestStopsAtContentLength(t *testing.T) {
	server := httpServer{
		apiKey:        []byte("secret"),
		actionChannel: make(chan []*action, 1),
	}

	client, srvConn := net.Pipe()
	defer client.Close()
	defer srvConn.Close()

	done := make(chan string, 1)
	go func() {
		done <- server.handleHttpRequest(srvConn)
	}()

	// Send Content-Length: 6 followed by a valid body and trailing data without closing the socket.
	// If handleHttpRequest does not stop once contentLength bytes arrive, it blocks until httpReadTimeout
	// (or keeps buffering arbitrary data from an unauthenticated client).
	req := "POST / HTTP/1.1\r\n" +
		"Content-Length: 6\r\n" +
		"X-Api-Key: secret\r\n" +
		"\r\n" +
		"abort\r\n" +
		strings.Repeat("ignored-line\r\n", 100)
	if _, err := client.Write([]byte(req)); err != nil {
		t.Fatal(err)
	}

	// Keep the write end open; server must respond promptly once Content-Length bytes arrive.
	select {
	case resp := <-done:
		if !strings.HasPrefix(resp, httpOk) {
			t.Fatalf("expected 200 OK, got %q", resp)
		}
	case <-time.After(1 * time.Second):
		_ = client.Close()
		t.Fatal("server kept reading past Content-Length")
	}
}
