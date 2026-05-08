package main

import (
	"sync"
	"time"
)

type FixedWindow struct {
	limit     int
	window    time.Duration
	count     int
	windowEnd time.Time
	mu        sync.Mutex
}

func NewFixedWindow(limit int, window time.Duration) *FixedWindow {
	return &FixedWindow{
		limit:     limit,
		window:    window,
		windowEnd: time.Now().Add(window),
	}
}

func (fw *FixedWindow) Allow() bool {
	return fw.AllowN(1)
}

func (fw *FixedWindow) AllowN(n int) bool {
	fw.mu.Lock()
	defer fw.mu.Unlock()

	now := time.Now()
	if now.After(fw.windowEnd) {
		fw.count = 0
		fw.windowEnd = now.Add(fw.window)
	}

	if fw.count + n <= fw.limit {
		fw.count += n
		return true
	}

	return false
}
