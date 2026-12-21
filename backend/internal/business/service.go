package business

import (
	"context"
	"database/sql"
	"errors"
	"strconv"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

// Service handles business and store operations within tenant boundaries.
type Service interface {
	Create(ctx context.Context, userID string, req CreateBusinessRequest, clientIP string) (BusinessDTO, error)
	ListForUser(ctx context.Context, userID string) ([]db.ListUserBusinessesRow, error)
	GetByID(ctx context.Context, businessID string) (BusinessDTO, error)
	Update(ctx context.Context, businessID, userID string, req UpdateBusinessRequest, clientIP string) (BusinessDTO, error)
	ListStores(ctx context.Context, businessID, userID, roleName string) ([]StoreDTO, error)
	CreateStore(ctx context.Context, businessID, userID string, req CreateStoreRequest, clientIP string) (StoreDTO, error)
	GetStore(ctx context.Context, businessID, storeID string) (StoreDTO, error)
	UpdateStore(ctx context.Context, businessID, storeID, userID string, req UpdateStoreRequest, clientIP string) (StoreDTO, error)
	UpdateStoreStatus(ctx context.Context, businessID, storeID, userID string, req UpdateStoreStatusRequest, clientIP string) (StoreDTO, error)
	SetMainStore(ctx context.Context, businessID, storeID, userID, clientIP string) (StoreDTO, error)
}

type service struct {
	db       *sql.DB
	queries  *db.Queries
	auditSvc audit.Service
}

// NewService creates a new business Service.
func NewService(sqlDB *sql.DB, auditSvc audit.Service) Service {
	return &service{
		db:       sqlDB,
		queries:  db.New(sqlDB),
		auditSvc: auditSvc,
	}
}

func (s *service) Create(ctx context.Context, userID string, req CreateBusinessRequest, clientIP string) (BusinessDTO, error) {
	if len(strings.TrimSpace(req.Name)) < 2 {
		return BusinessDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "name",
			Message: "Business name must be at least 2 characters",
		})
	}
	if strings.TrimSpace(req.Category) == "" {
		return BusinessDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "category",
			Message: "Business category is required",
		})
	}

	taxPct := "0.00"
	if strings.TrimSpace(req.TaxPercentage) != "" {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(req.TaxPercentage), 64)
		if err != nil || parsed < 0 || parsed > 100 {
			return BusinessDTO{}, apperrors.ValidationError("Invalid tax percentage", apperrors.FieldError{
				Field:   "tax_percentage",
				Message: "Tax percentage must be between 0 and 100",
			})
		}
		taxPct = strconv.FormatFloat(parsed, 'f', 2, 64)
	}

	now := time.Now().UTC()
	tenantID := uuid.NewString()
	businessID := uuid.NewString()
	storeID := uuid.NewString()
	membershipID := uuid.NewString()

	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)

		if err := qtx.CreateTenant(ctx, db.CreateTenantParams{
			ID:        tenantID,
			Name:      strings.TrimSpace(req.Name),
			Status:    "ACTIVE",
			CreatedAt: now,
			UpdatedAt: now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := qtx.CreateBusiness(ctx, db.CreateBusinessParams{
			ID:            businessID,
			TenantID:      tenantID,
			Name:          strings.TrimSpace(req.Name),
			Category:      nullStr(req.Category),
			Description:   nullStr(req.Description),
			Phone:         nullStr(req.Phone),
			Email:         nullStr(req.Email),
			Address:       nullStr(req.Address),
			Currency:      "IDR",
			Timezone:      "Asia/Jakarta",
			TaxPercentage: taxPct,
			Status:        "ACTIVE",
			CreatedAt:     now,
			UpdatedAt:     now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := qtx.CreateStore(ctx, db.CreateStoreParams{
			ID:         storeID,
			BusinessID: businessID,
			Name:       "Toko Utama",
			Code:       "MAIN",
			Address:    nullStr(req.Address),
			Phone:      nullStr(req.Phone),
			Timezone:   "Asia/Jakarta",
			IsPrimary:  true,
			Status:     "ACTIVE",
			CreatedAt:  now,
			UpdatedAt:  now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		ownerRoleID, err := authorization.SeedBusinessRoles(ctx, tx, businessID)
		if err != nil {
			return apperrors.InternalError(err)
		}

		if err := authorization.SeedDefaultPaymentMethods(ctx, tx, businessID); err != nil {
			return apperrors.InternalError(err)
		}

		if err := authorization.SeedDefaultFinanceCategories(ctx, tx, businessID); err != nil {
			return apperrors.InternalError(err)
		}

		if err := qtx.CreateMembership(ctx, db.CreateMembershipParams{
			ID:         membershipID,
			BusinessID: businessID,
			UserID:     userID,
			Status:     "ACTIVE",
			CreatedAt:  now,
			UpdatedAt:  now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := qtx.AssignRoleToMembership(ctx, db.AssignRoleToMembershipParams{
			MembershipID: membershipID,
			RoleID:       ownerRoleID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		_ = s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "BUSINESS_CREATED",
			EntityType: "business",
			EntityID:   businessID,
			NewValue:   map[string]any{"name": strings.TrimSpace(req.Name), "category": strings.TrimSpace(req.Category)},
			IPAddress:  clientIP,
		})

		return nil
	})
	if err != nil {
		return BusinessDTO{}, err
	}

	return s.GetByID(ctx, businessID)
}

func (s *service) ListForUser(ctx context.Context, userID string) ([]db.ListUserBusinessesRow, error) {
	rows, err := s.queries.ListUserBusinesses(ctx, userID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	return rows, nil
}

func (s *service) GetByID(ctx context.Context, businessID string) (BusinessDTO, error) {
	b, err := s.queries.GetBusinessByID(ctx, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return BusinessDTO{}, apperrors.NotFound("Business not found")
		}
		return BusinessDTO{}, apperrors.InternalError(err)
	}
	dto := toBusinessDTO(b)
	dto.BusinessModel = "RETAIL"
	_ = s.db.QueryRowContext(ctx,
		`SELECT business_model, enable_consignment, enable_batch_expiry, auto_open_cash_drawer FROM businesses WHERE id = ?`,
		businessID,
	).Scan(&dto.BusinessModel, &dto.EnableConsignment, &dto.EnableBatchExpiry, &dto.AutoOpenCashDrawer)
	return dto, nil
}

func (s *service) Update(ctx context.Context, businessID, userID string, req UpdateBusinessRequest, clientIP string) (BusinessDTO, error) {
	if len(strings.TrimSpace(req.Name)) < 2 {
		return BusinessDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "name",
			Message: "Business name must be at least 2 characters",
		})
	}

	parsedTax, err := strconv.ParseFloat(strings.TrimSpace(req.TaxPercentage), 64)
	if err != nil || parsedTax < 0 || parsedTax > 100 {
		return BusinessDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "tax_percentage",
			Message: "Tax percentage must be between 0 and 100",
		})
	}
	taxPct := strconv.FormatFloat(parsedTax, 'f', 2, 64)

	existing, err := s.queries.GetBusinessByID(ctx, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return BusinessDTO{}, apperrors.NotFound("Business not found")
		}
		return BusinessDTO{}, apperrors.InternalError(err)
	}

	now := time.Now().UTC()
	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)
		if err := qtx.UpdateBusiness(ctx, db.UpdateBusinessParams{
			Name:          strings.TrimSpace(req.Name),
			Category:      nullStr(req.Category),
			Description:   nullStr(req.Description),
			Phone:         nullStr(req.Phone),
			Email:         nullStr(req.Email),
			Address:       nullStr(req.Address),
			TaxPercentage: taxPct,
			UpdatedAt:     now,
			ID:            businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		bizModel := strings.ToUpper(strings.TrimSpace(req.BusinessModel))
		switch bizModel {
		case "RETAIL", "CAFE", "CLINIC", "INGREDIENT_SHOP", "SERVICE":
		default:
			bizModel = ""
		}
		if bizModel != "" {
			if _, err := tx.ExecContext(ctx, `UPDATE businesses SET business_model = ? WHERE id = ?`, bizModel, businessID); err != nil {
				return apperrors.InternalError(err)
			}
		}
		if req.EnableConsignment != nil {
			if _, err := tx.ExecContext(ctx, `UPDATE businesses SET enable_consignment = ? WHERE id = ?`, *req.EnableConsignment, businessID); err != nil {
				return apperrors.InternalError(err)
			}
		}
		if req.EnableBatchExpiry != nil {
			if _, err := tx.ExecContext(ctx, `UPDATE businesses SET enable_batch_expiry = ? WHERE id = ?`, *req.EnableBatchExpiry, businessID); err != nil {
				return apperrors.InternalError(err)
			}
		}
		if req.AutoOpenCashDrawer != nil {
			if _, err := tx.ExecContext(ctx, `UPDATE businesses SET auto_open_cash_drawer = ? WHERE id = ?`, *req.AutoOpenCashDrawer, businessID); err != nil {
				return apperrors.InternalError(err)
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "BUSINESS_UPDATED",
			EntityType: "business",
			EntityID:   businessID,
			OldValue: map[string]any{
				"name":           existing.Name,
				"category":       existing.Category.String,
				"tax_percentage": existing.TaxPercentage,
			},
			NewValue: map[string]any{
				"name":           strings.TrimSpace(req.Name),
				"category":       strings.TrimSpace(req.Category),
				"tax_percentage": taxPct,
			},
			IPAddress: clientIP,
		})
	})
	if err != nil {
		return BusinessDTO{}, err
	}

	return s.GetByID(ctx, businessID)
}

