package middleware

import (
	"net/http"
	"sync"
	"time"

	apperrors "business-management-saas/backend/pkg/errors"
)

type attemptRecord struct {
	count         int
	violations    int
	windowStart   time.Time
	cooldownUntil time.Time
}

// RateLimitConfig configures layered authentication rate limiting and cooldowns.
// Note: This implementation is in-memory per-process; for multi-instance horizontal scaling,
// replace or back it with a distributed store such as Redis.
type RateLimitConfig struct {
	MaxAttempts   int
	Window        time.Duration
	IPMaxAttempts int
	IPWindow      time.Duration
	BaseCooldown  time.Duration
	MaxCooldown   time.Duration
}

// AuthRateLimiter tracks failed authentication attempts per key (e.g. IP + email) and per IP.
// It is thread-safe and enforces escalating cooldowns on repeated violations without permanent lockouts.
type AuthRateLimiter struct {
	mu       sync.Mutex
	attempts map[string]attemptRecord
	cfg      RateLimitConfig
}

// NewAuthRateLimiter creates an in-memory layered rate limiter (e.g., 5 per-account attempts and 20 per-IP attempts per 15 minutes).
func NewAuthRateLimiter(maxAttempts int, window time.Duration) *AuthRateLimiter {
	ipMax := maxAttempts * 4
	if ipMax < 20 {
		ipMax = 20
	}
	return NewAuthRateLimiterWithConfig(RateLimitConfig{
		MaxAttempts:   maxAttempts,
		Window:        window,
		IPMaxAttempts: ipMax,
		IPWindow:      window,
		BaseCooldown:  window,
		MaxCooldown:   window * 4,
	})
}

// NewAuthRateLimiterWithConfig creates an AuthRateLimiter with explicit thresholds and cooldown durations.
func NewAuthRateLimiterWithConfig(cfg RateLimitConfig) *AuthRateLimiter {
	if cfg.MaxAttempts <= 0 {
		cfg.MaxAttempts = 5
	}
	if cfg.Window <= 0 {
		cfg.Window = 15 * time.Minute
	}
	if cfg.IPMaxAttempts <= 0 {
		cfg.IPMaxAttempts = cfg.MaxAttempts * 4
	}
	if cfg.IPWindow <= 0 {
		cfg.IPWindow = cfg.Window
	}
	if cfg.BaseCooldown <= 0 {
		cfg.BaseCooldown = cfg.Window
	}
	if cfg.MaxCooldown < cfg.BaseCooldown {
		cfg.MaxCooldown = cfg.BaseCooldown * 4
	}
	return &AuthRateLimiter{
		attempts: make(map[string]attemptRecord),
		cfg:      cfg,
	}
}

func rateLimitError() error {
	return apperrors.New(http.StatusTooManyRequests, "RATE_LIMIT_EXCEEDED", "Too many failed attempts. Please try again later.")
}

func (l *AuthRateLimiter) checkKeyLocked(key string, maxAttempts int, window time.Duration, now time.Time) bool {
	rec, exists := l.attempts[key]
	if !exists {
		return false
	}
	if !rec.cooldownUntil.IsZero() && now.Before(rec.cooldownUntil) {
		return true
	}
	if !rec.cooldownUntil.IsZero() && !now.Before(rec.cooldownUntil) {
		// Cooldown expired: reset attempt count for the new window, retain violation count briefly.
		rec.count = 0
		rec.cooldownUntil = time.Time{}
		rec.windowStart = now
		l.attempts[key] = rec
		return false
	}
	if now.Sub(rec.windowStart) > window {
		delete(l.attempts, key)
		return false
	}
	return rec.count >= maxAttempts
}

