package main

import (
	"os"
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestOpenAOFError(t *testing.T) {
	badPath := filepath.Join(t.TempDir(), "nonexistent", "appendonly.aof")
	if _, err := OpenAOF(badPath); err == nil {
		t.Fatal("expected OpenAOF to fail for nonexistent parent directory")
	}
}

func TestAOFLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "appendonly.aof")
	aof, err := OpenAOF(path)
	if err != nil {
		t.Fatalf("OpenAOF: %v", err)
	}
	defer aof.file.Close()

	futureMS := strconv.FormatInt(time.Now().Add(10*time.Second).UnixMilli(), 10)
	pastMS := strconv.FormatInt(time.Now().Add(-10*time.Second).UnixMilli(), 10)

	if err := aof.Append("SET", "k1", "v1"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := aof.Append("SET", "k2", "v2", "PXAT", futureMS); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := aof.Append("SET", "expired", "old"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := aof.Append("SET", "expired", "new", "PXAT", pastMS); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := aof.Append("SET", "deleted", "v3"); err != nil {
		t.Fatalf("Append: %v", err)
	}
	if err := aof.Append("DEL", "deleted"); err != nil {
		t.Fatalf("Append: %v", err)
	}

	store := NewKVStore()
	if err := aof.Load(store); err != nil {
		t.Fatalf("Load: %v", err)
	}

	if v, ok := store.Get("k1"); !ok || v != "v1" {
		t.Fatalf("k1 = (%q, %v), want (\"v1\", true)", v, ok)
	}
	if v, ok := store.Get("k2"); !ok || v != "v2" {
		t.Fatalf("k2 = (%q, %v), want (\"v2\", true)", v, ok)
	}
	if v, ok := store.Get("expired"); ok || v != "" {
		t.Fatalf("expired = (%q, %v), want (\"\", false)", v, ok)
	}
	if v, ok := store.Get("deleted"); ok || v != "" {
		t.Fatalf("deleted = (%q, %v), want (\"\", false)", v, ok)
	}
}

func TestAOFLoadErrors(t *testing.T) {
	t.Run("closed file seek error", func(t *testing.T) {
		aof, err := OpenAOF(filepath.Join(t.TempDir(), "test.aof"))
		if err != nil {
			t.Fatalf("OpenAOF: %v", err)
		}
		aof.file.Close()
		if err := aof.Load(NewKVStore()); err == nil {
			t.Fatal("expected Load on closed file to fail")
		}
	})

	t.Run("corrupt RESP", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "bad.aof")
		if err := os.WriteFile(path, []byte("NOT_RESP\r\n"), 0644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		aof, err := OpenAOF(path)
		if err != nil {
			t.Fatalf("OpenAOF: %v", err)
		}
		defer aof.file.Close()
		if err := aof.Load(NewKVStore()); err == nil {
			t.Fatal("expected Load on corrupt RESP to fail")
		}
	})

	t.Run("invalid SET arg count", func(t *testing.T) {
		aof, err := OpenAOF(filepath.Join(t.TempDir(), "badset.aof"))
		if err != nil {
			t.Fatalf("OpenAOF: %v", err)
		}
		defer aof.file.Close()
		if err := aof.Append("SET", "onlykey"); err != nil {
			t.Fatalf("Append: %v", err)
		}
		if err := aof.Load(NewKVStore()); err == nil {
			t.Fatal("expected Load on short SET command to fail")
		}
	})

	t.Run("invalid PXAT timestamp", func(t *testing.T) {
		aof, err := OpenAOF(filepath.Join(t.TempDir(), "badpxat.aof"))
		if err != nil {
			t.Fatalf("OpenAOF: %v", err)
		}
		defer aof.file.Close()
		if err := aof.Append("SET", "k", "v", "PXAT", "notanumber"); err != nil {
			t.Fatalf("Append: %v", err)
		}
		if err := aof.Load(NewKVStore()); err == nil {
			t.Fatal("expected Load on invalid PXAT timestamp to fail")
		}
	})

	t.Run("truncated trailing command is ignored", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "truncated.aof")
		content := "*3\r\n$3\r\nSET\r\n$1\r\nk\r\n$1\r\nv\r\n*3\r\n$3\r\nSET\r\n$2\r\nk2\r\n$5\r\nab"
		if err := os.WriteFile(path, []byte(content), 0644); err != nil {
			t.Fatalf("WriteFile: %v", err)
		}
		aof, err := OpenAOF(path)
		if err != nil {
			t.Fatalf("OpenAOF: %v", err)
		}
		defer aof.file.Close()

		store := NewKVStore()
		if err := aof.Load(store); err != nil {
			t.Fatalf("Load: %v", err)
		}
		if v, ok := store.Get("k"); !ok || v != "v" {
			t.Fatalf("k = (%q, %v), want (\"v\", true)", v, ok)
		}
		if _, ok := store.Get("k2"); ok {
			t.Fatal("expected incomplete trailing SET to be ignored")
		}
	})
}