func (s *service) ListStores(ctx context.Context, businessID, userID, roleName string) ([]StoreDTO, error) {
	var rows []db.Store
	var err error
	if roleName == authorization.RoleOwner || roleName == authorization.RoleFinance {
		rows, err = s.queries.ListStoresByBusinessID(ctx, businessID)
	} else {
		rows, err = s.queries.ListStoresForUser(ctx, db.ListStoresForUserParams{
			BusinessID: businessID,
			UserID:     userID,
		})
	}
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	stores := make([]StoreDTO, 0, len(rows))
	for _, r := range rows {
		stores = append(stores, toStoreDTO(r))
	}
	return stores, nil
}

func (s *service) GetStore(ctx context.Context, businessID, storeID string) (StoreDTO, error) {
	st, err := s.queries.GetStoreByIDAndBusiness(ctx, db.GetStoreByIDAndBusinessParams{
		ID:         storeID,
		BusinessID: businessID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return StoreDTO{}, apperrors.NotFound("Store not found")
		}
		return StoreDTO{}, apperrors.InternalError(err)
	}
	return toStoreDTO(st), nil
}

func (s *service) UpdateStore(ctx context.Context, businessID, storeID, userID string, req UpdateStoreRequest, clientIP string) (StoreDTO, error) {
	if len(strings.TrimSpace(req.Name)) < 2 {
		return StoreDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "name",
			Message: "Store name must be at least 2 characters",
		})
	}

	existing, err := s.queries.GetStoreByIDAndBusiness(ctx, db.GetStoreByIDAndBusinessParams{
		ID:         storeID,
		BusinessID: businessID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return StoreDTO{}, apperrors.NotFound("Store not found")
		}
		return StoreDTO{}, apperrors.InternalError(err)
	}

	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)
		if err := qtx.UpdateStore(ctx, db.UpdateStoreParams{
			Name:       strings.TrimSpace(req.Name),
			Address:    nullStr(req.Address),
			Phone:      nullStr(req.Phone),
			UpdatedAt:  time.Now().UTC(),
			ID:         storeID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "STORE_UPDATED",
			EntityType: "store",
			EntityID:   storeID,
			OldValue:   map[string]any{"name": existing.Name, "address": existing.Address.String},
			NewValue:   map[string]any{"name": strings.TrimSpace(req.Name), "address": strings.TrimSpace(req.Address)},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return StoreDTO{}, err
	}

	return s.GetStore(ctx, businessID, storeID)
}

