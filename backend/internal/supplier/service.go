package supplier

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"

	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

// Service handles supplier management business logic.
type Service interface {
	Create(ctx context.Context, businessID, userID string, req CreateSupplierRequest, clientIP string) (SupplierDTO, error)
	GetByID(ctx context.Context, businessID, id string) (SupplierDTO, error)
	List(ctx context.Context, businessID string, query ListQuery) ([]SupplierDTO, int64, error)
	Update(ctx context.Context, businessID, userID, id string, req UpdateSupplierRequest, clientIP string) (SupplierDTO, error)
	UpdateStatus(ctx context.Context, businessID, userID, id string, req UpdateStatusRequest, clientIP string) (SupplierDTO, error)
}

type service struct {
	sqlDB    *sql.DB
	repo     Repository
	auditSvc audit.Service
}

// NewService creates a new supplier Service.
func NewService(sqlDB *sql.DB, repo Repository, auditSvc audit.Service) Service {
	return &service{sqlDB: sqlDB, repo: repo, auditSvc: auditSvc}
}

func validateSupplierInput(name string, email *string) (string, error) {
	trimmed := strings.TrimSpace(name)
	if trimmed == "" {
		return "", apperrors.ValidationError("Supplier name is required")
	}
	if len(trimmed) > 150 {
		return "", apperrors.ValidationError("Supplier name must be at most 150 characters")
	}
	if email != nil && strings.TrimSpace(*email) != "" {
		trimmedEmail := strings.TrimSpace(*email)
		if len(trimmedEmail) > 255 {
			return "", apperrors.ValidationError("Supplier email must be at most 255 characters")
		}
		if _, err := mail.ParseAddress(trimmedEmail); err != nil {
			return "", apperrors.ValidationError("Invalid email format")
		}
	}
	return trimmed, nil
}

