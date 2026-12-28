package auth

import (
	"context"
	"database/sql"
	"errors"
	"net/mail"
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
	"business-management-saas/backend/pkg/logger"
	"business-management-saas/backend/pkg/middleware"
	"business-management-saas/backend/pkg/security"
)

// SessionTokens holds raw tokens to set as cookies (never persisted raw in DB).
type SessionTokens struct {
	RawSessionToken string
	CSRFToken       string
	ExpiresAt       time.Time
}

// Service handles authentication, session lifecycle, and user profile operations.
type Service interface {
	Register(ctx context.Context, req RegisterRequest, clientIP string) (AuthResponse, SessionTokens, error)
	Login(ctx context.Context, req LoginRequest, clientIP string) (AuthResponse, SessionTokens, error)
	Logout(ctx context.Context, sessionID string) error
	Me(ctx context.Context, userID, requestedBusinessID string) (MeResponse, error)
	UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (UserDTO, error)
	ChangePassword(ctx context.Context, userID, sessionID string, req ChangePasswordRequest, clientIP string) error
}

type service struct {
	db          *sql.DB
	queries     *db.Queries
	sessionTTL  time.Duration
	rateLimiter *middleware.AuthRateLimiter
	auditSvc    audit.Service
}

// NewService creates a new auth Service.
func NewService(sqlDB *sql.DB, sessionTTL time.Duration, rateLimiter *middleware.AuthRateLimiter, auditSvc audit.Service) Service {
	return &service{
		db:          sqlDB,
		queries:     db.New(sqlDB),
		sessionTTL:  sessionTTL,
		rateLimiter: rateLimiter,
		auditSvc:    auditSvc,
	}
}

