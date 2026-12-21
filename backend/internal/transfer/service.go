package transfer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

// Service handles inter-store stock transfer business logic.
type Service interface {
	Create(ctx context.Context, businessID, userID string, req CreateTransferRequest, clientIP string) (TransferDetailDTO, error)
	GetByID(ctx context.Context, businessID, id string) (TransferDetailDTO, error)
	List(ctx context.Context, businessID string, query ListQuery) ([]TransferListItemDTO, int64, error)
	Dispatch(ctx context.Context, businessID, userID, id, clientIP string) (TransferDetailDTO, error)
	Receive(ctx context.Context, businessID, userID, id, clientIP string) (TransferDetailDTO, error)
	Cancel(ctx context.Context, businessID, userID, id string, req CancelTransferRequest, clientIP string) (TransferDetailDTO, error)
}

type service struct {
	sqlDB    *sql.DB
	repo     Repository
	auditSvc audit.Service
}

// NewService creates a new transfer Service.
func NewService(sqlDB *sql.DB, repo Repository, auditSvc audit.Service) Service {
	return &service{sqlDB: sqlDB, repo: repo, auditSvc: auditSvc}
}

func (s *service) nextTransferNumber(ctx context.Context, tx *sql.Tx, businessID string, nowUTC time.Time) (string, error) {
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
		DocumentType: "TRF",
		CounterDate:  counterDate,
		UpdatedAt:    nowUTC,
	}); err != nil {
		return "", err
	}
	seq, err := s.repo.GetDocumentCounterForUpdate(ctx, tx, db.GetDocumentCounterForUpdateParams{
		BusinessID:   businessID,
		DocumentType: "TRF",
		CounterDate:  counterDate,
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("TRF-%s-%04d", localNow.Format("20060102"), seq), nil
}

func (s *service) Create(ctx context.Context, businessID, userID string, req CreateTransferRequest, clientIP string) (TransferDetailDTO, error) {
	fromID := strings.TrimSpace(req.FromStoreID)
	toID := strings.TrimSpace(req.ToStoreID)
	if fromID == "" || toID == "" {
		return TransferDetailDTO{}, apperrors.ValidationError("Both from_store_id and to_store_id are required")
	}
	if fromID == toID {
		return TransferDetailDTO{}, apperrors.ValidationError("Source store and destination store must be different")
	}
	trfDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.TransferDate))
	if err != nil {
		return TransferDetailDTO{}, apperrors.ValidationError("Valid transfer_date (YYYY-MM-DD) is required")
	}
	if len(req.Items) == 0 {
		return TransferDetailDTO{}, apperrors.ValidationError("At least one product item is required")
	}

	transferID := uuid.NewString()
	now := time.Now().UTC()

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		fromStore, err := s.repo.GetStoreByIDAndBusiness(ctx, tx, fromID, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.ValidationError("Source store not found in this business")
			}
			return apperrors.InternalError(err)
		}
		if fromStore.Status != "ACTIVE" {
			return apperrors.New(422, "STORE_INACTIVE", "Source store is inactive")
		}

		toStore, err := s.repo.GetStoreByIDAndBusiness(ctx, tx, toID, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.ValidationError("Destination store not found in this business")
			}
			return apperrors.InternalError(err)
		}
		if toStore.Status != "ACTIVE" {
			return apperrors.New(422, "STORE_INACTIVE", "Destination store is inactive")
		}

		trfNumber, err := s.nextTransferNumber(ctx, tx, businessID, now)
		if err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.CreateTransfer(ctx, tx, db.CreateStockTransferParams{
			ID:             transferID,
			BusinessID:     businessID,
			FromStoreID:    fromStore.ID,
			ToStoreID:      toStore.ID,
			TransferNumber: trfNumber,
			TransferDate:   trfDate,
			Status:         "DRAFT",
			Notes:          nullPtrStr(req.Notes),
			CreatedBy:      userID,
			CreatedAt:      now,
			UpdatedAt:      now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		seen := make(map[string]bool)
		for _, it := range req.Items {
			pid := strings.TrimSpace(it.ProductID)
			if pid == "" {
				return apperrors.ValidationError("product_id is required")
			}
			if seen[pid] {
				return apperrors.ValidationError("Duplicate product in stock transfer")
			}
			seen[pid] = true

			qty, err := decimal.NewFromString(strings.TrimSpace(it.Quantity))
			if err != nil || !qty.GreaterThan(decimal.Zero) {
				return apperrors.ValidationError("quantity must be greater than zero")
			}
			prod, err := s.repo.GetProductForCheckout(ctx, tx, pid, businessID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return apperrors.ValidationError("Product not found in this business")
				}
				return apperrors.InternalError(err)
			}

			// Validate source inventory currently has enough stock
			inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, fromStore.ID, prod.ID)
			if err != nil {
				return apperrors.InternalError(err)
			}
			avail, _ := decimal.NewFromString(inv.Quantity)
			if avail.LessThan(qty) {
				return apperrors.New(422, "INSUFFICIENT_STOCK", "Insufficient stock in source store for "+prod.Name)
			}

			if err := s.repo.CreateTransferItem(ctx, tx, db.CreateStockTransferItemParams{
				ID:                  uuid.NewString(),
				TransferID:          transferID,
				ProductID:           prod.ID,
				ProductNameSnapshot: prod.Name,
				SkuSnapshot:         prod.Sku,
				UnitSnapshot:        prod.Unit,
				Quantity:            qty.StringFixed(3),
				CreatedAt:           now,
			}); err != nil {
				return apperrors.InternalError(err)
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "STOCK_TRANSFER_CREATED",
			EntityType: "STOCK_TRANSFER",
			EntityID:   transferID,
			NewValue:   map[string]any{"transfer_number": trfNumber, "from_store_id": fromStore.ID, "to_store_id": toStore.ID},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return TransferDetailDTO{}, err
	}
	return s.GetByID(ctx, businessID, transferID)
}

