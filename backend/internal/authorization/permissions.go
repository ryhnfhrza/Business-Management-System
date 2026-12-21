package authorization

import (
	"context"
	"database/sql"
	"fmt"
	"time"

	"github.com/google/uuid"

	"business-management-saas/backend/pkg/database/db"
)

const (
	RoleOwner        = "OWNER"
	RoleCashier      = "CASHIER"
	RoleWarehouse    = "WAREHOUSE"
	RoleFinance      = "FINANCE"
	RoleStoreManager = "STORE_MANAGER"
)

// CashierPermissions defines the exact permissions granted to the CASHIER role.
var CashierPermissions = map[string]bool{
	"business.view":        true,
	"store.view":           true,
	"product.view":         true,
	"inventory.view":       true,
	"pos.create":           true,
	"transaction.view_own": true,
	"customer.view":        true,
	"customer.create":      true,
	"shift.manage":         true,
	"promo.view":           true,
}

// WarehousePermissions defines permissions for stock/inventory & purchasing staff.
var WarehousePermissions = map[string]bool{
	"business.view":       true,
	"store.view":          true,
	"product.view":        true,
	"product.create":      true,
	"product.update":      true,
	"inventory.view":      true,
	"inventory.stock_in":  true,
	"inventory.stock_out": true,
	"inventory.adjust":    true,
	"supplier.view":       true,
	"purchase.view":       true,
	"purchase.create":     true,
	"purchase.receive":    true,
	"transfer.view":       true,
	"transfer.create":     true,
	"transfer.manage":     true,
	"batch.view":          true,
	"batch.manage":        true,
}

// FinancePermissions defines permissions for finance & accounting staff.
var FinancePermissions = map[string]bool{
	"business.view":        true,
	"store.view":           true,
	"dashboard.view":       true,
	"report.view":          true,
	"finance.view":         true,
	"income.create":        true,
	"income.update":        true,
	"income.void":          true,
	"expense.create":       true,
	"expense.update":       true,
	"expense.void":         true,
	"purchase.view":        true,
	"purchase.pay":         true,
	"transaction.view_all": true,
	"audit.view":           true,
	"supplier.view":        true,
	"customer.view":        true,
	"account.view":         true,
	"account.manage":       true,
	"budget.view":          true,
	"budget.manage":        true,
}

// StoreManagerPermissions defines permissions for branch managers.
var StoreManagerPermissions = map[string]bool{
	"business.view":        true,
	"store.view":           true,
	"dashboard.view":       true,
	"report.view":          true,
	"product.view":         true,
	"inventory.view":       true,
	"inventory.stock_in":   true,
	"inventory.stock_out":  true,
	"inventory.adjust":     true,
	"pos.create":           true,
	"transaction.view_own": true,
	"transaction.view_all": true,
	"transaction.void":     true,
	"customer.view":        true,
	"customer.create":      true,
	"customer.update":      true,
	"supplier.view":        true,
	"purchase.view":        true,
	"purchase.create":      true,
	"purchase.receive":     true,
	"transfer.view":        true,
	"transfer.create":      true,
	"transfer.manage":      true,
	"shift.manage":         true,
	"promo.view":           true,
	"budget.view":          true,
	"batch.view":           true,
	"batch.manage":         true,
	"branch_staff.manage":  true,
}

