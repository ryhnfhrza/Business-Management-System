package category

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

// Service handles category business logic within a business tenant.
type Service interface {
	Create(ctx context.Context, businessID, userID string, req CreateCategoryRequest, clientIP string) (CategoryDTO, error)
	List(ctx context.Context, businessID string, query ListCategoriesQuery) ([]CategoryDTO, int64, error)
	GetByID(ctx context.Context, businessID, categoryID string) (CategoryDTO, error)
	Update(ctx context.Context, businessID, userID, categoryID string, req UpdateCategoryRequest, clientIP string) (CategoryDTO, error)
	Deactivate(ctx context.Context, businessID, userID, categoryID, clientIP string) error
}

type service struct {
	sqlDB    *sql.DB
	repo     Repository
	auditSvc audit.Service
}

// NewService creates a new category Service.
func NewService(sqlDB *sql.DB, repo Repository, auditSvc audit.Service) Service {
	return &service{
		sqlDB:    sqlDB,
		repo:     repo,
		auditSvc: auditSvc,
	}
}

func (s *service) Create(ctx context.Context, businessID, userID string, req CreateCategoryRequest, clientIP string) (CategoryDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 100 {
		return CategoryDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "name",
			Message: "Category name is required and must be at most 100 characters",
		})
	}

	now := time.Now().UTC()
	categoryID := uuid.NewString()
	desc := strings.TrimSpace(req.Description)

	err := database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if err := s.repo.Create(ctx, tx, db.CreateCategoryParams{
			ID:          categoryID,
			BusinessID:  businessID,
			Name:        name,
			Description: sql.NullString{String: desc, Valid: desc != ""},
			Status:      "ACTIVE",
			CreatedAt:   now,
			UpdatedAt:   now,
		}); err != nil {
			if isDuplicateKeyError(err) {
				return apperrors.New(409, "DUPLICATE_RESOURCE", "Category name already exists in this business")
			}
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "CATEGORY_CREATED",
			EntityType: "product_category",
			EntityID:   categoryID,
			NewValue:   map[string]any{"name": name, "status": "ACTIVE"},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return CategoryDTO{}, err
	}

	return s.GetByID(ctx, businessID, categoryID)
}

func (s *service) List(ctx context.Context, businessID string, query ListCategoriesQuery) ([]CategoryDTO, int64, error) {
	page, limit := normalizePagination(query.Page, query.Limit)
	offset := int32((page - 1) * limit)

	var searchParam sql.NullString
	if trimmed := strings.TrimSpace(query.Search); trimmed != "" {
		searchParam = sql.NullString{String: trimmed, Valid: true}
	}

	var statusParam sql.NullString
	if trimmed := strings.ToUpper(strings.TrimSpace(query.Status)); trimmed != "" {
		statusParam = sql.NullString{String: trimmed, Valid: true}
	}

	total, err := s.repo.CountByBusiness(ctx, db.CountCategoriesByBusinessParams{
		BusinessID: businessID,
		Search:     searchParam,
		Status:     statusParam,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListByBusiness(ctx, db.ListCategoriesByBusinessParams{
		BusinessID: businessID,
		Search:     searchParam,
		Status:     statusParam,
		Limit:      int32(limit),
		Offset:     offset,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]CategoryDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, CategoryDTO{
			ID:           r.ID,
			BusinessID:   r.BusinessID,
			Name:         r.Name,
			Description:  r.Description.String,
			Status:       r.Status,
			ProductCount: r.ProductCount,
			CreatedAt:    r.CreatedAt,
			UpdatedAt:    r.UpdatedAt,
		})
	}
	return items, total, nil
}

func (s *service) GetByID(ctx context.Context, businessID, categoryID string) (CategoryDTO, error) {
	row, err := s.repo.GetByIDAndBusiness(ctx, categoryID, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CategoryDTO{}, apperrors.NotFound("Category not found")
		}
		return CategoryDTO{}, apperrors.InternalError(err)
	}

	return CategoryDTO{
		ID:           row.ID,
		BusinessID:   row.BusinessID,
		Name:         row.Name,
		Description:  row.Description.String,
		Status:       row.Status,
		ProductCount: row.ProductCount,
		CreatedAt:    row.CreatedAt,
		UpdatedAt:    row.UpdatedAt,
	}, nil
}

func (s *service) Update(ctx context.Context, businessID, userID, categoryID string, req UpdateCategoryRequest, clientIP string) (CategoryDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 100 {
		return CategoryDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "name",
			Message: "Category name is required and must be at most 100 characters",
		})
	}

	existing, err := s.repo.GetByIDAndBusiness(ctx, categoryID, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CategoryDTO{}, apperrors.NotFound("Category not found")
		}
		return CategoryDTO{}, apperrors.InternalError(err)
	}

	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status == "" {
		status = existing.Status
	}
	if status != "ACTIVE" && status != "INACTIVE" {
		return CategoryDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "status",
			Message: "Status must be ACTIVE or INACTIVE",
		})
	}

	desc := strings.TrimSpace(req.Description)
	now := time.Now().UTC()

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if err := s.repo.Update(ctx, tx, db.UpdateCategoryParams{
			Name:        name,
			Description: sql.NullString{String: desc, Valid: desc != ""},
			Status:      status,
			UpdatedAt:   now,
			ID:          categoryID,
			BusinessID:  businessID,
		}); err != nil {
			if isDuplicateKeyError(err) {
				return apperrors.New(409, "DUPLICATE_RESOURCE", "Category name already exists in this business")
			}
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "CATEGORY_UPDATED",
			EntityType: "product_category",
			EntityID:   categoryID,
			OldValue:   map[string]any{"name": existing.Name, "status": existing.Status},
			NewValue:   map[string]any{"name": name, "status": status},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return CategoryDTO{}, err
	}

	return s.GetByID(ctx, businessID, categoryID)
}

func (s *service) Deactivate(ctx context.Context, businessID, userID, categoryID, clientIP string) error {
	existing, err := s.repo.GetByIDAndBusiness(ctx, categoryID, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperrors.NotFound("Category not found")
		}
		return apperrors.InternalError(err)
	}

	return database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if err := s.repo.Deactivate(ctx, tx, db.DeactivateCategoryParams{
			UpdatedAt:  time.Now().UTC(),
			ID:         categoryID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "CATEGORY_DEACTIVATED",
			EntityType: "product_category",
			EntityID:   categoryID,
			OldValue:   map[string]any{"name": existing.Name, "status": existing.Status},
			NewValue:   map[string]any{"status": "INACTIVE"},
			IPAddress:  clientIP,
		})
	})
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

func isDuplicateKeyError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
