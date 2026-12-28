package testutil

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadTestDSN_Guard(t *testing.T) {
	t.Run("rejects when APP_ENV is production", func(t *testing.T) {
		t.Setenv("APP_ENV", "production")
		t.Setenv("TEST_DATABASE_URL", "kasir_user:pass@tcp(localhost:3306)/business_management_test")

		_, _, err := LoadTestDSN()
		require.ErrorIs(t, err, ErrProductionEnvForbidden)
	})

	t.Run("rejects when TEST_DATABASE_URL is missing", func(t *testing.T) {
		t.Setenv("APP_ENV", "test")
		t.Setenv("TEST_DATABASE_URL", "")
		t.Setenv("DATABASE_NAME", "business_management")

		_, _, err := LoadTestDSN()
		require.ErrorIs(t, err, ErrMissingTestDatabaseURL)
	})

	t.Run("rejects development database name", func(t *testing.T) {
		t.Setenv("APP_ENV", "test")
		t.Setenv("TEST_DATABASE_URL", "kasir_user:pass@tcp(localhost:3306)/business_management")

		_, _, err := LoadTestDSN()
		require.ErrorIs(t, err, ErrInvalidTestDatabase)
		assert.Contains(t, err.Error(), "business_management_test")
	})

	t.Run("rejects arbitrary or production database name", func(t *testing.T) {
		t.Setenv("APP_ENV", "test")
		t.Setenv("TEST_DATABASE_URL", "kasir_user:pass@tcp(localhost:3306)/prod_db")

		_, _, err := LoadTestDSN()
		require.ErrorIs(t, err, ErrInvalidTestDatabase)
	})

	t.Run("accepts valid business_management_test DSN", func(t *testing.T) {
		t.Setenv("APP_ENV", "test")
		t.Setenv("TEST_DATABASE_URL", "kasir_user:pass@tcp(127.0.0.1:3307)/business_management_test")

		dsn, parsed, err := LoadTestDSN()
		require.NoError(t, err)
		assert.Equal(t, AllowedTestDatabaseName, parsed.DBName)
		assert.Contains(t, dsn, "business_management_test")
		assert.True(t, parsed.ParseTime)

		cfg := BuildTestAppConfig(parsed)
		assert.Equal(t, "test", cfg.AppEnv)
		assert.Equal(t, "127.0.0.1", cfg.DatabaseHost)
		assert.Equal(t, "3307", cfg.DatabasePort)
		assert.Equal(t, AllowedTestDatabaseName, cfg.DatabaseName)
	})
}
