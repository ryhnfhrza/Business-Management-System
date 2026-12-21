package purchase

import (
	"context"
	"database/sql"

	"business-management-saas/backend/pkg/database/db"
)

// Repository defines database operations for purchase management.
type Repository interface {
	GetBusinessByID(ctx context.Context, executor db.DBTX, businessID string) (db.Business, error)
	GetPrimaryStoreByBusinessID(ctx context.Context, executor db.DBTX, businessID string) (db.Store, error)
	GetSupplierByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.Supplier, error)
	GetProductForCheckout(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetProductForCheckoutRow, error)
	GetInventoryForUpdate(ctx context.Context, executor db.DBTX, businessID, storeID, productID string) (db.GetInventoryForUpdateRow, error)
	UpdateInventoryQuantity(ctx context.Context, executor db.DBTX, arg db.UpdateInventoryQuantityParams) error
	CreateStockMovement(ctx context.Context, executor db.DBTX, arg db.CreateStockMovementParams) error
	UpsertDocumentCounter(ctx context.Context, executor db.DBTX, arg db.UpsertDocumentCounterParams) error
	GetDocumentCounterForUpdate(ctx context.Context, executor db.DBTX, arg db.GetDocumentCounterForUpdateParams) (int32, error)

	CreatePurchase(ctx context.Context, executor db.DBTX, arg db.CreatePurchaseParams) error
	CreatePurchaseItem(ctx context.Context, executor db.DBTX, arg db.CreatePurchaseItemParams) error
	DeletePurchaseItemsByPurchaseID(ctx context.Context, executor db.DBTX, purchaseID string) error
	UpdatePurchase(ctx context.Context, executor db.DBTX, arg db.UpdatePurchaseParams) error
	CancelPurchase(ctx context.Context, executor db.DBTX, arg db.CancelPurchaseParams) error
	GetPurchaseByID(ctx context.Context, id, businessID string) (db.GetPurchaseByIDRow, error)
	GetPurchaseForUpdate(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetPurchaseForUpdateRow, error)
	ListPurchases(ctx context.Context, arg db.ListPurchasesParams) ([]db.ListPurchasesRow, error)
	CountPurchases(ctx context.Context, arg db.CountPurchasesParams) (int64, error)
	GetSupplierPurchaseSummary(ctx context.Context, businessID, supplierID string) (db.GetSupplierPurchaseSummaryRow, error)
	ListPurchaseItems(ctx context.Context, executor db.DBTX, purchaseID string) ([]db.PurchaseItem, error)
	UpdatePurchaseItemReceived(ctx context.Context, executor db.DBTX, arg db.UpdatePurchaseItemReceivedParams) error
	UpdatePurchaseStatus(ctx context.Context, executor db.DBTX, arg db.UpdatePurchaseStatusParams) error

	CreatePurchaseReceipt(ctx context.Context, executor db.DBTX, arg db.CreatePurchaseReceiptParams) error
	CreatePurchaseReceiptItem(ctx context.Context, executor db.DBTX, arg db.CreatePurchaseReceiptItemParams) error
	ListPurchaseReceipts(ctx context.Context, purchaseID, businessID string) ([]db.ListPurchaseReceiptsRow, error)
	ListPurchaseReceiptItems(ctx context.Context, receiptID string) ([]db.ListPurchaseReceiptItemsRow, error)

	CreatePurchasePayment(ctx context.Context, executor db.DBTX, arg db.CreatePurchasePaymentParams) error
	ListPurchasePayments(ctx context.Context, purchaseID, businessID string) ([]db.ListPurchasePaymentsRow, error)
	UpdatePurchasePaidAmount(ctx context.Context, executor db.DBTX, arg db.UpdatePurchasePaidAmountParams) error
}

type repository struct {
	defaultDB *sql.DB
}

// NewRepository creates a new purchase Repository.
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

func (r *repository) GetPrimaryStoreByBusinessID(ctx context.Context, executor db.DBTX, businessID string) (db.Store, error) {
	return r.q(executor).GetPrimaryStoreByBusinessID(ctx, businessID)
}