func (s *service) Register(ctx context.Context, req RegisterRequest, clientIP string) (AuthResponse, SessionTokens, error) {
	email := normalizeEmail(req.Email)
	if err := s.rateLimiter.Check("register:" + clientIP); err != nil {
		return AuthResponse{}, SessionTokens{}, err
	}

	if err := validateRegister(req, email); err != nil {
		return AuthResponse{}, SessionTokens{}, err
	}

	taxPct := "0.00"
	if strings.TrimSpace(req.TaxPercentage) != "" {
		parsed, err := strconv.ParseFloat(strings.TrimSpace(req.TaxPercentage), 64)
		if err != nil || parsed < 0 || parsed > 100 {
			return AuthResponse{}, SessionTokens{}, apperrors.ValidationError("Invalid tax percentage", apperrors.FieldError{
				Field:   "tax_percentage",
				Message: "Tax percentage must be between 0 and 100",
			})
		}
		taxPct = strconv.FormatFloat(parsed, 'f', 2, 64)
	}

	passwordHash, err := security.HashPassword(req.Password)
	if err != nil {
		return AuthResponse{}, SessionTokens{}, apperrors.InternalError(err)
	}

	rawToken, err := security.GenerateRandomToken(32)
	if err != nil {
		return AuthResponse{}, SessionTokens{}, apperrors.InternalError(err)
	}
	csrfToken, err := security.GenerateRandomToken(32)
	if err != nil {
		return AuthResponse{}, SessionTokens{}, apperrors.InternalError(err)
	}

	now := time.Now().UTC()
	expiresAt := now.Add(s.sessionTTL)

	userID := uuid.NewString()
	tenantID := uuid.NewString()
	businessID := uuid.NewString()
	storeID := uuid.NewString()
	membershipID := uuid.NewString()
	sessionID := uuid.NewString()

	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)

		if err := qtx.CreateUser(ctx, db.CreateUserParams{
			ID:                 userID,
			Name:               strings.TrimSpace(req.Name),
			Email:              email,
			PasswordHash:       passwordHash,
			Status:             "ACTIVE",
			MustChangePassword: false,
			CreatedAt:          now,
			UpdatedAt:          now,
		}); err != nil {
			if isDuplicateKeyError(err) {
				return apperrors.New(409, "DUPLICATE_RESOURCE", "Email is already registered")
			}
			return apperrors.InternalError(err)
		}

		if err := qtx.CreateTenant(ctx, db.CreateTenantParams{
			ID:        tenantID,
			Name:      strings.TrimSpace(req.BusinessName),
			Status:    "ACTIVE",
			CreatedAt: now,
			UpdatedAt: now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := qtx.CreateBusiness(ctx, db.CreateBusinessParams{
			ID:            businessID,
			TenantID:      tenantID,
			Name:          strings.TrimSpace(req.BusinessName),
			Category:      nullStr(req.BusinessCategory),
			Description:   nullStr(req.BusinessDescription),
			Phone:         nullStr(req.Phone),
			Email:         sql.NullString{String: email, Valid: true},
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

		if err := qtx.CreateSession(ctx, db.CreateSessionParams{
			ID:        sessionID,
			UserID:    userID,
			TokenHash: security.HashToken(rawToken),
			ExpiresAt: expiresAt,
			CreatedAt: now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return nil
	})
	if err != nil {
		s.rateLimiter.RecordFailure("register:" + clientIP)
		return AuthResponse{}, SessionTokens{}, err
	}

	s.rateLimiter.Reset("register:" + clientIP)

	return AuthResponse{
			User: UserDTO{
				ID:                 userID,
				Name:               strings.TrimSpace(req.Name),
				Email:              email,
				Status:             "ACTIVE",
				MustChangePassword: false,
			},
			ActiveBusinessID: businessID,
			CSRFToken:        csrfToken,
		}, SessionTokens{
			RawSessionToken: rawToken,
			CSRFToken:       csrfToken,
			ExpiresAt:       expiresAt,
		}, nil
}

func (s *service) Login(ctx context.Context, req LoginRequest, clientIP string) (AuthResponse, SessionTokens, error) {
	email := normalizeEmail(req.Email)
	reqID := middleware.GetRequestID(ctx)
	if scope, err := s.rateLimiter.CheckLogin(clientIP, email); err != nil {
		logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
			EventType: logger.EventRateLimitExceeded,
			SourceIP:  clientIP,
			RequestID: reqID,
			Endpoint:  "POST /api/v1/auth/login",
			Outcome:   "BLOCKED",
			Reason:    "LOGIN_RATE_LIMIT_" + strings.ToUpper(scope),
		})
		return AuthResponse{}, SessionTokens{}, err
	}

	if email == "" || req.Password == "" {
		if s.rateLimiter.RecordLoginFailure(clientIP, email) {
			logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
				EventType: logger.EventSuspiciousAuthActivity,
				SourceIP:  clientIP,
				RequestID: reqID,
				Endpoint:  "POST /api/v1/auth/login",
				Outcome:   "BLOCKED",
				Reason:    "LOGIN_COOLDOWN_TRIGGERED",
			})
		}
		logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
			EventType: logger.EventLoginFailed,
			SourceIP:  clientIP,
			RequestID: reqID,
			Endpoint:  "POST /api/v1/auth/login",
			Outcome:   "FAILURE",
			Reason:    "MISSING_CREDENTIALS",
		})
		return AuthResponse{}, SessionTokens{}, apperrors.ValidationError("Email and password are required")
	}

	user, err := s.queries.GetUserByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			if s.rateLimiter.RecordLoginFailure(clientIP, email) {
				logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
					EventType: logger.EventSuspiciousAuthActivity,
					SourceIP:  clientIP,
					RequestID: reqID,
					Endpoint:  "POST /api/v1/auth/login",
					Outcome:   "BLOCKED",
					Reason:    "LOGIN_COOLDOWN_TRIGGERED",
				})
			}
			logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
				EventType: logger.EventLoginFailed,
				SourceIP:  clientIP,
				RequestID: reqID,
				Endpoint:  "POST /api/v1/auth/login",
				Outcome:   "FAILURE",
				Reason:    "INVALID_CREDENTIALS",
			})
			return AuthResponse{}, SessionTokens{}, apperrors.New(401, "UNAUTHORIZED", "Invalid email or password")
		}
		return AuthResponse{}, SessionTokens{}, apperrors.InternalError(err)
	}

	if user.Status != "ACTIVE" {
		if s.rateLimiter.RecordLoginFailure(clientIP, email) {
			logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
				EventType:   logger.EventSuspiciousAuthActivity,
				ActorUserID: user.ID,
				SourceIP:    clientIP,
				RequestID:   reqID,
				Endpoint:    "POST /api/v1/auth/login",
				Outcome:     "BLOCKED",
				Reason:      "LOGIN_COOLDOWN_TRIGGERED",
			})
		}
		logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
			EventType:   logger.EventLoginFailed,
			ActorUserID: user.ID,
			SourceIP:    clientIP,
			RequestID:   reqID,
			Endpoint:    "POST /api/v1/auth/login",
			Outcome:     "FAILURE",
			Reason:      "USER_INACTIVE",
		})
		return AuthResponse{}, SessionTokens{}, apperrors.New(401, "UNAUTHORIZED", "Invalid email or password")
	}

	ok, err := security.VerifyPassword(req.Password, user.PasswordHash)
	if err != nil || !ok {
		if s.rateLimiter.RecordLoginFailure(clientIP, email) {
			logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
				EventType:   logger.EventSuspiciousAuthActivity,
				ActorUserID: user.ID,
				SourceIP:    clientIP,
				RequestID:   reqID,
				Endpoint:    "POST /api/v1/auth/login",
				Outcome:     "BLOCKED",
				Reason:      "LOGIN_COOLDOWN_TRIGGERED",
			})
		}
		logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
			EventType:   logger.EventLoginFailed,
			ActorUserID: user.ID,
			SourceIP:    clientIP,
			RequestID:   reqID,
			Endpoint:    "POST /api/v1/auth/login",
			Outcome:     "FAILURE",
			Reason:      "INVALID_CREDENTIALS",
		})
		return AuthResponse{}, SessionTokens{}, apperrors.New(401, "UNAUTHORIZED", "Invalid email or password")
	}

	s.rateLimiter.ResetLogin(clientIP, email)

	rawToken, err := security.GenerateRandomToken(32)
	if err != nil {
		return AuthResponse{}, SessionTokens{}, apperrors.InternalError(err)
	}
	csrfToken, err := security.GenerateRandomToken(32)
	if err != nil {
		return AuthResponse{}, SessionTokens{}, apperrors.InternalError(err)
	}

	now := time.Now().UTC()
	expiresAt := now.Add(s.sessionTTL)
	sessionID := uuid.NewString()

	if err := s.queries.CreateSession(ctx, db.CreateSessionParams{
		ID:        sessionID,
		UserID:    user.ID,
		TokenHash: security.HashToken(rawToken),
		ExpiresAt: expiresAt,
		CreatedAt: now,
	}); err != nil {
		return AuthResponse{}, SessionTokens{}, apperrors.InternalError(err)
	}

	businesses, err := s.queries.ListUserBusinesses(ctx, user.ID)
	if err != nil {
		return AuthResponse{}, SessionTokens{}, apperrors.InternalError(err)
	}

	activeBizID := ""
	if len(businesses) > 0 {
		activeBizID = businesses[0].ID
	}

	logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
		EventType:   logger.EventLoginSuccess,
		ActorUserID: user.ID,
		BusinessID:  activeBizID,
		SourceIP:    clientIP,
		RequestID:   reqID,
		Endpoint:    "POST /api/v1/auth/login",
		Outcome:     "SUCCESS",
	})

	return AuthResponse{
			User:             toUserDTO(user),
			ActiveBusinessID: activeBizID,
			CSRFToken:        csrfToken,
		}, SessionTokens{
			RawSessionToken: rawToken,
			CSRFToken:       csrfToken,
			ExpiresAt:       expiresAt,
		}, nil
}