func TestAOFRewriteAndClear(t *testing.T) {
	path := filepath.Join(t.TempDir(), "appendonly.aof")
	aof, err := OpenAOF(path)
	if err != nil {
		t.Fatalf("OpenAOF: %v", err)
	}
	defer func() { aof.file.Close() }()

	store := NewKVStore()
	store.Set("k1", "v2", time.Time{})
	store.Set("ttl", "v3", time.Now().Add(10*time.Second))
	store.Set("expired", "old", time.Now().Add(-10*time.Second))

	if err := aof.Rewrite(store); err != nil {
		t.Fatalf("Rewrite: %v", err)
	}
	if err := aof.Append("SET", "after", "rewrite"); err != nil {
		t.Fatalf("Append after Rewrite: %v", err)
	}

	reloaded := NewKVStore()
	if err := aof.Load(reloaded); err != nil {
		t.Fatalf("Load after Rewrite: %v", err)
	}
	if v, ok := reloaded.Get("k1"); !ok || v != "v2" {
		t.Fatalf("k1 = (%q, %v), want (\"v2\", true)", v, ok)
	}
	if v, ok := reloaded.Get("ttl"); !ok || v != "v3" {
		t.Fatalf("ttl = (%q, %v), want (\"v3\", true)", v, ok)
	}
	if v, ok := reloaded.Get("after"); !ok || v != "rewrite" {
		t.Fatalf("after = (%q, %v), want (\"rewrite\", true)", v, ok)
	}
	if _, ok := reloaded.Get("expired"); ok {
		t.Fatal("expected expired key to be omitted by Rewrite")
	}

	if err := aof.Clear(); err != nil {
		t.Fatalf("Clear: %v", err)
	}
	cleared := NewKVStore()
	if err := aof.Load(cleared); err != nil {
		t.Fatalf("Load after Clear: %v", err)
	}
	if cleared.Len() != 0 {
		t.Fatalf("expected empty store after Clear, got %d keys", cleared.Len())
	}
}

func TestAOFRewriteAndClearErrors(t *testing.T) {
	t.Run("rewrite fails when tmp path is a directory", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "appendonly.aof")
		aof, err := OpenAOF(path)
		if err != nil {
			t.Fatalf("OpenAOF: %v", err)
		}
		defer aof.file.Close()

		if err := os.Mkdir(path+".tmp", 0755); err != nil {
			t.Fatalf("Mkdir: %v", err)
		}
		if err := aof.Rewrite(NewKVStore()); err == nil {
			t.Fatal("expected Rewrite to fail when .tmp is a directory")
		}
	})

	t.Run("clear fails on closed file", func(t *testing.T) {
		aof, err := OpenAOF(filepath.Join(t.TempDir(), "appendonly.aof"))
		if err != nil {
			t.Fatalf("OpenAOF: %v", err)
		}
		aof.file.Close()
		if err := aof.Clear(); err == nil {
			t.Fatal("expected Clear on closed file to fail")
		}
	})
}
