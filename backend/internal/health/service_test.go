package health

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type stubRepo struct {
	err error
}

func (s *stubRepo) Ping(_ context.Context) error {
	return s.err
}

func TestService_Check_Healthy(t *testing.T) {
	svc := NewService(&stubRepo{}, "business-management-saas", "test")

	res, ok := svc.Check(context.Background())
	require.True(t, ok)
	assert.Equal(t, "ok", res.Status)
	assert.Equal(t, "connected", res.Database)
	assert.Equal(t, "business-management-saas", res.Service)
	assert.Equal(t, "test", res.Env)
	assert.NotEmpty(t, res.TimeUTC)
}

func TestService_Check_Degraded(t *testing.T) {
	svc := NewService(&stubRepo{err: errors.New("connection refused")}, "business-management-saas", "test")

	res, ok := svc.Check(context.Background())
	require.False(t, ok)
	assert.Equal(t, "degraded", res.Status)
	assert.Equal(t, "disconnected", res.Database)
}
