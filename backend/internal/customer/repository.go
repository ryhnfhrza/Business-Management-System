package customer

import (
	"context"
	"database/sql"

	"business-management-saas/backend/pkg/database/db"
)

// Repository defines database operations for customers.
type Repository interface {
	Create(ctx context.Context, executor db.DBTX, arg db.CreateCustomerParams) error
	GetByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.Customer, error)
	Update(ctx context.Context, executor db.DBTX, arg db.UpdateCustomerParams) error
	UpdateStatus(ctx context.Context, executor db.DBTX, arg db.UpdateCustomerStatusParams) error
	List(ctx context.Context, arg db.ListCustomersParams) ([]db.Customer, error)
	Count(ctx context.Context, arg db.CountCustomersParams) (int64, error)
	ListActiveForPOS(ctx context.Context, arg db.ListActiveCustomersForPOSParams) ([]db.ListActiveCustomersForPOSRow, error)
	ListSales(ctx context.Context, arg db.ListSalesByCustomerParams) ([]db.ListSalesByCustomerRow, error)
	CountSales(ctx context.Context, arg db.CountSalesByCustomerParams) (int64, error)
	GetSummary(ctx context.Context, arg db.GetCustomerSummaryParams) (db.GetCustomerSummaryRow, error)
}

type repository struct {
	defaultDB *sql.DB
}

// NewRepository creates a new customer Repository.
func NewRepository(sqlDB *sql.DB) Repository {
	return &repository{defaultDB: sqlDB}
}

func (r *repository) q(executor db.DBTX) *db.Queries {
	if executor == nil {
		return db.New(r.defaultDB)
	}
	return db.New(executor)
}

func (r *repository) Create(ctx context.Context, executor db.DBTX, arg db.CreateCustomerParams) error {
	return r.q(executor).CreateCustomer(ctx, arg)
}

func (r *repository) GetByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.Customer, error) {
	return r.q(executor).GetCustomerByID(ctx, db.GetCustomerByIDParams{ID: id, BusinessID: businessID})
}

func (r *repository) Update(ctx context.Context, executor db.DBTX, arg db.UpdateCustomerParams) error {
	return r.q(executor).UpdateCustomer(ctx, arg)
}

func (r *repository) UpdateStatus(ctx context.Context, executor db.DBTX, arg db.UpdateCustomerStatusParams) error {
	return r.q(executor).UpdateCustomerStatus(ctx, arg)
}

func (r *repository) List(ctx context.Context, arg db.ListCustomersParams) ([]db.Customer, error) {
	return r.q(nil).ListCustomers(ctx, arg)
}

func (r *repository) Count(ctx context.Context, arg db.CountCustomersParams) (int64, error) {
	return r.q(nil).CountCustomers(ctx, arg)
}

func (r *repository) ListActiveForPOS(ctx context.Context, arg db.ListActiveCustomersForPOSParams) ([]db.ListActiveCustomersForPOSRow, error) {
	return r.q(nil).ListActiveCustomersForPOS(ctx, arg)
}

func (r *repository) ListSales(ctx context.Context, arg db.ListSalesByCustomerParams) ([]db.ListSalesByCustomerRow, error) {
	return r.q(nil).ListSalesByCustomer(ctx, arg)
}

func (r *repository) CountSales(ctx context.Context, arg db.CountSalesByCustomerParams) (int64, error) {
	return r.q(nil).CountSalesByCustomer(ctx, arg)
}

func (r *repository) GetSummary(ctx context.Context, arg db.GetCustomerSummaryParams) (db.GetCustomerSummaryRow, error) {
	return r.q(nil).GetCustomerSummary(ctx, arg)
}
