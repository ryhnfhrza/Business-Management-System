package purchase

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

var validPaymentMethods = map[string]bool{
	"CASH":          true,
	"BANK_TRANSFER": true,
	"QRIS":          true,
	"DEBIT_CARD":    true,
	"E_WALLET":      true,
	"OTHER":         true,
}

// Service handles purchase management, goods receipt, and supplier payment logic.
type Service interface {
	Create(ctx context.Context, businessID, userID string, req CreatePurchaseRequest, clientIP string) (PurchaseDetailDTO, error)
	Update(ctx context.Context, businessID, userID, id string, req UpdatePurchaseRequest, clientIP string) (PurchaseDetailDTO, error)
	Cancel(ctx context.Context, businessID, userID, id string, req CancelPurchaseRequest, clientIP string) (PurchaseDetailDTO, error)
	GetByID(ctx context.Context, businessID, id string) (PurchaseDetailDTO, error)
	List(ctx context.Context, businessID string, query ListQuery) ([]PurchaseListItemDTO, int64, error)
	ListBySupplier(ctx context.Context, businessID, supplierID string, page, limit int) ([]PurchaseListItemDTO, int64, SupplierPurchaseSummaryDTO, error)
	Receive(ctx context.Context, businessID, userID, id string, req ReceivePurchaseRequest, clientIP string) (PurchaseDetailDTO, error)
	ListReceipts(ctx context.Context, businessID, id string) ([]PurchaseReceiptDTO, error)
	RecordPayment(ctx context.Context, businessID, userID, id string, req RecordPaymentRequest, clientIP string) (PurchaseDetailDTO, error)
	ListPayments(ctx context.Context, businessID, id string) ([]PurchasePaymentDTO, error)
}

type service struct {
	sqlDB    *sql.DB
	repo     Repository
	auditSvc audit.Service
}

// NewService creates a new purchase Service.
func NewService(sqlDB *sql.DB, repo Repository, auditSvc audit.Service) Service {
	return &service{sqlDB: sqlDB, repo: repo, auditSvc: auditSvc}
}

func (s *service) nextDocNumber(ctx context.Context, tx *sql.Tx, businessID, prefix string, nowUTC time.Time) (string, error) {
	biz, err := s.repo.GetBusinessByID(ctx, tx, businessID)
	if err != nil {
		return "", err
	}
	loc, err := time.LoadLocation(biz.Timezone)
	if err != nil {
		loc = time.FixedZone("Asia/Jakarta", 7*3600)
	}
	localNow := nowUTC.In(loc)
	counterDate := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, time.UTC)

	if err := s.repo.UpsertDocumentCounter(ctx, tx, db.UpsertDocumentCounterParams{
		BusinessID:   businessID,
		DocumentType: prefix,
		CounterDate:  counterDate,
		UpdatedAt:    nowUTC,
	}); err != nil {
		return "", err
	}
	seq, err := s.repo.GetDocumentCounterForUpdate(ctx, tx, db.GetDocumentCounterForUpdateParams{
		BusinessID:   businessID,
		DocumentType: prefix,
		CounterDate:  counterDate,
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s-%04d", prefix, localNow.Format("20060102"), seq), nil
}

type resolvedItem struct {
	product  db.GetProductForCheckoutRow
	qty      decimal.Decimal
	unitCost int64
	subtotal int64
}

func (s *service) validateItems(ctx context.Context, tx *sql.Tx, businessID string, rawItems []PurchaseItemInput) ([]resolvedItem, int64, error) {
	if len(rawItems) == 0 {
		return nil, 0, apperrors.ValidationError("At least one purchase item is required")
	}

	resolved := make([]resolvedItem, 0, len(rawItems))
	var subtotal int64

	for _, it := range rawItems {
		if strings.TrimSpace(it.ProductID) == "" {
			return nil, 0, apperrors.ValidationError("Product ID is required for every item")
		}
		if it.UnitCost < 0 {
			return nil, 0, apperrors.ValidationError("Unit cost cannot be negative")
		}
		qty, err := decimal.NewFromString(strings.TrimSpace(it.Quantity))
		if err != nil || !qty.GreaterThan(decimal.Zero) {
			return nil, 0, apperrors.ValidationError("Quantity must be greater than zero")
		}
		if qty.Exponent() < -3 {
			return nil, 0, apperrors.ValidationError("Quantity supports at most 3 decimal places")
		}

		prod, err := s.repo.GetProductForCheckout(ctx, tx, strings.TrimSpace(it.ProductID), businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return nil, 0, apperrors.ValidationError("Product not found in this business")
			}
			return nil, 0, apperrors.InternalError(err)
		}
		if prod.Status != "ACTIVE" {
			return nil, 0, apperrors.New(422, "PRODUCT_INACTIVE", "Inactive product cannot be added to purchase")
		}

		lineSub := qty.Mul(decimal.NewFromInt(it.UnitCost)).Round(0).IntPart()
		subtotal += lineSub
		resolved = append(resolved, resolvedItem{
			product:  prod,
			qty:      qty,
			unitCost: it.UnitCost,
			subtotal: lineSub,
		})
	}
	return resolved, subtotal, nil
}