func (s *service) nextSupplierCode(ctx context.Context, tx *sql.Tx, businessID string, now time.Time) (string, error) {
	qtx := db.New(tx)
	counterDate := time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	if err := qtx.UpsertDocumentCounter(ctx, db.UpsertDocumentCounterParams{
		BusinessID:   businessID,
		DocumentType: "SUP",
		CounterDate:  counterDate,
		UpdatedAt:    now,
	}); err != nil {
		return "", err
	}
	lastNum, err := qtx.GetDocumentCounterForUpdate(ctx, db.GetDocumentCounterForUpdateParams{
		BusinessID:   businessID,
		DocumentType: "SUP",
		CounterDate:  counterDate,
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("SUP-%04d", lastNum), nil
}

func (s *service) Create(ctx context.Context, businessID, userID string, req CreateSupplierRequest, clientIP string) (SupplierDTO, error) {
	name, err := validateSupplierInput(req.Name, req.Email)
	if err != nil {
		return SupplierDTO{}, err
	}

	supID := uuid.NewString()
	now := time.Now().UTC()

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		code, err := s.nextSupplierCode(ctx, tx, businessID, now)
		if err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.Create(ctx, tx, db.CreateSupplierParams{
			ID:            supID,
			BusinessID:    businessID,
			SupplierCode:  sql.NullString{String: code, Valid: true},
			Name:          name,
			ContactPerson: nullPtrStr(req.ContactPerson),
			Phone:         nullPtrStr(req.Phone),
			Email:         nullPtrStr(req.Email),
			Address:       nullPtrStr(req.Address),
			Notes:         nullPtrStr(req.Notes),
			IsActive:      true,
			CreatedAt:     now,
			UpdatedAt:     now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "SUPPLIER_CREATED",
			EntityType: "SUPPLIER",
			EntityID:   supID,
			NewValue:   map[string]any{"supplier_code": code, "name": name},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return SupplierDTO{}, err
	}
	return s.GetByID(ctx, businessID, supID)
}

func (s *service) GetByID(ctx context.Context, businessID, id string) (SupplierDTO, error) {
	sup, err := s.repo.GetByID(ctx, nil, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SupplierDTO{}, apperrors.NotFound("Supplier not found")
		}
		return SupplierDTO{}, apperrors.InternalError(err)
	}
	return toDTO(sup), nil
}

func (s *service) List(ctx context.Context, businessID string, query ListQuery) ([]SupplierDTO, int64, error) {
	page, limit := normalizePagination(query.Page, query.Limit)
	startAt, endAt, err := parseDateFilter(query.StartDate, query.EndDate)
	if err != nil {
		return nil, 0, err
	}

	var activeNull sql.NullBool
	if query.IsActive != nil {
		activeNull = sql.NullBool{Bool: *query.IsActive, Valid: true}
	}

	total, err := s.repo.Count(ctx, db.CountSuppliersParams{
		BusinessID: businessID,
		IsActive:   activeNull,
		StartAt:    startAt,
		EndAt:      endAt,
		Search:     nullStr(query.Search),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.List(ctx, db.ListSuppliersParams{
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

	items := make([]SupplierDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toDTO(r))
	}
	return items, total, nil
}

func (s *service) Update(ctx context.Context, businessID, userID, id string, req UpdateSupplierRequest, clientIP string) (SupplierDTO, error) {
	name, err := validateSupplierInput(req.Name, req.Email)
	if err != nil {
		return SupplierDTO{}, err
	}

	existing, err := s.repo.GetByID(ctx, nil, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SupplierDTO{}, apperrors.NotFound("Supplier not found")
		}
		return SupplierDTO{}, apperrors.InternalError(err)
	}

	now := time.Now().UTC()
	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if err := s.repo.Update(ctx, tx, db.UpdateSupplierParams{
			Name:          name,
			ContactPerson: nullPtrStr(req.ContactPerson),
			Phone:         nullPtrStr(req.Phone),
			Email:         nullPtrStr(req.Email),
			Address:       nullPtrStr(req.Address),
			Notes:         nullPtrStr(req.Notes),
			UpdatedAt:     now,
			ID:            id,
			BusinessID:    businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "SUPPLIER_UPDATED",
			EntityType: "SUPPLIER",
			EntityID:   id,
			OldValue:   map[string]any{"name": existing.Name, "contact_person": existing.ContactPerson.String},
			NewValue:   map[string]any{"name": name},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return SupplierDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func (s *service) UpdateStatus(ctx context.Context, businessID, userID, id string, req UpdateStatusRequest, clientIP string) (SupplierDTO, error) {
	existing, err := s.repo.GetByID(ctx, nil, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return SupplierDTO{}, apperrors.NotFound("Supplier not found")
		}
		return SupplierDTO{}, apperrors.InternalError(err)
	}
	if existing.IsActive == req.IsActive {
		return toDTO(existing), nil
	}

	action := "SUPPLIER_DEACTIVATED"
	if req.IsActive {
		action = "SUPPLIER_ACTIVATED"
	}

	now := time.Now().UTC()
	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if err := s.repo.UpdateStatus(ctx, tx, db.UpdateSupplierStatusParams{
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
			EntityType: "SUPPLIER",
			EntityID:   id,
			OldValue:   map[string]any{"is_active": existing.IsActive},
			NewValue:   map[string]any{"is_active": req.IsActive},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return SupplierDTO{}, err
	}
	return s.GetByID(ctx, businessID, id)
}

func toDTO(s db.Supplier) SupplierDTO {
	return SupplierDTO{
		ID:            s.ID,
		BusinessID:    s.BusinessID,
		SupplierCode:  s.SupplierCode.String,
		Name:          s.Name,
		ContactPerson: strPtr(s.ContactPerson),
		Phone:         strPtr(s.Phone),
		Email:         strPtr(s.Email),
		Address:       strPtr(s.Address),
		Notes:         strPtr(s.Notes),
		IsActive:      s.IsActive,
		CreatedAt:     s.CreatedAt,
		UpdatedAt:     s.UpdatedAt,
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
