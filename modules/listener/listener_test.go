package listener

import (
	"io"
	"net"
	"testing"
	"time"

	"go.uber.org/zap"
)

func TestCloseStopsAcceptLoop(t *testing.T) {
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	defer tcp.Close()

	l := NewListener(tcp, nil, nil, zap.NewNop())
	done := make(chan struct{})
	go func() {
		l.loop()
		close(done)
	}()

	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("listener still accepting connections after Close")
	}
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
}

func TestCloseCancelsHandoff(t *testing.T) {
	tcp, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	l := NewListener(tcp, nil, nil, zap.NewNop())
	server, client := net.Pipe()
	defer server.Close()
	defer client.Close()
	go l.handoff(server, []byte("GET / HTTP/1.1\r\n"))
	if err := l.Close(); err != nil {
		t.Fatal(err)
	}
	client.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := client.Read(make([]byte, 1)); err != io.EOF {
		t.Fatalf("expected EOF after Close, got %v", err)
	}
}