func (r *repository) GetSupplierByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.Supplier, error) {
	return r.q(executor).GetSupplierByID(ctx, db.GetSupplierByIDParams{ID: id, BusinessID: businessID})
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

func (r *repository) CreatePurchase(ctx context.Context, executor db.DBTX, arg db.CreatePurchaseParams) error {
	return r.q(executor).CreatePurchase(ctx, arg)
}

func (r *repository) CreatePurchaseItem(ctx context.Context, executor db.DBTX, arg db.CreatePurchaseItemParams) error {
	return r.q(executor).CreatePurchaseItem(ctx, arg)
}

func (r *repository) DeletePurchaseItemsByPurchaseID(ctx context.Context, executor db.DBTX, purchaseID string) error {
	return r.q(executor).DeletePurchaseItemsByPurchaseID(ctx, purchaseID)
}

func (r *repository) UpdatePurchase(ctx context.Context, executor db.DBTX, arg db.UpdatePurchaseParams) error {
	return r.q(executor).UpdatePurchase(ctx, arg)
}

func (r *repository) CancelPurchase(ctx context.Context, executor db.DBTX, arg db.CancelPurchaseParams) error {
	return r.q(executor).CancelPurchase(ctx, arg)
}

func (r *repository) GetPurchaseByID(ctx context.Context, id, businessID string) (db.GetPurchaseByIDRow, error) {
	return r.q(nil).GetPurchaseByID(ctx, db.GetPurchaseByIDParams{ID: id, BusinessID: businessID})
}

func (r *repository) GetPurchaseForUpdate(ctx context.Context, executor db.DBTX, id, businessID string) (db.GetPurchaseForUpdateRow, error) {
	return r.q(executor).GetPurchaseForUpdate(ctx, db.GetPurchaseForUpdateParams{ID: id, BusinessID: businessID})
}

func (r *repository) ListPurchases(ctx context.Context, arg db.ListPurchasesParams) ([]db.ListPurchasesRow, error) {
	return r.q(nil).ListPurchases(ctx, arg)
}

func (r *repository) CountPurchases(ctx context.Context, arg db.CountPurchasesParams) (int64, error) {
	return r.q(nil).CountPurchases(ctx, arg)
}

func (r *repository) GetSupplierPurchaseSummary(ctx context.Context, businessID, supplierID string) (db.GetSupplierPurchaseSummaryRow, error) {
	return r.q(nil).GetSupplierPurchaseSummary(ctx, db.GetSupplierPurchaseSummaryParams{
		BusinessID: businessID, SupplierID: supplierID,
	})
}

func (r *repository) ListPurchaseItems(ctx context.Context, executor db.DBTX, purchaseID string) ([]db.PurchaseItem, error) {
	return r.q(executor).ListPurchaseItems(ctx, purchaseID)
}

func (r *repository) UpdatePurchaseItemReceived(ctx context.Context, executor db.DBTX, arg db.UpdatePurchaseItemReceivedParams) error {
	return r.q(executor).UpdatePurchaseItemReceived(ctx, arg)
}

func (r *repository) UpdatePurchaseStatus(ctx context.Context, executor db.DBTX, arg db.UpdatePurchaseStatusParams) error {
	return r.q(executor).UpdatePurchaseStatus(ctx, arg)
}

func (r *repository) CreatePurchaseReceipt(ctx context.Context, executor db.DBTX, arg db.CreatePurchaseReceiptParams) error {
	return r.q(executor).CreatePurchaseReceipt(ctx, arg)
}

func (r *repository) CreatePurchaseReceiptItem(ctx context.Context, executor db.DBTX, arg db.CreatePurchaseReceiptItemParams) error {
	return r.q(executor).CreatePurchaseReceiptItem(ctx, arg)
}

func (r *repository) ListPurchaseReceipts(ctx context.Context, purchaseID, businessID string) ([]db.ListPurchaseReceiptsRow, error) {
	return r.q(nil).ListPurchaseReceipts(ctx, db.ListPurchaseReceiptsParams{
		PurchaseID: purchaseID, BusinessID: businessID,
	})
}

func (r *repository) ListPurchaseReceiptItems(ctx context.Context, receiptID string) ([]db.ListPurchaseReceiptItemsRow, error) {
	return r.q(nil).ListPurchaseReceiptItems(ctx, receiptID)
}

func (r *repository) CreatePurchasePayment(ctx context.Context, executor db.DBTX, arg db.CreatePurchasePaymentParams) error {
	return r.q(executor).CreatePurchasePayment(ctx, arg)
}

func (r *repository) ListPurchasePayments(ctx context.Context, purchaseID, businessID string) ([]db.ListPurchasePaymentsRow, error) {
	return r.q(nil).ListPurchasePayments(ctx, db.ListPurchasePaymentsParams{
		PurchaseID: purchaseID, BusinessID: businessID,
	})
}

func (r *repository) UpdatePurchasePaidAmount(ctx context.Context, executor db.DBTX, arg db.UpdatePurchasePaidAmountParams) error {
	return r.q(executor).UpdatePurchasePaidAmount(ctx, arg)
}
