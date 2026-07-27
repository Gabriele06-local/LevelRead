package ratelimit

import (
	"fmt"
	"sync"
	"time"

	"github.com/levelread/backend/internal/kv"
	"golang.org/x/time/rate"
)

type RateLimiter struct {
	kv      *kv.Client
	mu      sync.RWMutex
	clients map[string]*rate.Limiter
	rps     rate.Limit
	burst   int
}

func New(kvClient *kv.Client, rps float64, burst int) *RateLimiter {
	return &RateLimiter{
		kv:      kvClient,
		clients: make(map[string]*rate.Limiter),
		rps:     rate.Limit(rps),
		burst:   burst,
	}
}

func (rl *RateLimiter) Allow(key string) bool {
	if rl.kv != nil {
		return rl.allowRedis(key)
	}
	return rl.allowMemory(key)
}

func (rl *RateLimiter) allowRedis(key string) bool {
	now := time.Now().Unix()
	redisKey := fmt.Sprintf("rl:%s:%d", key, now)

	n, err := rl.kv.Incr(redisKey)
	if err != nil {
		return rl.allowMemory(key)
	}

	if n == 1 {
		rl.kv.Expire(redisKey, 2)
	}

	return n <= rl.burst
}

func (rl *RateLimiter) allowMemory(key string) bool {
	rl.mu.RLock()
	limiter, exists := rl.clients[key]
	rl.mu.RUnlock()

	if !exists {
		limiter = rate.NewLimiter(rl.rps, rl.burst)
		rl.mu.Lock()
		rl.clients[key] = limiter
		rl.mu.Unlock()
	}

	return limiter.Allow()
}
