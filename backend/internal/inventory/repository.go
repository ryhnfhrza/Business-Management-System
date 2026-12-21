package inventory

import (
	"context"
	"database/sql"

	"business-management-saas/backend/pkg/database/db"
)

// Repository defines database operations for inventory and stock movements.
type Repository interface {
	GetPrimaryStoreByBusinessID(ctx context.Context, executor db.DBTX, businessID string) (db.Store, error)
	GetBusinessByID(ctx context.Context, businessID string) (db.Business, error)
	GetInventoryForUpdate(ctx context.Context, executor db.DBTX, businessID, storeID, productID string) (db.GetInventoryForUpdateRow, error)
	UpdateInventoryQuantity(ctx context.Context, executor db.DBTX, params db.UpdateInventoryQuantityParams) error
	CreateStockMovement(ctx context.Context, executor db.DBTX, params db.CreateStockMovementParams) error
	GetInventorySummary(ctx context.Context, arg db.GetInventorySummaryParams) (db.GetInventorySummaryRow, error)
	ListInventories(ctx context.Context, params db.ListInventoriesParams) ([]db.ListInventoriesRow, error)
	CountInventories(ctx context.Context, params db.CountInventoriesParams) (int64, error)
	GetInventoryByProduct(ctx context.Context, arg db.GetInventoryByProductParams) (db.GetInventoryByProductRow, error)
	ListStockMovements(ctx context.Context, params db.ListStockMovementsParams) ([]db.ListStockMovementsRow, error)
	CountStockMovements(ctx context.Context, params db.CountStockMovementsParams) (int64, error)
}

type mysqlRepository struct {
	queries *db.Queries
}

// NewRepository creates a new MySQL-backed inventory repository.
func NewRepository(sqlDB *sql.DB) Repository {
	return &mysqlRepository{queries: db.New(sqlDB)}
}

func (r *mysqlRepository) GetPrimaryStoreByBusinessID(ctx context.Context, executor db.DBTX, businessID string) (db.Store, error) {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.GetPrimaryStoreByBusinessID(ctx, businessID)
}

func (r *mysqlRepository) GetBusinessByID(ctx context.Context, businessID string) (db.Business, error) {
	return r.queries.GetBusinessByID(ctx, businessID)
}

func (r *mysqlRepository) GetInventoryForUpdate(ctx context.Context, executor db.DBTX, businessID, storeID, productID string) (db.GetInventoryForUpdateRow, error) {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.GetInventoryForUpdate(ctx, db.GetInventoryForUpdateParams{
		BusinessID: businessID,
		StoreID:    storeID,
		ProductID:  productID,
	})
}

func (r *mysqlRepository) UpdateInventoryQuantity(ctx context.Context, executor db.DBTX, params db.UpdateInventoryQuantityParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.UpdateInventoryQuantity(ctx, params)
}

func (r *mysqlRepository) CreateStockMovement(ctx context.Context, executor db.DBTX, params db.CreateStockMovementParams) error {
	q := r.queries
	if executor != nil {
		q = db.New(executor)
	}
	return q.CreateStockMovement(ctx, params)
}

func (r *mysqlRepository) GetInventorySummary(ctx context.Context, arg db.GetInventorySummaryParams) (db.GetInventorySummaryRow, error) {
	return r.queries.GetInventorySummary(ctx, arg)
}

func (r *mysqlRepository) ListInventories(ctx context.Context, params db.ListInventoriesParams) ([]db.ListInventoriesRow, error) {
	return r.queries.ListInventories(ctx, params)
}

func (r *mysqlRepository) CountInventories(ctx context.Context, params db.CountInventoriesParams) (int64, error) {
	return r.queries.CountInventories(ctx, params)
}

func (r *mysqlRepository) GetInventoryByProduct(ctx context.Context, arg db.GetInventoryByProductParams) (db.GetInventoryByProductRow, error) {
	return r.queries.GetInventoryByProduct(ctx, arg)
}

func (r *mysqlRepository) ListStockMovements(ctx context.Context, params db.ListStockMovementsParams) ([]db.ListStockMovementsRow, error) {
	return r.queries.ListStockMovements(ctx, params)
}

func (r *mysqlRepository) CountStockMovements(ctx context.Context, params db.CountStockMovementsParams) (int64, error) {
	return r.queries.CountStockMovements(ctx, params)
}
