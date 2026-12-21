package category

import (
	"context"
	"database/sql"

	"business-management-saas/backend/pkg/database/db"
)

// Repository defines database operations for product categories.
type Repository interface {
	Create(ctx context.Context, executor db.DBTX, params db.CreateCategoryParams) error
	GetByIDAndBusiness(ctx context.Context, id, businessID string) (db.GetCategoryByIDAndBusinessRow, error)
	ListByBusiness(ctx context.Context, params db.ListCategoriesByBusinessParams) ([]db.ListCategoriesByBusinessRow, error)
	CountByBusiness(ctx context.Context, params db.CountCategoriesByBusinessParams) (int64, error)
	Update(ctx context.Context, executor db.DBTX, params db.UpdateCategoryParams) error
	Deactivate(ctx context.Context, executor db.DBTX, params db.DeactivateCategoryParams) error
}

type mysqlRepository struct {
	db      *sql.DB
	queries *db.Queries
}

// NewRepository creates a new MySQL-backed category repository.
func NewRepository(sqlDB *sql.DB) Repository {
	return &mysqlRepository{
		db:      sqlDB,
		queries: db.New(sqlDB),
	}
}

func (r *mysqlRepository) Create(ctx context.Context, executor db.DBTX, params db.CreateCategoryParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.CreateCategory(ctx, params)
}

func (r *mysqlRepository) GetByIDAndBusiness(ctx context.Context, id, businessID string) (db.GetCategoryByIDAndBusinessRow, error) {
	return r.queries.GetCategoryByIDAndBusiness(ctx, db.GetCategoryByIDAndBusinessParams{
		ID:         id,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) ListByBusiness(ctx context.Context, params db.ListCategoriesByBusinessParams) ([]db.ListCategoriesByBusinessRow, error) {
	return r.queries.ListCategoriesByBusiness(ctx, params)
}

func (r *mysqlRepository) CountByBusiness(ctx context.Context, params db.CountCategoriesByBusinessParams) (int64, error) {
	return r.queries.CountCategoriesByBusiness(ctx, params)
}

func (r *mysqlRepository) Update(ctx context.Context, executor db.DBTX, params db.UpdateCategoryParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.UpdateCategory(ctx, params)
}

func (r *mysqlRepository) Deactivate(ctx context.Context, executor db.DBTX, params db.DeactivateCategoryParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.DeactivateCategory(ctx, params)
}
