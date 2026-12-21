package middleware

import (
	"net/http"
	"sync"
	"time"

	apperrors "business-management-saas/backend/pkg/errors"
)

type attemptRecord struct {
	count       int
	windowStart time.Time
}

// AuthRateLimiter tracks failed authentication attempts per key (e.g. IP + email).
type AuthRateLimiter struct {
	mu          sync.Mutex
	attempts    map[string]attemptRecord
	maxAttempts int
	window      time.Duration
}

// NewAuthRateLimiter creates an in-memory rate limiter (e.g., 5 attempts per 15 minutes).
func NewAuthRateLimiter(maxAttempts int, window time.Duration) *AuthRateLimiter {
	return &AuthRateLimiter{
		attempts:    make(map[string]attemptRecord),
		maxAttempts: maxAttempts,
		window:      window,
	}
}

// Check returns an HTTP 429 AppError if the key has exceeded maxAttempts in the current window.
func (l *AuthRateLimiter) Check(key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	rec, exists := l.attempts[key]
	if !exists {
		return nil
	}

	if time.Since(rec.windowStart) > l.window {
		delete(l.attempts, key)
		return nil
	}

	if rec.count >= l.maxAttempts {
		return apperrors.New(http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many failed attempts. Please try again later.")
	}
	return nil
}

// RecordFailure increments the failed attempt counter for key.
func (l *AuthRateLimiter) RecordFailure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	if len(l.attempts) > 1000 {
		for k, v := range l.attempts {
			if now.Sub(v.windowStart) > l.window {
				delete(l.attempts, k)
			}
		}
	}
	rec, exists := l.attempts[key]
	if !exists || now.Sub(rec.windowStart) > l.window {
		l.attempts[key] = attemptRecord{
			count:       1,
			windowStart: now,
		}
		return
	}

	rec.count++
	l.attempts[key] = rec
}

// Reset clears the attempt counter for key after a successful authentication.
func (l *AuthRateLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}
