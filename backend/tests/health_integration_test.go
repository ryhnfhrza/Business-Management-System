//go:build integration

package tests

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/configs"
	"business-management-saas/backend/internal/health"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/response"
)

func TestHealthEndpoint_Integration(t *testing.T) {
	cfg, err := configs.Load()
	require.NoError(t, err)

	ctx := context.Background()
	db, err := database.NewMySQL(ctx, cfg.MySQLDSN())
	require.NoError(t, err)
	defer func() { _ = db.Close() }()

	repo := health.NewRepository(db)
	svc := health.NewService(repo, cfg.AppName, cfg.AppEnv)
	handler := health.NewHandler(svc)

	r := chi.NewRouter()
	r.Get("/api/v1/health", handler.GetHealth)

	req := httptest.NewRequest(http.MethodGet, "/api/v1/health", nil)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)

	assert.Equal(t, http.StatusOK, rec.Code)

	var body response.SuccessBody
	require.NoError(t, json.Unmarshal(rec.Body.Bytes(), &body))
	assert.True(t, body.Success)
	assert.Equal(t, "Service is healthy", body.Message)
}
