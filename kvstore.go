package main

import (
	"sync"
	"time"
)

type entry struct {
	value  string
	expiry time.Time
}

type KVStore struct {
	mu   sync.RWMutex
	data map[string]entry
}

func (e entry) isExpired() bool {
	return !e.expiry.IsZero() && time.Now().After(e.expiry)
}

func NewKVStore() *KVStore {
	return &KVStore{data: make(map[string]entry)}
}

func (s *KVStore) deleteExpiredKeys() {
	s.mu.Lock()
	defer s.mu.Unlock()
	now := time.Now()
	for key, e := range s.data {
		if !e.expiry.IsZero() && now.After(e.expiry) {
			delete(s.data, key)
		}
	}
}

func (s *KVStore) Set(key, value string, ttl time.Duration) {
	s.mu.Lock()
	defer s.mu.Unlock()
	e := entry{value: value}
	if ttl > 0 {
		e.expiry = time.Now().Add(ttl)
	}
	s.data[key] = e
}

func (s *KVStore) Get(key string) (string, bool) {
	s.mu.RLock()
	e, ok := s.data[key]
	if !ok {
		s.mu.RUnlock()
		return "", false
	}
	if !e.isExpired() {
		s.mu.RUnlock()
		return e.value, true
	}
	s.mu.RUnlock()

	s.mu.Lock()
	defer s.mu.Unlock()
	if e, ok := s.data[key]; ok && e.isExpired() {
		delete(s.data, key)
	}
	return "", false
}

func (s *KVStore) Del(key string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	e, ok := s.data[key]
	if !ok {
		return false
	}
	delete(s.data, key)
	return !e.isExpired()
}

func (s *KVStore) StartCleaner(interval time.Duration) {
	ticker := time.NewTicker(interval)
	go func() {
		for range ticker.C {
			s.deleteExpiredKeys()
		}
	}()
}
