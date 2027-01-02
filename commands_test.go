package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func TestHandleCommandSetEX(t *testing.T) {
	tests := []struct {
		name     string
		args     []string
		wantResp string
		wantVal  string
		wantOK   bool
	}{
		{
			name:     "valid EX",
			args:     []string{"SET", "k1", "v1", "EX", "10"},
			wantResp: "+OK\r\n",
			wantVal:  "v1",
			wantOK:   true,
		},
		{
			name:     "lowercase ex",
			args:     []string{"SET", "k2", "v2", "ex", "5"},
			wantResp: "+OK\r\n",
			wantVal:  "v2",
			wantOK:   true,
		},
		{
			name:     "wrong arg count 4",
			args:     []string{"SET", "k3", "v3", "EX"},
			wantResp: "-ERR wrong number of arguments for 'set'\r\n",
		},
		{
			name:     "wrong arg count 2",
			args:     []string{"SET", "k3"},
			wantResp: "-ERR wrong number of arguments for 'set'\r\n",
		},
		{
			name:     "unsupported option",
			args:     []string{"SET", "k4", "v4", "PX", "100"},
			wantResp: "-ERR syntax error\r\n",
		},
		{
			name:     "zero ttl",
			args:     []string{"SET", "k5", "v5", "EX", "0"},
			wantResp: "-ERR invalid expire time in 'set' command\r\n",
		},
		{
			name:     "negative ttl",
			args:     []string{"SET", "k6", "v6", "EX", "-5"},
			wantResp: "-ERR invalid expire time in 'set' command\r\n",
		},
		{
			name:     "non-integer ttl",
			args:     []string{"SET", "k7", "v7", "EX", "abc"},
			wantResp: "-ERR invalid expire time in 'set' command\r\n",
		},
		{
			name:     "overflow ttl",
			args:     []string{"SET", "k8", "v8", "EX", "1000000001"},
			wantResp: "-ERR invalid expire time in 'set' command\r\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
			if err != nil {
				t.Fatalf("OpenAOF: %v", err)
			}
			srv := NewServer(NewKVStore(), aof)
			var buf bytes.Buffer
			if err := srv.handleCommand(&buf, tc.args); err != nil {
				t.Fatalf("handleCommand returned error: %v", err)
			}
			if got := buf.String(); got != tc.wantResp {
				t.Fatalf("got %q, want %q", got, tc.wantResp)
			}
			if tc.wantOK {
				val, ok := srv.store.Get(tc.args[1])
				if !ok || val != tc.wantVal {
					t.Fatalf("store.Get(%q) = (%q, %v), want (%q, true)", tc.args[1], val, ok, tc.wantVal)
				}
			}
		})
	}
}

func TestHandleCommandSetInvalidEXPreservesExistingKey(t *testing.T) {
	aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
	if err != nil {
		t.Fatalf("OpenAOF: %v", err)
	}
	srv := NewServer(NewKVStore(), aof)
	srv.store.Set("k", "original", time.Time{})

	var buf bytes.Buffer
	if err := srv.handleCommand(&buf, []string{"SET", "k", "new", "EX", "-1"}); err != nil {
		t.Fatalf("handleCommand returned error: %v", err)
	}
	if got := buf.String(); got != "-ERR invalid expire time in 'set' command\r\n" {
		t.Fatalf("got %q, want invalid expire time error", got)
	}
	if val, ok := srv.store.Get("k"); !ok || val != "original" {
		t.Fatalf("expected existing key to remain %q, got (%q, %v)", "original", val, ok)
	}
}

func TestHandleCommandCore(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(*Server)
		args     []string
		wantResp string
		wantErr  bool
	}{
		{
			name:    "empty args",
			args:    nil,
			wantErr: true,
		},
		{
			name:     "ping no args",
			args:     []string{"PING"},
			wantResp: "+PONG\r\n",
		},
		{
			name:     "ping with message",
			args:     []string{"ping", "hello"},
			wantResp: "$5\r\nhello\r\n",
		},
		{
			name:     "ping wrong arg count",
			args:     []string{"PING", "a", "b"},
			wantResp: "-ERR wrong number of arguments for 'ping'\r\n",
		},
		{
			name:     "echo valid",
			args:     []string{"ECHO", "world"},
			wantResp: "$5\r\nworld\r\n",
		},
		{
			name:     "echo wrong arg count",
			args:     []string{"ECHO"},
			wantResp: "-ERR wrong number of arguments for 'echo'\r\n",
		},
		{
			name:     "get missing",
			args:     []string{"GET", "missing"},
			wantResp: "$-1\r\n",
		},
		{
			name: "get hit",
			setup: func(s *Server) {
				s.store.Set("k", "v", time.Time{})
			},
			args:     []string{"GET", "k"},
			wantResp: "$1\r\nv\r\n",
		},
		{
			name: "get expired",
			setup: func(s *Server) {
				s.store.Set("k", "v", time.Now().Add(-time.Second))
			},
			args:     []string{"GET", "k"},
			wantResp: "$-1\r\n",
		},
		{
			name:     "get wrong arg count",
			args:     []string{"GET"},
			wantResp: "-ERR wrong number of arguments for 'get'\r\n",
		},
		{
			name: "del multiple",
			setup: func(s *Server) {
				s.store.Set("a", "1", time.Time{})
				s.store.Set("b", "2", time.Time{})
				s.store.Set("exp", "3", time.Now().Add(-time.Second))
			},
			args:     []string{"DEL", "a", "b", "missing", "exp"},
			wantResp: ":2\r\n",
		},
		{
			name:     "del wrong arg count",
			args:     []string{"DEL"},
			wantResp: "-ERR wrong number of arguments for 'del'\r\n",
		},
		{
			name:     "unknown command",
			args:     []string{"NOPE"},
			wantResp: "-ERR unknown command\r\n",
		},
		{
			name:     "rewriteaof valid",
			args:     []string{"REWRITEAOF"},
			wantResp: "+OK\r\n",
		},
		{
			name:     "rewriteaof wrong arg count",
			args:     []string{"REWRITEAOF", "extra"},
			wantResp: "-ERR wrong number of arguments for 'rewriteaof'\r\n",
		},
		{
			name: "flushall valid",
			setup: func(s *Server) {
				s.store.Set("k", "v", time.Time{})
			},
			args:     []string{"FLUSHALL"},
			wantResp: "+OK\r\n",
		},
		{
			name:     "flushall wrong arg count",
			args:     []string{"FLUSHALL", "extra"},
			wantResp: "-ERR wrong number of arguments for 'flushall'\r\n",
		},
		{
			name:     "info wrong arg count",
			args:     []string{"INFO", "extra"},
			wantResp: "-ERR wrong number of arguments for 'info'\r\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
			if err != nil {
				t.Fatalf("OpenAOF: %v", err)
			}
			srv := NewServer(NewKVStore(), aof)
			if tc.setup != nil {
				tc.setup(srv)
			}
			var buf bytes.Buffer
			err = srv.handleCommand(&buf, tc.args)
			if (err != nil) != tc.wantErr {
				t.Fatalf("handleCommand error = %v, wantErr = %v", err, tc.wantErr)
			}
			if got := buf.String(); got != tc.wantResp {
				t.Fatalf("got %q, want %q", got, tc.wantResp)
			}
		})
	}
}

