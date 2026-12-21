package product

import (
	"context"
	"database/sql"
	"errors"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

// Service handles product business logic and atomic inventory initialization.
type Service interface {
	Create(ctx context.Context, businessID, userID string, req CreateProductRequest, clientIP string) (ProductDTO, error)
	List(ctx context.Context, businessID string, query ListProductsQuery) ([]ProductDTO, int64, error)
	GetByID(ctx context.Context, businessID, productID string) (ProductDTO, error)
	Update(ctx context.Context, businessID, userID, productID string, req UpdateProductRequest, clientIP string) (ProductDTO, error)
	Deactivate(ctx context.Context, businessID, userID, productID, clientIP string) error
}

type service struct {
	sqlDB    *sql.DB
	repo     Repository
	auditSvc audit.Service
}

// NewService creates a new product Service.
func NewService(sqlDB *sql.DB, repo Repository, auditSvc audit.Service) Service {
	return &service{
		sqlDB:    sqlDB,
		repo:     repo,
		auditSvc: auditSvc,
	}
}

func (s *service) Create(ctx context.Context, businessID, userID string, req CreateProductRequest, clientIP string) (ProductDTO, error) {
	minStock, err := validateProductInput(req.Name, req.Unit, req.PurchasePrice, req.SellingPrice, req.MinimumStock, req.ImageURL)
	if err != nil {
		return ProductDTO{}, err
	}

	now := time.Now().UTC()
	productID := uuid.NewString()

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if req.CategoryID != nil && strings.TrimSpace(*req.CategoryID) != "" {
			catID := strings.TrimSpace(*req.CategoryID)
			cat, err := s.repo.GetCategoryByIDAndBusiness(ctx, tx, catID, businessID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return apperrors.ValidationError("Category not found in this business", apperrors.FieldError{
						Field:   "category_id",
						Message: "Category does not belong to the active business",
					})
				}
				return apperrors.InternalError(err)
			}
			if cat.Status != "ACTIVE" {
				return apperrors.ValidationError("Inactive category cannot be assigned", apperrors.FieldError{
					Field:   "category_id",
					Message: "Selected category is inactive",
				})
			}
		}

		if err := s.repo.CreateProduct(ctx, tx, db.CreateProductParams{
			ID:            productID,
			BusinessID:    businessID,
			CategoryID:    nullPtrStr(req.CategoryID),
			Name:          strings.TrimSpace(req.Name),
			Sku:           nullPtrStr(req.SKU),
			Barcode:       nullPtrStr(req.Barcode),
			Description:   nullStr(req.Description),
			ImageUrl:      nullPtrStr(req.ImageURL),
			PurchasePrice: req.PurchasePrice,
			SellingPrice:  req.SellingPrice,
			Unit:          strings.TrimSpace(req.Unit),
			MinimumStock:  minStock,
			Status:        "ACTIVE",
			CreatedAt:     now,
			UpdatedAt:     now,
		}); err != nil {
			if mapped := mapDuplicateProductErr(err); mapped != nil {
				return mapped
			}
			return apperrors.InternalError(err)
		}

		if _, err := s.repo.GetPrimaryStoreByBusinessID(ctx, tx, businessID); err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.InitInventoriesForNewProductAllStores(ctx, tx, db.InitInventoriesForNewProductAllStoresParams{
			ProductID:  productID,
			UpdatedAt:  now,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "PRODUCT_CREATED",
			EntityType: "product",
			EntityID:   productID,
			NewValue: map[string]any{
				"name":           strings.TrimSpace(req.Name),
				"purchase_price": req.PurchasePrice,
				"selling_price":  req.SellingPrice,
				"unit":           strings.TrimSpace(req.Unit),
			},
			IPAddress: clientIP,
		})
	})
	if err != nil {
		return ProductDTO{}, err
	}

	return s.GetByID(ctx, businessID, productID)
}

