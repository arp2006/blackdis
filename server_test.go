package main

import (
	"bufio"
	"context"
	"errors"
	"net"
	"path/filepath"
	"testing"
	"time"
)

func TestHandleConnectionWakesIdleClient(t *testing.T) {
	aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
	if err != nil {
		t.Fatalf("OpenAOF: %v", err)
	}
	defer aof.file.Close()

	srv := NewServer(NewKVStore(), aof)
	serverConn, clientConn := net.Pipe()
	defer clientConn.Close()

	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		srv.handleConnection(ctx, serverConn)
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("handleConnection did not exit after context cancellation")
	}
}

func TestServeGracefulShutdown(t *testing.T) {
	aofPath := filepath.Join(t.TempDir(), "test.aof")
	aof, err := OpenAOF(aofPath)
	if err != nil {
		t.Fatalf("OpenAOF: %v", err)
	}

	srv := NewServer(NewKVStore(), aof)
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}

	ctx, cancel := context.WithCancel(context.Background())
	serveDone := make(chan struct{})
	go func() {
		srv.Serve(ctx, ln)
		close(serveDone)
	}()

	conn, err := net.Dial("tcp", ln.Addr().String())
	if err != nil {
		t.Fatalf("net.Dial: %v", err)
	}
	defer conn.Close()

	if _, err := conn.Write([]byte("*3\r\n$3\r\nSET\r\n$1\r\nk\r\n$1\r\nv\r\n")); err != nil {
		t.Fatalf("Write: %v", err)
	}
	r := bufio.NewReader(conn)
	line, err := r.ReadString('\n')
	if err != nil {
		t.Fatalf("ReadString: %v", err)
	}
	if line != "+OK\r\n" {
		t.Fatalf("got %q, want +OK\\r\\n", line)
	}

	// Cancel context while the client connection is still open and idle.
	cancel()

	select {
	case <-serveDone:
	case <-time.After(time.Second):
		t.Fatal("Serve did not shut down promptly after context cancellation")
	}

	// Idle client should see EOF/closed connection.
	conn.SetReadDeadline(time.Now().Add(time.Second))
	if _, err := r.ReadByte(); err == nil {
		t.Fatal("expected idle client connection to be closed on shutdown")
	}

	// Listener should be closed to new connections.
	if c, err := net.DialTimeout("tcp", ln.Addr().String(), 200*time.Millisecond); err == nil {
		c.Close()
		t.Fatal("expected listener to refuse new connections after shutdown")
	}

	// Data written before shutdown should be persisted in the AOF.
	reopened, err := OpenAOF(aofPath)
	if err != nil {
		t.Fatalf("OpenAOF reopen: %v", err)
	}
	defer reopened.file.Close()

	store := NewKVStore()
	if err := reopened.Load(store); err != nil {
		t.Fatalf("Load: %v", err)
	}
	if v, ok := store.Get("k"); !ok || v != "v" {
		t.Fatalf("reloaded k = (%q, %v), want (\"v\", true)", v, ok)
	}
}

func TestHandleConnectionBadCommandAndWriteError(t *testing.T) {
	t.Run("invalid RESP exits handleConnection", func(t *testing.T) {
		aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
		if err != nil {
			t.Fatalf("OpenAOF: %v", err)
		}
		defer aof.file.Close()

		srv := NewServer(NewKVStore(), aof)
		serverConn, clientConn := net.Pipe()
		defer clientConn.Close()

		done := make(chan struct{})
		go func() {
			srv.handleConnection(context.Background(), serverConn)
			close(done)
		}()

		if _, err := clientConn.Write([]byte("BAD\r\n")); err != nil {
			t.Fatalf("Write: %v", err)
		}
		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("handleConnection did not exit on bad RESP")
		}
	})

	t.Run("write failure exits handleConnection", func(t *testing.T) {
		aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
		if err != nil {
			t.Fatalf("OpenAOF: %v", err)
		}
		defer aof.file.Close()

		srv := NewServer(NewKVStore(), aof)
		serverConn, clientConn := net.Pipe()

		done := make(chan struct{})
		go func() {
			srv.handleConnection(context.Background(), serverConn)
			close(done)
		}()

		if _, err := clientConn.Write([]byte("*1\r\n$4\r\nPING\r\n")); err != nil {
			t.Fatalf("Write: %v", err)
		}
		// Close client before reading response so server's write fails.
		clientConn.Close()

		select {
		case <-done:
		case <-time.After(time.Second):
			t.Fatal("handleConnection did not exit on write error")
		}
	})
}

type flakyListener struct {
	net.Listener
	errOnce bool
}

func (l *flakyListener) Accept() (net.Conn, error) {
	if !l.errOnce {
		l.errOnce = true
		return nil, errors.New("temporary accept error")
	}
	return l.Listener.Accept()
}

func TestServeAcceptErrorAndClosedAOFSync(t *testing.T) {
	aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
	if err != nil {
		t.Fatalf("OpenAOF: %v", err)
	}
	aof.file.Close() // exercise Sync() error path on shutdown

	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("net.Listen: %v", err)
	}
	flaky := &flakyListener{Listener: ln}

	srv := NewServer(NewKVStore(), aof)
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() {
		srv.Serve(ctx, flaky)
		close(done)
	}()

	time.Sleep(20 * time.Millisecond)
	cancel()

	select {
	case <-done:
	case <-time.After(time.Second):
		t.Fatal("Serve did not exit after cancel")
	}
}
