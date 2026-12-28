package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestTrustedProxyResolver(t *testing.T) {
	t.Run("RejectsWildcardAndTrustAll", func(t *testing.T) {
		for _, bad := range []string{"*", "0.0.0.0/0", "::/0", "not-an-ip"} {
			_, err := NewTrustedProxyResolver([]string{bad})
			require.Error(t, err, "expected error for %q", bad)
		}
	})

	t.Run("DefaultResolver_IgnoresSpoofedHeaders", func(t *testing.T) {
		res, err := NewTrustedProxyResolver(nil)
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = "198.51.100.42:5555"
		req.Header.Set("X-Forwarded-For", "1.2.3.4")
		req.Header.Set("X-Real-IP", "5.6.7.8")
		req.Header.Set("Forwarded", "for=9.9.9.9")

		assert.Equal(t, "198.51.100.42", res.ClientIP(req))
	})

	t.Run("TrustedProxy_WalksChainRightToLeft", func(t *testing.T) {
		res, err := NewTrustedProxyResolver([]string{"10.0.0.0/8", "172.16.0.1"})
		require.NoError(t, err)

		// Attacker injects fake leftmost IP "1.1.1.1", real client is "203.0.113.77", proxy hops are 172.16.0.1 -> 10.0.0.5
		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = "10.0.0.5:41234"
		req.Header.Set("X-Forwarded-For", "1.1.1.1, 203.0.113.77, 172.16.0.1")

		assert.Equal(t, "203.0.113.77", res.ClientIP(req))
	})

	t.Run("UntrustedPeer_CannotSpoofEvenWhenTrustedProxiesConfigured", func(t *testing.T) {
		res, err := NewTrustedProxyResolver([]string{"10.0.0.0/8"})
		require.NoError(t, err)

		req := httptest.NewRequest(http.MethodPost, "/api/v1/auth/login", nil)
		req.RemoteAddr = "198.51.100.99:9000"
		req.Header.Set("X-Forwarded-For", "127.0.0.1")

		assert.Equal(t, "198.51.100.99", res.ClientIP(req))
	})
}