// SeedBusinessRoles creates OWNER (all permissions) and CASHIER (limited permissions) roles for a new business.
// Returns the OWNER role ID.
func SeedBusinessRoles(ctx context.Context, executor db.DBTX, businessID string) (string, error) {
	q := db.New(executor)
	now := time.Now().UTC()

	ownerRoleID := uuid.NewString()

	if err := q.CreateRole(ctx, db.CreateRoleParams{
		ID:          ownerRoleID,
		BusinessID:  businessID,
		Name:        RoleOwner,
		Description: sql.NullString{String: "Pemilik bisnis dengan akses penuh", Valid: true},
		IsSystem:    true,
		CreatedAt:   now,
	}); err != nil {
		return "", fmt.Errorf("create owner role: %w", err)
	}

	roleSpecs := []struct {
		ID    string
		Name  string
		Desc  string
		Perms map[string]bool
	}{
		{uuid.NewString(), RoleCashier, "Kasir dengan akses operasional terbatas", CashierPermissions},
		{uuid.NewString(), RoleWarehouse, "Pengamat & admin stok gudang (inventori, pembelian, transfer stok)", WarehousePermissions},
		{uuid.NewString(), RoleFinance, "Manajemen keuangan (pemasukan, pengeluaran, laporan & ekspor keuangan)", FinancePermissions},
		{uuid.NewString(), RoleStoreManager, "Kepala cabang (operasional cabang, void transaksi, stok, dan laporan cabang)", StoreManagerPermissions},
	}

	for _, rs := range roleSpecs {
		if err := q.CreateRole(ctx, db.CreateRoleParams{
			ID:          rs.ID,
			BusinessID:  businessID,
			Name:        rs.Name,
			Description: sql.NullString{String: rs.Desc, Valid: true},
			IsSystem:    true,
			CreatedAt:   now,
		}); err != nil {
			return "", fmt.Errorf("create role %s: %w", rs.Name, err)
		}
	}

	perms, err := q.ListAllPermissions(ctx)
	if err != nil {
		return "", fmt.Errorf("list permissions: %w", err)
	}

	for _, p := range perms {
		if err := q.AssignPermissionToRole(ctx, db.AssignPermissionToRoleParams{
			RoleID:       ownerRoleID,
			PermissionID: p.ID,
		}); err != nil {
			return "", fmt.Errorf("assign permission %s to owner: %w", p.Code, err)
		}

		for _, rs := range roleSpecs {
			if rs.Perms[p.Code] {
				if err := q.AssignPermissionToRole(ctx, db.AssignPermissionToRoleParams{
					RoleID:       rs.ID,
					PermissionID: p.ID,
				}); err != nil {
					return "", fmt.Errorf("assign permission %s to %s: %w", p.Code, rs.Name, err)
				}
			}
		}
	}

	return ownerRoleID, nil
}

// SeedDefaultPaymentMethods seeds the 6 standard manual payment methods for a new business.
func SeedDefaultPaymentMethods(ctx context.Context, executor db.DBTX, businessID string) error {
	q := db.New(executor)
	now := time.Now().UTC()
	methods := []struct {
		code string
		name string
	}{
		{"CASH", "Tunai (Cash)"},
		{"QRIS", "QRIS"},
		{"BANK_TRANSFER", "Transfer Bank"},
		{"DEBIT_CARD", "Kartu Debit"},
		{"E_WALLET", "E-Wallet"},
		{"OTHER", "Lainnya"},
	}
	for _, m := range methods {
		if err := q.SeedDefaultPaymentMethod(ctx, db.SeedDefaultPaymentMethodParams{
			ID:         uuid.NewString(),
			BusinessID: businessID,
			Code:       m.code,
			Name:       m.name,
			CreatedAt:  now,
		}); err != nil {
			return fmt.Errorf("seed payment method %s: %w", m.code, err)
		}
	}
	return nil
}

// SeedDefaultFinanceCategories seeds default income and expense categories for a new business.
func SeedDefaultFinanceCategories(ctx context.Context, executor db.DBTX, businessID string) error {
	q := db.New(executor)
	now := time.Now().UTC()

	incomeCats := []string{"Other Income", "Service Income", "Additional Income", "Other"}
	for _, name := range incomeCats {
		if err := q.SeedDefaultIncomeCategory(ctx, db.SeedDefaultIncomeCategoryParams{
			ID:         uuid.NewString(),
			BusinessID: businessID,
			Name:       name,
			CreatedAt:  now,
		}); err != nil {
			return fmt.Errorf("seed income category %s: %w", name, err)
		}
	}

	expenseCats := []string{"Operational", "Salary", "Electricity", "Internet", "Rent", "Transportation", "Marketing", "Maintenance", "Other"}
	for _, name := range expenseCats {
		if err := q.SeedDefaultExpenseCategory(ctx, db.SeedDefaultExpenseCategoryParams{
			ID:         uuid.NewString(),
			BusinessID: businessID,
			Name:       name,
			CreatedAt:  now,
		}); err != nil {
			return fmt.Errorf("seed expense category %s: %w", name, err)
		}
	}
	return nil
}
