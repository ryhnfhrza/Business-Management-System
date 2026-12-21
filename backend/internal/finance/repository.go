package finance

import (
	"context"
	"database/sql"

	"business-management-saas/backend/pkg/database/db"
)

// Repository defines database operations for incomes, expenses, and finance categories.
type Repository interface {
	GetBusinessByID(ctx context.Context, executor db.DBTX, businessID string) (db.Business, error)
	UpsertDocumentCounter(ctx context.Context, executor db.DBTX, params db.UpsertDocumentCounterParams) error
	GetDocumentCounterForUpdate(ctx context.Context, executor db.DBTX, params db.GetDocumentCounterForUpdateParams) (int32, error)

	ListIncomeCategories(ctx context.Context, businessID string) ([]db.IncomeCategory, error)
	GetIncomeCategoryByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.IncomeCategory, error)
	CreateIncomeCategory(ctx context.Context, executor db.DBTX, params db.CreateIncomeCategoryParams) error
	UpdateIncomeCategory(ctx context.Context, executor db.DBTX, params db.UpdateIncomeCategoryParams) error

	ListExpenseCategories(ctx context.Context, businessID string) ([]db.ExpenseCategory, error)
	GetExpenseCategoryByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.ExpenseCategory, error)
	CreateExpenseCategory(ctx context.Context, executor db.DBTX, params db.CreateExpenseCategoryParams) error
	UpdateExpenseCategory(ctx context.Context, executor db.DBTX, params db.UpdateExpenseCategoryParams) error

	CreateIncome(ctx context.Context, executor db.DBTX, params db.CreateIncomeParams) error
	GetIncomeByID(ctx context.Context, id, businessID string) (db.GetIncomeByIDRow, error)
	ListIncomes(ctx context.Context, params db.ListIncomesParams) ([]db.ListIncomesRow, error)
	CountIncomes(ctx context.Context, params db.CountIncomesParams) (int64, error)
	UpdateIncome(ctx context.Context, executor db.DBTX, params db.UpdateIncomeParams) error
	VoidIncome(ctx context.Context, executor db.DBTX, updatedAt interface{}, id, businessID string) error

	CreateExpense(ctx context.Context, executor db.DBTX, params db.CreateExpenseParams) error
	GetExpenseByID(ctx context.Context, id, businessID string) (db.GetExpenseByIDRow, error)
	ListExpenses(ctx context.Context, params db.ListExpensesParams) ([]db.ListExpensesRow, error)
	CountExpenses(ctx context.Context, params db.CountExpensesParams) (int64, error)
	UpdateExpense(ctx context.Context, executor db.DBTX, params db.UpdateExpenseParams) error
	VoidExpense(ctx context.Context, executor db.DBTX, updatedAt interface{}, id, businessID string) error
}

type mysqlRepository struct {
	queries *db.Queries
}

// NewRepository creates a new MySQL-backed finance repository.
func NewRepository(sqlDB *sql.DB) Repository {
	return &mysqlRepository{queries: db.New(sqlDB)}
}

func (r *mysqlRepository) q(executor db.DBTX) *db.Queries {
	if executor != nil {
		return db.New(executor)
	}
	return r.queries
}

func (r *mysqlRepository) GetBusinessByID(ctx context.Context, executor db.DBTX, businessID string) (db.Business, error) {
	return r.q(executor).GetBusinessByID(ctx, businessID)
}

func (r *mysqlRepository) UpsertDocumentCounter(ctx context.Context, executor db.DBTX, params db.UpsertDocumentCounterParams) error {
	return r.q(executor).UpsertDocumentCounter(ctx, params)
}

func (r *mysqlRepository) GetDocumentCounterForUpdate(ctx context.Context, executor db.DBTX, params db.GetDocumentCounterForUpdateParams) (int32, error) {
	return r.q(executor).GetDocumentCounterForUpdate(ctx, params)
}

func (r *mysqlRepository) ListIncomeCategories(ctx context.Context, businessID string) ([]db.IncomeCategory, error) {
	return r.queries.ListIncomeCategories(ctx, businessID)
}

func (r *mysqlRepository) GetIncomeCategoryByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.IncomeCategory, error) {
	return r.q(executor).GetIncomeCategoryByID(ctx, db.GetIncomeCategoryByIDParams{ID: id, BusinessID: businessID})
}