func TestHandleCommandInfo(t *testing.T) {
	aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
	if err != nil {
		t.Fatalf("OpenAOF: %v", err)
	}
	defer aof.file.Close()

	srv := NewServer(NewKVStore(), aof)
	srv.store.Set("k", "v", time.Time{})
	srv.connected.Add(2)
	srv.processed.Add(5)

	var buf bytes.Buffer
	if err := srv.handleCommand(&buf, []string{"INFO"}); err != nil {
		t.Fatalf("handleCommand INFO: %v", err)
	}
	got := buf.String()
	for _, want := range []string{
		"connected_clients: 2",
		"total_commands_processed: 5",
		"keys: 1",
		"store_memory:",
		"heap_memory:",
	} {
		if !strings.Contains(got, want) {
			t.Fatalf("INFO output %q missing %q", got, want)
		}
	}
}

func TestHandleCommandAOFErrors(t *testing.T) {
	tests := []struct {
		name     string
		setup    func(*Server)
		args     []string
		wantResp string
	}{
		{
			name:     "SET append failure",
			args:     []string{"SET", "k", "v"},
			wantResp: "-ERR failed to append to AOF\r\n",
		},
		{
			name: "DEL append failure",
			setup: func(s *Server) {
				s.store.Set("k", "v", time.Time{})
			},
			args:     []string{"DEL", "k"},
			wantResp: "-ERR failed to append to AOF\r\n",
		},
		{
			name: "REWRITEAOF failure",
			setup: func(s *Server) {
				if err := os.Mkdir(s.aof.file.Name()+".tmp", 0755); err != nil {
					panic(err)
				}
			},
			args:     []string{"REWRITEAOF"},
			wantResp: "-ERR failed to rewrite AOF\r\n",
		},
		{
			name:     "FLUSHALL failure",
			args:     []string{"FLUSHALL"},
			wantResp: "-ERR failed to clear AOF\r\n",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
			if err != nil {
				t.Fatalf("OpenAOF: %v", err)
			}
			srv := NewServer(NewKVStore(), aof)
			if tc.setup != nil {
				tc.setup(srv)
			}
			aof.file.Close()

			var buf bytes.Buffer
			if err := srv.handleCommand(&buf, tc.args); err != nil {
				t.Fatalf("handleCommand returned error: %v", err)
			}
			if got := buf.String(); got != tc.wantResp {
				t.Fatalf("got %q, want %q", got, tc.wantResp)
			}
		})
	}
}

func TestHandleCommandFlushAllClearsStoreAndAOF(t *testing.T) {
	aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
	if err != nil {
		t.Fatalf("OpenAOF: %v", err)
	}
	defer aof.file.Close()

	srv := NewServer(NewKVStore(), aof)
	var buf bytes.Buffer
	if err := srv.handleCommand(&buf, []string{"SET", "k", "v"}); err != nil {
		t.Fatalf("SET: %v", err)
	}
	buf.Reset()

	if err := srv.handleCommand(&buf, []string{"FLUSHALL"}); err != nil {
		t.Fatalf("FLUSHALL: %v", err)
	}
	if buf.String() != "+OK\r\n" {
		t.Fatalf("got %q, want +OK\\r\\n", buf.String())
	}
	if srv.store.Len() != 0 {
		t.Fatalf("store.Len() = %d, want 0", srv.store.Len())
	}
	reloaded := NewKVStore()
	if err := aof.Load(reloaded); err != nil {
		t.Fatalf("aof.Load: %v", err)
	}
	if reloaded.Len() != 0 {
		t.Fatalf("reloaded.Len() = %d, want 0", reloaded.Len())
	}
}
