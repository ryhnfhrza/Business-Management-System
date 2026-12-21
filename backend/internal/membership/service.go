package membership

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/security"
)

// Service manages business memberships and Cashier onboarding.
type Service interface {
	ListMembers(ctx context.Context, businessID string) ([]MemberDTO, error)
	CreateCashier(ctx context.Context, businessID, actorUserID string, req CreateCashierRequest, clientIP string) (MemberDTO, error)
	UpdateMemberStatus(ctx context.Context, businessID, actorUserID, membershipID string, req UpdateMemberStatusRequest, clientIP string) (MemberDTO, error)
	GetStoreAccess(ctx context.Context, businessID, membershipID string) ([]string, error)
	UpdateStoreAccess(ctx context.Context, businessID, actorUserID, membershipID string, storeIDs []string, clientIP string) ([]string, error)
	GetMemberPermissions(ctx context.Context, businessID, membershipID string) (MemberPermissionsDTO, error)
	UpdateMemberPermissions(ctx context.Context, businessID, actorUserID, membershipID string, desiredPermissions []string, clientIP string) (MemberPermissionsDTO, error)
}

type service struct {
	db       *sql.DB
	queries  *db.Queries
	auditSvc audit.Service
}

// NewService creates a new membership Service.
func NewService(sqlDB *sql.DB, auditSvc audit.Service) Service {
	return &service{
		db:       sqlDB,
		queries:  db.New(sqlDB),
		auditSvc: auditSvc,
	}
}

func (s *service) ListMembers(ctx context.Context, businessID string) ([]MemberDTO, error) {
	rows, err := s.queries.ListMembersByBusinessID(ctx, businessID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	members := make([]MemberDTO, 0, len(rows))
	for _, r := range rows {
		members = append(members, MemberDTO{
			MembershipID:       r.MembershipID,
			BusinessID:         r.BusinessID,
			UserID:             r.UserID,
			Name:               r.UserName,
			Email:              r.UserEmail,
			Role:               r.RoleName,
			Status:             r.MembershipStatus,
			MustChangePassword: r.MustChangePassword,
		})
	}
	return members, nil
}

func (s *service) CreateCashier(ctx context.Context, businessID, actorUserID string, req CreateCashierRequest, clientIP string) (MemberDTO, error) {
	email := strings.ToLower(strings.TrimSpace(req.Email))
	name := strings.TrimSpace(req.Name)

	var details []apperrors.FieldError
	if len(name) < 2 || len(name) > 120 {
		details = append(details, apperrors.FieldError{Field: "name", Message: "Name must be between 2 and 120 characters"})
	}
	if _, err := mail.ParseAddress(email); err != nil || email == "" || len(email) > 255 {
		details = append(details, apperrors.FieldError{Field: "email", Message: "Valid email is required (max 255 characters)"})
	}
	if len(req.TemporaryPassword) < 8 {
		details = append(details, apperrors.FieldError{Field: "temporary_password", Message: "Temporary password must be at least 8 characters"})
	}
	roleName := strings.ToUpper(strings.TrimSpace(req.Role))
	if roleName == "" {
		roleName = authorization.RoleCashier
	}
	switch roleName {
	case authorization.RoleCashier, authorization.RoleWarehouse, authorization.RoleFinance, authorization.RoleStoreManager:
	default:
		details = append(details, apperrors.FieldError{Field: "role", Message: "Role must be CASHIER, WAREHOUSE, FINANCE, or STORE_MANAGER"})
	}
	if len(details) > 0 {
		return MemberDTO{}, apperrors.ValidationError("Validation failed", details...)
	}

	passwordHash, err := security.HashPassword(req.TemporaryPassword)
	if err != nil {
		return MemberDTO{}, apperrors.InternalError(err)
	}

	targetRole, err := s.queries.GetRoleByBusinessAndName(ctx, db.GetRoleByBusinessAndNameParams{
		BusinessID: businessID,
		Name:       roleName,
	})
	if err != nil {
		return MemberDTO{}, apperrors.InternalError(err)
	}

	targetStoreID := strings.TrimSpace(req.StoreID)
	if targetStoreID != "" {
		if _, err := s.queries.GetStoreByIDAndBusiness(ctx, db.GetStoreByIDAndBusinessParams{
			ID:         targetStoreID,
			BusinessID: businessID,
		}); err != nil {
			return MemberDTO{}, apperrors.ValidationError("Selected store does not belong to this business")
		}
	}

	now := time.Now().UTC()
	userID := uuid.NewString()
	membershipID := uuid.NewString()

	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)

		if err := qtx.CreateUser(ctx, db.CreateUserParams{
			ID:                 userID,
			Name:               name,
			Email:              email,
			PasswordHash:       passwordHash,
			Status:             "ACTIVE",
			MustChangePassword: true,
			CreatedAt:          now,
			UpdatedAt:          now,
		}); err != nil {
			if isDuplicateKeyError(err) {
				return apperrors.New(409, "DUPLICATE_RESOURCE", "Email is already registered")
			}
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
			RoleID:       targetRole.ID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		// Grant specified store access or default primary store access for store-scoped roles
		if targetStoreID != "" {
			_ = qtx.GrantUserStoreAccess(ctx, db.GrantUserStoreAccessParams{
				ID:         uuid.NewString(),
				BusinessID: businessID,
				UserID:     userID,
				StoreID:    targetStoreID,
				CreatedAt:  now,
			})
		} else if roleName != authorization.RoleFinance {
			if primaryStore, err := qtx.GetPrimaryStoreByBusinessID(ctx, businessID); err == nil {
				_ = qtx.GrantUserStoreAccess(ctx, db.GrantUserStoreAccessParams{
					ID:         uuid.NewString(),
					BusinessID: businessID,
					UserID:     userID,
					StoreID:    primaryStore.ID,
					CreatedAt:  now,
				})
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     actorUserID,
			Action:     "MEMBER_CREATED",
			EntityType: "membership",
			EntityID:   membershipID,
			NewValue: map[string]any{
				"user_id":  userID,
				"name":     name,
				"email":    email,
				"role":     roleName,
				"store_id": targetStoreID,
			},
			IPAddress: clientIP,
		})
	})
	if err != nil {
		return MemberDTO{}, err
	}

	return MemberDTO{
		MembershipID:       membershipID,
		BusinessID:         businessID,
		UserID:             userID,
		Name:               name,
		Email:              email,
		Role:               roleName,
		Status:             "ACTIVE",
		MustChangePassword: true,
	}, nil
}

