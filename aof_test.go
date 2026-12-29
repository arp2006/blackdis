package main

import (
	"path/filepath"
	"strconv"
	"testing"
	"time"
)

func TestAOFLoad(t *testing.T) {
	path := filepath.Join(t.TempDir(), "appendonly.aof")
	aof, err := OpenAOF(path)
	if err != nil {
		t.Fatalf("OpenAOF: %v", err)
	}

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
