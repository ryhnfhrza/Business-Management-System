package configs

import (
	"fmt"
	"net"
	"os"
	"strconv"
	"strings"
	"time"

	"github.com/joho/godotenv"
)

// Config holds all application configuration loaded from environment variables.
type Config struct {
	AppEnv          string
	AppPort         string
	AppName         string
	DatabaseHost    string
	DatabasePort    string
	DatabaseUser    string
	DatabasePass    string
	DatabaseName    string
	FrontendURL     string
	SessionTTLHours int
	SessionSecret   string
	CSRFSecret      string
	TrustedProxies  []string
}

var insecureSecretDefaults = map[string]bool{
	"dev_session_secret":                      true,
	"dev_csrf_secret":                         true,
	"change_me_to_random_64_char_secret":      true,
	"change_me_to_random_64_char_csrf_secret": true,
	"change_me_in_local_env":                  true,
	"change_me_root_password":                 true,
	"kasirpassword":                           true,
	"rootpassword":                            true,
	"secret":                                  true,
	"changeme":                                true,
	"password":                                true,
}

// Load reads configuration from .env (if present) and OS environment variables.
func Load() (*Config, error) {
	// Load root .env or local .env if available; ignore if missing (e.g. in Docker/prod).
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")
	_ = godotenv.Load("../../.env")

	return LoadFromEnv()
}

// LoadFromEnv parses and validates configuration strictly from current OS environment variables.
func LoadFromEnv() (*Config, error) {
	ttlHours, err := strconv.Atoi(getEnv("SESSION_TTL_HOURS", "24"))
	if err != nil || ttlHours <= 0 {
		ttlHours = 24
	}

	cfg := &Config{
		AppEnv:          getEnv("APP_ENV", "development"),
		AppPort:         getEnv("APP_PORT", "8080"),
		AppName:         getEnv("APP_NAME", "business-management-saas"),
		DatabaseHost:    getEnv("DATABASE_HOST", "localhost"),
		DatabasePort:    getEnv("DATABASE_PORT", "3306"),
		DatabaseUser:    getEnv("DATABASE_USER", ""),
		DatabasePass:    getEnv("DATABASE_PASSWORD", ""),
		DatabaseName:    getEnv("DATABASE_NAME", "business_management"),
		FrontendURL:     getEnv("FRONTEND_URL", "http://localhost:5173"),
		SessionTTLHours: ttlHours,
		SessionSecret:   os.Getenv("SESSION_SECRET"),
		CSRFSecret:      os.Getenv("CSRF_SECRET"),
		TrustedProxies:  parseCSV(os.Getenv("TRUSTED_PROXIES")),
	}

	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return cfg, nil
}

// Validate enforces required configuration and strict production secrets checks without exposing secret values.
func (c *Config) Validate() error {
	if c.DatabaseUser == "" {
		return fmt.Errorf("DATABASE_USER is required")
	}

	for _, entry := range c.TrustedProxies {
		if entry == "*" || entry == "0.0.0.0/0" || entry == "::/0" {
			return fmt.Errorf("TRUSTED_PROXIES cannot use wildcard or trust-all CIDR")
		}
		if ip := net.ParseIP(entry); ip == nil {
			if _, _, err := net.ParseCIDR(entry); err != nil {
				return fmt.Errorf("TRUSTED_PROXIES contains invalid IP/CIDR entry")
			}
		}
	}

	if strings.EqualFold(c.AppEnv, "production") {
		if strings.TrimSpace(c.DatabasePass) == "" || isInsecureDefault(c.DatabasePass) {
			return fmt.Errorf("DATABASE_PASSWORD must be set to a non-default value in production")
		}
		if len(strings.TrimSpace(c.SessionSecret)) < 32 || isInsecureDefault(c.SessionSecret) {
			return fmt.Errorf("SESSION_SECRET must be set to a non-default value of at least 32 characters in production")
		}
		if len(strings.TrimSpace(c.CSRFSecret)) < 32 || isInsecureDefault(c.CSRFSecret) {
			return fmt.Errorf("CSRF_SECRET must be set to a non-default value of at least 32 characters in production")
		}
		if strings.TrimSpace(c.FrontendURL) == "" || c.FrontendURL == "*" {
			return fmt.Errorf("FRONTEND_URL must be explicitly configured in production")
		}
	}
	return nil
}

func isInsecureDefault(val string) bool {
	return insecureSecretDefaults[strings.ToLower(strings.TrimSpace(val))]
}

func parseCSV(raw string) []string {
	if strings.TrimSpace(raw) == "" {
		return nil
	}
	parts := strings.Split(raw, ",")
	out := make([]string, 0, len(parts))
	for _, p := range parts {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			out = append(out, trimmed)
		}
	}
	return out
}

// MySQLDSN returns the MySQL Data Source Name with UTC and utf8mb4 configured.
func (c *Config) MySQLDSN() string {
	return fmt.Sprintf(
		"%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=UTC",
		c.DatabaseUser,
		c.DatabasePass,
		c.DatabaseHost,
		c.DatabasePort,
		c.DatabaseName,
	)
}

// SessionTTL returns the configured session duration.
func (c *Config) SessionTTL() time.Duration {
	return time.Duration(c.SessionTTLHours) * time.Hour
}

func getEnv(key, fallback string) string {
	if val := os.Getenv(key); val != "" {
		return val
	}
	return fallback
}
