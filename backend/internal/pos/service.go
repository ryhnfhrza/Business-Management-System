package pos

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

// Service handles POS catalog, atomic checkout, payments, transaction history, and per-item void.
type Service interface {
	ListPaymentMethods(ctx context.Context, businessID string) ([]PaymentMethodDTO, error)
	ListPOSProducts(ctx context.Context, businessID, storeID, search, categoryID string) ([]POSProductDTO, error)
	Checkout(ctx context.Context, businessID, userID, idempotencyKey string, req CheckoutRequest, clientIP string) (SaleDetailDTO, bool, error)
	ListTransactions(ctx context.Context, businessID, actorUserID string, canViewAll bool, query ListSalesQuery) ([]SaleSummaryDTO, int64, error)
	GetTransaction(ctx context.Context, businessID, actorUserID string, canViewAll bool, saleID string) (SaleDetailDTO, error)
	VoidTransaction(ctx context.Context, businessID, actorUserID, saleID string, req VoidSaleRequest, clientIP string) (SaleDetailDTO, error)
}

type service struct {
	sqlDB    *sql.DB
	repo     Repository
	auditSvc audit.Service
}

// NewService creates a new POS Service.
func NewService(sqlDB *sql.DB, repo Repository, auditSvc audit.Service) Service {
	return &service{
		sqlDB:    sqlDB,
		repo:     repo,
		auditSvc: auditSvc,
	}
}