func (l *AuthRateLimiter) recordFailureLocked(key string, maxAttempts int, window time.Duration, now time.Time) (triggeredCooldown bool) {
	if len(l.attempts) > 2000 {
		for k, v := range l.attempts {
			if v.cooldownUntil.IsZero() && now.Sub(v.windowStart) > window {
				delete(l.attempts, k)
			} else if !v.cooldownUntil.IsZero() && now.After(v.cooldownUntil.Add(window)) {
				delete(l.attempts, k)
			}
		}
	}

	rec, exists := l.attempts[key]
	if !exists || (rec.cooldownUntil.IsZero() && now.Sub(rec.windowStart) > window) {
		l.attempts[key] = attemptRecord{
			count:       1,
			windowStart: now,
		}
		return false
	}

	// If already in cooldown and client keeps hammering, extend/escalate cooldown up to MaxCooldown.
	if !rec.cooldownUntil.IsZero() && now.Before(rec.cooldownUntil) {
		rec.count++
		l.attempts[key] = rec
		return false
	}
	if !rec.cooldownUntil.IsZero() && !now.Before(rec.cooldownUntil) {
		rec.count = 0
		rec.cooldownUntil = time.Time{}
		rec.windowStart = now
	}

	rec.count++
	if rec.count >= maxAttempts {
		rec.violations++
		cd := l.cfg.BaseCooldown
		for i := 1; i < rec.violations && cd < l.cfg.MaxCooldown; i++ {
			cd *= 2
		}
		if cd > l.cfg.MaxCooldown {
			cd = l.cfg.MaxCooldown
		}
		rec.cooldownUntil = now.Add(cd)
		triggeredCooldown = true
	}
	l.attempts[key] = rec
	return triggeredCooldown
}

// Check returns an HTTP 429 AppError if the key has exceeded MaxAttempts or is in cooldown.
func (l *AuthRateLimiter) Check(key string) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.checkKeyLocked(key, l.cfg.MaxAttempts, l.cfg.Window, time.Now()) {
		return rateLimitError()
	}
	return nil
}

// RecordFailure increments the failed attempt counter for key and applies cooldown when threshold is reached.
func (l *AuthRateLimiter) RecordFailure(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.recordFailureLocked(key, l.cfg.MaxAttempts, l.cfg.Window, time.Now())
}

// Reset clears the attempt counter and cooldown for key after a successful authentication.
func (l *AuthRateLimiter) Reset(key string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	delete(l.attempts, key)
}

// CheckLogin enforces layered rate limiting across both IP (password-spraying protection) and IP+email.
// Returns the violated scope ("ip" or "ip_email") and an HTTP 429 AppError if blocked.
func (l *AuthRateLimiter) CheckLogin(ip, email string) (string, error) {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	ipKey := "login_ip:" + ip
	if l.checkKeyLocked(ipKey, l.cfg.IPMaxAttempts, l.cfg.IPWindow, now) {
		return "ip", rateLimitError()
	}
	if email != "" {
		acctKey := "login:" + ip + ":" + email
		if l.checkKeyLocked(acctKey, l.cfg.MaxAttempts, l.cfg.Window, now) {
			return "ip_email", rateLimitError()
		}
	}
	return "", nil
}

// RecordLoginFailure records a failed login for both IP and (if non-empty) IP+email.
// Returns true if either bucket just entered a cooldown period.
func (l *AuthRateLimiter) RecordLoginFailure(ip, email string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	ipCooldown := l.recordFailureLocked("login_ip:"+ip, l.cfg.IPMaxAttempts, l.cfg.IPWindow, now)
	acctCooldown := false
	if email != "" {
		acctCooldown = l.recordFailureLocked("login:"+ip+":"+email, l.cfg.MaxAttempts, l.cfg.Window, now)
	}
	return ipCooldown || acctCooldown
}

// ResetLogin clears the IP+email bucket on successful login (IP bucket decays naturally or can be reset if empty).
func (l *AuthRateLimiter) ResetLogin(ip, email string) {
	l.mu.Lock()
	defer l.mu.Unlock()
	if email != "" {
		delete(l.attempts, "login:"+ip+":"+email)
	}
}
