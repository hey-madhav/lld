package main

import "sync"

type LimitManager struct {
	limiters map[string]RateLimiter
	mu       sync.RWMutex
	factory  func() RateLimiter
}

func NewLimitManager(factory func() RateLimiter) *LimitManager {
	return &LimitManager{
		limiters: make(map[string]RateLimiter),
		factory:  factory,
	}
}

func (m *LimitManager) getLimiter(key string) RateLimiter {
	m.mu.RLock()
	limiter, exists := m.limiters[key]
	m.mu.RUnlock()

	if exists {
		return limiter
	}

	m.mu.Lock()
	defer m.mu.Unlock()

	if limiter, exists = m.limiters[key]; exists {
		return limiter
	}

	limiter = m.factory()
	m.limiters[key] = limiter
	return limiter
}

func (m *LimitManager) Allow(key string) bool {
	limiter := m.getLimiter(key)
	return limiter.Allow()
}
