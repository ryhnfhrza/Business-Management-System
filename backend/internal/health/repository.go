package health

import (
	"context"
	"database/sql"
)

// Repository defines database operations for the health module.
type Repository interface {
	Ping(ctx context.Context) error
	Stats() *sql.DBStats
}

type mysqlRepository struct {
	db *sql.DB
}

// NewRepository creates a new MySQL-backed health repository.
func NewRepository(db *sql.DB) Repository {
	return &mysqlRepository{db: db}
}

func (r *mysqlRepository) Ping(ctx context.Context) error {
	var ok int
	return r.db.QueryRowContext(ctx, "SELECT 1").Scan(&ok)
}

func (r *mysqlRepository) Stats() *sql.DBStats {
	if r.db == nil {
		return nil
	}
	st := r.db.Stats()
	return &st
}
