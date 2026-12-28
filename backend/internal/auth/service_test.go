package auth

import (
	"context"
	"database/sql"
	"testing"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
	"business-management-saas/backend/pkg/middleware"
)

func TestValidateRegister_TableDriven(t *testing.T) {
	tests := []struct {
		name      string
		req       RegisterRequest
		wantErr   bool
		wantField string
	}{
		{
			name: "valid registration payload",
			req: RegisterRequest{
				Name:                 "Andi Pratama",
				Email:                "andi@example.com",
				Password:             "Password123!",
				PasswordConfirmation: "Password123!",
				BusinessName:         "Toko Sejahtera",
				BusinessCategory:     "Retail",
			},
			wantErr: false,
		},
		{
			name: "empty or short name",
			req: RegisterRequest{
				Name:                 "A",
				Email:                "andi@example.com",
				Password:             "Password123!",
				PasswordConfirmation: "Password123!",
				BusinessName:         "Toko Sejahtera",
				BusinessCategory:     "Retail",
			},
			wantErr:   true,
			wantField: "name",
		},
		{
			name: "invalid email format",
			req: RegisterRequest{
				Name:                 "Andi Pratama",
				Email:                "not-an-email",
				Password:             "Password123!",
				PasswordConfirmation: "Password123!",
				BusinessName:         "Toko Sejahtera",
				BusinessCategory:     "Retail",
			},
			wantErr:   true,
			wantField: "email",
		},
		{
			name: "password too short",
			req: RegisterRequest{
				Name:                 "Andi Pratama",
				Email:                "andi@example.com",
				Password:             "1234567",
				PasswordConfirmation: "1234567",
				BusinessName:         "Toko Sejahtera",
				BusinessCategory:     "Retail",
			},
			wantErr:   true,
			wantField: "password",
		},
		{
			name: "password confirmation mismatch",
			req: RegisterRequest{
				Name:                 "Andi Pratama",
				Email:                "andi@example.com",
				Password:             "Password123!",
				PasswordConfirmation: "Different123!",
				BusinessName:         "Toko Sejahtera",
				BusinessCategory:     "Retail",
			},
			wantErr:   true,
			wantField: "password_confirmation",
		},
		{
			name: "missing business name",
			req: RegisterRequest{
				Name:                 "Andi Pratama",
				Email:                "andi@example.com",
				Password:             "Password123!",
				PasswordConfirmation: "Password123!",
				BusinessName:         " ",
				BusinessCategory:     "Retail",
			},
			wantErr:   true,
			wantField: "business_name",
		},
		{
			name: "missing business category",
			req: RegisterRequest{
				Name:                 "Andi Pratama",
				Email:                "andi@example.com",
				Password:             "Password123!",
				PasswordConfirmation: "Password123!",
				BusinessName:         "Toko Sejahtera",
				BusinessCategory:     "",
			},
			wantErr:   true,
			wantField: "business_category",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			err := validateRegister(tc.req, normalizeEmail(tc.req.Email))
			if !tc.wantErr {
				require.NoError(t, err)
				return
			}
			require.Error(t, err)
			appErr, ok := apperrors.AsAppError(err)
			require.True(t, ok)
			assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
			require.NotEmpty(t, appErr.Details)
			assert.Equal(t, tc.wantField, appErr.Details[0].Field)
		})
	}
}

func TestService_RegisterAndChangePassword_ValidationWithoutDB(t *testing.T) {
	rl := middleware.NewAuthRateLimiter(5, time.Minute)
	svc := NewService(nil, 24*time.Hour, rl, nil)

	t.Run("Register rejects invalid tax percentage", func(t *testing.T) {
		_, _, err := svc.Register(context.Background(), RegisterRequest{
			Name:                 "Andi Pratama",
			Email:                "andi@example.com",
			Password:             "Password123!",
			PasswordConfirmation: "Password123!",
			BusinessName:         "Toko Sejahtera",
			BusinessCategory:     "Retail",
			TaxPercentage:        "150",
		}, "127.0.0.1")
		require.Error(t, err)
		appErr, ok := apperrors.AsAppError(err)
		require.True(t, ok)
		assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
		assert.Equal(t, "tax_percentage", appErr.Details[0].Field)
	})

	t.Run("ChangePassword validates old password, min length, and confirmation", func(t *testing.T) {
		err := svc.ChangePassword(context.Background(), "u1", "s1", ChangePasswordRequest{
			OldPassword:             "",
			NewPassword:             "short",
			NewPasswordConfirmation: "mismatch",
		}, "127.0.0.1")
		require.Error(t, err)
		appErr, ok := apperrors.AsAppError(err)
		require.True(t, ok)
		assert.Equal(t, "VALIDATION_ERROR", appErr.Code)
		assert.Len(t, appErr.Details, 3)
	})
}

func TestAuthHelpers(t *testing.T) {
	assert.Equal(t, "user@example.com", normalizeEmail("  USER@Example.COM "))
	assert.Equal(t, sql.NullString{String: "abc", Valid: true}, nullStr("  abc  "))
	assert.Equal(t, sql.NullString{String: "", Valid: false}, nullStr("   "))

	dto := toUserDTO(db.User{
		ID:                 "u1",
		Name:               "Budi",
		Email:              "budi@example.com",
		AvatarUrl:          sql.NullString{String: "https://cdn.example.com/a.png", Valid: true},
		Status:             "ACTIVE",
		MustChangePassword: true,
	})
	require.NotNil(t, dto.AvatarURL)
	assert.Equal(t, "https://cdn.example.com/a.png", *dto.AvatarURL)
	assert.True(t, dto.MustChangePassword)

	assert.True(t, isDuplicateKeyError(&mysql.MySQLError{Number: 1062}))
	assert.False(t, isDuplicateKeyError(&mysql.MySQLError{Number: 1452}))
}
