package middleware

import (
	"fmt"
	"net"
	"net/http"
	"strings"
	"sync/atomic"
)

// TrustedProxyResolver resolves client IP addresses safely by only honoring forwarding headers
// when the direct peer (r.RemoteAddr) belongs to an explicitly configured trusted proxy IP/CIDR.
type TrustedProxyResolver struct {
	trustedNets []*net.IPNet
}

var defaultIPResolver atomic.Pointer[TrustedProxyResolver]

func init() {
	defaultIPResolver.Store(&TrustedProxyResolver{})
}

// NewTrustedProxyResolver parses explicit trusted proxy IPs or CIDRs.
// Wildcards ("*", "0.0.0.0/0", "::/0") are rejected.
func NewTrustedProxyResolver(entries []string) (*TrustedProxyResolver, error) {
	nets := make([]*net.IPNet, 0, len(entries))
	for _, raw := range entries {
		entry := strings.TrimSpace(raw)
		if entry == "" {
			continue
		}
		if entry == "*" || entry == "0.0.0.0/0" || entry == "::/0" {
			return nil, fmt.Errorf("wildcard or trust-all proxy entry %q is not allowed", entry)
		}
		if strings.Contains(entry, "/") {
			_, cidr, err := net.ParseCIDR(entry)
			if err != nil {
				return nil, fmt.Errorf("invalid trusted proxy CIDR %q: %w", entry, err)
			}
			nets = append(nets, cidr)
			continue
		}
		ip := net.ParseIP(entry)
		if ip == nil {
			return nil, fmt.Errorf("invalid trusted proxy IP %q", entry)
		}
		bits := 32
		if ip.To4() == nil {
			bits = 128
		} else {
			ip = ip.To4()
		}
		nets = append(nets, &net.IPNet{IP: ip, Mask: net.CIDRMask(bits, bits)})
	}
	return &TrustedProxyResolver{trustedNets: nets}, nil
}

// SetDefaultClientIPResolver sets the process-wide trusted proxy resolver.
func SetDefaultClientIPResolver(r *TrustedProxyResolver) {
	if r == nil {
		r = &TrustedProxyResolver{}
	}
	defaultIPResolver.Store(r)
}

// GetDefaultClientIPResolver returns the active TrustedProxyResolver.
func GetDefaultClientIPResolver() *TrustedProxyResolver {
	if r := defaultIPResolver.Load(); r != nil {
		return r
	}
	return &TrustedProxyResolver{}
}

// GetClientIP extracts the client IP using the configured TrustedProxyResolver.
func GetClientIP(r *http.Request) string {
	return GetDefaultClientIPResolver().ClientIP(r)
}

func (t *TrustedProxyResolver) isTrusted(ip net.IP) bool {
	if ip == nil || len(t.trustedNets) == 0 {
		return false
	}
	for _, n := range t.trustedNets {
		if n.Contains(ip) {
			return true
		}
	}
	return false
}

// IsTrustedPeer reports whether the direct peer (r.RemoteAddr) is an explicitly configured trusted proxy.
func (t *TrustedProxyResolver) IsTrustedPeer(r *http.Request) bool {
	remoteStr := extractRemoteHost(r.RemoteAddr)
	return t.isTrusted(net.ParseIP(remoteStr))
}

// ClientIP resolves the client IP without trusting spoofed forwarding headers from untrusted peers.
func (t *TrustedProxyResolver) ClientIP(r *http.Request) string {
	remoteStr := extractRemoteHost(r.RemoteAddr)
	remoteIP := net.ParseIP(remoteStr)
	if !t.isTrusted(remoteIP) {
		return remoteStr
	}

	// Walk X-Forwarded-For from right to left to prevent client-spoofed leftmost IP injection.
	if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		for i := len(parts) - 1; i >= 0; i-- {
			candidate := strings.TrimSpace(parts[i])
			ip := net.ParseIP(candidate)
			if ip == nil {
				break
			}
			if !t.isTrusted(ip) {
				return ip.String()
			}
		}
	}

	if xri := strings.TrimSpace(r.Header.Get("X-Real-IP")); xri != "" {
		if ip := net.ParseIP(xri); ip != nil && !t.isTrusted(ip) {
			return ip.String()
		}
	}

	return remoteStr
}

func extractRemoteHost(remoteAddr string) string {
	host, _, err := net.SplitHostPort(remoteAddr)
	if err == nil {
		return host
	}
	return strings.TrimSpace(remoteAddr)
}
