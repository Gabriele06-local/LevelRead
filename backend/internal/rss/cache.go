package rss

import (
	"sync"
	"time"
)

type Cache struct {
	mu      sync.RWMutex
	items   []Item
	expires time.Time
	ttl     time.Duration
}

func NewCache(ttl time.Duration) *Cache {
	return &Cache{ttl: ttl}
}

func (c *Cache) Get() ([]Item, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.items != nil && time.Now().Before(c.expires) {
		return c.items, true
	}
	return nil, false
}

func (c *Cache) Set(items []Item) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = items
	c.expires = time.Now().Add(c.ttl)
}
