package inventory

import (
	"context"
	"database/sql"
	"errors"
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

const (
	MovementStockIn    = "STOCK_IN"
	MovementStockOut   = "STOCK_OUT"
	MovementAdjustment = "ADJUSTMENT"
)

// Service handles inventory business logic using exact decimal arithmetic and row-level locking.
type Service interface {
	StockIn(ctx context.Context, businessID, userID string, req StockInRequest, clientIP string) (InventoryItemDTO, error)
	StockOut(ctx context.Context, businessID, userID string, req StockOutRequest, clientIP string) (InventoryItemDTO, error)
	Adjust(ctx context.Context, businessID, userID string, req StockAdjustmentRequest, clientIP string) (InventoryItemDTO, error)
	GetSummary(ctx context.Context, businessID, storeID string) (InventorySummaryDTO, error)
	List(ctx context.Context, businessID string, query ListInventoryQuery) ([]InventoryItemDTO, int64, error)
	GetByProduct(ctx context.Context, businessID, storeID, productID string) (InventoryItemDTO, error)
	ListMovements(ctx context.Context, businessID string, query ListMovementsQuery) ([]StockMovementDTO, int64, error)
}

type service struct {
	sqlDB    *sql.DB
	repo     Repository
	auditSvc audit.Service
}

// NewService creates a new inventory Service.
func NewService(sqlDB *sql.DB, repo Repository, auditSvc audit.Service) Service {
	return &service{
		sqlDB:    sqlDB,
		repo:     repo,
		auditSvc: auditSvc,
	}
}

func (s *service) StockIn(ctx context.Context, businessID, userID string, req StockInRequest, clientIP string) (InventoryItemDTO, error) {
	if strings.TrimSpace(req.ProductID) == "" {
		return InventoryItemDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "product_id",
			Message: "Product ID is required",
		})
	}

	qtyIn, err := parsePositiveQty(req.Quantity, "quantity")
	if err != nil {
		return InventoryItemDTO{}, err
	}

	notes := strings.TrimSpace(req.Notes)
	now := time.Now().UTC()

	var resolvedStoreID string
	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		store, err := s.resolveStore(ctx, tx, businessID, userID, req.StoreID, true)
		if err != nil {
			return err
		}
		resolvedStoreID = store.ID

		inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, store.ID, req.ProductID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Product inventory not found")
			}
			return apperrors.InternalError(err)
		}

		if inv.ProductStatus != "ACTIVE" {
			return apperrors.New(422, "PRODUCT_INACTIVE", "Cannot modify stock for an inactive product")
		}

		qtyBefore, err := decimal.NewFromString(inv.Quantity)
		if err != nil {
			return apperrors.InternalError(err)
		}
		qtyAfter := qtyBefore.Add(qtyIn)

		if err := s.repo.UpdateInventoryQuantity(ctx, tx, db.UpdateInventoryQuantityParams{
			Quantity:   qtyAfter.StringFixed(3),
			UpdatedAt:  now,
			ID:         inv.ID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.CreateStockMovement(ctx, tx, db.CreateStockMovementParams{
			ID:             uuid.NewString(),
			BusinessID:     businessID,
			StoreID:        store.ID,
			ProductID:      req.ProductID,
			MovementType:   MovementStockIn,
			Quantity:       qtyIn.StringFixed(3),
			QuantityBefore: qtyBefore.StringFixed(3),
			QuantityAfter:  qtyAfter.StringFixed(3),
			Notes:          sql.NullString{String: notes, Valid: notes != ""},
			CreatedBy:      userID,
			CreatedAt:      now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "STOCK_IN",
			EntityType: "inventory",
			EntityID:   inv.ID,
			OldValue:   map[string]any{"product_id": req.ProductID, "quantity": qtyBefore.StringFixed(3)},
			NewValue:   map[string]any{"product_id": req.ProductID, "quantity": qtyAfter.StringFixed(3), "added": qtyIn.StringFixed(3), "notes": notes},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return InventoryItemDTO{}, err
	}

	return s.GetByProduct(ctx, businessID, resolvedStoreID, req.ProductID)
}

func (s *service) resolveStore(ctx context.Context, tx *sql.Tx, businessID, userID, requestedStoreID string, requireActive bool) (db.Store, error) {
	roleName := authorization.RoleOwner
	if tc, ok := authorization.GetTenantContext(ctx); ok && tc.RoleName != "" {
		roleName = tc.RoleName
	}
	return authorization.ResolveStore(ctx, tx, businessID, userID, roleName, requestedStoreID, requireActive)
}

func (s *service) StockOut(ctx context.Context, businessID, userID string, req StockOutRequest, clientIP string) (InventoryItemDTO, error) {
	var details []apperrors.FieldError
	if strings.TrimSpace(req.ProductID) == "" {
		details = append(details, apperrors.FieldError{Field: "product_id", Message: "Product ID is required"})
	}
	notes := strings.TrimSpace(req.Notes)
	if notes == "" {
		details = append(details, apperrors.FieldError{Field: "notes", Message: "Reason/notes is required for stock out"})
	}
	if len(details) > 0 {
		return InventoryItemDTO{}, apperrors.ValidationError("Validation failed", details...)
	}

	qtyOut, err := parsePositiveQty(req.Quantity, "quantity")
	if err != nil {
		return InventoryItemDTO{}, err
	}

	now := time.Now().UTC()

	var resolvedStoreID string
	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		store, err := s.resolveStore(ctx, tx, businessID, userID, req.StoreID, true)
		if err != nil {
			return err
		}
		resolvedStoreID = store.ID

		inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, store.ID, req.ProductID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Product inventory not found")
			}
			return apperrors.InternalError(err)
		}

		if inv.ProductStatus != "ACTIVE" {
			return apperrors.New(422, "PRODUCT_INACTIVE", "Cannot modify stock for an inactive product")
		}

		qtyBefore, err := decimal.NewFromString(inv.Quantity)
		if err != nil {
			return apperrors.InternalError(err)
		}
		if qtyBefore.LessThan(qtyOut) {
			return apperrors.New(422, "INSUFFICIENT_STOCK", "Insufficient stock available for stock out")
		}

		qtyAfter := qtyBefore.Sub(qtyOut)

		if err := s.repo.UpdateInventoryQuantity(ctx, tx, db.UpdateInventoryQuantityParams{
			Quantity:   qtyAfter.StringFixed(3),
			UpdatedAt:  now,
			ID:         inv.ID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.CreateStockMovement(ctx, tx, db.CreateStockMovementParams{
			ID:             uuid.NewString(),
			BusinessID:     businessID,
			StoreID:        store.ID,
			ProductID:      req.ProductID,
			MovementType:   MovementStockOut,
			Quantity:       qtyOut.StringFixed(3),
			QuantityBefore: qtyBefore.StringFixed(3),
			QuantityAfter:  qtyAfter.StringFixed(3),
			Notes:          sql.NullString{String: notes, Valid: true},
			CreatedBy:      userID,
			CreatedAt:      now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "STOCK_OUT",
			EntityType: "inventory",
			EntityID:   inv.ID,
			OldValue:   map[string]any{"product_id": req.ProductID, "quantity": qtyBefore.StringFixed(3)},
			NewValue:   map[string]any{"product_id": req.ProductID, "quantity": qtyAfter.StringFixed(3), "deducted": qtyOut.StringFixed(3), "notes": notes},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return InventoryItemDTO{}, err
	}

	return s.GetByProduct(ctx, businessID, resolvedStoreID, req.ProductID)
}

func (s *service) Adjust(ctx context.Context, businessID, userID string, req StockAdjustmentRequest, clientIP string) (InventoryItemDTO, error) {
	var details []apperrors.FieldError
	if strings.TrimSpace(req.ProductID) == "" {
		details = append(details, apperrors.FieldError{Field: "product_id", Message: "Product ID is required"})
	}
	notes := strings.TrimSpace(req.Notes)
	if notes == "" {
		details = append(details, apperrors.FieldError{Field: "notes", Message: "Reason/notes is required for stock adjustment"})
	}
	if len(details) > 0 {
		return InventoryItemDTO{}, apperrors.ValidationError("Validation failed", details...)
	}

	actualQty, err := parseNonNegativeQty(req.ActualQuantity, "actual_quantity")
	if err != nil {
		return InventoryItemDTO{}, err
	}

	now := time.Now().UTC()

	var resolvedStoreID string
	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		store, err := s.resolveStore(ctx, tx, businessID, userID, req.StoreID, true)
		if err != nil {
			return err
		}
		resolvedStoreID = store.ID

		inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, store.ID, req.ProductID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Product inventory not found")
			}
			return apperrors.InternalError(err)
		}

		if inv.ProductStatus != "ACTIVE" {
			return apperrors.New(422, "PRODUCT_INACTIVE", "Cannot adjust stock for an inactive product")
		}

		qtyBefore, err := decimal.NewFromString(inv.Quantity)
		if err != nil {
			return apperrors.InternalError(err)
		}

		if actualQty.Equal(qtyBefore) {
			return apperrors.New(422, "NO_STOCK_CHANGE", "Actual physical quantity is identical to current system stock")
		}

		diff := actualQty.Sub(qtyBefore)
		absChange := diff.Abs()

		if err := s.repo.UpdateInventoryQuantity(ctx, tx, db.UpdateInventoryQuantityParams{
			Quantity:   actualQty.StringFixed(3),
			UpdatedAt:  now,
			ID:         inv.ID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.CreateStockMovement(ctx, tx, db.CreateStockMovementParams{
			ID:             uuid.NewString(),
			BusinessID:     businessID,
			StoreID:        store.ID,
			ProductID:      req.ProductID,
			MovementType:   MovementAdjustment,
			Quantity:       absChange.StringFixed(3),
			QuantityBefore: qtyBefore.StringFixed(3),
			QuantityAfter:  actualQty.StringFixed(3),
			Notes:          sql.NullString{String: notes, Valid: true},
			CreatedBy:      userID,
			CreatedAt:      now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "STOCK_ADJUSTED",
			EntityType: "inventory",
			EntityID:   inv.ID,
			OldValue:   map[string]any{"product_id": req.ProductID, "quantity": qtyBefore.StringFixed(3)},
			NewValue:   map[string]any{"product_id": req.ProductID, "quantity": actualQty.StringFixed(3), "difference": diff.StringFixed(3), "notes": notes},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return InventoryItemDTO{}, err
	}

	return s.GetByProduct(ctx, businessID, resolvedStoreID, req.ProductID)
}

func (s *service) GetSummary(ctx context.Context, businessID, storeID string) (InventorySummaryDTO, error) {
	row, err := s.repo.GetInventorySummary(ctx, db.GetInventorySummaryParams{
		StoreID:    nullStr(storeID),
		BusinessID: businessID,
	})
	if err != nil {
		return InventorySummaryDTO{}, apperrors.InternalError(err)
	}
	return InventorySummaryDTO{
		TotalProducts:   row.TotalProducts,
		InStockCount:    toInt64(row.InStockCount),
		LowStockCount:   toInt64(row.LowStockCount),
		OutOfStockCount: toInt64(row.OutOfStockCount),
	}, nil
}

func (s *service) List(ctx context.Context, businessID string, query ListInventoryQuery) ([]InventoryItemDTO, int64, error) {
	page, limit := normalizePagination(query.Page, query.Limit)
	offset := int32((page - 1) * limit)

	var searchParam sql.NullString
	if trimmed := strings.TrimSpace(query.Search); trimmed != "" {
		searchParam = sql.NullString{String: trimmed, Valid: true}
	}

	lowStockParam := sql.NullBool{Bool: query.LowStockOnly, Valid: query.LowStockOnly}
	storeParam := nullStr(query.StoreID)

	total, err := s.repo.CountInventories(ctx, db.CountInventoriesParams{
		StoreID:      storeParam,
		BusinessID:   businessID,
		Search:       searchParam,
		LowStockOnly: lowStockParam,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListInventories(ctx, db.ListInventoriesParams{
		StoreID:      storeParam,
		BusinessID:   businessID,
		Search:       searchParam,
		LowStockOnly: lowStockParam,
		Limit:        int32(limit),
		Offset:       offset,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]InventoryItemDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toInventoryItemDTO(
			r.ID, r.BusinessID, r.StoreID, r.ProductID,
			r.ProductName, r.Sku, r.Barcode, r.Unit,
			r.MinimumStock, r.Quantity, r.ProductStatus, r.UpdatedAt,
		))
	}
	return items, total, nil
}

func (s *service) GetByProduct(ctx context.Context, businessID, storeID, productID string) (InventoryItemDTO, error) {
	r, err := s.repo.GetInventoryByProduct(ctx, db.GetInventoryByProductParams{
		StoreID:    nullStr(storeID),
		BusinessID: businessID,
		ProductID:  productID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return InventoryItemDTO{}, apperrors.NotFound("Product inventory not found")
		}
		return InventoryItemDTO{}, apperrors.InternalError(err)
	}

	return toInventoryItemDTO(
		r.ID, r.BusinessID, r.StoreID, r.ProductID,
		r.ProductName, r.Sku, r.Barcode, r.Unit,
		r.MinimumStock, r.Quantity, r.ProductStatus, r.UpdatedAt,
	), nil
}

func (s *service) ListMovements(ctx context.Context, businessID string, query ListMovementsQuery) ([]StockMovementDTO, int64, error) {
	page, limit := normalizePagination(query.Page, query.Limit)
	offset := int32((page - 1) * limit)

	biz, err := s.repo.GetBusinessByID(ctx, businessID)
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}
	loc, err := time.LoadLocation(biz.Timezone)
	if err != nil {
		loc = time.UTC
	}

	var startAt, endAt sql.NullTime
	if strings.TrimSpace(query.StartDate) != "" {
		t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(query.StartDate), loc)
		if err != nil {
			return nil, 0, apperrors.ValidationError("Invalid start_date format (use YYYY-MM-DD)")
		}
		startAt = sql.NullTime{Time: t.UTC(), Valid: true}
	}
	if strings.TrimSpace(query.EndDate) != "" {
		t, err := time.ParseInLocation("2006-01-02", strings.TrimSpace(query.EndDate), loc)
		if err != nil {
			return nil, 0, apperrors.ValidationError("Invalid end_date format (use YYYY-MM-DD)")
		}
		endOfDay := t.Add(24*time.Hour - time.Millisecond)
		endAt = sql.NullTime{Time: endOfDay.UTC(), Valid: true}
	}

	productParam := nullStr(query.ProductID)
	typeParam := nullStr(strings.ToUpper(query.MovementType))
	searchParam := nullStr(query.Search)
	sortDir := nullStr(strings.ToLower(query.SortDir))

	total, err := s.repo.CountStockMovements(ctx, db.CountStockMovementsParams{
		BusinessID:   businessID,
		StoreID:      nullStr(query.StoreID),
		ProductID:    productParam,
		MovementType: typeParam,
		StartAt:      startAt,
		EndAt:        endAt,
		Search:       searchParam,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListStockMovements(ctx, db.ListStockMovementsParams{
		BusinessID:   businessID,
		StoreID:      nullStr(query.StoreID),
		ProductID:    productParam,
		MovementType: typeParam,
		StartAt:      startAt,
		EndAt:        endAt,
		Search:       searchParam,
		SortDir:      sortDir,
		Limit:        int32(limit),
		Offset:       offset,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]StockMovementDTO, 0, len(rows))
	for _, r := range rows {
		qBefore, _ := decimal.NewFromString(r.QuantityBefore)
		qAfter, _ := decimal.NewFromString(r.QuantityAfter)
		diff := qAfter.Sub(qBefore)

		var sku *string
		if r.Sku.Valid {
			v := r.Sku.String
			sku = &v
		}

		items = append(items, StockMovementDTO{
			ID:             r.ID,
			BusinessID:     r.BusinessID,
			StoreID:        r.StoreID,
			ProductID:      r.ProductID,
			ProductName:    r.ProductName,
			SKU:            sku,
			Unit:           r.Unit,
			MovementType:   r.MovementType,
			Quantity:       r.Quantity,
			QuantityBefore: r.QuantityBefore,
			QuantityAfter:  r.QuantityAfter,
			Difference:     diff.StringFixed(3),
			Notes:          r.Notes.String,
			CreatedBy:      r.CreatedBy,
			CreatedByName:  r.CreatedByName,
			CreatedAt:      r.CreatedAt,
		})
	}
	return items, total, nil
}

func parsePositiveQty(raw, field string) (decimal.Decimal, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return decimal.Zero, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   field,
			Message: "Quantity is required",
		})
	}
	val, err := decimal.NewFromString(trimmed)
	if err != nil {
		return decimal.Zero, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   field,
			Message: "Quantity must be a valid decimal number",
		})
	}
	if val.Exponent() < -3 {
		return decimal.Zero, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   field,
			Message: "Quantity supports at most 3 decimal places",
		})
	}
	if !val.GreaterThan(decimal.Zero) {
		return decimal.Zero, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   field,
			Message: "Quantity must be greater than zero",
		})
	}
	return val, nil
}