func (r *mysqlRepository) CreateIncomeCategory(ctx context.Context, executor db.DBTX, params db.CreateIncomeCategoryParams) error {
	return r.q(executor).CreateIncomeCategory(ctx, params)
}

func (r *mysqlRepository) UpdateIncomeCategory(ctx context.Context, executor db.DBTX, params db.UpdateIncomeCategoryParams) error {
	return r.q(executor).UpdateIncomeCategory(ctx, params)
}

func (r *mysqlRepository) ListExpenseCategories(ctx context.Context, businessID string) ([]db.ExpenseCategory, error) {
	return r.queries.ListExpenseCategories(ctx, businessID)
}

func (r *mysqlRepository) GetExpenseCategoryByID(ctx context.Context, executor db.DBTX, id, businessID string) (db.ExpenseCategory, error) {
	return r.q(executor).GetExpenseCategoryByID(ctx, db.GetExpenseCategoryByIDParams{ID: id, BusinessID: businessID})
}

func (r *mysqlRepository) CreateExpenseCategory(ctx context.Context, executor db.DBTX, params db.CreateExpenseCategoryParams) error {
	return r.q(executor).CreateExpenseCategory(ctx, params)
}

func (r *mysqlRepository) UpdateExpenseCategory(ctx context.Context, executor db.DBTX, params db.UpdateExpenseCategoryParams) error {
	return r.q(executor).UpdateExpenseCategory(ctx, params)
}

func (r *mysqlRepository) CreateIncome(ctx context.Context, executor db.DBTX, params db.CreateIncomeParams) error {
	return r.q(executor).CreateIncome(ctx, params)
}

func (r *mysqlRepository) GetIncomeByID(ctx context.Context, id, businessID string) (db.GetIncomeByIDRow, error) {
	return r.queries.GetIncomeByID(ctx, db.GetIncomeByIDParams{ID: id, BusinessID: businessID})
}

func (r *mysqlRepository) ListIncomes(ctx context.Context, params db.ListIncomesParams) ([]db.ListIncomesRow, error) {
	return r.queries.ListIncomes(ctx, params)
}

func (r *mysqlRepository) CountIncomes(ctx context.Context, params db.CountIncomesParams) (int64, error) {
	return r.queries.CountIncomes(ctx, params)
}

func (r *mysqlRepository) UpdateIncome(ctx context.Context, executor db.DBTX, params db.UpdateIncomeParams) error {
	return r.q(executor).UpdateIncome(ctx, params)
}

func (r *mysqlRepository) VoidIncome(ctx context.Context, executor db.DBTX, updatedAt interface{}, id, businessID string) error {
	t, _ := updatedAt.(db.VoidIncomeParams)
	if t.ID != "" {
		return r.q(executor).VoidIncome(ctx, t)
	}
	return nil
}

func (r *mysqlRepository) CreateExpense(ctx context.Context, executor db.DBTX, params db.CreateExpenseParams) error {
	return r.q(executor).CreateExpense(ctx, params)
}

func (r *mysqlRepository) GetExpenseByID(ctx context.Context, id, businessID string) (db.GetExpenseByIDRow, error) {
	return r.queries.GetExpenseByID(ctx, db.GetExpenseByIDParams{ID: id, BusinessID: businessID})
}

func (r *mysqlRepository) ListExpenses(ctx context.Context, params db.ListExpensesParams) ([]db.ListExpensesRow, error) {
	return r.queries.ListExpenses(ctx, params)
}

func (r *mysqlRepository) CountExpenses(ctx context.Context, params db.CountExpensesParams) (int64, error) {
	return r.queries.CountExpenses(ctx, params)
}

func (r *mysqlRepository) UpdateExpense(ctx context.Context, executor db.DBTX, params db.UpdateExpenseParams) error {
	return r.q(executor).UpdateExpense(ctx, params)
}

func (r *mysqlRepository) VoidExpense(ctx context.Context, executor db.DBTX, updatedAt interface{}, id, businessID string) error {
	t, _ := updatedAt.(db.VoidExpenseParams)
	if t.ID != "" {
		return r.q(executor).VoidExpense(ctx, t)
	}
	return nil
}
