package logger

import (
	"context"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"
)

// Security event type constants (OWASP A09:2025).
const (
	EventLoginSuccess             = "LOGIN_SUCCESS"
	EventLoginFailed              = "LOGIN_FAILED"
	EventLogout                   = "LOGOUT"
	EventSessionExpired           = "SESSION_EXPIRED"
	EventAccessDenied             = "ACCESS_DENIED"
	EventCSRFRejected             = "CSRF_REJECTED"
	EventRateLimitExceeded        = "RATE_LIMIT_EXCEEDED"
	EventInvalidRoleAccess        = "INVALID_ROLE_ACCESS"
	EventCrossTenantAccessAttempt = "CROSS_TENANT_ACCESS_ATTEMPT"
	EventPasswordChange           = "PASSWORD_CHANGE"
	EventSuspiciousAuthActivity   = "SUSPICIOUS_AUTHENTICATION_ACTIVITY"
)

// SecurityEvent represents a structured security-relevant event.
// Sensitive fields (passwords, session tokens, CSRF tokens, Authorization headers) must never be placed here.
type SecurityEvent struct {
	EventType   string
	ActorUserID string
	BusinessID  string
	SourceIP    string
	RequestID   string
	Endpoint    string
	Outcome     string
	Reason      string
}

var defaultSecurityLogger atomic.Pointer[slog.Logger]

// SetDefaultSecurityLogger sets the logger used by LogSecurityEvent when no explicit logger is passed.
func SetDefaultSecurityLogger(l *slog.Logger) {
	if l != nil {
		defaultSecurityLogger.Store(l)
	}
}

// GetDefaultSecurityLogger returns the configured security logger (or slog.Default()).
func GetDefaultSecurityLogger() *slog.Logger {
	if l := defaultSecurityLogger.Load(); l != nil {
		return l
	}
	return slog.Default()
}

type floodBucket struct {
	count       int
	suppressed  int
	windowStart time.Time
}

var (
	floodMu      sync.Mutex
	floodBuckets = make(map[string]floodBucket)
)

const (
	floodWindow   = 30 * time.Second
	floodMaxBurst = 25
)

// ResetSecurityEventFloodControl resets the in-memory log flood limiter (intended for tests).
func ResetSecurityEventFloodControl() {
	floodMu.Lock()
	defer floodMu.Unlock()
	floodBuckets = make(map[string]floodBucket)
}

// LogSecurityEvent emits a structured security event log without sensitive credentials.
// It is fail-open (never blocks or fails business requests) and throttles identical burst floods.
func LogSecurityEvent(ctx context.Context, log *slog.Logger, ev SecurityEvent) {
	if log == nil {
		log = GetDefaultSecurityLogger()
	}

	suppressed := 0
	if ev.EventType == EventRateLimitExceeded || ev.EventType == EventCSRFRejected || ev.EventType == EventAccessDenied {
		key := ev.EventType + "|" + ev.SourceIP + "|" + ev.Endpoint
		now := time.Now().UTC()

		floodMu.Lock()
		if len(floodBuckets) > 2000 {
			for k, b := range floodBuckets {
				if now.Sub(b.windowStart) > floodWindow {
					delete(floodBuckets, k)
				}
			}
		}
		b, ok := floodBuckets[key]
		if !ok || now.Sub(b.windowStart) > floodWindow {
			b = floodBucket{count: 1, windowStart: now}
			floodBuckets[key] = b
			floodMu.Unlock()
		} else {
			b.count++
			if b.count > floodMaxBurst {
				emitThrottleAlert := b.count == floodMaxBurst+1
				b.suppressed++
				floodBuckets[key] = b
				floodMu.Unlock()
				if emitThrottleAlert {
					log.WarnContext(ctx, "security event burst throttled",
						slog.String("log_kind", "security_event_throttle"),
						slog.String("event_type", ev.EventType),
						slog.String("source_ip", ev.SourceIP),
						slog.String("endpoint", ev.Endpoint),
						slog.Int("threshold", floodMaxBurst),
						slog.Duration("window", floodWindow),
					)
				}
				return
			}
			suppressed = b.suppressed
			b.suppressed = 0
			floodBuckets[key] = b
			floodMu.Unlock()
		}
	}

	attrs := []any{
		slog.String("log_kind", "security_event"),
		slog.String("event_type", ev.EventType),
		slog.String("timestamp", time.Now().UTC().Format(time.RFC3339)),
		slog.String("outcome", ev.Outcome),
	}
	if ev.ActorUserID != "" {
		attrs = append(attrs, slog.String("actor_user_id", ev.ActorUserID))
	}
	if ev.BusinessID != "" {
		attrs = append(attrs, slog.String("business_id", ev.BusinessID))
	}
	if ev.SourceIP != "" {
		attrs = append(attrs, slog.String("source_ip", ev.SourceIP))
	}
	if ev.RequestID != "" {
		attrs = append(attrs, slog.String("request_id", ev.RequestID))
	}
	if ev.Endpoint != "" {
		attrs = append(attrs, slog.String("endpoint", ev.Endpoint))
	}
	if ev.Reason != "" {
		attrs = append(attrs, slog.String("reason", ev.Reason))
	}
	if suppressed > 0 {
		attrs = append(attrs, slog.Int("suppressed_prior_events", suppressed))
	}

	switch ev.EventType {
	case EventLoginSuccess, EventLogout, EventPasswordChange:
		log.InfoContext(ctx, "security event", attrs...)
	default:
		log.WarnContext(ctx, "security event", attrs...)
	}
}