func (s *service) UpdateMemberStatus(ctx context.Context, businessID, actorUserID, membershipID string, req UpdateMemberStatusRequest, clientIP string) (MemberDTO, error) {
	status := strings.ToUpper(strings.TrimSpace(req.Status))
	if status != "ACTIVE" && status != "INACTIVE" {
		return MemberDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "status",
			Message: "Status must be ACTIVE or INACTIVE",
		})
	}

	existing, err := s.queries.GetMembershipByIDAndBusiness(ctx, db.GetMembershipByIDAndBusinessParams{
		ID:         membershipID,
		BusinessID: businessID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MemberDTO{}, apperrors.NotFound("Member not found")
		}
		return MemberDTO{}, apperrors.InternalError(err)
	}

	if existing.RoleName == authorization.RoleOwner && status == "INACTIVE" {
		return MemberDTO{}, apperrors.New(422, "OWNER_DEACTIVATION_FORBIDDEN", "Business Owner cannot be deactivated")
	}

	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)
		if err := qtx.UpdateMembershipStatus(ctx, db.UpdateMembershipStatusParams{
			Status:     status,
			UpdatedAt:  time.Now().UTC(),
			ID:         membershipID,
			BusinessID: businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     actorUserID,
			Action:     "MEMBER_UPDATED",
			EntityType: "membership",
			EntityID:   membershipID,
			OldValue:   map[string]any{"status": existing.Status},
			NewValue:   map[string]any{"status": status},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return MemberDTO{}, err
	}

	user, err := s.queries.GetUserByID(ctx, existing.UserID)
	if err != nil {
		return MemberDTO{}, apperrors.InternalError(err)
	}

	return MemberDTO{
		MembershipID:       existing.ID,
		BusinessID:         existing.BusinessID,
		UserID:             existing.UserID,
		Name:               user.Name,
		Email:              user.Email,
		Role:               existing.RoleName,
		Status:             status,
		MustChangePassword: user.MustChangePassword,
	}, nil
}

func (s *service) GetStoreAccess(ctx context.Context, businessID, membershipID string) ([]string, error) {
	member, err := s.queries.GetMembershipByIDAndBusiness(ctx, db.GetMembershipByIDAndBusinessParams{
		ID:         membershipID,
		BusinessID: businessID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.NotFound("Member not found")
		}
		return nil, apperrors.InternalError(err)
	}
	ids, err := s.queries.ListUserStoreAccessIDs(ctx, db.ListUserStoreAccessIDsParams{
		BusinessID: businessID,
		UserID:     member.UserID,
	})
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	if ids == nil {
		return []string{}, nil
	}
	return ids, nil
}

func (s *service) UpdateStoreAccess(ctx context.Context, businessID, actorUserID, membershipID string, storeIDs []string, clientIP string) ([]string, error) {
	member, err := s.queries.GetMembershipByIDAndBusiness(ctx, db.GetMembershipByIDAndBusinessParams{
		ID:         membershipID,
		BusinessID: businessID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return nil, apperrors.NotFound("Member not found")
		}
		return nil, apperrors.InternalError(err)
	}
	if member.RoleName == authorization.RoleOwner {
		return nil, apperrors.New(422, "OWNER_HAS_ALL_STORES", "Owner always has access to all stores")
	}

	now := time.Now().UTC()
	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)
		if err := qtx.RevokeAllUserStoreAccess(ctx, db.RevokeAllUserStoreAccessParams{
			BusinessID: businessID,
			UserID:     member.UserID,
		}); err != nil {
			return apperrors.InternalError(err)
		}
		for _, sid := range storeIDs {
			st, err := qtx.GetStoreByIDAndBusiness(ctx, db.GetStoreByIDAndBusinessParams{
				ID:         strings.TrimSpace(sid),
				BusinessID: businessID,
			})
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return apperrors.ValidationError("Store not found in this business")
				}
				return apperrors.InternalError(err)
			}
			if err := qtx.GrantUserStoreAccess(ctx, db.GrantUserStoreAccessParams{
				ID:         uuid.NewString(),
				BusinessID: businessID,
				UserID:     member.UserID,
				StoreID:    st.ID,
				CreatedAt:  now,
			}); err != nil {
				return apperrors.InternalError(err)
			}
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     actorUserID,
			Action:     "MEMBER_STORE_ACCESS_UPDATED",
			EntityType: "membership",
			EntityID:   membershipID,
			NewValue:   map[string]any{"store_ids": storeIDs},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.GetStoreAccess(ctx, businessID, membershipID)
}