func (s *service) Logout(ctx context.Context, sessionID string) error {
	if sessionID == "" {
		return nil
	}
	now := time.Now().UTC()
	if err := s.queries.RevokeSessionByID(ctx, db.RevokeSessionByIDParams{
		RevokedAt: sql.NullTime{Time: now, Valid: true},
		ID:        sessionID,
	}); err != nil {
		return apperrors.InternalError(err)
	}
	return nil
}

func (s *service) Me(ctx context.Context, userID, requestedBusinessID string) (MeResponse, error) {
	user, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return MeResponse{}, apperrors.New(401, "UNAUTHORIZED", "User not found")
		}
		return MeResponse{}, apperrors.InternalError(err)
	}

	rows, err := s.queries.ListUserBusinesses(ctx, userID)
	if err != nil {
		return MeResponse{}, apperrors.InternalError(err)
	}

	businesses := make([]BusinessSummaryDTO, 0, len(rows))
	for _, r := range rows {
		bizModel := "RETAIL"
		var enableConsign, enableBatch, autoDrawer bool
		_ = s.db.QueryRowContext(ctx,
			`SELECT business_model, enable_consignment, enable_batch_expiry, auto_open_cash_drawer FROM businesses WHERE id = ?`,
			r.ID,
		).Scan(&bizModel, &enableConsign, &enableBatch, &autoDrawer)

		businesses = append(businesses, BusinessSummaryDTO{
			ID:                 r.ID,
			TenantID:           r.TenantID,
			Name:               r.Name,
			Category:           r.Category.String,
			BusinessModel:      bizModel,
			EnableConsignment:  enableConsign,
			EnableBatchExpiry:  enableBatch,
			AutoOpenCashDrawer: autoDrawer,
			Currency:           r.Currency,
			Timezone:           r.Timezone,
			TaxPercentage:      r.TaxPercentage,
			Role:               r.RoleName,
			PrimaryStoreID:     r.PrimaryStoreID.String,
			PrimaryStoreName:   r.PrimaryStoreName.String,
		})
	}

	activeBizID := ""
	activeRole := ""
	var activePerms []string

	if len(businesses) > 0 {
		targetID := businesses[0].ID
		if requestedBusinessID != "" {
			for _, b := range businesses {
				if b.ID == requestedBusinessID {
					targetID = b.ID
					break
				}
			}
		}

		membership, err := s.queries.GetActiveMembership(ctx, db.GetActiveMembershipParams{
			BusinessID: targetID,
			UserID:     userID,
		})
		if err == nil {
			activeBizID = targetID
			activeRole = membership.RoleName
			perms, pErr := s.queries.ListPermissionsByMembershipID(ctx, membership.ID)
			if pErr == nil {
				permMap := make(map[string]bool, len(perms))
				for _, p := range perms {
					permMap[p] = true
				}
				_ = authorization.ApplyPermissionOverrides(ctx, s.db, membership.ID, permMap)
				activePerms = make([]string, 0, len(permMap))
				for p := range permMap {
					activePerms = append(activePerms, p)
				}
			}
		}
	}

	return MeResponse{
		User:              toUserDTO(user),
		Businesses:        businesses,
		ActiveBusinessID:  activeBizID,
		ActiveRole:        activeRole,
		ActivePermissions: activePerms,
	}, nil
}