func (s *service) Dispatch(ctx context.Context, businessID, userID, id, clientIP string) (TransferDetailDTO, error) {
	now := time.Now().UTC()
	err := database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		trf, err := s.repo.GetTransferForUpdate(ctx, tx, id, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Stock transfer not found")
			}
			return apperrors.InternalError(err)
		}
		if trf.Status != "DRAFT" {
			return apperrors.New(422, "INVALID_TRANSFER_STATUS", "Only DRAFT stock transfers can be dispatched")
		}

		items, err := s.repo.ListTransferItems(ctx, tx, id)
		if err != nil {
			return apperrors.InternalError(err)
		}
		for _, it := range items {
			qty, _ := decimal.NewFromString(it.Quantity)
			inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, trf.FromStoreID, it.ProductID)
			if err != nil {
				return apperrors.InternalError(err)
			}
			before, _ := decimal.NewFromString(inv.Quantity)
			if before.LessThan(qty) {
				return apperrors.New(422, "INSUFFICIENT_STOCK", "Insufficient stock in source store for "+it.ProductNameSnapshot)
			}
			after := before.Sub(qty)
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
				StoreID:        trf.FromStoreID,
				ProductID:      it.ProductID,
				MovementType:   "STOCK_OUT",
				Quantity:       qty.StringFixed(3),
				QuantityBefore: before.StringFixed(3),
				QuantityAfter:  after.StringFixed(3),
				ReferenceType:  sql.NullString{String: "STOCK_TRANSFER", Valid: true},
				ReferenceID:    sql.NullString{String: id, Valid: true},
				Notes:          sql.NullString{String: "Transfer keluar " + trf.TransferNumber, Valid: true},
				CreatedBy:      userID,
				CreatedAt:      now,
			}); err != nil {
				return apperrors.InternalError(err)
			}
		}

		if err := s.repo.UpdateDispatched(ctx, tx, db.UpdateStockTransferDispatchedParams{
			DispatchedBy: sql.NullString{String: userID, Valid: true},
			DispatchedAt: sql.NullTime{Time: now, Valid: true},
			UpdatedAt:    now,
			ID:           id,
			BusinessID:   businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "STOCK_TRANSFER_DISPATCHED",
			EntityType: "STOCK_TRANSFER",
			EntityID:   id,
			NewValue:   map[string]any{"status": "IN_TRANSIT"},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return TransferDetailDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) Receive(ctx context.Context, businessID, userID, id, clientIP string) (TransferDetailDTO, error) {
	now := time.Now().UTC()
	err := database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		trf, err := s.repo.GetTransferForUpdate(ctx, tx, id, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Stock transfer not found")
			}
			return apperrors.InternalError(err)
		}
		if trf.Status != "IN_TRANSIT" {
			return apperrors.New(422, "INVALID_TRANSFER_STATUS", "Only IN_TRANSIT stock transfers can be received")
		}

		items, err := s.repo.ListTransferItems(ctx, tx, id)
		if err != nil {
			return apperrors.InternalError(err)
		}
		for _, it := range items {
			qty, _ := decimal.NewFromString(it.Quantity)
			inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, trf.ToStoreID, it.ProductID)
			if err != nil {
				return apperrors.InternalError(err)
			}
			before, _ := decimal.NewFromString(inv.Quantity)
			after := before.Add(qty)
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
				StoreID:        trf.ToStoreID,
				ProductID:      it.ProductID,
				MovementType:   "STOCK_IN",
				Quantity:       qty.StringFixed(3),
				QuantityBefore: before.StringFixed(3),
				QuantityAfter:  after.StringFixed(3),
				ReferenceType:  sql.NullString{String: "STOCK_TRANSFER", Valid: true},
				ReferenceID:    sql.NullString{String: id, Valid: true},
				Notes:          sql.NullString{String: "Transfer masuk " + trf.TransferNumber, Valid: true},
				CreatedBy:      userID,
				CreatedAt:      now,
			}); err != nil {
				return apperrors.InternalError(err)
			}
		}

		if err := s.repo.UpdateReceived(ctx, tx, db.UpdateStockTransferReceivedParams{
			ReceivedBy: sql.NullString{String: userID, Valid: true},
			ReceivedAt: sql.NullTime{Time: now, Valid: true},
			UpdatedAt:  now,
			ID:         id,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "STOCK_TRANSFER_COMPLETED",
			EntityType: "STOCK_TRANSFER",
			EntityID:   id,
			NewValue:   map[string]any{"status": "COMPLETED"},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return TransferDetailDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) Cancel(ctx context.Context, businessID, userID, id string, req CancelTransferRequest, clientIP string) (TransferDetailDTO, error) {
	reason := strings.TrimSpace(req.Reason)
	if reason == "" {
		return TransferDetailDTO{}, apperrors.ValidationError("Cancel reason is required")
	}
	now := time.Now().UTC()

	err := database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		trf, err := s.repo.GetTransferForUpdate(ctx, tx, id, businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Stock transfer not found")
			}
			return apperrors.InternalError(err)
		}
		if trf.Status == "COMPLETED" || trf.Status == "CANCELLED" {
			return apperrors.New(422, "INVALID_TRANSFER_STATUS", "Transfer cannot be cancelled in status "+trf.Status)
		}

		// If IN_TRANSIT, safely return stock back to from_store with STOCK_IN movement
		if trf.Status == "IN_TRANSIT" {
			items, err := s.repo.ListTransferItems(ctx, tx, id)
			if err != nil {
				return apperrors.InternalError(err)
			}
			for _, it := range items {
				qty, _ := decimal.NewFromString(it.Quantity)
				inv, err := s.repo.GetInventoryForUpdate(ctx, tx, businessID, trf.FromStoreID, it.ProductID)
				if err != nil {
					return apperrors.InternalError(err)
				}
				before, _ := decimal.NewFromString(inv.Quantity)
				after := before.Add(qty)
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
					StoreID:        trf.FromStoreID,
					ProductID:      it.ProductID,
					MovementType:   "STOCK_IN",
					Quantity:       qty.StringFixed(3),
					QuantityBefore: before.StringFixed(3),
					QuantityAfter:  after.StringFixed(3),
					ReferenceType:  sql.NullString{String: "STOCK_TRANSFER", Valid: true},
					ReferenceID:    sql.NullString{String: id, Valid: true},
					Notes:          sql.NullString{String: "Pembatalan transfer " + trf.TransferNumber + ": " + reason, Valid: true},
					CreatedBy:      userID,
					CreatedAt:      now,
				}); err != nil {
					return apperrors.InternalError(err)
				}
			}
		}

		if err := s.repo.UpdateCancelled(ctx, tx, db.UpdateStockTransferCancelledParams{
			CancelledBy:  sql.NullString{String: userID, Valid: true},
			CancelledAt:  sql.NullTime{Time: now, Valid: true},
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
			Action:     "STOCK_TRANSFER_CANCELLED",
			EntityType: "STOCK_TRANSFER",
			EntityID:   id,
			NewValue:   map[string]any{"previous_status": trf.Status, "reason": reason},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return TransferDetailDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) GetByID(ctx context.Context, businessID, id string) (TransferDetailDTO, error) {
	t, err := s.repo.GetTransferByID(ctx, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return TransferDetailDTO{}, apperrors.NotFound("Stock transfer not found")
		}
		return TransferDetailDTO{}, apperrors.InternalError(err)
	}
	rawItems, err := s.repo.ListTransferItems(ctx, nil, id)
	if err != nil {
		return TransferDetailDTO{}, apperrors.InternalError(err)
	}
	items := make([]TransferItemDTO, 0, len(rawItems))
	for _, it := range rawItems {
		items = append(items, TransferItemDTO{
			ID:          it.ID,
			TransferID:  it.TransferID,
			ProductID:   it.ProductID,
			ProductName: it.ProductNameSnapshot,
			SKU:         strPtr(it.SkuSnapshot),
			Unit:        it.UnitSnapshot,
			Quantity:    it.Quantity,
		})
	}

	return TransferDetailDTO{
		ID:             t.ID,
		BusinessID:     t.BusinessID,
		FromStoreID:    t.FromStoreID,
		FromStoreName:  t.FromStoreName,
		ToStoreID:      t.ToStoreID,
		ToStoreName:    t.ToStoreName,
		TransferNumber: t.TransferNumber,
		TransferDate:   t.TransferDate,
		Status:         t.Status,
		Notes:          strPtr(t.Notes),
		CreatedByName:  t.CreatedByName,
		DispatchedAt:   nullTimePtr(t.DispatchedAt),
		ReceivedAt:     nullTimePtr(t.ReceivedAt),
		CancelledAt:    nullTimePtr(t.CancelledAt),
		CancelReason:   strPtr(t.CancelReason),
		Items:          items,
		CreatedAt:      t.CreatedAt,
		UpdatedAt:      t.UpdatedAt,
	}, nil
}