func (s *service) GetMemberPermissions(ctx context.Context, businessID, membershipID string) (MemberPermissionsDTO, error) {
	member, err := s.queries.GetMembershipByIDAndBusiness(ctx, db.GetMembershipByIDAndBusinessParams{
		ID:         membershipID,
		BusinessID: businessID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MemberPermissionsDTO{}, apperrors.NotFound("Member not found")
		}
		return MemberPermissionsDTO{}, apperrors.InternalError(err)
	}

	rolePerms, err := s.queries.ListPermissionsByMembershipID(ctx, member.ID)
	if err != nil {
		return MemberPermissionsDTO{}, apperrors.InternalError(err)
	}

	permMap := make(map[string]bool, len(rolePerms))
	for _, p := range rolePerms {
		permMap[p] = true
	}
	if err := authorization.ApplyPermissionOverrides(ctx, s.db, member.ID, permMap); err != nil {
		return MemberPermissionsDTO{}, apperrors.InternalError(err)
	}
	effective := make([]string, 0, len(permMap))
	for p := range permMap {
		effective = append(effective, p)
	}

	rows, err := s.db.QueryContext(ctx, `SELECT code, COALESCE(description, code) FROM permissions ORDER BY code ASC`)
	if err != nil {
		return MemberPermissionsDTO{}, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	var allPerms []PermissionItemDTO
	for rows.Next() {
		var item PermissionItemDTO
		if err := rows.Scan(&item.Code, &item.Description); err != nil {
			return MemberPermissionsDTO{}, apperrors.InternalError(err)
		}
		allPerms = append(allPerms, item)
	}

	return MemberPermissionsDTO{
		MembershipID:         member.ID,
		Role:                 member.RoleName,
		RolePermissions:      rolePerms,
		EffectivePermissions: effective,
		AllPermissions:       allPerms,
	}, nil
}

func (s *service) UpdateMemberPermissions(ctx context.Context, businessID, actorUserID, membershipID string, desiredPermissions []string, clientIP string) (MemberPermissionsDTO, error) {
	member, err := s.queries.GetMembershipByIDAndBusiness(ctx, db.GetMembershipByIDAndBusinessParams{
		ID:         membershipID,
		BusinessID: businessID,
	})
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MemberPermissionsDTO{}, apperrors.NotFound("Member not found")
		}
		return MemberPermissionsDTO{}, apperrors.InternalError(err)
	}
	if member.RoleName == authorization.RoleOwner {
		return MemberPermissionsDTO{}, apperrors.ValidationError("Hak akses Owner tidak dapat dibatasi")
	}

	rolePerms, err := s.queries.ListPermissionsByMembershipID(ctx, member.ID)
	if err != nil {
		return MemberPermissionsDTO{}, apperrors.InternalError(err)
	}
	roleSet := make(map[string]bool, len(rolePerms))
	for _, p := range rolePerms {
		roleSet[p] = true
	}
	desiredSet := make(map[string]bool, len(desiredPermissions))
	for _, p := range desiredPermissions {
		desiredSet[strings.TrimSpace(p)] = true
	}

	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `DELETE FROM membership_permission_overrides WHERE membership_id = ?`, member.ID); err != nil {
			return apperrors.InternalError(err)
		}
		for p := range desiredSet {
			if !roleSet[p] {
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO membership_permission_overrides (membership_id, permission_code, allowed) VALUES (?, ?, TRUE)`,
					member.ID, p,
				); err != nil {
					return apperrors.InternalError(err)
				}
			}
		}
		for p := range roleSet {
			if !desiredSet[p] {
				if _, err := tx.ExecContext(ctx,
					`INSERT INTO membership_permission_overrides (membership_id, permission_code, allowed) VALUES (?, ?, FALSE)`,
					member.ID, p,
				); err != nil {
					return apperrors.InternalError(err)
				}
			}
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     actorUserID,
			Action:     "MEMBER_PERMISSIONS_UPDATED",
			EntityType: "membership",
			EntityID:   membershipID,
			NewValue:   map[string]any{"permissions": desiredPermissions},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return MemberPermissionsDTO{}, err
	}
	return s.GetMemberPermissions(ctx, businessID, membershipID)
}

func isDuplicateKeyError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
