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