func parseNonNegativeQty(raw, field string) (decimal.Decimal, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return decimal.Zero, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   field,
			Message: "Quantity is required",
		})
	}
	val, err := decimal.NewFromString(trimmed)
	if err != nil {
		return decimal.Zero, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   field,
			Message: "Quantity must be a valid decimal number",
		})
	}
	if val.Exponent() < -3 {
		return decimal.Zero, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   field,
			Message: "Quantity supports at most 3 decimal places",
		})
	}
	if val.IsNegative() {
		return decimal.Zero, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   field,
			Message: "Quantity cannot be negative",
		})
	}
	return val, nil
}

func toInventoryItemDTO(
	id, businessID, storeID, productID, productName string,
	sku, barcode sql.NullString,
	unit, minStockStr, qtyStr, productStatus string,
	updatedAt time.Time,
) InventoryItemDTO {
	qtyDec, _ := decimal.NewFromString(qtyStr)
	minDec, _ := decimal.NewFromString(minStockStr)

	var skuPtr, barcodePtr *string
	if sku.Valid {
		v := sku.String
		skuPtr = &v
	}
	if barcode.Valid {
		v := barcode.String
		barcodePtr = &v
	}

	return InventoryItemDTO{
		ID:            id,
		BusinessID:    businessID,
		StoreID:       storeID,
		ProductID:     productID,
		ProductName:   productName,
		SKU:           skuPtr,
		Barcode:       barcodePtr,
		Unit:          unit,
		MinimumStock:  minStockStr,
		Quantity:      qtyStr,
		IsLowStock:    qtyDec.LessThanOrEqual(minDec),
		IsOutOfStock:  qtyDec.IsZero(),
		ProductStatus: productStatus,
		UpdatedAt:     updatedAt,
	}
}

func toInt64(v any) int64 {
	switch n := v.(type) {
	case int64:
		return n
	case int32:
		return int64(n)
	case []byte:
		d, err := decimal.NewFromString(string(n))
		if err == nil {
			return d.IntPart()
		}
	case string:
		d, err := decimal.NewFromString(n)
		if err == nil {
			return d.IntPart()
		}
	}
	return 0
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

func nullStr(s string) sql.NullString {
	trimmed := strings.TrimSpace(s)
	return sql.NullString{String: trimmed, Valid: trimmed != ""}
}
