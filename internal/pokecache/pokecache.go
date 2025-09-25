package pokecache

import (
	"sync"
	"time"
)

type Cache struct {
	Entries map[string]cacheEntry
	mu      *sync.Mutex
}

type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

func NewCache(interval time.Duration) Cache {
	cache := Cache{
		Entries: map[string]cacheEntry{},
		mu:      &sync.Mutex{},
	}

	cache.reapLoop(interval)

	return cache
}

func (c *Cache) reapLoop(interval time.Duration) {

	ticker := time.NewTicker(interval)

	go func() {
		for range ticker.C {
			c.mu.Lock()
			for key, entry := range c.Entries {
				if entry.createdAt.Add(interval).Before(time.Now()) {
					delete(c.Entries, key)
				}
			}
			c.mu.Unlock()
		}
	}()
}

func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.Entries[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) (val []byte, found bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.Entries[key]
	if !ok {
		return []byte{}, false
	}

	return entry.val, true
}
