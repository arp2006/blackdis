package main

import (
	"sync"
	"testing"
	"time"
)

func TestKVStoreConcurrent(t *testing.T) {
	kv := NewKVStore()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			kv.Set("k", "v", time.Time{})
			kv.Get("k")
			kv.Del("k")
		}()
	}
	wg.Wait()
}

func TestKVStoreTTL(t *testing.T) {
	kv := NewKVStore()
	kv.Set("persist", "v1", time.Time{})
	kv.Set("ephemeral", "v2", time.Now().Add(15*time.Millisecond))

	if v, ok := kv.Get("ephemeral"); !ok || v != "v2" {
		t.Fatalf("expected (v2, true), got (%q, %v)", v, ok)
	}

	time.Sleep(25 * time.Millisecond)

	if v, ok := kv.Get("ephemeral"); ok || v != "" {
		t.Fatalf("expected expired key to return (\"\", false), got (%q, %v)", v, ok)
	}
	if v, ok := kv.Get("persist"); !ok || v != "v1" {
		t.Fatalf("expected persistent key (v1, true), got (%q, %v)", v, ok)
	}
}

func TestKVStoreDelExpired(t *testing.T) {
	kv := NewKVStore()
	kv.Set("k", "v", time.Now().Add(15*time.Millisecond))
	time.Sleep(25 * time.Millisecond)

	if kv.Del("k") {
		t.Fatal("expected Del on expired key to return false")
	}
}

func TestKVStoreDeleteExpiredKeys(t *testing.T) {
	kv := NewKVStore()
	kv.Set("persist", "v1", time.Time{})
	kv.Set("expired", "v2", time.Now().Add(15*time.Millisecond))
	time.Sleep(25 * time.Millisecond)

	kv.deleteExpiredKeys()

	if _, ok := kv.data["expired"]; ok {
		t.Fatal("expected expired key to be removed by deleteExpiredKeys")
	}
	if v, ok := kv.Get("persist"); !ok || v != "v1" {
		t.Fatalf("expected persistent key (v1, true), got (%q, %v)", v, ok)
	}
}

func TestKVStoreLenAndUsedMemory(t *testing.T) {
	kv := NewKVStore()
	if got := kv.Len(); got != 0 {
		t.Fatalf("empty Len() = %d, want 0", got)
	}
	if got := kv.UsedMemory(); got != 0 {
		t.Fatalf("empty UsedMemory() = %d, want 0", got)
	}

	kv.Set("ab", "cde", time.Time{})
	if got := kv.Len(); got != 1 {
		t.Fatalf("Len() = %d, want 1", got)
	}
	if got := kv.UsedMemory(); got <= 5 {
		t.Fatalf("UsedMemory() = %d, expected > 5", got)
	}

	kv.Del("ab")
	if got := kv.Len(); got != 0 {
		t.Fatalf("Len() after Del = %d, want 0", got)
	}
	if got := kv.UsedMemory(); got != 0 {
		t.Fatalf("UsedMemory() after Del = %d, want 0", got)
	}
}

func TestKVStoreStartCleaner(t *testing.T) {
	kv := NewKVStore()
	kv.StartCleaner(10 * time.Millisecond)
	kv.Set("temp", "v", time.Now().Add(15*time.Millisecond))

	deadline := time.Now().Add(500 * time.Millisecond)
	for time.Now().Before(deadline) {
		kv.mu.RLock()
		_, exists := kv.data["temp"]
		kv.mu.RUnlock()
		if !exists {
			return
		}
		time.Sleep(10 * time.Millisecond)
	}
	t.Fatal("expected StartCleaner to remove expired key")
}

func TestKVStoreClear(t *testing.T) {
	kv := NewKVStore()
	kv.Set("a", "1", time.Time{})
	kv.Set("b", "2", time.Now().Add(time.Minute))

	kv.Clear()

	if kv.Len() != 0 {
		t.Fatalf("Len() after Clear = %d, want 0", kv.Len())
	}
	if _, ok := kv.Get("a"); ok {
		t.Fatal("expected key 'a' to be removed after Clear")
	}
	if _, ok := kv.Get("b"); ok {
		t.Fatal("expected key 'b' to be removed after Clear")
	}
}
