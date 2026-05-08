package main

import "time"

type RateLimiter interface {
	Allow() bool
	AllowN(n int) bool
}

type LimiterType string

const (
	TokenBucketType LimiterType = "token_bucket"
	FixedWindowType LimiterType = "fixed_window"
)

func NewRateLimiter(t LimiterType) RateLimiter {
	switch t {
	case TokenBucketType:
		return NewTokenBucket(10, 5)
	case FixedWindowType:
		return NewFixedWindow(10, time.Second)
	default:
		return nil
	}
}
