package configs

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConfigValidate_ProductionSecrets(t *testing.T) {
	validSession := "prod-session-secret-0123456789abcdef0123456789"
	validCSRF := "prod-csrf-secret-0123456789abcdef0123456789abc"

	t.Run("Production_Fails_WithoutSecrets", func(t *testing.T) {
		cfg := &Config{
			AppEnv:       "production",
			DatabaseUser: "prod_user",
			FrontendURL:  "https://app.example.com",
		}
		err := cfg.Validate()
		require.Error(t, err)
		assert.Contains(t, err.Error(), "DATABASE_PASSWORD")
	})

	t.Run("Production_Fails_WithEmptyOrInsecureDefaults", func(t *testing.T) {
		cases := []struct {
			name string
			cfg  Config
			want string
		}{
			{
				name: "insecure db password",
				cfg: Config{
					AppEnv: "production", DatabaseUser: "u", DatabasePass: "kasirpassword",
					SessionSecret: validSession, CSRFSecret: validCSRF, FrontendURL: "https://app.example.com",
				},
				want: "DATABASE_PASSWORD",
			},
			{
				name: "empty session secret",
				cfg: Config{
					AppEnv: "production", DatabaseUser: "u", DatabasePass: "StrongDBPass!99",
					SessionSecret: "", CSRFSecret: validCSRF, FrontendURL: "https://app.example.com",
				},
				want: "SESSION_SECRET",
			},
			{
				name: "default session secret",
				cfg: Config{
					AppEnv: "production", DatabaseUser: "u", DatabasePass: "StrongDBPass!99",
					SessionSecret: "dev_session_secret", CSRFSecret: validCSRF, FrontendURL: "https://app.example.com",
				},
				want: "SESSION_SECRET",
			},
			{
				name: "default csrf secret",
				cfg: Config{
					AppEnv: "production", DatabaseUser: "u", DatabasePass: "StrongDBPass!99",
					SessionSecret: validSession, CSRFSecret: "dev_csrf_secret", FrontendURL: "https://app.example.com",
				},
				want: "CSRF_SECRET",
			},
			{
				name: "wildcard trusted proxy",
				cfg: Config{
					AppEnv: "production", DatabaseUser: "u", DatabasePass: "StrongDBPass!99",
					SessionSecret: validSession, CSRFSecret: validCSRF, FrontendURL: "https://app.example.com",
					TrustedProxies: []string{"0.0.0.0/0"},
				},
				want: "TRUSTED_PROXIES",
			},
		}

		for _, tc := range cases {
			t.Run(tc.name, func(t *testing.T) {
				err := tc.cfg.Validate()
				require.Error(t, err)
				assert.Contains(t, err.Error(), tc.want)
				assert.NotContains(t, err.Error(), "StrongDBPass!99")
				assert.NotContains(t, err.Error(), validSession)
			})
		}
	})

	t.Run("Production_Succeeds_WithStrongSecrets", func(t *testing.T) {
		cfg := &Config{
			AppEnv:         "production",
			DatabaseUser:   "prod_user",
			DatabasePass:   "StrongProdDBPass!2026",
			SessionSecret:  validSession,
			CSRFSecret:     validCSRF,
			FrontendURL:    "https://app.example.com",
			TrustedProxies: []string{"10.0.0.1", "172.16.0.0/12"},
		}
		require.NoError(t, cfg.Validate())
	})

	t.Run("Development_AllowsLocalDefaults", func(t *testing.T) {
		cfg := &Config{
			AppEnv:       "development",
			DatabaseUser: "kasir_user",
			DatabasePass: "kasirpassword",
			FrontendURL:  "http://localhost:5173",
		}
		require.NoError(t, cfg.Validate())
	})
}
