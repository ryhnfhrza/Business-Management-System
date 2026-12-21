package pos

import (
	"context"
	"database/sql"

	"business-management-saas/backend/pkg/database/db"
)

// Repository defines database operations for POS, checkout, payments, and sales void.
type Repository interface {
	ListPaymentMethods(ctx context.Context, businessID string) ([]db.PaymentMethod, error)
	GetPaymentMethodByIDAndBusiness(ctx context.Context, executor db.DBTX, id, businessID string) (db.PaymentMethod, error)
	ListPOSProducts(ctx context.Context, params db.ListPOSProductsParams) ([]db.ListPOSProductsRow, error)
	GetBusinessByID(ctx context.Context, executor db.DBTX, businessID string) (db.Business, error)
	GetPrimaryStoreByBusinessID(ctx context.Context, executor db.DBTX, businessID string) (db.Store, error)
	GetProductForCheckout(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetProductForCheckoutRow, error)
	GetCustomerForCheckout(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetCustomerForCheckoutRow, error)
	GetInventoryForUpdate(ctx context.Context, executor db.DBTX, businessID, storeID, productID string) (db.GetInventoryForUpdateRow, error)
	UpdateInventoryQuantity(ctx context.Context, executor db.DBTX, params db.UpdateInventoryQuantityParams) error
	CreateStockMovement(ctx context.Context, executor db.DBTX, params db.CreateStockMovementParams) error
	UpsertDocumentCounter(ctx context.Context, executor db.DBTX, params db.UpsertDocumentCounterParams) error
	GetDocumentCounterForUpdate(ctx context.Context, executor db.DBTX, params db.GetDocumentCounterForUpdateParams) (int32, error)
	GetSaleByIdempotencyKey(ctx context.Context, executor db.DBTX, businessID, idempotencyKey string) (db.GetSaleByIdempotencyKeyRow, error)
	CreateSale(ctx context.Context, executor db.DBTX, params db.CreateSaleParams) error
	CreateSaleItem(ctx context.Context, executor db.DBTX, params db.CreateSaleItemParams) error
	CreatePayment(ctx context.Context, executor db.DBTX, params db.CreatePaymentParams) error
	GetSaleByIDAndBusiness(ctx context.Context, id, businessID string) (db.GetSaleByIDAndBusinessRow, error)
	GetSaleForUpdate(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetSaleForUpdateRow, error)
	ListSaleItemsBySaleID(ctx context.Context, executor db.DBTX, saleID string) ([]db.SaleItem, error)
	ListPaymentsBySaleID(ctx context.Context, saleID, businessID string) ([]db.ListPaymentsBySaleIDRow, error)
	ListSalesByBusiness(ctx context.Context, params db.ListSalesByBusinessParams) ([]db.ListSalesByBusinessRow, error)
	CountSalesByBusiness(ctx context.Context, params db.CountSalesByBusinessParams) (int64, error)
	VoidSale(ctx context.Context, executor db.DBTX, params db.VoidSaleParams) error
	VoidPaymentsBySaleID(ctx context.Context, executor db.DBTX, saleID, businessID string) error
	UpdateSaleItemRestocked(ctx context.Context, executor db.DBTX, isRestocked bool, itemID, saleID string) error
}

type mysqlRepository struct {
	queries *db.Queries
}

// NewRepository creates a new MySQL-backed POS repository.
func NewRepository(sqlDB *sql.DB) Repository {
	return &mysqlRepository{queries: db.New(sqlDB)}
}

func (r *mysqlRepository) q(executor db.DBTX) *db.Queries {
	if executor != nil {
		return db.New(executor)
	}
	return r.queries
}

func (r *mysqlRepository) ListPaymentMethods(ctx context.Context, businessID string) ([]db.PaymentMethod, error) {
	return r.queries.ListPaymentMethodsByBusiness(ctx, businessID)
}