func (s *service) List(ctx context.Context, businessID string, query ListQuery) ([]TransferListItemDTO, int64, error) {
	page, limit := query.Page, query.Limit
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 20
	}

	total, err := s.repo.CountTransfers(ctx, db.CountStockTransfersParams{
		BusinessID: businessID,
		StoreID:    nullStr(query.StoreID),
		Status:     nullStr(strings.ToUpper(query.Status)),
		Search:     nullStr(query.Search),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListTransfers(ctx, db.ListStockTransfersParams{
		BusinessID: businessID,
		StoreID:    nullStr(query.StoreID),
		Status:     nullStr(strings.ToUpper(query.Status)),
		Search:     nullStr(query.Search),
		Limit:      int32(limit),
		Offset:     int32((page - 1) * limit),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]TransferListItemDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, TransferListItemDTO{
			ID:             r.ID,
			BusinessID:     r.BusinessID,
			FromStoreID:    r.FromStoreID,
			FromStoreName:  r.FromStoreName,
			ToStoreID:      r.ToStoreID,
			ToStoreName:    r.ToStoreName,
			TransferNumber: r.TransferNumber,
			TransferDate:   r.TransferDate,
			Status:         r.Status,
			Notes:          strPtr(r.Notes),
			ItemCount:      r.ItemCount,
			CreatedByName:  r.CreatedByName,
			CreatedAt:      r.CreatedAt,
		})
	}
	return items, total, nil
}

func strPtr(ns sql.NullString) *string {
	if !ns.Valid {
		return nil
	}
	v := ns.String
	return &v
}

func nullTimePtr(nt sql.NullTime) *time.Time {
	if !nt.Valid {
		return nil
	}
	t := nt.Time
	return &t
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
