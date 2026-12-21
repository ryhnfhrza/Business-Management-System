package customer

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

// Service handles customer management business logic.
type Service interface {
	Create(ctx context.Context, businessID, userID string, req CreateCustomerRequest, clientIP string) (CustomerDTO, error)
	GetByID(ctx context.Context, businessID, id string) (CustomerDTO, error)
	List(ctx context.Context, businessID string, query ListQuery) ([]CustomerDTO, int64, error)
	ListForPOS(ctx context.Context, businessID, search string) ([]POSCustomerDTO, error)
	Update(ctx context.Context, businessID, userID, id string, req UpdateCustomerRequest, clientIP string) (CustomerDTO, error)
	UpdateStatus(ctx context.Context, businessID, userID, id string, req UpdateStatusRequest, clientIP string) (CustomerDTO, error)
	GetSalesHistory(ctx context.Context, businessID, id string, page, limit int) ([]CustomerSaleItemDTO, int64, error)
	GetSummary(ctx context.Context, businessID, id string) (CustomerSummaryDTO, error)
}

type service struct {
	sqlDB    *sql.DB
	repo     Repository
	auditSvc audit.Service
}

// NewService creates a new customer Service.
func NewService(sqlDB *sql.DB, repo Repository, auditSvc audit.Service) Service {
	return &service{sqlDB: sqlDB, repo: repo, auditSvc: auditSvc}
}

func validateCustomerInput(name string, email *string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", apperrors.ValidationError("Customer name is required")
	}
	if len(trimmed) > 150 {
		return "", apperrors.ValidationError("Customer name must be at most 150 characters")
	}
	if email != nil && strings.TrimSpace(*email) != "" {
		trimmedEmail := strings.TrimSpace(*email)
		if len(trimmedEmail) > 255 {
			return "", apperrors.ValidationError("Customer email must be at most 255 characters")
		}
		if _, err := mail.ParseAddress(trimmedEmail); err != nil {
			return "", apperrors.ValidationError("Invalid email format")
		}
	}
	return trimmed, nil
}