func (s *service) ListPaymentMethods(ctx context.Context, businessID string) ([]PaymentMethodDTO, error) {
	rows, err := s.repo.ListPaymentMethods(ctx, businessID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	res := make([]PaymentMethodDTO, 0, len(rows))
	for _, r := range rows {
		res = append(res, PaymentMethodDTO{
			ID:         r.ID,
			BusinessID: r.BusinessID,
			Code:       r.Code,
			Name:       r.Name,
			Status:     r.Status,
		})
	}
	return res, nil
}

func (s *service) ListPOSProducts(ctx context.Context, businessID, storeID, search, categoryID string) ([]POSProductDTO, error) {
	resolvedStoreID := nullStr(storeID)
	if tc, ok := authorization.GetTenantContext(ctx); ok && s.sqlDB != nil {
		ac, _ := authorization.GetAuthContext(ctx)
		st, err := authorization.ResolveStore(ctx, s.sqlDB, businessID, ac.UserID, tc.RoleName, storeID, false)
		if err != nil {
			return nil, err
		}
		resolvedStoreID = sql.NullString{String: st.ID, Valid: true}
	}
	rows, err := s.repo.ListPOSProducts(ctx, db.ListPOSProductsParams{
		StoreID:    resolvedStoreID,
		BusinessID: businessID,
		Search:     nullStr(search),
		CategoryID: nullStr(categoryID),
		Limit:      100,
		Offset:     0,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	res := make([]POSProductDTO, 0, len(rows))
	for _, r := range rows {
		res = append(res, POSProductDTO{
			ID:            r.ID,
			BusinessID:    r.BusinessID,
			CategoryID:    ptrFromNull(r.CategoryID),
			CategoryName:  ptrFromNull(r.CategoryName),
			Name:          r.Name,
			SKU:           ptrFromNull(r.Sku),
			Barcode:       ptrFromNull(r.Barcode),
			ImageURL:      ptrFromNull(r.ImageUrl),
			SellingPrice:  r.SellingPrice,
			Unit:          r.Unit,
			MinimumStock:  r.MinimumStock,
			StockQuantity: r.StockQuantity,
		})
	}
	return res, nil
}

func (s *service) Checkout(
	ctx context.Context,
	businessID, userID, idempotencyKey string,
	req CheckoutRequest,
	clientIP string,
) (SaleDetailDTO, bool, error) {
	idempotencyKey = strings.TrimSpace(idempotencyKey)
	if idempotencyKey == "" || len(idempotencyKey) > 100 {
		return SaleDetailDTO{}, false, apperrors.ValidationError("Idempotency-Key header is required (max 100 chars)")
	}
	if len(req.Items) == 0 {
		return SaleDetailDTO{}, false, apperrors.ValidationError("Cart cannot be empty")
	}
	if len(req.Payments) == 0 {
		return SaleDetailDTO{}, false, apperrors.ValidationError("At least one payment is required")
	}

	reqHash := hashCheckoutRequest(req)

	// Fast-path idempotency check before opening write locks
	existingSale, err := s.repo.GetSaleByIdempotencyKey(ctx, nil, businessID, idempotencyKey)
	if err == nil {
		if existingSale.RequestHash != reqHash {
			return SaleDetailDTO{}, false, apperrors.New(409, "IDEMPOTENCY_CONFLICT", "Idempotency-Key already used with a different checkout payload")
		}
		detail, dErr := s.buildSaleDetail(ctx, existingSale.ID, businessID)
		return detail, true, dErr
	} else if !errors.Is(err, sql.ErrNoRows) {
		return SaleDetailDTO{}, false, apperrors.InternalError(err)
	}

	// Validate & deduplicate items, then sort by product_id to prevent deadlocks on FOR UPDATE
	seenProducts := make(map[string]bool, len(req.Items))
	sortedItems := make([]CheckoutItemInput, len(req.Items))
	copy(sortedItems, req.Items)
	for _, it := range sortedItems {
		if strings.TrimSpace(it.ProductID) == "" {
			return SaleDetailDTO{}, false, apperrors.ValidationError("Product ID is required for all cart items")
		}
		if seenProducts[it.ProductID] {
			return SaleDetailDTO{}, false, apperrors.ValidationError("Duplicate product_id in cart items; combine quantities into a single line")
		}
		seenProducts[it.ProductID] = true
	}
	sort.Slice(sortedItems, func(i, j int) bool {
		return sortedItems[i].ProductID < sortedItems[j].ProductID
	})

	discType := strings.ToUpper(strings.TrimSpace(req.DiscountType))
	if discType == "" {
		discType = "NONE"
	}
	discVal := decimal.Zero
	if strings.TrimSpace(req.DiscountValue) != "" {
		d, err := decimal.NewFromString(strings.TrimSpace(req.DiscountValue))
		if err != nil {
			return SaleDetailDTO{}, false, apperrors.ValidationError("Invalid discount_value")
		}
		discVal = d
	}

	var saleID string
	var isReplay bool

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		// Re-check idempotency inside transaction
		existingTx, err := s.repo.GetSaleByIdempotencyKey(ctx, tx, businessID, idempotencyKey)
		if err == nil {
			if existingTx.RequestHash != reqHash {
				return apperrors.New(409, "IDEMPOTENCY_CONFLICT", "Idempotency-Key already used with a different checkout payload")
			}
			saleID = existingTx.ID
			isReplay = true
			return nil
		} else if !errors.Is(err, sql.ErrNoRows) {
			return apperrors.InternalError(err)
		}

		biz, err := s.repo.GetBusinessByID(ctx, tx, businessID)
		if err != nil {
			return apperrors.InternalError(err)
		}
		roleName := authorization.RoleOwner
		if tc, ok := authorization.GetTenantContext(ctx); ok && tc.RoleName != "" {
			roleName = tc.RoleName
		}
		store, err := authorization.ResolveStore(ctx, tx, businessID, userID, roleName, req.StoreID, true)
		if err != nil {
			return err
		}

		taxPct, err := decimal.NewFromString(biz.TaxPercentage)
		if err != nil {
			return apperrors.InternalError(err)
		}

		type preparedItem struct {
			product   db.GetProductForCheckoutRow
			inv       db.GetInventoryForUpdateRow
			qty       decimal.Decimal
			qtyBefore decimal.Decimal
			qtyAfter  decimal.Decimal
			discount  int64
			subtotal  int64
		}

		prepared := make([]preparedItem, 0, len(sortedItems))
		var subtotal int64

		for _, item := range sortedItems {
			qty, err := decimal.NewFromString(strings.TrimSpace(item.Quantity))
			if err != nil || !qty.GreaterThan(decimal.Zero) || qty.Exponent() < -3 {
				return apperrors.ValidationError("Invalid item quantity (must be > 0 with at most 3 decimals)")
			}

			prod, err := s.repo.GetProductForCheckout(ctx, tx, item.ProductID, businessID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return apperrors.NotFound("Product not found in this business")
				}
				return apperrors.InternalError(err)
			}
			if prod.Status != "ACTIVE" {
				return apperrors.New(422, "PRODUCT_INACTIVE", fmt.Sprintf("Product %s is inactive", prod.Name))
			}

			inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, store.ID, prod.ID)
			if err != nil {
				return apperrors.InternalError(err)
			}

			qtyBefore, err := decimal.NewFromString(inv.Quantity)
			if err != nil {
				return apperrors.InternalError(err)
			}
			if qtyBefore.LessThan(qty) {
				return apperrors.New(422, "INSUFFICIENT_STOCK", fmt.Sprintf("Insufficient stock for %s (available: %s)", prod.Name, qtyBefore.StringFixed(3)))
			}

			itemSub, err := ComputeItemSubtotal(qty, prod.SellingPrice, item.DiscountAmount)
			if err != nil {
				return apperrors.ValidationError(err.Error())
			}

			subtotal += itemSub
			prepared = append(prepared, preparedItem{
				product:   prod,
				inv:       inv,
				qty:       qty,
				qtyBefore: qtyBefore,
				qtyAfter:  qtyBefore.Sub(qty),
				discount:  item.DiscountAmount,
				subtotal:  itemSub,
			})
		}

		discountAmount, taxAmount, grandTotal, err := ComputeTransactionTotals(subtotal, discType, discVal, taxPct)
		if err != nil {
			return apperrors.ValidationError(err.Error())
		}

		promoIDNull, promoCodeNull, pDisc, pTax, pGrand, err := applyPromoInTx(ctx, tx, businessID, store.ID, biz.Timezone, req.PromoCode, subtotal, discountAmount, taxPct)
		if err != nil {
			return err
		}
		if promoIDNull.Valid {
			discountAmount, taxAmount, grandTotal = pDisc, pTax, pGrand
		}

		pointsRedeemed, pointsDiscount, lDisc, lTax, lGrand, err := applyLoyaltyRedeemInTx(ctx, tx, businessID, req.CustomerID, req.RedeemPoints, subtotal, discountAmount, taxPct)
		if err != nil {
			return err
		}
		if pointsRedeemed > 0 {
			discountAmount, taxAmount, grandTotal = lDisc, lTax, lGrand
		}

		// Validate payments
		type preparedPayment struct {
			methodID     string
			amount       int64
			cashReceived sql.NullInt64
			changeAmount int64
			refNumber    sql.NullString
			notes        sql.NullString
		}

		preparedPayments := make([]preparedPayment, 0, len(req.Payments))
		var totalAllocated int64

		for _, p := range req.Payments {
			if p.Amount <= 0 {
				return apperrors.New(422, "INVALID_PAYMENT_AMOUNT", "Payment amount must be greater than zero")
			}

			pm, err := s.repo.GetPaymentMethodByIDAndBusiness(ctx, tx, p.PaymentMethodID, businessID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return apperrors.ValidationError("Invalid payment method")
				}
				return apperrors.InternalError(err)
			}
			if pm.Status != "ACTIVE" {
				return apperrors.ValidationError("Selected payment method is inactive")
			}

			var cashRec sql.NullInt64
			var changeAmt int64
			if pm.Code == "CASH" {
				if p.CashReceived == nil {
					return apperrors.New(422, "INVALID_PAYMENT_AMOUNT", "cash_received is required for CASH payment")
				}
				if *p.CashReceived < p.Amount {
					return apperrors.New(422, "INVALID_PAYMENT_AMOUNT", "Cash received cannot be less than allocated cash amount")
				}
				cashRec = sql.NullInt64{Int64: *p.CashReceived, Valid: true}
				changeAmt = *p.CashReceived - p.Amount
			}

			totalAllocated += p.Amount
			preparedPayments = append(preparedPayments, preparedPayment{
				methodID:     pm.ID,
				amount:       p.Amount,
				cashReceived: cashRec,
				changeAmount: changeAmt,
				refNumber:    nullPtrStr(p.ReferenceNumber),
				notes:        nullPtrStr(p.Notes),
			})
		}

		if totalAllocated != grandTotal {
			return apperrors.New(422, "INVALID_PAYMENT_AMOUNT", fmt.Sprintf("Total payment (%d) must equal grand total (%d)", totalAllocated, grandTotal))
		}

		// Generate daily business-timezone transaction number using document_counters
		now := time.Now().UTC()
		loc, locErr := time.LoadLocation(biz.Timezone)
		if locErr != nil {
			loc = time.UTC
		}
		localNow := now.In(loc)
		counterDate, _ := time.Parse("2006-01-02", localNow.Format("2006-01-02"))

		if err := s.repo.UpsertDocumentCounter(ctx, tx, db.UpsertDocumentCounterParams{
			BusinessID:   businessID,
			DocumentType: "TRX",
			CounterDate:  counterDate,
			UpdatedAt:    now,
		}); err != nil {
			return apperrors.InternalError(err)
		}
		seq, err := s.repo.GetDocumentCounterForUpdate(ctx, tx, db.GetDocumentCounterForUpdateParams{
			BusinessID:   businessID,
			DocumentType: "TRX",
			CounterDate:  counterDate,
		})
		if err != nil {
			return apperrors.InternalError(err)
		}
		trxNumber := fmt.Sprintf("TRX-%s-%04d", localNow.Format("20060102"), seq)

		var customerIDNull sql.NullString
		if req.CustomerID != nil && strings.TrimSpace(*req.CustomerID) != "" {
			cid := strings.TrimSpace(*req.CustomerID)
			cust, err := s.repo.GetCustomerForCheckout(ctx, tx, cid, businessID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return apperrors.ValidationError("Customer not found in this business")
				}
				return apperrors.InternalError(err)
			}
			if !cust.IsActive {
				return apperrors.New(422, "CUSTOMER_INACTIVE", "Inactive customer cannot be selected for checkout")
			}
			customerIDNull = sql.NullString{String: cust.ID, Valid: true}
		}

		saleID = uuid.NewString()
		if err := s.repo.CreateSale(ctx, tx, db.CreateSaleParams{
			ID:                    saleID,
			BusinessID:            businessID,
			StoreID:               store.ID,
			CashierID:             userID,
			CustomerID:            customerIDNull,
			TransactionNumber:     trxNumber,
			Subtotal:              subtotal,
			DiscountAmount:        discountAmount,
			TaxPercentageSnapshot: biz.TaxPercentage,
			TaxAmount:             taxAmount,
			GrandTotal:            grandTotal,
			Notes:                 nullStr(req.Notes),
			Status:                "COMPLETED",
			IdempotencyKey:        idempotencyKey,
			RequestHash:           reqHash,
			CreatedAt:             now,
			UpdatedAt:             now,
		}); err != nil {
			var mysqlErr *mysql.MySQLError
			if errors.As(err, &mysqlErr) && mysqlErr.Number == 1062 {
				return apperrors.New(409, "IDEMPOTENCY_CONFLICT", "Duplicate checkout request")
			}
			return apperrors.InternalError(err)
		}

		if err := linkShiftAndAwardPointsInTx(
			ctx, tx, businessID, store.ID, userID, saleID,
			req.ShiftID, customerIDNull, promoIDNull, promoCodeNull,
			subtotal, discountAmount, pointsRedeemed, pointsDiscount, now,
		); err != nil {
			return err
		}

		for _, it := range prepared {
			if err := s.repo.CreateSaleItem(ctx, tx, db.CreateSaleItemParams{
				ID:                   uuid.NewString(),
				SaleID:               saleID,
				ProductID:            it.product.ID,
				ProductNameSnapshot:  it.product.Name,
				SkuSnapshot:          it.product.Sku,
				UnitSnapshot:         it.product.Unit,
				Quantity:             it.qty.StringFixed(3),
				SellingPriceSnapshot: it.product.SellingPrice,
				CostPriceSnapshot:    it.product.PurchasePrice,
				DiscountAmount:       it.discount,
				Subtotal:             it.subtotal,
				CreatedAt:            now,
			}); err != nil {
				return apperrors.InternalError(err)
			}

			if err := s.repo.UpdateInventoryQuantity(ctx, tx, db.UpdateInventoryQuantityParams{
				Quantity:   it.qtyAfter.StringFixed(3),
				UpdatedAt:  now,
				ID:         it.inv.ID,
				BusinessID: businessID,
			}); err != nil {
				return apperrors.InternalError(err)
			}

			if err := s.repo.CreateStockMovement(ctx, tx, db.CreateStockMovementParams{
				ID:             uuid.NewString(),
				BusinessID:     businessID,
				StoreID:        store.ID,
				ProductID:      it.product.ID,
				MovementType:   "SALE",
				Quantity:       it.qty.StringFixed(3),
				QuantityBefore: it.qtyBefore.StringFixed(3),
				QuantityAfter:  it.qtyAfter.StringFixed(3),
				ReferenceType:  sql.NullString{String: "SALE", Valid: true},
				ReferenceID:    sql.NullString{String: saleID, Valid: true},
				Notes:          sql.NullString{String: "POS Sale " + trxNumber, Valid: true},
				CreatedBy:      userID,
				CreatedAt:      now,
			}); err != nil {
				return apperrors.InternalError(err)
			}
		}

		for _, p := range preparedPayments {
			if err := s.repo.CreatePayment(ctx, tx, db.CreatePaymentParams{
				ID:              uuid.NewString(),
				BusinessID:      businessID,
				SaleID:          saleID,
				PaymentMethodID: p.methodID,
				Amount:          p.amount,
				CashReceived:    p.cashReceived,
				ChangeAmount:    p.changeAmount,
				ReferenceNumber: p.refNumber,
				Notes:           p.notes,
				Status:          "RECORDED",
				ReceivedBy:      userID,
				CreatedAt:       now,
			}); err != nil {
				return apperrors.InternalError(err)
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "SALE_CREATED",
			EntityType: "sale",
			EntityID:   saleID,
			NewValue: map[string]any{
				"transaction_number": trxNumber,
				"grand_total":        grandTotal,
				"items_count":        len(prepared),
			},
			IPAddress: clientIP,
		})
	})
	if err != nil {
		return SaleDetailDTO{}, false, err
	}

	detail, err := s.buildSaleDetail(ctx, saleID, businessID)
	return detail, isReplay, err
}