func (s *service) List(ctx context.Context, businessID string, query ListProductsQuery) ([]ProductDTO, int64, error) {
	page, limit := normalizePagination(query.Page, query.Limit)
	offset := int32((page - 1) * limit)

	searchParam := nullStr(query.Search)
	categoryParam := nullStr(query.CategoryID)
	statusParam := nullStr(strings.ToUpper(query.Status))
	sortParam := nullStr(query.SortBy)

	total, err := s.repo.CountProductsByBusiness(ctx, db.CountProductsByBusinessParams{
		BusinessID: businessID,
		Search:     searchParam,
		CategoryID: categoryParam,
		Status:     statusParam,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListProductsByBusiness(ctx, db.ListProductsByBusinessParams{
		BusinessID: businessID,
		Search:     searchParam,
		CategoryID: categoryParam,
		Status:     statusParam,
		SortBy:     sortParam,
		Limit:      int32(limit),
		Offset:     offset,
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]ProductDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toProductDTOFromListRow(r))
	}
	return items, total, nil
}

func (s *service) GetByID(ctx context.Context, businessID, productID string) (ProductDTO, error) {
	row, err := s.repo.GetProductByIDAndBusiness(ctx, productID, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ProductDTO{}, apperrors.NotFound("Product not found")
		}
		return ProductDTO{}, apperrors.InternalError(err)
	}
	return toProductDTOFromDetailRow(row), nil
}

func (s *service) Update(ctx context.Context, businessID, userID, productID string, req UpdateProductRequest, clientIP string) (ProductDTO, error) {
	minStock, err := validateProductInput(req.Name, req.Unit, req.PurchasePrice, req.SellingPrice, req.MinimumStock, req.ImageURL)
	if err != nil {
		return ProductDTO{}, err
	}

	existing, err := s.repo.GetProductByIDAndBusiness(ctx, productID, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ProductDTO{}, apperrors.NotFound("Product not found")
		}
		return ProductDTO{}, apperrors.InternalError(err)
	}

	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status == "" {
		status = existing.Status
	}
	if status != "ACTIVE" && status != "INACTIVE" {
		return ProductDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "status",
			Message: "Status must be ACTIVE or INACTIVE",
		})
	}

	now := time.Now().UTC()

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if req.CategoryID != nil && strings.TrimSpace(*req.CategoryID) != "" {
			catID := strings.TrimSpace(*req.CategoryID)
			cat, err := s.repo.GetCategoryByIDAndBusiness(ctx, tx, catID, businessID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return apperrors.ValidationError("Category not found in this business", apperrors.FieldError{
						Field:   "category_id",
						Message: "Category does not belong to the active business",
					})
				}
				return apperrors.InternalError(err)
			}
			if cat.Status != "ACTIVE" && (!existing.CategoryID.Valid || existing.CategoryID.String != catID) {
				return apperrors.ValidationError("Inactive category cannot be assigned", apperrors.FieldError{
					Field:   "category_id",
					Message: "Selected category is inactive",
				})
			}
		}

		if err := s.repo.UpdateProduct(ctx, tx, db.UpdateProductParams{
			CategoryID:    nullPtrStr(req.CategoryID),
			Name:          strings.TrimSpace(req.Name),
			Sku:           nullPtrStr(req.SKU),
			Barcode:       nullPtrStr(req.Barcode),
			Description:   nullStr(req.Description),
			ImageUrl:      nullPtrStr(req.ImageURL),
			PurchasePrice: req.PurchasePrice,
			SellingPrice:  req.SellingPrice,
			Unit:          strings.TrimSpace(req.Unit),
			MinimumStock:  minStock,
			Status:        status,
			UpdatedAt:     now,
			ID:            productID,
			BusinessID:    businessID,
		}); err != nil {
			if mapped := mapDuplicateProductErr(err); mapped != nil {
				return mapped
			}
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "PRODUCT_UPDATED",
			EntityType: "product",
			EntityID:   productID,
			OldValue: map[string]any{
				"name":           existing.Name,
				"purchase_price": existing.PurchasePrice,
				"selling_price":  existing.SellingPrice,
				"status":         existing.Status,
			},
			NewValue: map[string]any{
				"name":           strings.TrimSpace(req.Name),
				"purchase_price": req.PurchasePrice,
				"selling_price":  req.SellingPrice,
				"status":         status,
			},
			IPAddress: clientIP,
		})
	})
	if err != nil {
		return ProductDTO{}, err
	}

	return s.GetByID(ctx, businessID, productID)
}

func (s *service) Deactivate(ctx context.Context, businessID, userID, productID, clientIP string) error {
	existing, err := s.repo.GetProductByIDAndBusiness(ctx, productID, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperrors.NotFound("Product not found")
		}
		return apperrors.InternalError(err)
	}

	return database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if err := s.repo.DeactivateProduct(ctx, tx, db.DeactivateProductParams{
			UpdatedAt:  time.Now().UTC(),
			ID:         productID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "PRODUCT_DEACTIVATED",
			EntityType: "product",
			EntityID:   productID,
			OldValue:   map[string]any{"name": existing.Name, "status": existing.Status},
			NewValue:   map[string]any{"status": "INACTIVE"},
			IPAddress:  clientIP,
		})
	})
}

