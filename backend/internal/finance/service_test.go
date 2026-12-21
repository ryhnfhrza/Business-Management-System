package finance

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	apperrors "business-management-saas/backend/pkg/errors"
)

func TestCreateIncome_Validation(t *testing.T) {
	svc := NewService(nil, nil, nil)

	_, err := svc.CreateIncome(context.Background(), "biz-1", "usr-1", CreateIncomeRequest{
		Amount:      0,
		Description: "Setoran modal",
		IncomeDate:  "2026-12-15",
	}, "127.0.0.1")
	require.Error(t, err)
	appErr, ok := apperrors.AsAppError(err)
	require.True(t, ok)
	assert.Equal(t, "VALIDATION_ERROR", appErr.Code)

	_, err = svc.CreateIncome(context.Background(), "biz-1", "usr-1", CreateIncomeRequest{
		Amount:      10000,
		Description: "   ",
		IncomeDate:  "2026-12-15",
	}, "127.0.0.1")
	require.Error(t, err)

	_, err = svc.CreateIncome(context.Background(), "biz-1", "usr-1", CreateIncomeRequest{
		Amount:      10000,
		Description: "Valid",
		IncomeDate:  "15-12-2026",
	}, "127.0.0.1")
	require.Error(t, err)
}

func TestCreateExpense_Validation(t *testing.T) {
	svc := NewService(nil, nil, nil)

	_, err := svc.CreateExpense(context.Background(), "biz-1", "usr-1", CreateExpenseRequest{
		CategoryID:  "",
		Amount:      10000,
		Description: "Beli plastik",
		ExpenseDate: "2026-12-15",
	}, "127.0.0.1")
	require.Error(t, err)

	_, err = svc.CreateExpense(context.Background(), "biz-1", "usr-1", CreateExpenseRequest{
		CategoryID:  "cat-1",
		Amount:      -500,
		Description: "Beli plastik",
		ExpenseDate: "2026-12-15",
	}, "127.0.0.1")
	require.Error(t, err)
}
