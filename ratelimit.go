package main

import (
	"sync"
	"time"
)

type RateLimiter struct {
	limits map[string]*HostLimiter
	mu     sync.RWMutex
}

type HostLimiter struct {
	lastRequest time.Time
	minDelay    time.Duration
	mu          sync.Mutex
}

func NewRateLimiter(defaultDelay time.Duration) *RateLimiter {
	return &RateLimiter{
		limits: make(map[string]*HostLimiter),
	}
}

func (rl *RateLimiter) getHostLimiter(host string, minDelay time.Duration) *HostLimiter {
	rl.mu.RLock()
	limiter, exists := rl.limits[host]
	rl.mu.RUnlock()

	if exists {
		return limiter
	}

	rl.mu.Lock()
	defer rl.mu.Unlock()

	limiter, exists = rl.limits[host]
	if exists {
		return limiter
	}

	limiter = &HostLimiter{
		lastRequest: time.Time{},
		minDelay:    minDelay,
	}
	rl.limits[host] = limiter
	return limiter
}

func (rl *RateLimiter) Wait(host string, minDelay time.Duration) {
	limiter := rl.getHostLimiter(host, minDelay)
	limiter.mu.Lock()
	defer limiter.mu.Unlock()

	if !limiter.lastRequest.IsZero() {
		elapsed := time.Since(limiter.lastRequest)
		if elapsed < limiter.minDelay {
			time.Sleep(limiter.minDelay - elapsed)
		}
	}

	limiter.lastRequest = time.Now()
}

func (rl *RateLimiter) SetHostDelay(host string, delay time.Duration) {
	limiter := rl.getHostLimiter(host, delay)
	limiter.mu.Lock()
	defer limiter.mu.Unlock()
	limiter.minDelay = delay
}