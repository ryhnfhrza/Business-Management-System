package health

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepo struct {
	err   error
	stats *sql.DBStats
}

func (s *stubRepo) Ping(_ context.Context) error {
	return s.err
}

func (s *stubRepo) Stats() *sql.DBStats {
	return s.stats
}

func TestService_Check_Healthy(t *testing.T) {
	svc := NewService(&stubRepo{stats: &sql.DBStats{MaxOpenConnections: 25, OpenConnections: 2, Idle: 2, WaitDuration: 5 * time.Millisecond}}, "business-management-saas", "test")

	res, ok := svc.Check(context.Background())
	require.True(t, ok)
	assert.Equal(t, "ok", res.Status)
	assert.Equal(t, "connected", res.Database)
	assert.Equal(t, "business-management-saas", res.Service)
	assert.Equal(t, "test", res.Env)
	assert.NotEmpty(t, res.TimeUTC)
	require.NotNil(t, res.DBPool)
	assert.Equal(t, 25, res.DBPool.MaxOpenConnections)
}

func TestService_Check_ProductionHidesDBPool(t *testing.T) {
	svc := NewService(&stubRepo{stats: &sql.DBStats{MaxOpenConnections: 25}}, "business-management-saas", "production")

	res, ok := svc.Check(context.Background())
	require.True(t, ok)
	assert.Nil(t, res.DBPool)
}

func TestService_Check_Degraded(t *testing.T) {
	svc := NewService(&stubRepo{err: errors.New("connection refused")}, "business-management-saas", "test")

	res, ok := svc.Check(context.Background())
	require.False(t, ok)
	assert.Equal(t, "degraded", res.Status)
	assert.Equal(t, "disconnected", res.Database)
}