func (s *service) Create(ctx context.Context, businessID, userID string, req CreatePurchaseRequest, clientIP string) (PurchaseDetailDTO, error) {
	if strings.TrimSpace(req.SupplierID) == "" {
		return PurchaseDetailDTO{}, apperrors.ValidationError("Supplier ID is required")
	}
	purDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PurchaseDate))
	if err != nil {
		return PurchaseDetailDTO{}, apperrors.ValidationError("Valid purchase_date (YYYY-MM-DD) is required")
	}

	purchaseID := uuid.NewString()
	now := time.Now().UTC()

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		sup, err := s.repo.GetSupplierByID(ctx, tx, strings.TrimSpace(req.SupplierID), businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.ValidationError("Supplier not found in this business")
			}
			return apperrors.InternalError(err)
		}
		if !sup.IsActive {
			return apperrors.New(422, "SUPPLIER_INACTIVE", "Inactive supplier cannot be used for new purchase")
		}

		roleName := authorization.RoleOwner
		if tc, ok := authorization.GetTenantContext(ctx); ok && tc.RoleName != "" {
			roleName = tc.RoleName
		}
		store, err := authorization.ResolveStore(ctx, tx, businessID, userID, roleName, req.StoreID, true)
		if err != nil {
			return err
		}

		items, subtotal, err := s.validateItems(ctx, tx, businessID, req.Items)
		if err != nil {
			return err
		}

		purNumber, err := s.nextDocNumber(ctx, tx, businessID, "PUR", now)
		if err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.CreatePurchase(ctx, tx, db.CreatePurchaseParams{
			ID:             purchaseID,
			BusinessID:     businessID,
			StoreID:        store.ID,
			SupplierID:     sup.ID,
			PurchaseNumber: purNumber,
			PurchaseDate:   purDate,
			Status:         "DRAFT",
			PaymentStatus:  "UNPAID",
			Subtotal:       subtotal,
			GrandTotal:     subtotal,
			Notes:          nullPtrStr(req.Notes),
			CreatedBy:      userID,
			CreatedAt:      now,
			UpdatedAt:      now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		for _, it := range items {
			if err := s.repo.CreatePurchaseItem(ctx, tx, db.CreatePurchaseItemParams{
				ID:                  uuid.NewString(),
				PurchaseID:          purchaseID,
				ProductID:           it.product.ID,
				ProductNameSnapshot: it.product.Name,
				SkuSnapshot:         it.product.Sku,
				UnitSnapshot:        it.product.Unit,
				Quantity:            it.qty.StringFixed(3),
				UnitCost:            it.unitCost,
				Subtotal:            it.subtotal,
				CreatedAt:           now,
				UpdatedAt:           now,
			}); err != nil {
				return apperrors.InternalError(err)
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "PURCHASE_CREATED",
			EntityType: "PURCHASE",
			EntityID:   purchaseID,
			NewValue:   map[string]any{"purchase_number": purNumber, "supplier_id": sup.ID, "grand_total": subtotal},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return PurchaseDetailDTO{}, err
	}
	return s.GetByID(ctx, businessID, purchaseID)
}

func (s *service) Update(ctx context.Context, businessID, userID, id string, req UpdatePurchaseRequest, clientIP string) (PurchaseDetailDTO, error) {
	if strings.TrimSpace(req.SupplierID) == "" {
		return PurchaseDetailDTO{}, apperrors.ValidationError("Supplier ID is required")
	}
	purDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PurchaseDate))
	if err != nil {
		return PurchaseDetailDTO{}, apperrors.ValidationError("Valid purchase_date (YYYY-MM-DD) is required")
	}

	now := time.Now().UTC()
	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		existing, err := s.repo.GetPurchaseForUpdate(ctx, tx, id, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Purchase not found")
			}
			return apperrors.InternalError(err)
		}
		if existing.Status != "DRAFT" {
			return apperrors.New(422, "PURCHASE_NOT_EDITABLE", "Only DRAFT purchases can be updated")
		}

		sup, err := s.repo.GetSupplierByID(ctx, tx, strings.TrimSpace(req.SupplierID), businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.ValidationError("Supplier not found in this business")
			}
			return apperrors.InternalError(err)
		}
		if !sup.IsActive {
			return apperrors.New(422, "SUPPLIER_INACTIVE", "Inactive supplier cannot be selected")
		}

		items, subtotal, err := s.validateItems(ctx, tx, businessID, req.Items)
		if err != nil {
			return err
		}
		if existing.PaidAmount > subtotal {
			return apperrors.New(422, "TOTAL_BELOW_PAID", "Grand total cannot be less than already paid amount")
		}
		payStatus := computePaymentStatus(existing.PaidAmount, subtotal)

		if err := s.repo.UpdatePurchase(ctx, tx, db.UpdatePurchaseParams{
			SupplierID:    sup.ID,
			PurchaseDate:  purDate,
			Subtotal:      subtotal,
			GrandTotal:    subtotal,
			PaymentStatus: payStatus,
			Notes:         nullPtrStr(req.Notes),
			UpdatedAt:     now,
			ID:            id,
			BusinessID:    businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.DeletePurchaseItemsByPurchaseID(ctx, tx, id); err != nil {
			return apperrors.InternalError(err)
		}
		for _, it := range items {
			if err := s.repo.CreatePurchaseItem(ctx, tx, db.CreatePurchaseItemParams{
				ID:                  uuid.NewString(),
				PurchaseID:          id,
				ProductID:           it.product.ID,
				ProductNameSnapshot: it.product.Name,
				SkuSnapshot:         it.product.Sku,
				UnitSnapshot:        it.product.Unit,
				Quantity:            it.qty.StringFixed(3),
				UnitCost:            it.unitCost,
				Subtotal:            it.subtotal,
				CreatedAt:           now,
				UpdatedAt:           now,
			}); err != nil {
				return apperrors.InternalError(err)
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "PURCHASE_UPDATED",
			EntityType: "PURCHASE",
			EntityID:   id,
			OldValue:   map[string]any{"grand_total": existing.GrandTotal},
			NewValue:   map[string]any{"grand_total": subtotal},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return PurchaseDetailDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) Cancel(ctx context.Context, businessID, userID, id string, req CancelPurchaseRequest, clientIP string) (PurchaseDetailDTO, error) {
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return PurchaseDetailDTO{}, apperrors.ValidationError("Cancel reason is required")
	}
	now := time.Now().UTC()

	err := database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		existing, err := s.repo.GetPurchaseForUpdate(ctx, tx, id, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Purchase not found")
			}
			return apperrors.InternalError(err)
		}
		if existing.Status != "DRAFT" {
			return apperrors.New(422, "PURCHASE_CANNOT_CANCEL", "Only DRAFT purchases can be cancelled")
		}
		if existing.PaidAmount > 0 {
			return apperrors.New(422, "PURCHASE_HAS_PAYMENTS", "Cannot cancel purchase that already has recorded payments")
		}

		if err := s.repo.CancelPurchase(ctx, tx, db.CancelPurchaseParams{
			CancelledAt:  sql.NullTime{Time: now, Valid: true},
			CancelledBy:  sql.NullString{String: userID, Valid: true},
			CancelReason: sql.NullString{String: reason, Valid: true},
			UpdatedAt:    now,
			ID:           id,
			BusinessID:   businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "PURCHASE_CANCELLED",
			EntityType: "PURCHASE",
			EntityID:   id,
			NewValue:   map[string]any{"reason": reason},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return PurchaseDetailDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) Receive(ctx context.Context, businessID, userID, id string, req ReceivePurchaseRequest, clientIP string) (PurchaseDetailDTO, error) {
	if len(req.Items) == 0 {
		return PurchaseDetailDTO{}, apperrors.ValidationError("At least one item quantity must be specified")
	}
	now := time.Now().UTC()

	err := database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		pur, err := s.repo.GetPurchaseForUpdate(ctx, tx, id, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Purchase not found")
			}
			return apperrors.InternalError(err)
		}
		if pur.Status != "DRAFT" && pur.Status != "PARTIALLY_RECEIVED" {
			return apperrors.New(422, "PURCHASE_ALREADY_FINAL", "Purchase cannot receive goods in status "+pur.Status)
		}

		dbItems, err := s.repo.ListPurchaseItems(ctx, tx, id)
		if err != nil {
			return apperrors.InternalError(err)
		}
		itemMap := make(map[string]db.PurchaseItem, len(dbItems))
		for _, it := range dbItems {
			itemMap[it.ID] = it
		}

		receiptID := uuid.NewString()
		receiptNum, err := s.nextDocNumber(ctx, tx, businessID, "RCV", now)
		if err != nil {
			return apperrors.InternalError(err)
		}
		if err := s.repo.CreatePurchaseReceipt(ctx, tx, db.CreatePurchaseReceiptParams{
			ID:            receiptID,
			BusinessID:    businessID,
			PurchaseID:    id,
			StoreID:       pur.StoreID,
			ReceiptNumber: receiptNum,
			ReceivedAt:    now,
			Notes:         nullPtrStr(req.Notes),
			ReceivedBy:    userID,
			CreatedAt:     now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		seenItem := make(map[string]bool)
		for _, in := range req.Items {
			if seenItem[in.PurchaseItemID] {
				return apperrors.ValidationError("Duplicate purchase_item_id in receipt request")
			}
			seenItem[in.PurchaseItemID] = true

			it, ok := itemMap[in.PurchaseItemID]
			if !ok {
				return apperrors.ValidationError("Purchase item not found in this purchase")
			}
			qtyRec, err := decimal.NewFromString(strings.TrimSpace(in.QuantityReceived))
			if err != nil || !qtyRec.GreaterThan(decimal.Zero) {
				return apperrors.ValidationError("quantity_received must be greater than zero")
			}

			ordered, _ := decimal.NewFromString(it.Quantity)
			alreadyRec, _ := decimal.NewFromString(it.ReceivedQuantity)
			remaining := ordered.Sub(alreadyRec)
			if qtyRec.GreaterThan(remaining) {
				return apperrors.New(422, "RECEIPT_EXCEEDS_REMAINING", "Received quantity exceeds remaining quantity for "+it.ProductNameSnapshot)
			}

			inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, pur.StoreID, it.ProductID)
			if err != nil {
				return apperrors.InternalError(err)
			}
			before, _ := decimal.NewFromString(inv.Quantity)
			after := before.Add(qtyRec)

			if err := s.repo.UpdateInventoryQuantity(ctx, tx, db.UpdateInventoryQuantityParams{
				Quantity:   after.StringFixed(3),
				UpdatedAt:  now,
				ID:         inv.ID,
				BusinessID: businessID,
			}); err != nil {
				return apperrors.InternalError(err)
			}

			if err := s.repo.CreateStockMovement(ctx, tx, db.CreateStockMovementParams{
				ID:             uuid.NewString(),
				BusinessID:     businessID,
				StoreID:        pur.StoreID,
				ProductID:      it.ProductID,
				MovementType:   "STOCK_IN",
				Quantity:       qtyRec.StringFixed(3),
				QuantityBefore: before.StringFixed(3),
				QuantityAfter:  after.StringFixed(3),
				ReferenceType:  sql.NullString{String: "PURCHASE", Valid: true},
				ReferenceID:    sql.NullString{String: id, Valid: true},
				Notes:          sql.NullString{String: fmt.Sprintf("Penerimaan %s (%s)", pur.PurchaseNumber, receiptNum), Valid: true},
				CreatedBy:      userID,
				CreatedAt:      now,
			}); err != nil {
				return apperrors.InternalError(err)
			}

			newRec := alreadyRec.Add(qtyRec)
			if err := s.repo.UpdatePurchaseItemReceived(ctx, tx, db.UpdatePurchaseItemReceivedParams{
				ReceivedQuantity: newRec.StringFixed(3),
				UpdatedAt:        now,
				ID:               it.ID,
				PurchaseID:       id,
			}); err != nil {
				return apperrors.InternalError(err)
			}
			it.ReceivedQuantity = newRec.StringFixed(3)
			itemMap[it.ID] = it

			if err := s.repo.CreatePurchaseReceiptItem(ctx, tx, db.CreatePurchaseReceiptItemParams{
				ID:               uuid.NewString(),
				ReceiptID:        receiptID,
				PurchaseItemID:   it.ID,
				ProductID:        it.ProductID,
				QuantityReceived: qtyRec.StringFixed(3),
				CreatedAt:        now,
			}); err != nil {
				return apperrors.InternalError(err)
			}
		}

		allReceived := true
		for _, it := range itemMap {
			ordered, _ := decimal.NewFromString(it.Quantity)
			rec, _ := decimal.NewFromString(it.ReceivedQuantity)
			if rec.LessThan(ordered) {
				allReceived = false
				break
			}
		}
		newStatus := "PARTIALLY_RECEIVED"
		if allReceived {
			newStatus = "RECEIVED"
		}
		if err := s.repo.UpdatePurchaseStatus(ctx, tx, db.UpdatePurchaseStatusParams{
			Status:     newStatus,
			UpdatedAt:  now,
			ID:         id,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "PURCHASE_RECEIVED",
			EntityType: "PURCHASE",
			EntityID:   id,
			NewValue:   map[string]any{"receipt_number": receiptNum, "status": newStatus},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return PurchaseDetailDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) RecordPayment(ctx context.Context, businessID, userID, id string, req RecordPaymentRequest, clientIP string) (PurchaseDetailDTO, error) {
	if req.Amount <= 0 {
		return PurchaseDetailDTO{}, apperrors.ValidationError("Payment amount must be greater than zero")
	}
	method := strings.ToUpper(strings.TrimSpace(req.PaymentMethod))
	if !validPaymentMethods[method] {
		return PurchaseDetailDTO{}, apperrors.ValidationError("Invalid payment method")
	}
	payDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.PaymentDate))
	if err != nil {
		return PurchaseDetailDTO{}, apperrors.ValidationError("Valid payment_date (YYYY-MM-DD) is required")
	}

	now := time.Now().UTC()
	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		pur, err := s.repo.GetPurchaseForUpdate(ctx, tx, id, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Purchase not found")
			}
			return apperrors.InternalError(err)
		}
		if pur.Status == "CANCELLED" {
			return apperrors.New(422, "PURCHASE_CANCELLED", "Cannot record payment for a cancelled purchase")
		}
		remaining := pur.GrandTotal - pur.PaidAmount
		if req.Amount > remaining {
			return apperrors.New(422, "PAYMENT_EXCEEDS_REMAINING", "Payment amount exceeds remaining balance")
		}

		if err := s.repo.CreatePurchasePayment(ctx, tx, db.CreatePurchasePaymentParams{
			ID:              uuid.NewString(),
			BusinessID:      businessID,
			PurchaseID:      id,
			PaymentDate:     payDate,
			Amount:          req.Amount,
			PaymentMethod:   method,
			ReferenceNumber: nullPtrStr(req.ReferenceNumber),
			Notes:           nullPtrStr(req.Notes),
			CreatedBy:       userID,
			CreatedAt:       now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		newPaid := pur.PaidAmount + req.Amount
		newPayStatus := computePaymentStatus(newPaid, pur.GrandTotal)
		if err := s.repo.UpdatePurchasePaidAmount(ctx, tx, db.UpdatePurchasePaidAmountParams{
			PaidAmount:    newPaid,
			PaymentStatus: newPayStatus,
			UpdatedAt:     now,
			ID:            id,
			BusinessID:    businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "PURCHASE_PAYMENT_RECORDED",
			EntityType: "PURCHASE",
			EntityID:   id,
			NewValue:   map[string]any{"amount": req.Amount, "payment_method": method, "payment_status": newPayStatus},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return PurchaseDetailDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) GetByID(ctx context.Context, businessID, id string) (PurchaseDetailDTO, error) {
	p, err := s.repo.GetPurchaseByID(ctx, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return PurchaseDetailDTO{}, apperrors.NotFound("Purchase not found")
		}
		return PurchaseDetailDTO{}, apperrors.InternalError(err)
	}

	dbItems, err := s.repo.ListPurchaseItems(ctx, nil, id)
	if err != nil {
		return PurchaseDetailDTO{}, apperrors.InternalError(err)
	}
	items := make([]PurchaseItemDTO, 0, len(dbItems))
	for _, it := range dbItems {
		ordered, _ := decimal.NewFromString(it.Quantity)
		rec, _ := decimal.NewFromString(it.ReceivedQuantity)
		rem := ordered.Sub(rec)
		items = append(items, PurchaseItemDTO{
			ID:                it.ID,
			PurchaseID:        it.PurchaseID,
			ProductID:         it.ProductID,
			ProductName:       it.ProductNameSnapshot,
			SKU:               strPtr(it.SkuSnapshot),
			Unit:              it.UnitSnapshot,
			Quantity:          it.Quantity,
			ReceivedQuantity:  it.ReceivedQuantity,
			RemainingQuantity: rem.StringFixed(3),
			UnitCost:          it.UnitCost,
			Subtotal:          it.Subtotal,
		})
	}

	receipts, err := s.ListReceipts(ctx, businessID, id)
	if err != nil {
		return PurchaseDetailDTO{}, err
	}
	payments, err := s.ListPayments(ctx, businessID, id)
	if err != nil {
		return PurchaseDetailDTO{}, err
	}

	var cancelledAt *time.Time
	if p.CancelledAt.Valid {
		t := p.CancelledAt.Time
		cancelledAt = &t
	}

	return PurchaseDetailDTO{
		ID:              p.ID,
		BusinessID:      p.BusinessID,
		StoreID:         p.StoreID,
		SupplierID:      p.SupplierID,
		SupplierName:    p.SupplierName,
		SupplierCode:    p.SupplierCode.String,
		SupplierPhone:   strPtr(p.SupplierPhone),
		PurchaseNumber:  p.PurchaseNumber,
		PurchaseDate:    p.PurchaseDate,
		Status:          p.Status,
		PaymentStatus:   p.PaymentStatus,
		Subtotal:        p.Subtotal,
		GrandTotal:      p.GrandTotal,
		PaidAmount:      p.PaidAmount,
		RemainingAmount: p.GrandTotal - p.PaidAmount,
		Notes:           strPtr(p.Notes),
		CreatedByName:   p.CreatedByName,
		CancelledAt:     cancelledAt,
		CancelReason:    strPtr(p.CancelReason),
		Items:           items,
		Receipts:        receipts,
		Payments:        payments,
		CreatedAt:       p.CreatedAt,
		UpdatedAt:       p.UpdatedAt,
	}, nil
}

func (s *service) List(ctx context.Context, businessID string, query ListQuery) ([]PurchaseListItemDTO, int64, error) {
	page, limit := normalizePagination(query.Page, query.Limit)
	startDate, endDate, err := parseDateFilter(query.StartDate, query.EndDate)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountPurchases(ctx, db.CountPurchasesParams{
		BusinessID: businessID,
		StoreID:    nullStr(query.StoreID),
		SupplierID: nullStr(query.SupplierID),
		Status:     nullStr(strings.ToUpper(query.Status)),
		StartDate:  startDate,
		EndDate:    endDate,
		Search:     nullStr(query.Search),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListPurchases(ctx, db.ListPurchasesParams{
		BusinessID: businessID,
		StoreID:    nullStr(query.StoreID),
		SupplierID: nullStr(query.SupplierID),
		Status:     nullStr(strings.ToUpper(query.Status)),
		StartDate:  startDate,
		EndDate:    endDate,
		Search:     nullStr(query.Search),
		Limit:      int32(limit),
		Offset:     int32((page - 1) * limit),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]PurchaseListItemDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, PurchaseListItemDTO{
			ID:              r.ID,
			BusinessID:      r.BusinessID,
			SupplierID:      r.SupplierID,
			SupplierName:    r.SupplierName,
			PurchaseNumber:  r.PurchaseNumber,
			PurchaseDate:    r.PurchaseDate,
			Status:          r.Status,
			PaymentStatus:   r.PaymentStatus,
			Subtotal:        r.Subtotal,
			GrandTotal:      r.GrandTotal,
			PaidAmount:      r.PaidAmount,
			RemainingAmount: r.GrandTotal - r.PaidAmount,
			ItemCount:       r.ItemCount,
			CreatedByName:   r.CreatedByName,
			CreatedAt:       r.CreatedAt,
		})
	}
	return items, total, nil
}

func (s *service) ListBySupplier(ctx context.Context, businessID, supplierID string, page, limit int) ([]PurchaseListItemDTO, int64, SupplierPurchaseSummaryDTO, error) {
	if _, err := s.repo.GetSupplierByID(ctx, nil, supplierID, businessID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, SupplierPurchaseSummaryDTO{}, apperrors.NotFound("Supplier not found")
		}
		return nil, 0, SupplierPurchaseSummaryDTO{}, apperrors.InternalError(err)
	}

	items, total, err := s.List(ctx, businessID, ListQuery{
		SupplierID: supplierID,
		Page:       page,
		Limit:      limit,
	})
	if err != nil {
		return nil, 0, SupplierPurchaseSummaryDTO{}, err
	}

	sumRow, err := s.repo.GetSupplierPurchaseSummary(ctx, businessID, supplierID)
	if err != nil {
		return nil, 0, SupplierPurchaseSummaryDTO{}, apperrors.InternalError(err)
	}

	return items, total, SupplierPurchaseSummaryDTO{
		TotalPurchasesCount: sumRow.TotalPurchasesCount,
		TotalPurchaseAmount: toInt64(sumRow.TotalPurchaseAmount),
		TotalPaidAmount:     toInt64(sumRow.TotalPaidAmount),
	}, nil
}

func (s *service) ListReceipts(ctx context.Context, businessID, id string) ([]PurchaseReceiptDTO, error) {
	rows, err := s.repo.ListPurchaseReceipts(ctx, id, businessID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	out := make([]PurchaseReceiptDTO, 0, len(rows))
	for _, r := range rows {
		rawItems, err := s.repo.ListPurchaseReceiptItems(ctx, r.ID)
		if err != nil {
			return nil, apperrors.InternalError(err)
		}
		items := make([]PurchaseReceiptItemDTO, 0, len(rawItems))
		for _, it := range rawItems {
			items = append(items, PurchaseReceiptItemDTO{
				ID:               it.ID,
				PurchaseItemID:   it.PurchaseItemID,
				ProductID:        it.ProductID,
				ProductName:      it.ProductNameSnapshot,
				SKU:              strPtr(it.SkuSnapshot),
				Unit:             it.UnitSnapshot,
				QuantityReceived: it.QuantityReceived,
			})
		}
		out = append(out, PurchaseReceiptDTO{
			ID:             r.ID,
			PurchaseID:     r.PurchaseID,
			ReceiptNumber:  r.ReceiptNumber,
			ReceivedAt:     r.ReceivedAt,
			Notes:          strPtr(r.Notes),
			ReceivedByName: r.ReceivedByName,
			Items:          items,
		})
	}
	return out, nil
}

func (s *service) ListPayments(ctx context.Context, businessID, id string) ([]PurchasePaymentDTO, error) {
	rows, err := s.repo.ListPurchasePayments(ctx, id, businessID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	out := make([]PurchasePaymentDTO, 0, len(rows))
	for _, p := range rows {
		out = append(out, PurchasePaymentDTO{
			ID:              p.ID,
			PurchaseID:      p.PurchaseID,
			PaymentDate:     p.PaymentDate,
			Amount:          p.Amount,
			PaymentMethod:   p.PaymentMethod,
			ReferenceNumber: strPtr(p.ReferenceNumber),
			Notes:           strPtr(p.Notes),
			CreatedByName:   p.CreatedByName,
			CreatedAt:       p.CreatedAt,
		})
	}
	return out, nil
}

func computePaymentStatus(paid, total int64) string {
	if paid <= 0 {
		return "UNPAID"
	}
	if paid >= total {
		return "PAID"
	}
	return "PARTIALLY_PAID"
}

func strPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullPtrStr(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	trimmed := strings.TrimSpace(*s)
	if trimmed == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: trimmed, Valid: true}
}

func nullStr(s string) sql.NullString {
	trimmed := strings.TrimSpace(s)
	if trimmed == "" {
		return sql.NullString{}
	}
	return sql.NullString{String: trimmed, Valid: true}
}

func normalizePagination(page, limit int) (int, int) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	return page, limit
}

func parseDateFilter(startStr, endStr string) (sql.NullTime, sql.NullTime, error) {
	var startNull, endNull sql.NullTime
	if strings.TrimSpace(startStr) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(startStr))
		if err != nil {
			return startNull, endNull, apperrors.ValidationError("Invalid start_date (expected YYYY-MM-DD)")
		}
		startNull = sql.NullTime{Time: t, Valid: true}
	}
	if strings.TrimSpace(endStr) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(endStr))
		if err != nil {
			return startNull, endNull, apperrors.ValidationError("Invalid end_date (expected YYYY-MM-DD)")
		}
		endNull = sql.NullTime{Time: t, Valid: true}
	}
	return startNull, endNull, nil
}

func toInt64(v interface{}) int64 {
	if v == nil {
		return 0
	}
	switch val := v.(type) {
	case int64:
		return val
	case int32:
		return int64(val)
	case []byte:
		i, _ := strconv.ParseInt(strings.TrimSpace(string(val)), 10, 64)
		return i
	case string:
		i, _ := strconv.ParseInt(strings.TrimSpace(val), 10, 64)
		return i
	default:
		return 0
	}
}
