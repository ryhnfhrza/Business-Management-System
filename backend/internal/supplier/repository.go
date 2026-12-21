package supplier

import (
	"context"
	"database/sql"

	"business-management-saas/backend/pkg/database/db"
)

// Repository defines database operations for suppliers.
type Repository interface {
	Create(ctx context.Context, executor db.DBTX, arg db.CreateSupplierParams) error
	GetByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.Supplier, error)
	Update(ctx context.Context, executor db.DBTX, arg db.UpdateSupplierParams) error
	UpdateStatus(ctx context.Context, executor db.DBTX, arg db.UpdateSupplierStatusParams) error
	List(ctx context.Context, arg db.ListSuppliersParams) ([]db.Supplier, error)
	Count(ctx context.Context, arg db.CountSuppliersParams) (int64, error)
}

type repository struct {
	defaultDB *sql.DB
}

// NewRepository creates a new supplier Repository.
func NewRepository(sqlDB *sql.DB) Repository {
	return &repository{defaultDB: sqlDB}
}

func (r *repository) q(executor db.DBTX) *db.Queries {
	if executor == nil {
		return db.New(r.defaultDB)
	}
	return db.New(executor)
}

func (r *repository) Create(ctx context.Context, executor db.DBTX, arg db.CreateSupplierParams) error {
	return r.q(executor).CreateSupplier(ctx, arg)
}

func (r *repository) GetByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.Supplier, error) {
	return r.q(executor).GetSupplierByID(ctx, db.GetSupplierByIDParams{ID: id, BusinessID: businessID})
}

func (r *repository) Update(ctx context.Context, executor db.DBTX, arg db.UpdateSupplierParams) error {
	return r.q(executor).UpdateSupplier(ctx, arg)
}

func (r *repository) UpdateStatus(ctx context.Context, executor db.DBTX, arg db.UpdateSupplierStatusParams) error {
	return r.q(executor).UpdateSupplierStatus(ctx, arg)
}

func (r *repository) List(ctx context.Context, arg db.ListSuppliersParams) ([]db.Supplier, error) {
	return r.q(nil).ListSuppliers(ctx, arg)
}

func (r *repository) Count(ctx context.Context, arg db.CountSuppliersParams) (int64, error) {
	return r.q(nil).CountSuppliers(ctx, arg)
}
