package internal

import (
	"fmt"
	"sync"
	"testing"
	"time"
)

func TestCacheAddAndGet(t *testing.T) {
	cache := NewCache()
	key := "testKey"
	value := []byte("testValue")

	cache.Add(key, value)

	retrievedValue, exists := cache.Get(key)
	if !exists {
		t.Fatalf("expected key %s to exist in cache", key)
	}

	if string(retrievedValue) != string(value) {
		t.Fatalf("expected value %s, got %s", value, retrievedValue)
	}
}

func TestCacheSize(t *testing.T) {
	cache := NewCache()
	if size := cache.Size(); size != 0 {
		t.Fatalf("expected cache size 0, got %d", size)
	}

	cache.Add("key1", []byte("value1"))
	cache.Add("key2", []byte("value2"))

	if size := cache.Size(); size != 2 {
		t.Fatalf("expected cache size 2, got %d", size)
	}
}

func TestCacheReap(t *testing.T) {
	cache := &Cache{
		entries:  make(map[string]cacheEntry),
		mu:       &sync.RWMutex{},
		interval: 1 * time.Second,
	}

	cache.Add("oldKey", []byte("oldValue"))
	time.Sleep(2 * time.Second) // Wait for the entry to become stale
	cache.reap()

	if size := cache.Size(); size != 0 {
		t.Fatalf("expected cache size 0 after reaping, got %d", size)
	}
}

func TestCacheConcurrentAccess(t *testing.T) {
	cache := NewCache()
	var wg sync.WaitGroup
	numGoroutines := 100
	numEntries := 100

	// Concurrently add entries
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numEntries; j++ {
				key := fmt.Sprintf("key-%d-%d", id, j)
				value := []byte(fmt.Sprintf("value-%d-%d", id, j))
				cache.Add(key, value)
			}
		}(i)
	}

	wg.Wait()

	expectedSize := numGoroutines * numEntries
	if size := cache.Size(); size != expectedSize {
		t.Fatalf("expected cache size %d, got %d", expectedSize, size)
	}

	// Concurrently get entries
	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func(id int) {
			defer wg.Done()
			for j := 0; j < numEntries; j++ {
				key := fmt.Sprintf("key-%d-%d", id, j)
				if _, exists := cache.Get(key); !exists {
					t.Errorf("expected key %s to exist in cache", key)
				}
			}
		}(i)
	}

	wg.Wait()
}
