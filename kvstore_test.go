package main

import (
	"sync"
	"testing"
)

func TestKVStoreConcurrent(t *testing.T) {
	kv := NewKVStore()
	var wg sync.WaitGroup
	for i := 0; i < 100; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			kv.Set("k", "v")
			kv.Get("k")
			kv.Del("k")
		}()
	}
	wg.Wait()
}