func (s *service) CreateStore(ctx context.Context, businessID, userID string, req CreateStoreRequest, clientIP string) (StoreDTO, error) {
	name := strings.TrimSpace(req.Name)
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if len(name) < 2 {
		return StoreDTO{}, apperrors.ValidationError("Store name must be at least 2 characters")
	}
	if len(code) < 2 || len(code) > 50 {
		return StoreDTO{}, apperrors.ValidationError("Store code must be between 2 and 50 characters")
	}
	tz := strings.TrimSpace(req.Timezone)
	if tz == "" {
		tz = "Asia/Jakarta"
	}

	storeID := uuid.NewString()
	now := time.Now().UTC()

	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)
		if err := qtx.CreateStoreFull(ctx, db.CreateStoreFullParams{
			ID:         storeID,
			BusinessID: businessID,
			Name:       name,
			Code:       code,
			Address:    nullStr(req.Address),
			Phone:      nullStr(req.Phone),
			Timezone:   tz,
			IsPrimary:  false,
			Status:     "ACTIVE",
			CreatedAt:  now,
			UpdatedAt:  now,
		}); err != nil {
			var myErr *mysql.MySQLError
			if errors.As(err, &myErr) && myErr.Number == 1062 {
				return apperrors.New(409, "DUPLICATE_RESOURCE", "Store code already exists in this business")
			}
			return apperrors.InternalError(err)
		}

		if err := qtx.InitInventoriesForNewStore(ctx, db.InitInventoriesForNewStoreParams{
			StoreID:    storeID,
			UpdatedAt:  now,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "STORE_CREATED",
			EntityType: "store",
			EntityID:   storeID,
			NewValue:   map[string]any{"name": name, "code": code},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return StoreDTO{}, err
	}
	return s.GetStore(ctx, businessID, storeID)
}