func (s *service) ListTransactions(
	ctx context.Context,
	businessID, actorUserID string,
	canViewAll bool,
	query ListSalesQuery,
) ([]SaleSummaryDTO, int64, error) {
	page, limit := normalizePagination(query.Page, query.Limit)
	offset := int32((page - 1) * limit)

	biz, err := s.repo.GetBusinessByID(ctx, nil, businessID)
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
		endAt = sql.NullTime{Time: t.Add(24*time.Hour - time.Millisecond).UTC(), Valid: true}
	}

	cashierFilter := query.CashierID
	if !canViewAll {
		cashierFilter = actorUserID
	}

	total, err := s.repo.CountSalesByBusiness(ctx, db.CountSalesByBusinessParams{
		BusinessID: businessID,
		StoreID:    nullStr(query.StoreID),
		CashierID:  nullStr(cashierFilter),
		Status:     nullStr(strings.ToUpper(query.Status)),
		Search:     nullStr(query.Search),
		StartAt:    startAt,
		EndAt:      endAt,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListSalesByBusiness(ctx, db.ListSalesByBusinessParams{
		BusinessID: businessID,
		StoreID:    nullStr(query.StoreID),
		CashierID:  nullStr(cashierFilter),
		Status:     nullStr(strings.ToUpper(query.Status)),
		Search:     nullStr(query.Search),
		StartAt:    startAt,
		EndAt:      endAt,
		SortDir:    nullStr(strings.ToLower(query.SortDir)),
		Limit:      int32(limit),
		Offset:     offset,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]SaleSummaryDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, SaleSummaryDTO{
			ID:                    r.ID,
			BusinessID:            r.BusinessID,
			StoreID:               r.StoreID,
			CashierID:             r.CashierID,
			CashierName:           r.CashierName,
			CustomerID:            ptrFromNull(r.CustomerID),
			CustomerName:          ptrFromNull(r.CustomerName),
			TransactionNumber:     r.TransactionNumber,
			ItemCount:             r.ItemCount,
			Subtotal:              r.Subtotal,
			DiscountAmount:        r.DiscountAmount,
			TaxPercentageSnapshot: r.TaxPercentageSnapshot,
			TaxAmount:             r.TaxAmount,
			GrandTotal:            r.GrandTotal,
			Status:                r.Status,
			CreatedAt:             r.CreatedAt,
		})
	}
	return items, total, nil
}

