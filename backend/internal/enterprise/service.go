package enterprise

import (
	"database/sql"

	"business-management-saas/backend/internal/audit"
)

type Service struct {
	db       *sql.DB
	auditSvc audit.Service
}

func NewService(sqlDB *sql.DB, auditSvc audit.Service) *Service {
	return &Service{
		db:       sqlDB,
		auditSvc: auditSvc,
	}
}