func (r *mysqlRepository) GetCustomerForCheckout(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetCustomerForCheckoutRow, error) {
	return r.q(executor).GetCustomerForCheckout(ctx, db.GetCustomerForCheckoutParams{
		ID:         id,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) GetPaymentMethodByIDAndBusiness(ctx context.Context, executor db.DBTX, id, businessID string) (db.PaymentMethod, error) {
	return r.q(executor).GetPaymentMethodByIDAndBusiness(ctx, db.GetPaymentMethodByIDAndBusinessParams{
		ID:         id,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) ListPOSProducts(ctx context.Context, params db.ListPOSProductsParams) ([]db.ListPOSProductsRow, error) {
	return r.queries.ListPOSProducts(ctx, params)
}

func (r *mysqlRepository) GetBusinessByID(ctx context.Context, executor db.DBTX, businessID string) (db.Business, error) {
	return r.q(executor).GetBusinessByID(ctx, businessID)
}

func (r *mysqlRepository) GetPrimaryStoreByBusinessID(ctx context.Context, executor db.DBTX, businessID string) (db.Store, error) {
	return r.q(executor).GetPrimaryStoreByBusinessID(ctx, businessID)
}

func (r *mysqlRepository) GetProductForCheckout(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetProductForCheckoutRow, error) {
	return r.q(executor).GetProductForCheckout(ctx, db.GetProductForCheckoutParams{
		ID:         id,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) GetInventoryForUpdate(ctx context.Context, executor db.DBTX, businessID, storeID, productID string) (db.GetInventoryForUpdateRow, error) {
	return r.q(executor).GetInventoryForUpdate(ctx, db.GetInventoryForUpdateParams{
		BusinessID: businessID,
		StoreID:    storeID,
		ProductID:  productID,
	})
}

func (r *mysqlRepository) UpdateInventoryQuantity(ctx context.Context, executor db.DBTX, params db.UpdateInventoryQuantityParams) error {
	return r.q(executor).UpdateInventoryQuantity(ctx, params)
}

func (r *mysqlRepository) CreateStockMovement(ctx context.Context, executor db.DBTX, params db.CreateStockMovementParams) error {
	return r.q(executor).CreateStockMovement(ctx, params)
}

func (r *mysqlRepository) UpsertDocumentCounter(ctx context.Context, executor db.DBTX, params db.UpsertDocumentCounterParams) error {
	return r.q(executor).UpsertDocumentCounter(ctx, params)
}

func (r *mysqlRepository) GetDocumentCounterForUpdate(ctx context.Context, executor db.DBTX, params db.GetDocumentCounterForUpdateParams) (int32, error) {
	return r.q(executor).GetDocumentCounterForUpdate(ctx, params)
}

func (r *mysqlRepository) GetSaleByIdempotencyKey(ctx context.Context, executor db.DBTX, businessID, idempotencyKey string) (db.GetSaleByIdempotencyKeyRow, error) {
	return r.q(executor).GetSaleByIdempotencyKey(ctx, db.GetSaleByIdempotencyKeyParams{
		BusinessID:     businessID,
		IdempotencyKey: idempotencyKey,
	})
}

func (r *mysqlRepository) CreateSale(ctx context.Context, executor db.DBTX, params db.CreateSaleParams) error {
	return r.q(executor).CreateSale(ctx, params)
}

func (r *mysqlRepository) CreateSaleItem(ctx context.Context, executor db.DBTX, params db.CreateSaleItemParams) error {
	return r.q(executor).CreateSaleItem(ctx, params)
}

func (r *mysqlRepository) CreatePayment(ctx context.Context, executor db.DBTX, params db.CreatePaymentParams) error {
	return r.q(executor).CreatePayment(ctx, params)
}

func (r *mysqlRepository) GetSaleByIDAndBusiness(ctx context.Context, id, businessID string) (db.GetSaleByIDAndBusinessRow, error) {
	return r.queries.GetSaleByIDAndBusiness(ctx, db.GetSaleByIDAndBusinessParams{
		ID:         id,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) GetSaleForUpdate(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetSaleForUpdateRow, error) {
	return r.q(executor).GetSaleForUpdate(ctx, db.GetSaleForUpdateParams{
		ID:         id,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) ListSaleItemsBySaleID(ctx context.Context, executor db.DBTX, saleID string) ([]db.SaleItem, error) {
	return r.q(executor).ListSaleItemsBySaleID(ctx, saleID)
}

func (r *mysqlRepository) ListPaymentsBySaleID(ctx context.Context, saleID, businessID string) ([]db.ListPaymentsBySaleIDRow, error) {
	return r.queries.ListPaymentsBySaleID(ctx, db.ListPaymentsBySaleIDParams{
		SaleID:     saleID,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) ListSalesByBusiness(ctx context.Context, params db.ListSalesByBusinessParams) ([]db.ListSalesByBusinessRow, error) {
	return r.queries.ListSalesByBusiness(ctx, params)
}

func (r *mysqlRepository) CountSalesByBusiness(ctx context.Context, params db.CountSalesByBusinessParams) (int64, error) {
	return r.queries.CountSalesByBusiness(ctx, params)
}

func (r *mysqlRepository) VoidSale(ctx context.Context, executor db.DBTX, params db.VoidSaleParams) error {
	return r.q(executor).VoidSale(ctx, params)
}

func (r *mysqlRepository) VoidPaymentsBySaleID(ctx context.Context, executor db.DBTX, saleID, businessID string) error {
	return r.q(executor).VoidPaymentsBySaleID(ctx, db.VoidPaymentsBySaleIDParams{
		SaleID:     saleID,
		BusinessID: businessID,
	})
}

func (r *mysqlRepository) UpdateSaleItemRestocked(ctx context.Context, executor db.DBTX, isRestocked bool, itemID, saleID string) error {
	return r.q(executor).UpdateSaleItemRestocked(ctx, db.UpdateSaleItemRestockedParams{
		IsRestocked: sql.NullBool{Bool: isRestocked, Valid: true},
		ID:          itemID,
		SaleID:      saleID,
	})
}