func (s *service) GetTransaction(
	ctx context.Context,
	businessID, actorUserID string,
	canViewAll bool,
	saleID string,
) (SaleDetailDTO, error) {
	detail, err := s.buildSaleDetail(ctx, saleID, businessID)
	if err != nil {
		return SaleDetailDTO{}, err
	}
	if !canViewAll && detail.CashierID != actorUserID {
		return SaleDetailDTO{}, apperrors.New(403, "FORBIDDEN", "You can only view your own transactions")
	}
	return detail, nil
}

func (s *service) VoidTransaction(
	ctx context.Context,
	businessID, actorUserID, saleID string,
	req VoidSaleRequest,
	clientIP string,
) (SaleDetailDTO, error) {
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return SaleDetailDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "reason",
			Message: "Void reason is required",
		})
	}

	restockMap := make(map[string]bool, len(req.Items))
	for _, it := range req.Items {
		restockMap[it.SaleItemID] = it.Restock
	}

	now := time.Now().UTC()

	err := database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		sale, err := s.repo.GetSaleForUpdate(ctx, tx, saleID, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Transaction not found")
			}
			return apperrors.InternalError(err)
		}
		if sale.Status == "VOIDED" {
			return apperrors.New(422, "TRANSACTION_ALREADY_VOIDED", "Transaction has already been voided")
		}

		items, err := s.repo.ListSaleItemsBySaleID(ctx, tx, saleID)
		if err != nil {
			return apperrors.InternalError(err)
		}

		// Sort by product_id before locking inventories to avoid deadlocks
		sort.Slice(items, func(i, j int) bool {
			return items[i].ProductID < items[j].ProductID
		})

		if err := s.repo.VoidSale(ctx, tx, db.VoidSaleParams{
			VoidedAt:   sql.NullTime{Time: now, Valid: true},
			VoidedBy:   sql.NullString{String: actorUserID, Valid: true},
			VoidReason: sql.NullString{String: reason, Valid: true},
			UpdatedAt:  now,
			ID:         saleID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.VoidPaymentsBySaleID(ctx, tx, saleID, businessID); err != nil {
			return apperrors.InternalError(err)
		}

		restockedCount := 0
		for _, item := range items {
			restock := restockMap[item.ID]
			if err := s.repo.UpdateSaleItemRestocked(ctx, tx, restock, item.ID, saleID); err != nil {
				return apperrors.InternalError(err)
			}

			if restock {
				restockedCount++
				inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, sale.StoreID, item.ProductID)
				if err != nil {
					return apperrors.InternalError(err)
				}
				qtyBefore, _ := decimal.NewFromString(inv.Quantity)
				itemQty, _ := decimal.NewFromString(item.Quantity)
				qtyAfter := qtyBefore.Add(itemQty)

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
					StoreID:        sale.StoreID,
					ProductID:      item.ProductID,
					MovementType:   "SALE_VOID",
					Quantity:       itemQty.StringFixed(3),
					QuantityBefore: qtyBefore.StringFixed(3),
					QuantityAfter:  qtyAfter.StringFixed(3),
					ReferenceType:  sql.NullString{String: "SALE", Valid: true},
					ReferenceID:    sql.NullString{String: saleID, Valid: true},
					Notes:          sql.NullString{String: "Void " + sale.TransactionNumber + ": " + reason, Valid: true},
					CreatedBy:      actorUserID,
					CreatedAt:      now,
				}); err != nil {
					return apperrors.InternalError(err)
				}
			}
		}

		reversePromoAndPointsOnVoidInTx(ctx, tx, businessID, saleID, sale.TransactionNumber, actorUserID, now)

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     actorUserID,
			Action:     "SALE_VOIDED",
			EntityType: "sale",
			EntityID:   saleID,
			OldValue:   map[string]any{"status": "COMPLETED"},
			NewValue: map[string]any{
				"status":          "VOIDED",
				"reason":          reason,
				"restocked_items": restockedCount,
			},
			IPAddress: clientIP,
		})
	})
	if err != nil {
		return SaleDetailDTO{}, err
	}

	return s.buildSaleDetail(ctx, saleID, businessID)
}

