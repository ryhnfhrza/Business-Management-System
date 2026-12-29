package health

import (
	"context"
	"time"
)

// Service defines business logic for health checks.
type Service interface {
	Check(ctx context.Context) (StatusResponse, bool)
}

type service struct {
	repo    Repository
	appName string
	appEnv  string
}

// NewService creates a new health service.
func NewService(repo Repository, appName, appEnv string) Service {
	return &service{
		repo:    repo,
		appName: appName,
		appEnv:  appEnv,
	}
}

func (s *service) Check(ctx context.Context) (StatusResponse, bool) {
	dbStatus := "connected"
	healthy := true

	if err := s.repo.Ping(ctx); err != nil {
		dbStatus = "disconnected"
		healthy = false
	}

	status := "ok"
	if !healthy {
		status = "degraded"
	}

	res := StatusResponse{
		Status:   status,
		Service:  s.appName,
		Env:      s.appEnv,
		Database: dbStatus,
		TimeUTC:  time.Now().UTC().Format(time.RFC3339),
	}
	if s.appEnv == "test" {
		if st := s.repo.Stats(); st != nil {
			res.DBPool = &DBPoolStats{
				MaxOpenConnections: st.MaxOpenConnections,
				OpenConnections:    st.OpenConnections,
				InUse:              st.InUse,
				Idle:               st.Idle,
				WaitCount:          st.WaitCount,
				WaitDurationMs:     st.WaitDuration.Milliseconds(),
			}
		}
	}
	return res, healthy
}
