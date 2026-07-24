package internal

import (
	"sync"
	"time"
)

// Cache for the pokedex
// Holds a map of entries and a mutex for manipulation protection
type Cache struct {
	cache map[string]cacheEntry
	reap  time.Duration
	mu    *sync.Mutex
}

// Single item of the cache containing data and time created
type cacheEntry struct {
	createdAt time.Time
	val       []byte
}

// Creates and returns a new cache struct
func NewCache(interval time.Duration) Cache {
	c := Cache{}
	c.mu = &sync.Mutex{}
	c.mu.Lock()
	defer c.mu.Unlock()
	c.cache = make(map[string]cacheEntry, 0)
	c.reap = interval
	go c.reapLoop()
	return c
}

// Adds a new element to the cache
func (c *Cache) Add(key string, val []byte) {
	c.mu.Lock()
	defer c.mu.Unlock()

	entry := cacheEntry{time.Now(), val}
	c.cache[key] = entry
}

// Retrieves an element with specified key from the cache
func (c *Cache) Get(key string) ([]byte, bool) {
	val, exist := c.cache[key]
	if exist {
		return val.val, exist
	} else {
		return nil, exist
	}
}

// Creates a loop to remove older entries from the cache
func (c *Cache) reapLoop() {
	tick := time.NewTicker(c.reap)
	for range tick.C {
		c.mu.Lock()
		for key, val := range c.cache {
			if time.Since(val.createdAt) > c.reap {
				delete(c.cache, key)
			}
		}
		c.mu.Unlock()
	}
}