func (s *service) UpdateStoreStatus(ctx context.Context, businessID, storeID, userID string, req UpdateStoreStatusRequest, clientIP string) (StoreDTO, error) {
	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status != "ACTIVE" && status != "INACTIVE" {
		return StoreDTO{}, apperrors.ValidationError("Status must be ACTIVE or INACTIVE")
	}

	existing, err := s.queries.GetStoreByIDAndBusiness(ctx, db.GetStoreByIDAndBusinessParams{
		ID:         storeID,
		BusinessID: businessID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return StoreDTO{}, apperrors.NotFound("Store not found")
		}
		return StoreDTO{}, apperrors.InternalError(err)
	}
	if existing.IsPrimary && status == "INACTIVE" {
		return StoreDTO{}, apperrors.New(422, "CANNOT_DEACTIVATE_MAIN_STORE", "Active main store cannot be deactivated; assign another main store first")
	}
	if existing.Status == status {
		return toStoreDTO(existing), nil
	}

	action := "STORE_DEACTIVATED"
	if status == "ACTIVE" {
		action = "STORE_ACTIVATED"
	}

	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)
		if err := qtx.UpdateStoreStatus(ctx, db.UpdateStoreStatusParams{
			Status:     status,
			UpdatedAt:  time.Now().UTC(),
			ID:         storeID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     action,
			EntityType: "store",
			EntityID:   storeID,
			OldValue:   map[string]any{"status": existing.Status},
			NewValue:   map[string]any{"status": status},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return StoreDTO{}, err
	}
	return s.GetStore(ctx, businessID, storeID)
}

func (s *service) SetMainStore(ctx context.Context, businessID, storeID, userID, clientIP string) (StoreDTO, error) {
	existing, err := s.queries.GetStoreByIDAndBusiness(ctx, db.GetStoreByIDAndBusinessParams{
		ID:         storeID,
		BusinessID: businessID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return StoreDTO{}, apperrors.NotFound("Store not found")
		}
		return StoreDTO{}, apperrors.InternalError(err)
	}
	if existing.Status != "ACTIVE" {
		return StoreDTO{}, apperrors.New(422, "STORE_INACTIVE", "Inactive store cannot be set as main store")
	}
	if existing.IsPrimary {
		return toStoreDTO(existing), nil
	}

	now := time.Now().UTC()
	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)
		if err := qtx.ClearPrimaryStoreByBusiness(ctx, db.ClearPrimaryStoreByBusinessParams{
			UpdatedAt:  now,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}
		if err := qtx.SetPrimaryStore(ctx, db.SetPrimaryStoreParams{
			UpdatedAt:  now,
			ID:         storeID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "MAIN_STORE_CHANGED",
			EntityType: "store",
			EntityID:   storeID,
			NewValue:   map[string]any{"main_store_id": storeID, "name": existing.Name},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return StoreDTO{}, err
	}
	return s.GetStore(ctx, businessID, storeID)
}

func nullStr(s string) sql.NullString {
	trimmed := strings.TrimSpace(s)
	return sql.NullString{String: trimmed, Valid: trimmed != ""}
}

func toBusinessDTO(b db.Business) BusinessDTO {
	var logo *string
	if b.LogoUrl.Valid {
		v := b.LogoUrl.String
		logo = &v
	}
	return BusinessDTO{
		ID:            b.ID,
		TenantID:      b.TenantID,
		Name:          b.Name,
		Category:      b.Category.String,
		Description:   b.Description.String,
		Phone:         b.Phone.String,
		Email:         b.Email.String,
		Address:       b.Address.String,
		LogoURL:       logo,
		Currency:      b.Currency,
		Timezone:      b.Timezone,
		TaxPercentage: b.TaxPercentage,
		Status:        b.Status,
	}
}

func toStoreDTO(s db.Store) StoreDTO {
	return StoreDTO{
		ID:         s.ID,
		BusinessID: s.BusinessID,
		Name:       s.Name,
		Code:       s.Code,
		Address:    s.Address.String,
		Phone:      s.Phone.String,
		Timezone:   s.Timezone,
		IsPrimary:  s.IsPrimary,
		Status:     s.Status,
	}
}
