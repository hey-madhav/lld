package main

import "time"

func main() {
	manager := NewLimitManager(func() RateLimiter {
		return NewTokenBucket(5, 2)
	})

	userID := "user-123"

	for i := 0; i < 10; i++ {
		if manager.Allow(userID) {
			println("Allowed")
		} else {
			println("Rate limited")
		}
		time.Sleep(200 * time.Millisecond)
	}
}