func validateProductInput(name, unit string, purchasePrice, sellingPrice int64, minStockStr string, imageURL *string) (string, error) {
	var details []apperrors.FieldError
	trimmedName := strings.TrimSpace(name)
	if trimmedName == "" || len(trimmedName) > 150 {
		details = append(details, apperrors.FieldError{
			Field:   "name",
			Message: "Product name is required and must be at most 150 characters",
		})
	}
	trimmedUnit := strings.TrimSpace(unit)
	if trimmedUnit == "" || len(trimmedUnit) > 30 {
		details = append(details, apperrors.FieldError{
			Field:   "unit",
			Message: "Unit is required and must be at most 30 characters",
		})
	}
	if purchasePrice < 0 {
		details = append(details, apperrors.FieldError{
			Field:   "purchase_price",
			Message: "Purchase price must be greater than or equal to zero",
		})
	}
	if sellingPrice < 0 {
		details = append(details, apperrors.FieldError{
			Field:   "selling_price",
			Message: "Selling price must be greater than or equal to zero",
		})
	}

	minStock := "0.000"
	if strings.TrimSpace(minStockStr) != "" {
		val, err := strconv.ParseFloat(strings.TrimSpace(minStockStr), 64)
		if err != nil || val < 0 {
			details = append(details, apperrors.FieldError{
				Field:   "minimum_stock",
				Message: "Minimum stock must be a non-negative number",
			})
		} else {
			minStock = strconv.FormatFloat(val, 'f', 3, 64)
		}
	}

	if imageURL != nil && strings.TrimSpace(*imageURL) != "" {
		rawURL := strings.TrimSpace(*imageURL)
		if len(rawURL) > 500 {
			details = append(details, apperrors.FieldError{
				Field:   "image_url",
				Message: "Image URL must be at most 500 characters",
			})
		} else {
			parsed, err := url.ParseRequestURI(rawURL)
			if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
				details = append(details, apperrors.FieldError{
					Field:   "image_url",
					Message: "Image URL must be a valid http or https URL",
				})
			}
		}
	}

	if len(details) > 0 {
		return "", apperrors.ValidationError("Validation failed", details...)
	}
	return minStock, nil
}

func mapDuplicateProductErr(err error) error {
	var mysqlErr *mysql.MySQLError
	if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1062 {
		return nil
	}
	msg := mysqlErr.Message
	if strings.Contains(msg, "uq_products_business_sku") {
		return apperrors.New(409, "DUPLICATE_SKU", "SKU already exists in this business")
	}
	if strings.Contains(msg, "uq_products_business_barcode") {
		return apperrors.New(409, "DUPLICATE_BARCODE", "Barcode already exists in this business")
	}
	return apperrors.New(409, "DUPLICATE_RESOURCE", "Duplicate product resource")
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

func toProductDTOFromDetailRow(r db.GetProductByIDAndBusinessRow) ProductDTO {
	return ProductDTO{
		ID:            r.ID,
		BusinessID:    r.BusinessID,
		CategoryID:    ptrFromNull(r.CategoryID),
		CategoryName:  ptrFromNull(r.CategoryName),
		Name:          r.Name,
		SKU:           ptrFromNull(r.Sku),
		Barcode:       ptrFromNull(r.Barcode),
		Description:   r.Description.String,
		ImageURL:      ptrFromNull(r.ImageUrl),
		PurchasePrice: r.PurchasePrice,
		SellingPrice:  r.SellingPrice,
		Unit:          r.Unit,
		MinimumStock:  r.MinimumStock,
		StockQuantity: r.StockQuantity,
		Status:        r.Status,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}

func toProductDTOFromListRow(r db.ListProductsByBusinessRow) ProductDTO {
	return ProductDTO{
		ID:            r.ID,
		BusinessID:    r.BusinessID,
		CategoryID:    ptrFromNull(r.CategoryID),
		CategoryName:  ptrFromNull(r.CategoryName),
		Name:          r.Name,
		SKU:           ptrFromNull(r.Sku),
		Barcode:       ptrFromNull(r.Barcode),
		Description:   r.Description.String,
		ImageURL:      ptrFromNull(r.ImageUrl),
		PurchasePrice: r.PurchasePrice,
		SellingPrice:  r.SellingPrice,
		Unit:          r.Unit,
		MinimumStock:  r.MinimumStock,
		StockQuantity: r.StockQuantity,
		Status:        r.Status,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}
