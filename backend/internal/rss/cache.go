package rss

import (
	"encoding/json"
	"sync"
	"time"

	"github.com/levelread/backend/internal/kv"
)

const cacheKey = "rss:items"

type Cache struct {
	kv      *kv.Client
	mu      sync.RWMutex
	items   []Item
	expires time.Time
	ttl     time.Duration
}

func NewCache(kvClient *kv.Client, ttl time.Duration) *Cache {
	return &Cache{kv: kvClient, ttl: ttl}
}

func (c *Cache) Get() ([]Item, bool) {
	if c.kv != nil {
		return c.getRedis()
	}
	return c.getMemory()
}

func (c *Cache) Set(items []Item) {
	if c.kv != nil {
		c.setRedis(items)
		return
	}
	c.setMemory(items)
}

func (c *Cache) getRedis() ([]Item, bool) {
	data, err := c.kv.Get(cacheKey)
	if err != nil || data == "" {
		return nil, false
	}
	var items []Item
	if err := json.Unmarshal([]byte(data), &items); err != nil {
		return nil, false
	}
	return items, true
}

func (c *Cache) setRedis(items []Item) {
	data, err := json.Marshal(items)
	if err != nil {
		return
	}
	c.kv.Set(cacheKey, string(data), int(c.ttl.Seconds()))
}

func (c *Cache) getMemory() ([]Item, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()
	if c.items != nil && time.Now().Before(c.expires) {
		return c.items, true
	}
	return nil, false
}

func (c *Cache) setMemory(items []Item) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.items = items
	c.expires = time.Now().Add(c.ttl)
}
