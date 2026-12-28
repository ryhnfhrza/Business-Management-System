package testutil

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/joho/godotenv"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/configs"
	"business-management-saas/backend/pkg/database"
)

// AllowedTestDatabaseName is the only database name permitted for integration tests.
const AllowedTestDatabaseName = "business_management_test"

var (
	ErrProductionEnvForbidden = errors.New("refusing to run database tests when APP_ENV=production")
	ErrMissingTestDatabaseURL = errors.New("TEST_DATABASE_URL is required (will not fall back to .env)")
	ErrInvalidTestDatabase    = errors.New("invalid test database target")
)

// LoadTestDSN reads TEST_DATABASE_URL from the environment or .env.test (never .env)
// and validates that it points strictly to business_management_test and not production.
func LoadTestDSN() (string, *mysql.Config, error) {
	// Only load .env.test if present; NEVER fall back to main .env.
	_ = godotenv.Load(".env.test")
	_ = godotenv.Load("../.env.test")
	_ = godotenv.Load("../../.env.test")

	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		return "", nil, ErrProductionEnvForbidden
	}

	raw := strings.TrimSpace(os.Getenv("TEST_DATABASE_URL"))
	if raw == "" {
		return "", nil, ErrMissingTestDatabaseURL
	}

	// Support optional mysql:// prefix in case a migrate-style URL is passed.
	dsn := strings.TrimPrefix(raw, "mysql://")
	parsed, err := mysql.ParseDSN(dsn)
	if err != nil {
		return "", nil, fmt.Errorf("%w: failed to parse TEST_DATABASE_URL: %v", ErrInvalidTestDatabase, err)
	}

	if parsed.DBName != AllowedTestDatabaseName {
		return "", nil, fmt.Errorf(
			"%w: database must be %q, got %q",
			ErrInvalidTestDatabase,
			AllowedTestDatabaseName,
			parsed.DBName,
		)
	}

	// Ensure UTC & parseTime=True for consistent DATETIME(3) handling.
	parsed.ParseTime = true
	parsed.Loc = time.UTC
	if parsed.Params == nil {
		parsed.Params = map[string]string{}
	}
	if _, ok := parsed.Params["charset"]; !ok {
		parsed.Params["charset"] = "utf8mb4"
	}

	return parsed.FormatDSN(), parsed, nil
}

// BuildTestAppConfig constructs an isolated configs.Config from the validated test DSN.
func BuildTestAppConfig(parsed *mysql.Config) *configs.Config {
	host, port, err := net.SplitHostPort(parsed.Addr)
	if err != nil {
		host = parsed.Addr
		port = "3306"
	}
	return &configs.Config{
		AppEnv:          "test",
		AppPort:         "8080",
		AppName:         "business-management-saas-test",
		DatabaseHost:    host,
		DatabasePort:    port,
		DatabaseUser:    parsed.User,
		DatabasePass:    parsed.Passwd,
		DatabaseName:    parsed.DBName,
		FrontendURL:     "http://localhost:5173",
		SessionTTLHours: 24,
	}
}

// VerifyLiveTestDB confirms the live SQL connection is actually attached to AllowedTestDatabaseName.
func VerifyLiveTestDB(ctx context.Context, db *sql.DB) error {
	if strings.EqualFold(strings.TrimSpace(os.Getenv("APP_ENV")), "production") {
		return ErrProductionEnvForbidden
	}

	var currentDB sql.NullString
	if err := db.QueryRowContext(ctx, "SELECT DATABASE()").Scan(&currentDB); err != nil {
		return fmt.Errorf("failed to verify active database: %w", err)
	}
	if !currentDB.Valid || currentDB.String != AllowedTestDatabaseName {
		return fmt.Errorf(
			"%w: live connection is %q, expected %q",
			ErrInvalidTestDatabase,
			currentDB.String,
			AllowedTestDatabaseName,
		)
	}
	return nil
}

// GuardDestructiveOp must be called before any TRUNCATE, DROP, or database reset in tests.
func GuardDestructiveOp(ctx context.Context, db *sql.DB, operation string) error {
	if err := VerifyLiveTestDB(ctx, db); err != nil {
		return fmt.Errorf("blocked destructive operation %q: %w", operation, err)
	}
	return nil
}

// OpenTestDB opens and verifies an isolated connection to business_management_test.
func OpenTestDB(t *testing.T) (*sql.DB, *configs.Config, func()) {
	t.Helper()

	dsn, parsed, err := LoadTestDSN()
	require.NoError(t, err, "test database isolation guard failed")

	ctx := context.Background()
	db, err := database.NewMySQL(ctx, dsn)
	require.NoError(t, err, "failed to connect to isolated test database")

	require.NoError(t, VerifyLiveTestDB(ctx, db), "live test database verification failed")

	cfg := BuildTestAppConfig(parsed)
	cleanup := func() {
		_ = db.Close()
	}
	return db, cfg, cleanup
}
