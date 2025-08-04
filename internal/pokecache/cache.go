package pokecache

import (
	"sync"
	"time"
)

type cacheEntry struct {
	time time.Time
	val []byte
}

type Cache struct {
	data map[string]cacheEntry
	lock sync.RWMutex
}

func (c *Cache) Add(key string, val []byte) {
	c.lock.Lock()
	defer c.lock.Unlock()
	c.data[key] = cacheEntry{
		time: time.Now(),
		val: val,
	}
}

func (c *Cache) Get(key string) ([]byte, bool) {
	c.lock.Lock()
	defer c.lock.Unlock()
	entry, ok := c.data[key]
	if !ok {
		return nil, false
	} else {
		return entry.val, true
	}
}

func (c *Cache) ReadLoop(interval time.Duration) {
	for key, value := range c.data {
		if interval < time.Since(value.time) {
			delete (c.data, key)
		}
	}
}

func NewCache(interval time.Duration, data []byte) *Cache {
	cache := &Cache{
		data: make(map[string]cacheEntry),
		lock: sync.RWMutex{},
	}
	go cache.ReadLoop(interval)
	return cache
}