func (s *service) nextCustomerCode(ctx context.Context, tx *sql.Tx, businessID string, now time.Time) (string, error) {
	qtx := db.New(tx)
	counterDate := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := qtx.UpsertDocumentCounter(ctx, db.UpsertDocumentCounterParams{
		BusinessID:   businessID,
		DocumentType: "CUS",
		CounterDate:  counterDate,
		UpdatedAt:    now,
	}); err != nil {
		return "", err
	}
	lastNum, err := qtx.GetDocumentCounterForUpdate(ctx, db.GetDocumentCounterForUpdateParams{
		BusinessID:   businessID,
		DocumentType: "CUS",
		CounterDate:  counterDate,
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("CUS-%04d", lastNum), nil
}

func (s *service) Create(ctx context.Context, businessID, userID string, req CreateCustomerRequest, clientIP string) (CustomerDTO, error) {
	name, err := validateCustomerInput(req.Name, req.Email)
	if err != nil {
		return CustomerDTO{}, err
	}

	custID := uuid.NewString()
	now := time.Now().UTC()

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		code, err := s.nextCustomerCode(ctx, tx, businessID, now)
		if err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.Create(ctx, tx, db.CreateCustomerParams{
			ID:           custID,
			BusinessID:   businessID,
			CustomerCode: sql.NullString{String: code, Valid: true},
			Name:         name,
			Phone:        nullPtrStr(req.Phone),
			Email:        nullPtrStr(req.Email),
			Address:      nullPtrStr(req.Address),
			Notes:        nullPtrStr(req.Notes),
			IsActive:     true,
			CreatedAt:    now,
			UpdatedAt:    now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "CUSTOMER_CREATED",
			EntityType: "CUSTOMER",
			EntityID:   custID,
			NewValue:   map[string]any{"customer_code": code, "name": name},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return CustomerDTO{}, err
	}
	return s.GetByID(ctx, businessID, custID)
}

func (s *service) GetByID(ctx context.Context, businessID, id string) (CustomerDTO, error) {
	c, err := s.repo.GetByID(ctx, nil, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CustomerDTO{}, apperrors.NotFound("Customer not found")
		}
		return CustomerDTO{}, apperrors.InternalError(err)
	}
	return toDTO(c), nil
}

func (s *service) List(ctx context.Context, businessID string, query ListQuery) ([]CustomerDTO, int64, error) {
	page, limit := normalizePagination(query.Page, query.Limit)
	startAt, endAt, err := parseDateFilter(query.StartDate, query.EndDate)
	if err != nil {
		return nil, 0, err
	}

	var activeNull sql.NullBool
	if query.IsActive != nil {
		activeNull = sql.NullBool{Bool: *query.IsActive, Valid: true}
	}

	total, err := s.repo.Count(ctx, db.CountCustomersParams{
		BusinessID: businessID,
		IsActive:   activeNull,
		StartAt:    startAt,
		EndAt:      endAt,
		Search:     nullStr(query.Search),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.List(ctx, db.ListCustomersParams{
		BusinessID: businessID,
		IsActive:   activeNull,
		StartAt:    startAt,
		EndAt:      endAt,
		Search:     nullStr(query.Search),
		SortBy:     nullStr(query.SortBy),
		Limit:      int32(limit),
		Offset:     int32((page - 1) * limit),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]CustomerDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toDTO(r))
	}
	return items, total, nil
}

func (s *service) ListForPOS(ctx context.Context, businessID, search string) ([]POSCustomerDTO, error) {
	rows, err := s.repo.ListActiveForPOS(ctx, db.ListActiveCustomersForPOSParams{
		BusinessID: businessID,
		Search:     nullStr(search),
		Limit:      30,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	items := make([]POSCustomerDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, POSCustomerDTO{
			ID:           r.ID,
			CustomerCode: r.CustomerCode.String,
			Name:         r.Name,
			Phone:        strPtr(r.Phone),
			Email:        strPtr(r.Email),
		})
	}
	return items, nil
}

func (s *service) Update(ctx context.Context, businessID, userID, id string, req UpdateCustomerRequest, clientIP string) (CustomerDTO, error) {
	name, err := validateCustomerInput(req.Name, req.Email)
	if err != nil {
		return CustomerDTO{}, err
	}

	existing, err := s.repo.GetByID(ctx, nil, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CustomerDTO{}, apperrors.NotFound("Customer not found")
		}
		return CustomerDTO{}, apperrors.InternalError(err)
	}

	now := time.Now().UTC()
	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if err := s.repo.Update(ctx, tx, db.UpdateCustomerParams{
			Name:       name,
			Phone:      nullPtrStr(req.Phone),
			Email:      nullPtrStr(req.Email),
			Address:    nullPtrStr(req.Address),
			Notes:      nullPtrStr(req.Notes),
			UpdatedAt:  now,
			ID:         id,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "CUSTOMER_UPDATED",
			EntityType: "CUSTOMER",
			EntityID:   id,
			OldValue:   map[string]any{"name": existing.Name, "phone": existing.Phone.String, "email": existing.Email.String},
			NewValue:   map[string]any{"name": name},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return CustomerDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) UpdateStatus(ctx context.Context, businessID, userID, id string, req UpdateStatusRequest, clientIP string) (CustomerDTO, error) {
	existing, err := s.repo.GetByID(ctx, nil, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CustomerDTO{}, apperrors.NotFound("Customer not found")
		}
		return CustomerDTO{}, apperrors.InternalError(err)
	}
	if existing.IsActive == req.IsActive {
		return toDTO(existing), nil
	}

	action := "CUSTOMER_DEACTIVATED"
	if req.IsActive {
		action = "CUSTOMER_ACTIVATED"
	}

	now := time.Now().UTC()
	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if err := s.repo.UpdateStatus(ctx, tx, db.UpdateCustomerStatusParams{
			IsActive:   req.IsActive,
			UpdatedAt:  now,
			ID:         id,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     action,
			EntityType: "CUSTOMER",
			EntityID:   id,
			OldValue:   map[string]any{"is_active": existing.IsActive},
			NewValue:   map[string]any{"is_active": req.IsActive},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return CustomerDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) GetSalesHistory(ctx context.Context, businessID, id string, page, limit int) ([]CustomerSaleItemDTO, int64, error) {
	if _, err := s.repo.GetByID(ctx, nil, id, businessID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, 0, apperrors.NotFound("Customer not found")
		}
		return nil, 0, apperrors.InternalError(err)
	}

	page, limit = normalizePagination(page, limit)
	total, err := s.repo.CountSales(ctx, db.CountSalesByCustomerParams{
		BusinessID: businessID,
		CustomerID: sql.NullString{String: id, Valid: true},
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListSales(ctx, db.ListSalesByCustomerParams{
		BusinessID: businessID,
		CustomerID: sql.NullString{String: id, Valid: true},
		Limit:      int32(limit),
		Offset:     int32((page - 1) * limit),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]CustomerSaleItemDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, CustomerSaleItemDTO{
			ID:                r.ID,
			TransactionNumber: r.TransactionNumber,
			CreatedAt:         r.CreatedAt,
			GrandTotal:        r.GrandTotal,
			Status:            r.Status,
			CashierName:       r.CashierName,
			ItemCount:         r.ItemCount,
		})
	}
	return items, total, nil
}

func (s *service) GetSummary(ctx context.Context, businessID, id string) (CustomerSummaryDTO, error) {
	if _, err := s.repo.GetByID(ctx, nil, id, businessID); err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CustomerSummaryDTO{}, apperrors.NotFound("Customer not found")
		}
		return CustomerSummaryDTO{}, apperrors.InternalError(err)
	}

	row, err := s.repo.GetSummary(ctx, db.GetCustomerSummaryParams{
		BusinessID: businessID,
		CustomerID: sql.NullString{String: id, Valid: true},
	})
	if err != nil {
		return CustomerSummaryDTO{}, apperrors.InternalError(err)
	}

	var lastTx *time.Time
	if row.LastTransactionAt != nil {
		if t, ok := row.LastTransactionAt.(time.Time); ok {
			lastTx = &t
		}
	}

	return CustomerSummaryDTO{
		CustomerID:              id,
		ActiveTransactionsCount: toInt64(row.ActiveTransactionsCount),
		VoidedTransactionsCount: toInt64(row.VoidedTransactionsCount),
		TotalActiveSpent:        toInt64(row.TotalActiveSpent),
		LastTransactionAt:       lastTx,
	}, nil
}

func toDTO(c db.Customer) CustomerDTO {
	return CustomerDTO{
		ID:           c.ID,
		BusinessID:   c.BusinessID,
		CustomerCode: c.CustomerCode.String,
		Name:         c.Name,
		Phone:        strPtr(c.Phone),
		Email:        strPtr(c.Email),
		Address:      strPtr(c.Address),
		Notes:        strPtr(c.Notes),
		IsActive:     c.IsActive,
		CreatedAt:    c.CreatedAt,
		UpdatedAt:    c.UpdatedAt,
	}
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
		endNull = sql.NullTime{Time: t.Add(24*time.Hour - time.Millisecond), Valid: true}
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