func (s *service) UpdateProfile(ctx context.Context, userID string, req UpdateProfileRequest) (UserDTO, error) {
	name := strings.TrimSpace(req.Name)
	if len(name) < 2 || len(name) > 120 {
		return UserDTO{}, apperrors.ValidationError("Validation failed", apperrors.FieldError{
			Field:   "name",
			Message: "Name must be between 2 and 120 characters",
		})
	}

	var avatar sql.NullString
	if req.AvatarURL != nil && strings.TrimSpace(*req.AvatarURL) != "" {
		avatar = sql.NullString{String: strings.TrimSpace(*req.AvatarURL), Valid: true}
	}

	if err := s.queries.UpdateUserProfile(ctx, db.UpdateUserProfileParams{
		Name:      name,
		AvatarUrl: avatar,
		UpdatedAt: time.Now().UTC(),
		ID:        userID,
	}); err != nil {
		return UserDTO{}, apperrors.InternalError(err)
	}

	user, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		return UserDTO{}, apperrors.InternalError(err)
	}
	return toUserDTO(user), nil
}

func (s *service) ChangePassword(ctx context.Context, userID, sessionID string, req ChangePasswordRequest, clientIP string) error {
	rateKey := "chpwd:" + userID
	reqID := middleware.GetRequestID(ctx)
	if err := s.rateLimiter.Check(rateKey); err != nil {
		logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
			EventType:   logger.EventRateLimitExceeded,
			ActorUserID: userID,
			SourceIP:    clientIP,
			RequestID:   reqID,
			Endpoint:    "POST /api/v1/auth/change-password",
			Outcome:     "BLOCKED",
			Reason:      "CHANGE_PASSWORD_RATE_LIMIT",
		})
		return err
	}

	var details []apperrors.FieldError
	if req.OldPassword == "" {
		details = append(details, apperrors.FieldError{Field: "old_password", Message: "Current password is required"})
	}
	if len(req.NewPassword) < 8 {
		details = append(details, apperrors.FieldError{Field: "new_password", Message: "New password must be at least 8 characters"})
	}
	if req.NewPassword != req.NewPasswordConfirmation {
		details = append(details, apperrors.FieldError{Field: "new_password_confirmation", Message: "Password confirmation does not match"})
	}
	if len(details) > 0 {
		return apperrors.ValidationError("Validation failed", details...)
	}

	user, err := s.queries.GetUserByID(ctx, userID)
	if err != nil {
		return apperrors.InternalError(err)
	}

	ok, err := security.VerifyPassword(req.OldPassword, user.PasswordHash)
	if err != nil || !ok {
		s.rateLimiter.RecordFailure(rateKey)
		logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
			EventType:   logger.EventLoginFailed,
			ActorUserID: userID,
			SourceIP:    clientIP,
			RequestID:   reqID,
			Endpoint:    "POST /api/v1/auth/change-password",
			Outcome:     "FAILURE",
			Reason:      "INVALID_CURRENT_PASSWORD",
		})
		return apperrors.ValidationError("Current password is incorrect", apperrors.FieldError{
			Field:   "old_password",
			Message: "Current password is incorrect",
		})
	}
	s.rateLimiter.Reset(rateKey)

	newHash, err := security.HashPassword(req.NewPassword)
	if err != nil {
		return apperrors.InternalError(err)
	}

	now := time.Now().UTC()
	businesses, err := s.queries.ListUserBusinesses(ctx, userID)
	if err != nil {
		return apperrors.InternalError(err)
	}

	return database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		qtx := db.New(tx)
		if err := qtx.UpdateUserPassword(ctx, db.UpdateUserPasswordParams{
			PasswordHash:       newHash,
			MustChangePassword: false,
			UpdatedAt:          now,
			ID:                 userID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := qtx.RevokeOtherUserSessions(ctx, db.RevokeOtherUserSessionsParams{
			RevokedAt: sql.NullTime{Time: now, Valid: true},
			UserID:    userID,
			ID:        sessionID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		for _, b := range businesses {
			_ = s.auditSvc.Record(ctx, tx, audit.Entry{
				BusinessID: b.ID,
				UserID:     userID,
				Action:     "PASSWORD_CHANGED",
				EntityType: "user",
				EntityID:   userID,
				IPAddress:  clientIP,
			})
		}
		logger.LogSecurityEvent(ctx, nil, logger.SecurityEvent{
			EventType:   logger.EventPasswordChange,
			ActorUserID: userID,
			SourceIP:    clientIP,
			RequestID:   reqID,
			Endpoint:    "POST /api/v1/auth/change-password",
			Outcome:     "SUCCESS",
		})
		return nil
	})
}

func validateRegister(req RegisterRequest, email string) error {
	var details []apperrors.FieldError
	if len(strings.TrimSpace(req.Name)) < 2 {
		details = append(details, apperrors.FieldError{Field: "name", Message: "Name must be at least 2 characters"})
	}
	if _, err := mail.ParseAddress(email); err != nil || email == "" {
		details = append(details, apperrors.FieldError{Field: "email", Message: "Valid email is required"})
	}
	if len(req.Password) < 8 {
		details = append(details, apperrors.FieldError{Field: "password", Message: "Password must be at least 8 characters"})
	}
	if req.Password != req.PasswordConfirmation {
		details = append(details, apperrors.FieldError{Field: "password_confirmation", Message: "Password confirmation does not match"})
	}
	if len(strings.TrimSpace(req.BusinessName)) < 2 {
		details = append(details, apperrors.FieldError{Field: "business_name", Message: "Business name must be at least 2 characters"})
	}
	if strings.TrimSpace(req.BusinessCategory) == "" {
		details = append(details, apperrors.FieldError{Field: "business_category", Message: "Business category is required"})
	}
	if len(details) > 0 {
		return apperrors.ValidationError("Validation failed", details...)
	}
	return nil
}

func normalizeEmail(email string) string {
	return strings.ToLower(strings.TrimSpace(email))
}

func nullStr(s string) sql.NullString {
	trimmed := strings.TrimSpace(s)
	return sql.NullString{String: trimmed, Valid: trimmed != ""}
}

func toUserDTO(u db.User) UserDTO {
	var avatar *string
	if u.AvatarUrl.Valid {
		v := u.AvatarUrl.String
		avatar = &v
	}
	return UserDTO{
		ID:                 u.ID,
		Name:               u.Name,
		Email:              u.Email,
		AvatarURL:          avatar,
		Status:             u.Status,
		MustChangePassword: u.MustChangePassword,
	}
}

func isDuplicateKeyError(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
}
