package mocks

import (
	"context"
	"fmt"
	"sync"
	"time"
)

type CacheEntry struct {
	Value      interface{}
	Expiration time.Time
}

type InMemoryRedisClient struct {
	mu    sync.RWMutex
	cache map[string]CacheEntry
}

func NewInMemoryRedisClient() *InMemoryRedisClient {
	client := &InMemoryRedisClient{
		cache: make(map[string]CacheEntry),
	}
	
	// Start cleanup goroutine
	go client.cleanupExpired()
	
	return client
}

func (r *InMemoryRedisClient) SetNX(ctx context.Context, key string, value interface{}, expiration time.Duration) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()

	// Check if key already exists and not expired
	if entry, exists := r.cache[key]; exists {
		if time.Now().Before(entry.Expiration) {
			return false, nil // Key already exists
		}
	}

	// Set the key with expiration
	r.cache[key] = CacheEntry{
		Value:      value,
		Expiration: time.Now().Add(expiration),
	}

	return true, nil
}

func (r *InMemoryRedisClient) Del(ctx context.Context, key string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	delete(r.cache, key)
	return nil
}

func (r *InMemoryRedisClient) Get(ctx context.Context, key string) (interface{}, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entry, exists := r.cache[key]
	if !exists {
		return nil, fmt.Errorf("key not found: %s", key)
	}

	if time.Now().After(entry.Expiration) {
		return nil, fmt.Errorf("key expired: %s", key)
	}

	return entry.Value, nil
}

func (r *InMemoryRedisClient) Set(ctx context.Context, key string, value interface{}, expiration time.Duration) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.cache[key] = CacheEntry{
		Value:      value,
		Expiration: time.Now().Add(expiration),
	}

	return nil
}

func (r *InMemoryRedisClient) Exists(ctx context.Context, key string) (bool, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	entry, exists := r.cache[key]
	if !exists {
		return false, nil
	}

	if time.Now().After(entry.Expiration) {
		return false, nil
	}

	return true, nil
}

func (r *InMemoryRedisClient) cleanupExpired() {
	ticker := time.NewTicker(1 * time.Minute)
	defer ticker.Stop()

	for range ticker.C {
		r.mu.Lock()
		now := time.Now()
		for key, entry := range r.cache {
			if now.After(entry.Expiration) {
				delete(r.cache, key)
			}
		}
		r.mu.Unlock()
	}
}

func (r *InMemoryRedisClient) GetAllKeys() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	keys := make([]string, 0, len(r.cache))
	now := time.Now()
	
	for key, entry := range r.cache {
		if now.Before(entry.Expiration) {
			keys = append(keys, key)
		}
	}

	return keys
}

func (r *InMemoryRedisClient) Clear() {
	r.mu.Lock()
	defer r.mu.Unlock()

	r.cache = make(map[string]CacheEntry)
}