package configs

import (
	"fmt"
	"os"
	"strconv"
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
}

// Load reads configuration from .env (if present) and OS environment variables.
func Load() (*Config, error) {
	// Load root .env or local .env if available; ignore if missing (e.g. in Docker/prod).
	_ = godotenv.Load(".env")
	_ = godotenv.Load("../.env")
	_ = godotenv.Load("../../.env")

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
	}

	if cfg.DatabaseUser == "" {
		return nil, fmt.Errorf("DATABASE_USER is required")
	}

	return cfg, nil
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
