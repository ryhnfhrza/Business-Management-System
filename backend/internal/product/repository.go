package product

import (
	"context"
	"database/sql"

	"business-management-saas/backend/pkg/database/db"
)

// Repository defines database operations for products, category verification, and inventory init.
type Repository interface {
	CreateProduct(ctx context.Context, executor db.DBTX, params db.CreateProductParams) error
	CreateInventory(ctx context.Context, executor db.DBTX, params db.CreateInventoryParams) error
	InitInventoriesForNewProductAllStores(ctx context.Context, executor db.DBTX, params db.InitInventoriesForNewProductAllStoresParams) error
	GetPrimaryStoreByBusinessID(ctx context.Context, executor db.DBTX, businessID string) (db.Store, error)
	GetCategoryByIDAndBusiness(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetCategoryByIDAndBusinessRow, error)
	GetProductByIDAndBusiness(ctx context.Context, id, businessID string) (db.GetProductByIDAndBusinessRow, error)
	ListProductsByBusiness(ctx context.Context, params db.ListProductsByBusinessParams) ([]db.ListProductsByBusinessRow, error)
	CountProductsByBusiness(ctx context.Context, params db.CountProductsByBusinessParams) (int64, error)
	UpdateProduct(ctx context.Context, executor db.DBTX, params db.UpdateProductParams) error
	DeactivateProduct(ctx context.Context, executor db.DBTX, params db.DeactivateProductParams) error
}

type mysqlRepository struct {
	db      *sql.DB
	queries *db.Queries
}

// NewRepository creates a new MySQL-backed product repository.
func NewRepository(sqlDB *sql.DB) Repository {
	return &mysqlRepository{
		db:      sqlDB,
		queries: db.New(sqlDB),
	}
}

func (r *mysqlRepository) CreateProduct(ctx context.Context, executor db.DBTX, params db.CreateProductParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.CreateProduct(ctx, params)
}

func (r *mysqlRepository) CreateInventory(ctx context.Context, executor db.DBTX, params db.CreateInventoryParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.CreateInventory(ctx, params)
}

func (r *mysqlRepository) InitInventoriesForNewProductAllStores(ctx context.Context, executor db.DBTX, params db.InitInventoriesForNewProductAllStoresParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.InitInventoriesForNewProductAllStores(ctx, params)
}

func (r *mysqlRepository) GetPrimaryStoreByBusinessID(ctx context.Context, executor db.DBTX, businessID string) (db.Store, error) {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.GetPrimaryStoreByBusinessID(ctx, businessID)
}

func (r *mysqlRepository) GetCategoryByIDAndBusiness(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetCategoryByIDAndBusinessRow, error) {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.GetCategoryByIDAndBusiness(ctx, db.GetCategoryByIDAndBusinessParams{
		ID:         id,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) GetProductByIDAndBusiness(ctx context.Context, id, businessID string) (db.GetProductByIDAndBusinessRow, error) {
	return r.queries.GetProductByIDAndBusiness(ctx, db.GetProductByIDAndBusinessParams{
		ID:         id,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) ListProductsByBusiness(ctx context.Context, params db.ListProductsByBusinessParams) ([]db.ListProductsByBusinessRow, error) {
	return r.queries.ListProductsByBusiness(ctx, params)
}

func (r *mysqlRepository) CountProductsByBusiness(ctx context.Context, params db.CountProductsByBusinessParams) (int64, error) {
	return r.queries.CountProductsByBusiness(ctx, params)
}

func (r *mysqlRepository) UpdateProduct(ctx context.Context, executor db.DBTX, params db.UpdateProductParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.UpdateProduct(ctx, params)
}

func (r *mysqlRepository) DeactivateProduct(ctx context.Context, executor db.DBTX, params db.DeactivateProductParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.DeactivateProduct(ctx, params)
}
