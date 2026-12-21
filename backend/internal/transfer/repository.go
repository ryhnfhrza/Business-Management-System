package transfer

import (
	"context"
	"database/sql"

	"business-management-saas/backend/pkg/database/db"
)

// Repository defines database operations for stock transfers.
type Repository interface {
	GetBusinessByID(ctx context.Context, executor db.DBTX, businessID string) (db.Business, error)
	GetStoreByIDAndBusiness(ctx context.Context, executor db.DBTX, id, businessID string) (db.Store, error)
	GetProductForCheckout(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetProductForCheckoutRow, error)
	GetInventoryForUpdate(ctx context.Context, executor db.DBTX, businessID, storeID, productID string) (db.GetInventoryForUpdateRow, error)
	UpdateInventoryQuantity(ctx context.Context, executor db.DBTX, arg db.UpdateInventoryQuantityParams) error
	CreateStockMovement(ctx context.Context, executor db.DBTX, arg db.CreateStockMovementParams) error
	UpsertDocumentCounter(ctx context.Context, executor db.DBTX, arg db.UpsertDocumentCounterParams) error
	GetDocumentCounterForUpdate(ctx context.Context, executor db.DBTX, arg db.GetDocumentCounterForUpdateParams) (int32, error)

	CreateTransfer(ctx context.Context, executor db.DBTX, arg db.CreateStockTransferParams) error
	CreateTransferItem(ctx context.Context, executor db.DBTX, arg db.CreateStockTransferItemParams) error
	GetTransferByID(ctx context.Context, id, businessID string) (db.GetStockTransferByIDRow, error)
	GetTransferForUpdate(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetStockTransferForUpdateRow, error)
	ListTransferItems(ctx context.Context, executor db.DBTX, transferID string) ([]db.StockTransferItem, error)
	ListTransfers(ctx context.Context, arg db.ListStockTransfersParams) ([]db.ListStockTransfersRow, error)
	CountTransfers(ctx context.Context, arg db.CountStockTransfersParams) (int64, error)
	UpdateDispatched(ctx context.Context, executor db.DBTX, arg db.UpdateStockTransferDispatchedParams) error
	UpdateReceived(ctx context.Context, executor db.DBTX, arg db.UpdateStockTransferReceivedParams) error
	UpdateCancelled(ctx context.Context, executor db.DBTX, arg db.UpdateStockTransferCancelledParams) error
}

type repository struct {
	defaultDB *sql.DB
}

// NewRepository creates a new transfer Repository.
func NewRepository(sqlDB *sql.DB) Repository {
	return &repository{defaultDB: sqlDB}
}

func (r *repository) q(executor db.DBTX) *db.Queries {
	if executor == nil {
		return db.New(r.defaultDB)
	}
	return db.New(executor)
}

func (r *repository) GetBusinessByID(ctx context.Context, executor db.DBTX, businessID string) (db.Business, error) {
	return r.q(executor).GetBusinessByID(ctx, businessID)
}

func (r *repository) GetStoreByIDAndBusiness(ctx context.Context, executor db.DBTX, id, businessID string) (db.Store, error) {
	return r.q(executor).GetStoreByIDAndBusiness(ctx, db.GetStoreByIDAndBusinessParams{ID: id, BusinessID: businessID})
}

func (r *repository) GetProductForCheckout(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetProductForCheckoutRow, error) {
	return r.q(executor).GetProductForCheckout(ctx, db.GetProductForCheckoutParams{ID: id, BusinessID: businessID})
}

func (r *repository) GetInventoryForUpdate(ctx context.Context, executor db.DBTX, businessID, storeID, productID string) (db.GetInventoryForUpdateRow, error) {
	return r.q(executor).GetInventoryForUpdate(ctx, db.GetInventoryForUpdateParams{
		BusinessID: businessID, StoreID: storeID, ProductID: productID,
	})
}

func (r *repository) UpdateInventoryQuantity(ctx context.Context, executor db.DBTX, arg db.UpdateInventoryQuantityParams) error {
	return r.q(executor).UpdateInventoryQuantity(ctx, arg)
}

func (r *repository) CreateStockMovement(ctx context.Context, executor db.DBTX, arg db.CreateStockMovementParams) error {
	return r.q(executor).CreateStockMovement(ctx, arg)
}

func (r *repository) UpsertDocumentCounter(ctx context.Context, executor db.DBTX, arg db.UpsertDocumentCounterParams) error {
	return r.q(executor).UpsertDocumentCounter(ctx, arg)
}

func (r *repository) GetDocumentCounterForUpdate(ctx context.Context, executor db.DBTX, arg db.GetDocumentCounterForUpdateParams) (int32, error) {
	return r.q(executor).GetDocumentCounterForUpdate(ctx, arg)
}

func (r *repository) CreateTransfer(ctx context.Context, executor db.DBTX, arg db.CreateStockTransferParams) error {
	return r.q(executor).CreateStockTransfer(ctx, arg)
}

func (r *repository) CreateTransferItem(ctx context.Context, executor db.DBTX, arg db.CreateStockTransferItemParams) error {
	return r.q(executor).CreateStockTransferItem(ctx, arg)
}

func (r *repository) GetTransferByID(ctx context.Context, id, businessID string) (db.GetStockTransferByIDRow, error) {
	return r.q(nil).GetStockTransferByID(ctx, db.GetStockTransferByIDParams{ID: id, BusinessID: businessID})
}

func (r *repository) GetTransferForUpdate(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetStockTransferForUpdateRow, error) {
	return r.q(executor).GetStockTransferForUpdate(ctx, db.GetStockTransferForUpdateParams{ID: id, BusinessID: businessID})
}

func (r *repository) ListTransferItems(ctx context.Context, executor db.DBTX, transferID string) ([]db.StockTransferItem, error) {
	return r.q(executor).ListStockTransferItems(ctx, transferID)
}

func (r *repository) ListTransfers(ctx context.Context, arg db.ListStockTransfersParams) ([]db.ListStockTransfersRow, error) {
	return r.q(nil).ListStockTransfers(ctx, arg)
}

func (r *repository) CountTransfers(ctx context.Context, arg db.CountStockTransfersParams) (int64, error) {
	return r.q(nil).CountStockTransfers(ctx, arg)
}

func (r *repository) UpdateDispatched(ctx context.Context, executor db.DBTX, arg db.UpdateStockTransferDispatchedParams) error {
	return r.q(executor).UpdateStockTransferDispatched(ctx, arg)
}

func (r *repository) UpdateReceived(ctx context.Context, executor db.DBTX, arg db.UpdateStockTransferReceivedParams) error {
	return r.q(executor).UpdateStockTransferReceived(ctx, arg)
}

func (r *repository) UpdateCancelled(ctx context.Context, executor db.DBTX, arg db.UpdateStockTransferCancelledParams) error {
	return r.q(executor).UpdateStockTransferCancelled(ctx, arg)
}