func (s *service) buildSaleDetail(ctx context.Context, saleID, businessID string) (SaleDetailDTO, error) {
	sale, err := s.repo.GetSaleByIDAndBusiness(ctx, saleID, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SaleDetailDTO{}, apperrors.NotFound("Transaction not found")
		}
		return SaleDetailDTO{}, apperrors.InternalError(err)
	}

	rawItems, err := s.repo.ListSaleItemsBySaleID(ctx, nil, saleID)
	if err != nil {
		return SaleDetailDTO{}, apperrors.InternalError(err)
	}
	items := make([]SaleItemDTO, 0, len(rawItems))
	for _, it := range rawItems {
		var restocked *bool
		if it.IsRestocked.Valid {
			v := it.IsRestocked.Bool
			restocked = &v
		}
		items = append(items, SaleItemDTO{
			ID:                   it.ID,
			SaleID:               it.SaleID,
			ProductID:            it.ProductID,
			ProductNameSnapshot:  it.ProductNameSnapshot,
			SKUSnapshot:          ptrFromNull(it.SkuSnapshot),
			UnitSnapshot:         it.UnitSnapshot,
			Quantity:             it.Quantity,
			SellingPriceSnapshot: it.SellingPriceSnapshot,
			CostPriceSnapshot:    it.CostPriceSnapshot,
			DiscountAmount:       it.DiscountAmount,
			Subtotal:             it.Subtotal,
			IsRestocked:          restocked,
		})
	}

	rawPayments, err := s.repo.ListPaymentsBySaleID(ctx, saleID, businessID)
	if err != nil {
		return SaleDetailDTO{}, apperrors.InternalError(err)
	}
	payments := make([]PaymentDTO, 0, len(rawPayments))
	var totalPaid, totalChange int64
	for _, p := range rawPayments {
		var cashRec *int64
		if p.CashReceived.Valid {
			v := p.CashReceived.Int64
			cashRec = &v
		}
		totalPaid += p.Amount
		totalChange += p.ChangeAmount
		payments = append(payments, PaymentDTO{
			ID:                p.ID,
			PaymentMethodID:   p.PaymentMethodID,
			PaymentMethodCode: p.PaymentMethodCode,
			PaymentMethodName: p.PaymentMethodName,
			Amount:            p.Amount,
			CashReceived:      cashRec,
			ChangeAmount:      p.ChangeAmount,
			ReferenceNumber:   ptrFromNull(p.ReferenceNumber),
			Notes:             ptrFromNull(p.Notes),
			Status:            p.Status,
		})
	}

	var voidedAt *time.Time
	if sale.VoidedAt.Valid {
		t := sale.VoidedAt.Time
		voidedAt = &t
	}

	return SaleDetailDTO{
		ID:                    sale.ID,
		BusinessID:            sale.BusinessID,
		BusinessName:          sale.BusinessName,
		BusinessAddress:       sale.BusinessAddress.String,
		BusinessPhone:         sale.BusinessPhone.String,
		StoreID:               sale.StoreID,
		StoreName:             sale.StoreName,
		CashierID:             sale.CashierID,
		CashierName:           sale.CashierName,
		CustomerID:            ptrFromNull(sale.CustomerID),
		CustomerName:          ptrFromNull(sale.CustomerName),
		CustomerPhone:         ptrFromNull(sale.CustomerPhone),
		TransactionNumber:     sale.TransactionNumber,
		Subtotal:              sale.Subtotal,
		DiscountAmount:        sale.DiscountAmount,
		TaxPercentageSnapshot: sale.TaxPercentageSnapshot,
		TaxAmount:             sale.TaxAmount,
		GrandTotal:            sale.GrandTotal,
		TotalPaid:             totalPaid,
		TotalChange:           totalChange,
		Notes:                 sale.Notes.String,
		Status:                sale.Status,
		VoidedAt:              voidedAt,
		VoidedByName:          ptrFromNull(sale.VoidedByName),
		VoidReason:            ptrFromNull(sale.VoidReason),
		Items:                 items,
		Payments:              payments,
		CreatedAt:             sale.CreatedAt,
	}, nil
}

func hashCheckoutRequest(req CheckoutRequest) string {
	b, _ := json.Marshal(req)
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:])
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

func nullPtrStr(s *string) sql.NullString {
	if s == nil {
		return sql.NullString{}
	}
	trimmed := strings.TrimSpace(*s)
	return sql.NullString{String: trimmed, Valid: trimmed != ""}
}

func ptrFromNull(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}
