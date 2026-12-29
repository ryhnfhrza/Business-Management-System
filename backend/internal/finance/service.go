package finance

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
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

// Service handles manual income, expense, and category business logic.
type Service interface {
	ListIncomeCategories(ctx context.Context, businessID string) ([]CategoryDTO, error)
	CreateIncomeCategory(ctx context.Context, businessID string, req CreateCategoryRequest) (CategoryDTO, error)
	UpdateIncomeCategory(ctx context.Context, businessID, id string, req UpdateCategoryRequest) (CategoryDTO, error)

	ListExpenseCategories(ctx context.Context, businessID string) ([]CategoryDTO, error)
	CreateExpenseCategory(ctx context.Context, businessID string, req CreateCategoryRequest) (CategoryDTO, error)
	UpdateExpenseCategory(ctx context.Context, businessID, id string, req UpdateCategoryRequest) (CategoryDTO, error)

	CreateIncome(ctx context.Context, businessID, userID string, req CreateIncomeRequest, clientIP string) (IncomeDTO, error)
	GetIncome(ctx context.Context, businessID, id string) (IncomeDTO, error)
	ListIncomes(ctx context.Context, businessID string, query ListQuery) ([]IncomeDTO, int64, error)
	UpdateIncome(ctx context.Context, businessID, userID, id string, req UpdateIncomeRequest, clientIP string) (IncomeDTO, error)
	VoidIncome(ctx context.Context, businessID, userID, id, clientIP string) (IncomeDTO, error)

	CreateExpense(ctx context.Context, businessID, userID string, req CreateExpenseRequest, clientIP string) (ExpenseDTO, error)
	GetExpense(ctx context.Context, businessID, id string) (ExpenseDTO, error)
	ListExpenses(ctx context.Context, businessID string, query ListQuery) ([]ExpenseDTO, int64, error)
	UpdateExpense(ctx context.Context, businessID, userID, id string, req UpdateExpenseRequest, clientIP string) (ExpenseDTO, error)
	VoidExpense(ctx context.Context, businessID, userID, id, clientIP string) (ExpenseDTO, error)
}

type service struct {
	sqlDB    *sql.DB
	repo     Repository
	auditSvc audit.Service
}

// NewService creates a new finance Service.
func NewService(sqlDB *sql.DB, repo Repository, auditSvc audit.Service) Service {
	return &service{sqlDB: sqlDB, repo: repo, auditSvc: auditSvc}
}

func (s *service) ListIncomeCategories(ctx context.Context, businessID string) ([]CategoryDTO, error) {
	rows, err := s.repo.ListIncomeCategories(ctx, businessID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	res := make([]CategoryDTO, 0, len(rows))
	for _, r := range rows {
		res = append(res, CategoryDTO{ID: r.ID, BusinessID: r.BusinessID, Name: r.Name, Status: r.Status, CreatedAt: r.CreatedAt})
	}
	return res, nil
}

func (s *service) CreateIncomeCategory(ctx context.Context, businessID string, req CreateCategoryRequest) (CategoryDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 100 {
		return CategoryDTO{}, apperrors.ValidationError("Category name is required (max 100 chars)")
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	if err := s.repo.CreateIncomeCategory(ctx, nil, db.CreateIncomeCategoryParams{
		ID: id, BusinessID: businessID, Name: name, CreatedAt: now,
	}); err != nil {
		if isDupKey(err) {
			return CategoryDTO{}, apperrors.New(409, "DUPLICATE_RESOURCE", "Income category already exists")
		}
		return CategoryDTO{}, apperrors.InternalError(err)
	}
	return CategoryDTO{ID: id, BusinessID: businessID, Name: name, Status: "ACTIVE", CreatedAt: now}, nil
}

func (s *service) UpdateIncomeCategory(ctx context.Context, businessID, id string, req UpdateCategoryRequest) (CategoryDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 100 {
		return CategoryDTO{}, apperrors.ValidationError("Category name is required (max 100 chars)")
	}
	cat, err := s.repo.GetIncomeCategoryByID(ctx, nil, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CategoryDTO{}, apperrors.NotFound("Income category not found")
		}
		return CategoryDTO{}, apperrors.InternalError(err)
	}
	status := normalizeStatus(req.Status, cat.Status)
	if status == "" {
		return CategoryDTO{}, apperrors.ValidationError("Status must be ACTIVE or INACTIVE")
	}
	if err := s.repo.UpdateIncomeCategory(ctx, nil, db.UpdateIncomeCategoryParams{
		Name: name, Status: status, ID: id, BusinessID: businessID,
	}); err != nil {
		if isDupKey(err) {
			return CategoryDTO{}, apperrors.New(409, "DUPLICATE_RESOURCE", "Income category already exists")
		}
		return CategoryDTO{}, apperrors.InternalError(err)
	}
	return CategoryDTO{ID: id, BusinessID: businessID, Name: name, Status: status, CreatedAt: cat.CreatedAt}, nil
}

func (s *service) ListExpenseCategories(ctx context.Context, businessID string) ([]CategoryDTO, error) {
	rows, err := s.repo.ListExpenseCategories(ctx, businessID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	res := make([]CategoryDTO, 0, len(rows))
	for _, r := range rows {
		res = append(res, CategoryDTO{ID: r.ID, BusinessID: r.BusinessID, Name: r.Name, Status: r.Status, CreatedAt: r.CreatedAt})
	}
	return res, nil
}

func (s *service) CreateExpenseCategory(ctx context.Context, businessID string, req CreateCategoryRequest) (CategoryDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 100 {
		return CategoryDTO{}, apperrors.ValidationError("Category name is required (max 100 chars)")
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	if err := s.repo.CreateExpenseCategory(ctx, nil, db.CreateExpenseCategoryParams{
		ID: id, BusinessID: businessID, Name: name, CreatedAt: now,
	}); err != nil {
		if isDupKey(err) {
			return CategoryDTO{}, apperrors.New(409, "DUPLICATE_RESOURCE", "Expense category already exists")
		}
		return CategoryDTO{}, apperrors.InternalError(err)
	}
	return CategoryDTO{ID: id, BusinessID: businessID, Name: name, Status: "ACTIVE", CreatedAt: now}, nil
}

func (s *service) UpdateExpenseCategory(ctx context.Context, businessID, id string, req UpdateCategoryRequest) (CategoryDTO, error) {
	name := strings.TrimSpace(req.Name)
	if name == "" || len(name) > 100 {
		return CategoryDTO{}, apperrors.ValidationError("Category name is required (max 100 chars)")
	}
	cat, err := s.repo.GetExpenseCategoryByID(ctx, nil, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return CategoryDTO{}, apperrors.NotFound("Expense category not found")
		}
		return CategoryDTO{}, apperrors.InternalError(err)
	}
	status := normalizeStatus(req.Status, cat.Status)
	if status == "" {
		return CategoryDTO{}, apperrors.ValidationError("Status must be ACTIVE or INACTIVE")
	}
	if err := s.repo.UpdateExpenseCategory(ctx, nil, db.UpdateExpenseCategoryParams{
		Name: name, Status: status, ID: id, BusinessID: businessID,
	}); err != nil {
		if isDupKey(err) {
			return CategoryDTO{}, apperrors.New(409, "DUPLICATE_RESOURCE", "Expense category already exists")
		}
		return CategoryDTO{}, apperrors.InternalError(err)
	}
	return CategoryDTO{ID: id, BusinessID: businessID, Name: name, Status: status, CreatedAt: cat.CreatedAt}, nil
}

func (s *service) CreateIncome(ctx context.Context, businessID, userID string, req CreateIncomeRequest, clientIP string) (IncomeDTO, error) {
	if req.Amount <= 0 {
		return IncomeDTO{}, apperrors.ValidationError("Amount must be greater than zero")
	}
	if strings.TrimSpace(req.Description) == "" {
		return IncomeDTO{}, apperrors.ValidationError("Description is required")
	}
	incDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.IncomeDate))
	if err != nil {
		return IncomeDTO{}, apperrors.ValidationError("Valid income_date (YYYY-MM-DD) is required")
	}

	storeNull, err := s.resolveWriteStoreID(ctx, businessID, userID, req.StoreID)
	if err != nil {
		return IncomeDTO{}, err
	}

	incomeID := uuid.NewString()
	now := time.Now().UTC()

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		if req.CategoryID != nil && strings.TrimSpace(*req.CategoryID) != "" {
			cat, err := s.repo.GetIncomeCategoryByID(ctx, tx, strings.TrimSpace(*req.CategoryID), businessID)
			if err != nil {
				if errors.Is(err, sql.ErrNoRows) {
					return apperrors.ValidationError("Income category not found in this business")
				}
				return apperrors.InternalError(err)
			}
			if cat.Status != "ACTIVE" {
				return apperrors.ValidationError("Selected income category is inactive")
			}
		}

		incNumber, err := s.nextDocumentNumber(ctx, tx, businessID, "INC", now)
		if err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.CreateIncome(ctx, tx, db.CreateIncomeParams{
			ID:            incomeID,
			BusinessID:    businessID,
			StoreID:       storeNull,
			CategoryID:    nullPtrStr(req.CategoryID),
			IncomeNumber:  incNumber,
			Amount:        req.Amount,
			Description:   nullStr(req.Description),
			IncomeDate:    incDate,
			PaymentMethod: nullPtrStr(req.PaymentMethod),
			CreatedBy:     userID,
			CreatedAt:     now,
			UpdatedAt:     now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.applyCashAccountMutation(
			ctx, tx, businessID, userID, storeNull, req.CashAccountID,
			"incomes", incomeID, "INCOME", "IN", req.Amount,
			"Pemasukan "+incNumber+": "+strings.TrimSpace(req.Description), now,
		); err != nil {
			return err
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "INCOME_CREATED",
			EntityType: "income",
			EntityID:   incomeID,
			NewValue:   map[string]any{"income_number": incNumber, "amount": req.Amount, "income_date": req.IncomeDate},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return IncomeDTO{}, err
	}

	dto, err := s.GetIncome(ctx, businessID, incomeID)
	if err != nil {
		return IncomeDTO{}, err
	}
	if acctID := trimPtr(req.CashAccountID); acctID != "" {
		dto.CashAccountID = &acctID
	}
	return dto, nil
}

func (s *service) GetIncome(ctx context.Context, businessID, id string) (IncomeDTO, error) {
	r, err := s.repo.GetIncomeByID(ctx, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return IncomeDTO{}, apperrors.NotFound("Income not found")
		}
		return IncomeDTO{}, apperrors.InternalError(err)
	}
	if err := s.authorizeRecordStoreAccess(ctx, businessID, r.StoreID); err != nil {
		return IncomeDTO{}, err
	}
	return toIncomeDTOFromGet(r), nil
}

func (s *service) ListIncomes(ctx context.Context, businessID string, query ListQuery) ([]IncomeDTO, int64, error) {
	storeNull, err := s.resolveListStoreFilter(ctx, businessID, query.StoreID)
	if err != nil {
		return nil, 0, err
	}
	page, limit := normalizePagination(query.Page, query.Limit)
	startDate, endDate, err := parseDateFilter(query.StartDate, query.EndDate)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountIncomes(ctx, db.CountIncomesParams{
		BusinessID: businessID,
		StoreID:    storeNull,
		CategoryID: nullStr(query.CategoryID),
		Status:     nullStr(strings.ToUpper(query.Status)),
		StartDate:  startDate,
		EndDate:    endDate,
		Search:     nullStr(query.Search),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListIncomes(ctx, db.ListIncomesParams{
		BusinessID: businessID,
		StoreID:    storeNull,
		CategoryID: nullStr(query.CategoryID),
		Status:     nullStr(strings.ToUpper(query.Status)),
		StartDate:  startDate,
		EndDate:    endDate,
		Search:     nullStr(query.Search),
		Limit:      int32(limit),
		Offset:     int32((page - 1) * limit),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]IncomeDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toIncomeDTOFromList(r))
	}
	return items, total, nil
}

func (s *service) UpdateIncome(ctx context.Context, businessID, userID, id string, req UpdateIncomeRequest, clientIP string) (IncomeDTO, error) {
	if req.Amount <= 0 {
		return IncomeDTO{}, apperrors.ValidationError("Amount must be greater than zero")
	}
	incDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.IncomeDate))
	if err != nil {
		return IncomeDTO{}, apperrors.ValidationError("Valid income_date (YYYY-MM-DD) is required")
	}

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		var curStatus string
		var curAmount int64
		var curDesc sql.NullString
		var curCashAcct sql.NullString
		var curStoreID sql.NullString
		if err := tx.QueryRowContext(
			ctx,
			`SELECT status, amount, description, cash_account_id, store_id FROM incomes WHERE id = ? AND business_id = ? FOR UPDATE`,
			id, businessID,
		).Scan(&curStatus, &curAmount, &curDesc, &curCashAcct, &curStoreID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Income not found")
			}
			return apperrors.InternalError(err)
		}
		if err := s.authorizeRecordStoreAccess(ctx, businessID, curStoreID); err != nil {
			return err
		}
		if curStatus == "VOIDED" {
			return apperrors.New(422, "INCOME_ALREADY_VOIDED", "Voided income cannot be modified")
		}
		if req.StoreID != nil && trimPtr(req.StoreID) != curStoreID.String {
			return apperrors.ValidationError("Cabang (store_id) transaksi tidak dapat diubah; silakan void transaksi ini dan buat transaksi baru")
		}
		if req.CashAccountID != nil && trimPtr(req.CashAccountID) != curCashAcct.String {
			return apperrors.ValidationError("Akun kas tidak dapat diubah atau ditambahkan pada transaksi yang sudah dibuat; silakan void transaksi ini dan buat transaksi baru")
		}
		if curCashAcct.Valid && curCashAcct.String != "" && req.Amount != curAmount {
			return apperrors.ValidationError("Nominal transaksi yang terhubung ke akun kas tidak dapat diubah; silakan void transaksi ini dan buat transaksi baru")
		}

		if req.CategoryID != nil && strings.TrimSpace(*req.CategoryID) != "" {
			if _, err := s.repo.GetIncomeCategoryByID(ctx, tx, strings.TrimSpace(*req.CategoryID), businessID); err != nil {
				return apperrors.ValidationError("Income category not found in this business")
			}
		}

		if err := s.repo.UpdateIncome(ctx, tx, db.UpdateIncomeParams{
			CategoryID:    nullPtrStr(req.CategoryID),
			Amount:        req.Amount,
			Description:   nullStr(req.Description),
			IncomeDate:    incDate,
			PaymentMethod: nullPtrStr(req.PaymentMethod),
			UpdatedAt:     time.Now().UTC(),
			ID:            id,
			BusinessID:    businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "INCOME_UPDATED",
			EntityType: "income",
			EntityID:   id,
			OldValue:   map[string]any{"amount": curAmount, "description": curDesc.String},
			NewValue:   map[string]any{"amount": req.Amount, "description": req.Description},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return IncomeDTO{}, err
	}

	return s.GetIncome(ctx, businessID, id)
}

func (s *service) VoidIncome(ctx context.Context, businessID, userID, id, clientIP string) (IncomeDTO, error) {
	now := time.Now().UTC()
	err := database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		var curStatus string
		var curAmount int64
		var incNumber string
		var curCashAcct sql.NullString
		var curStoreID sql.NullString
		if err := tx.QueryRowContext(
			ctx,
			`SELECT status, amount, income_number, cash_account_id, store_id FROM incomes WHERE id = ? AND business_id = ? FOR UPDATE`,
			id, businessID,
		).Scan(&curStatus, &curAmount, &incNumber, &curCashAcct, &curStoreID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Income not found")
			}
			return apperrors.InternalError(err)
		}
		if err := s.authorizeRecordStoreAccess(ctx, businessID, curStoreID); err != nil {
			return err
		}
		if curStatus == "VOIDED" {
			return apperrors.New(422, "INCOME_ALREADY_VOIDED", "Income is already voided")
		}

		if curCashAcct.Valid && curCashAcct.String != "" {
			if err := s.mutateCashAccount(
				ctx, tx, businessID, userID, curStoreID, curCashAcct.String,
				"", id, "INCOME_VOID", "OUT", curAmount,
				"Reversal void pemasukan "+incNumber, now, false,
			); err != nil {
				return err
			}
		}

		if err := s.repo.VoidIncome(ctx, tx, db.VoidIncomeParams{
			UpdatedAt:  now,
			ID:         id,
			BusinessID: businessID,
		}, id, businessID); err != nil {
			return apperrors.InternalError(err)
		}

		newVal := map[string]any{"status": "VOIDED"}
		if curCashAcct.Valid && curCashAcct.String != "" {
			newVal["cash_account_id"] = curCashAcct.String
			newVal["reversed_amount"] = curAmount
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "INCOME_VOIDED",
			EntityType: "income",
			EntityID:   id,
			OldValue:   map[string]any{"status": "ACTIVE", "amount": curAmount},
			NewValue:   newVal,
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return IncomeDTO{}, err
	}

	return s.GetIncome(ctx, businessID, id)
}

func (s *service) CreateExpense(ctx context.Context, businessID, userID string, req CreateExpenseRequest, clientIP string) (ExpenseDTO, error) {
	if strings.TrimSpace(req.CategoryID) == "" {
		return ExpenseDTO{}, apperrors.ValidationError("Expense category_id is required")
	}
	if req.Amount <= 0 {
		return ExpenseDTO{}, apperrors.ValidationError("Amount must be greater than zero")
	}
	expDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.ExpenseDate))
	if err != nil {
		return ExpenseDTO{}, apperrors.ValidationError("Valid expense_date (YYYY-MM-DD) is required")
	}

	storeNull, err := s.resolveWriteStoreID(ctx, businessID, userID, req.StoreID)
	if err != nil {
		return ExpenseDTO{}, err
	}

	expenseID := uuid.NewString()
	now := time.Now().UTC()

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		cat, err := s.repo.GetExpenseCategoryByID(ctx, tx, strings.TrimSpace(req.CategoryID), businessID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.ValidationError("Expense category not found in this business")
			}
			return apperrors.InternalError(err)
		}
		if cat.Status != "ACTIVE" {
			return apperrors.ValidationError("Selected expense category is inactive")
		}

		expNumber, err := s.nextDocumentNumber(ctx, tx, businessID, "EXP", now)
		if err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.repo.CreateExpense(ctx, tx, db.CreateExpenseParams{
			ID:            expenseID,
			BusinessID:    businessID,
			StoreID:       storeNull,
			CategoryID:    cat.ID,
			ExpenseNumber: expNumber,
			Amount:        req.Amount,
			Description:   nullStr(req.Description),
			ExpenseDate:   expDate,
			PaymentMethod: nullPtrStr(req.PaymentMethod),
			AttachmentUrl: nullPtrStr(req.AttachmentURL),
			CreatedBy:     userID,
			CreatedAt:     now,
			UpdatedAt:     now,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		if err := s.applyCashAccountMutation(
			ctx, tx, businessID, userID, storeNull, req.CashAccountID,
			"expenses", expenseID, "EXPENSE", "OUT", req.Amount,
			"Pengeluaran "+expNumber+": "+strings.TrimSpace(req.Description), now,
		); err != nil {
			return err
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "EXPENSE_CREATED",
			EntityType: "expense",
			EntityID:   expenseID,
			NewValue:   map[string]any{"expense_number": expNumber, "amount": req.Amount, "expense_date": req.ExpenseDate},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return ExpenseDTO{}, err
	}

	dto, err := s.GetExpense(ctx, businessID, expenseID)
	if err != nil {
		return ExpenseDTO{}, err
	}
	if acctID := trimPtr(req.CashAccountID); acctID != "" {
		dto.CashAccountID = &acctID
	}
	return dto, nil
}

// applyCashAccountMutation validates ownership/active-status/balance, updates cash_accounts,
// links cash_account_id on the finance row, and inserts an account_mutations record atomically.
func (s *service) applyCashAccountMutation(
	ctx context.Context,
	tx *sql.Tx,
	businessID, userID string,
	txStoreID sql.NullString,
	cashAccountID *string,
	tableName, recordID, referenceType, mutationType string,
	amount int64,
	notes string,
	now time.Time,
) error {
	acctID := trimPtr(cashAccountID)
	if acctID == "" {
		return nil
	}
	return s.mutateCashAccount(ctx, tx, businessID, userID, txStoreID, acctID, tableName, recordID, referenceType, mutationType, amount, notes, now, true)
}

func (s *service) mutateCashAccount(
	ctx context.Context,
	tx *sql.Tx,
	businessID, userID string,
	txStoreID sql.NullString,
	acctID string,
	tableName, recordID, referenceType, mutationType string,
	amount int64,
	notes string,
	now time.Time,
	requireActive bool,
) error {
	var curBal int64
	var isActive bool
	var acctStoreID sql.NullString
	err := tx.QueryRowContext(
		ctx,
		`SELECT current_balance, is_active, store_id FROM cash_accounts WHERE id = ? AND business_id = ? FOR UPDATE`,
		acctID, businessID,
	).Scan(&curBal, &isActive, &acctStoreID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return apperrors.NotFound("Cash account not found")
		}
		return apperrors.InternalError(err)
	}
	if requireActive && !isActive {
		return apperrors.ValidationError("Selected cash account is inactive")
	}
	if requireActive {
		if !txStoreID.Valid || strings.TrimSpace(txStoreID.String) == "" {
			if acctStoreID.Valid && strings.TrimSpace(acctStoreID.String) != "" {
				return apperrors.ValidationError("Transaksi level bisnis hanya dapat menggunakan akun kas level bisnis (pusat)")
			}
		} else if acctStoreID.Valid && strings.TrimSpace(acctStoreID.String) != "" && acctStoreID.String != txStoreID.String {
			return apperrors.ValidationError("Akun kas tidak sesuai dengan cabang transaksi")
		}
	}

	balAfter := curBal + amount
	if mutationType == "OUT" {
		if curBal < amount {
			return apperrors.New(422, "INSUFFICIENT_BALANCE", "Cash account balance is insufficient")
		}
		balAfter = curBal - amount
	}

	if _, err := tx.ExecContext(
		ctx,
		`UPDATE cash_accounts SET current_balance = ?, updated_at = ? WHERE id = ? AND business_id = ?`,
		balAfter, now, acctID, businessID,
	); err != nil {
		return apperrors.InternalError(err)
	}

	if tableName != "" {
		if _, err := tx.ExecContext(
			ctx,
			`UPDATE `+tableName+` SET cash_account_id = ? WHERE id = ? AND business_id = ?`,
			acctID, recordID, businessID,
		); err != nil {
			return apperrors.InternalError(err)
		}
	}

	if _, err := tx.ExecContext(
		ctx,
		`INSERT INTO account_mutations (id, business_id, account_id, mutation_type, amount, balance_before, balance_after, reference_type, reference_id, notes, created_by, created_at)
		 VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)`,
		uuid.NewString(), businessID, acctID, mutationType, amount, curBal, balAfter, referenceType, recordID, notes, userID, now,
	); err != nil {
		return apperrors.InternalError(err)
	}

	return nil
}

func trimPtr(p *string) string {
	if p == nil {
		return ""
	}
	return strings.TrimSpace(*p)
}

func (s *service) GetExpense(ctx context.Context, businessID, id string) (ExpenseDTO, error) {
	r, err := s.repo.GetExpenseByID(ctx, id, businessID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return ExpenseDTO{}, apperrors.NotFound("Expense not found")
		}
		return ExpenseDTO{}, apperrors.InternalError(err)
	}
	if err := s.authorizeRecordStoreAccess(ctx, businessID, r.StoreID); err != nil {
		return ExpenseDTO{}, err
	}
	return toExpenseDTOFromGet(r), nil
}

func (s *service) ListExpenses(ctx context.Context, businessID string, query ListQuery) ([]ExpenseDTO, int64, error) {
	storeNull, err := s.resolveListStoreFilter(ctx, businessID, query.StoreID)
	if err != nil {
		return nil, 0, err
	}
	page, limit := normalizePagination(query.Page, query.Limit)
	startDate, endDate, err := parseDateFilter(query.StartDate, query.EndDate)
	if err != nil {
		return nil, 0, err
	}

	total, err := s.repo.CountExpenses(ctx, db.CountExpensesParams{
		BusinessID: businessID,
		StoreID:    storeNull,
		CategoryID: nullStr(query.CategoryID),
		Status:     nullStr(strings.ToUpper(query.Status)),
		StartDate:  startDate,
		EndDate:    endDate,
		Search:     nullStr(query.Search),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	rows, err := s.repo.ListExpenses(ctx, db.ListExpensesParams{
		BusinessID: businessID,
		StoreID:    storeNull,
		CategoryID: nullStr(query.CategoryID),
		Status:     nullStr(strings.ToUpper(query.Status)),
		StartDate:  startDate,
		EndDate:    endDate,
		Search:     nullStr(query.Search),
		Limit:      int32(limit),
		Offset:     int32((page - 1) * limit),
	})
	if err != nil {
		return nil, 0, apperrors.InternalError(err)
	}

	items := make([]ExpenseDTO, 0, len(rows))
	for _, r := range rows {
		items = append(items, toExpenseDTOFromList(r))
	}
	return items, total, nil
}

func (s *service) UpdateExpense(ctx context.Context, businessID, userID, id string, req UpdateExpenseRequest, clientIP string) (ExpenseDTO, error) {
	if strings.TrimSpace(req.CategoryID) == "" {
		return ExpenseDTO{}, apperrors.ValidationError("Expense category_id is required")
	}
	if req.Amount <= 0 {
		return ExpenseDTO{}, apperrors.ValidationError("Amount must be greater than zero")
	}
	expDate, err := time.Parse("2006-01-02", strings.TrimSpace(req.ExpenseDate))
	if err != nil {
		return ExpenseDTO{}, apperrors.ValidationError("Valid expense_date (YYYY-MM-DD) is required")
	}

	err = database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		var curStatus string
		var curAmount int64
		var curDesc sql.NullString
		var curCashAcct sql.NullString
		var curStoreID sql.NullString
		if err := tx.QueryRowContext(
			ctx,
			`SELECT status, amount, description, cash_account_id, store_id FROM expenses WHERE id = ? AND business_id = ? FOR UPDATE`,
			id, businessID,
		).Scan(&curStatus, &curAmount, &curDesc, &curCashAcct, &curStoreID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Expense not found")
			}
			return apperrors.InternalError(err)
		}
		if err := s.authorizeRecordStoreAccess(ctx, businessID, curStoreID); err != nil {
			return err
		}
		if curStatus == "VOIDED" {
			return apperrors.New(422, "EXPENSE_ALREADY_VOIDED", "Voided expense cannot be modified")
		}
		if req.StoreID != nil && trimPtr(req.StoreID) != curStoreID.String {
			return apperrors.ValidationError("Cabang (store_id) transaksi tidak dapat diubah; silakan void transaksi ini dan buat transaksi baru")
		}
		if req.CashAccountID != nil && trimPtr(req.CashAccountID) != curCashAcct.String {
			return apperrors.ValidationError("Akun kas tidak dapat diubah atau ditambahkan pada transaksi yang sudah dibuat; silakan void transaksi ini dan buat transaksi baru")
		}
		if curCashAcct.Valid && curCashAcct.String != "" && req.Amount != curAmount {
			return apperrors.ValidationError("Nominal transaksi yang terhubung ke akun kas tidak dapat diubah; silakan void transaksi ini dan buat transaksi baru")
		}

		if _, err := s.repo.GetExpenseCategoryByID(ctx, tx, strings.TrimSpace(req.CategoryID), businessID); err != nil {
			return apperrors.ValidationError("Expense category not found in this business")
		}

		if err := s.repo.UpdateExpense(ctx, tx, db.UpdateExpenseParams{
			CategoryID:    strings.TrimSpace(req.CategoryID),
			Amount:        req.Amount,
			Description:   nullStr(req.Description),
			ExpenseDate:   expDate,
			PaymentMethod: nullPtrStr(req.PaymentMethod),
			AttachmentUrl: nullPtrStr(req.AttachmentURL),
			UpdatedAt:     time.Now().UTC(),
			ID:            id,
			BusinessID:    businessID,
		}); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "EXPENSE_UPDATED",
			EntityType: "expense",
			EntityID:   id,
			OldValue:   map[string]any{"amount": curAmount, "description": curDesc.String},
			NewValue:   map[string]any{"amount": req.Amount, "description": req.Description},
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return ExpenseDTO{}, err
	}

	return s.GetExpense(ctx, businessID, id)
}

func (s *service) VoidExpense(ctx context.Context, businessID, userID, id, clientIP string) (ExpenseDTO, error) {
	now := time.Now().UTC()
	err := database.WithTx(ctx, s.sqlDB, func(tx *sql.Tx) error {
		var curStatus string
		var curAmount int64
		var expNumber string
		var curCashAcct sql.NullString
		var curStoreID sql.NullString
		if err := tx.QueryRowContext(
			ctx,
			`SELECT status, amount, expense_number, cash_account_id, store_id FROM expenses WHERE id = ? AND business_id = ? FOR UPDATE`,
			id, businessID,
		).Scan(&curStatus, &curAmount, &expNumber, &curCashAcct, &curStoreID); err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperrors.NotFound("Expense not found")
			}
			return apperrors.InternalError(err)
		}
		if err := s.authorizeRecordStoreAccess(ctx, businessID, curStoreID); err != nil {
			return err
		}
		if curStatus == "VOIDED" {
			return apperrors.New(422, "EXPENSE_ALREADY_VOIDED", "Expense is already voided")
		}

		if curCashAcct.Valid && curCashAcct.String != "" {
			if err := s.mutateCashAccount(
				ctx, tx, businessID, userID, curStoreID, curCashAcct.String,
				"", id, "EXPENSE_VOID", "IN", curAmount,
				"Reversal void pengeluaran "+expNumber, now, false,
			); err != nil {
				return err
			}
		}

		if err := s.repo.VoidExpense(ctx, tx, db.VoidExpenseParams{
			UpdatedAt:  now,
			ID:         id,
			BusinessID: businessID,
		}, id, businessID); err != nil {
			return apperrors.InternalError(err)
		}

		newVal := map[string]any{"status": "VOIDED"}
		if curCashAcct.Valid && curCashAcct.String != "" {
			newVal["cash_account_id"] = curCashAcct.String
			newVal["reversed_amount"] = curAmount
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     userID,
			Action:     "EXPENSE_VOIDED",
			EntityType: "expense",
			EntityID:   id,
			OldValue:   map[string]any{"status": "ACTIVE", "amount": curAmount},
			NewValue:   newVal,
			IPAddress:  clientIP,
		})
	})
	if err != nil {
		return ExpenseDTO{}, err
	}

	return s.GetExpense(ctx, businessID, id)
}

func (s *service) nextDocumentNumber(ctx context.Context, tx *sql.Tx, businessID, docType string, nowUTC time.Time) (string, error) {
	biz, err := s.repo.GetBusinessByID(ctx, tx, businessID)
	if err != nil {
		return "", err
	}
	loc, err := time.LoadLocation(biz.Timezone)
	if err != nil {
		loc = time.UTC
	}
	localNow := nowUTC.In(loc)
	counterDate, _ := time.Parse("2006-01-02", localNow.Format("2006-01-02"))

	if err := s.repo.UpsertDocumentCounter(ctx, tx, db.UpsertDocumentCounterParams{
		BusinessID:   businessID,
		DocumentType: docType,
		CounterDate:  counterDate,
		UpdatedAt:    nowUTC,
	}); err != nil {
		return "", err
	}
	seq, err := s.repo.GetDocumentCounterForUpdate(ctx, tx, db.GetDocumentCounterForUpdateParams{
		BusinessID:   businessID,
		DocumentType: docType,
		CounterDate:  counterDate,
	})
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s-%s-%04d", docType, localNow.Format("20060102"), seq), nil
}

func parseDateFilter(startStr, endStr string) (sql.NullTime, sql.NullTime, error) {
	var startT, endT sql.NullTime
	if strings.TrimSpace(startStr) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(startStr))
		if err != nil {
			return sql.NullTime{}, sql.NullTime{}, apperrors.ValidationError("Invalid start_date (use YYYY-MM-DD)")
		}
		startT = sql.NullTime{Time: t, Valid: true}
	}
	if strings.TrimSpace(endStr) != "" {
		t, err := time.Parse("2006-01-02", strings.TrimSpace(endStr))
		if err != nil {
			return sql.NullTime{}, sql.NullTime{}, apperrors.ValidationError("Invalid end_date (use YYYY-MM-DD)")
		}
		endT = sql.NullTime{Time: t, Valid: true}
	}
	return startT, endT, nil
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

func normalizeStatus(s, fallback string) string {
	trimmed := strings.ToUpper(strings.TrimSpace(s))
	if trimmed == "" {
		return fallback
	}
	if trimmed == "ACTIVE" || trimmed == "INACTIVE" {
		return trimmed
	}
	return ""
}

func isDupKey(err error) bool {
	var mysqlErr *mysql.MySQLError
	return errors.As(err, &mysqlErr) && mysqlErr.Number == 1062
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

func (s *service) resolveWriteStoreID(ctx context.Context, businessID, userID string, requestedStoreID *string) (sql.NullString, error) {
	if s.sqlDB == nil {
		return nullPtrStr(requestedStoreID), nil
	}
	tc, ok := authorization.GetTenantContext(ctx)
	if !ok {
		return nullPtrStr(requestedStoreID), nil
	}
	reqID := trimPtr(requestedStoreID)
	if tc.RoleName == authorization.RoleOwner || tc.RoleName == authorization.RoleFinance {
		if reqID == "" || strings.EqualFold(reqID, "ALL") {
			return sql.NullString{}, nil
		}
		st, err := authorization.ResolveStore(ctx, s.sqlDB, businessID, userID, tc.RoleName, reqID, false)
		if err != nil {
			return sql.NullString{}, err
		}
		return sql.NullString{String: st.ID, Valid: true}, nil
	}

	if strings.EqualFold(reqID, "ALL") {
		return sql.NullString{}, apperrors.New(http.StatusForbidden, "STORE_ACCESS_DENIED", "You do not have access to create business-level finance records")
	}
	st, err := authorization.ResolveStore(ctx, s.sqlDB, businessID, userID, tc.RoleName, reqID, false)
	if err != nil {
		return sql.NullString{}, err
	}
	return sql.NullString{String: st.ID, Valid: true}, nil
}

func (s *service) resolveListStoreFilter(ctx context.Context, businessID, requestedStoreID string) (sql.NullString, error) {
	req := strings.TrimSpace(requestedStoreID)
	if strings.EqualFold(req, "ALL") {
		req = ""
	}
	if s.sqlDB != nil {
		if tc, ok := authorization.GetTenantContext(ctx); ok {
			ac, _ := authorization.GetAuthContext(ctx)
			return authorization.ResolveOptionalStoreFilter(ctx, s.sqlDB, businessID, ac.UserID, tc.RoleName, req)
		}
	}
	if req == "" {
		return sql.NullString{}, nil
	}
	return sql.NullString{String: req, Valid: true}, nil
}

func (s *service) authorizeRecordStoreAccess(ctx context.Context, businessID string, recordStoreID sql.NullString) error {
	if s.sqlDB == nil {
		return nil
	}
	tc, ok := authorization.GetTenantContext(ctx)
	if !ok {
		return nil
	}
	if tc.RoleName == authorization.RoleOwner || tc.RoleName == authorization.RoleFinance {
		return nil
	}
	if !recordStoreID.Valid || strings.TrimSpace(recordStoreID.String) == "" {
		return apperrors.New(http.StatusForbidden, "STORE_ACCESS_DENIED", "You do not have access to business-level finance records")
	}
	ac, _ := authorization.GetAuthContext(ctx)
	_, err := authorization.ResolveStore(ctx, s.sqlDB, businessID, ac.UserID, tc.RoleName, recordStoreID.String, false)
	return err
}

func toIncomeDTOFromGet(r db.GetIncomeByIDRow) IncomeDTO {
	return IncomeDTO{
		ID:            r.ID,
		BusinessID:    r.BusinessID,
		StoreID:       ptrFromNull(r.StoreID),
		CategoryID:    ptrFromNull(r.CategoryID),
		CategoryName:  ptrFromNull(r.CategoryName),
		IncomeNumber:  r.IncomeNumber,
		SourceType:    r.SourceType,
		Amount:        r.Amount,
		Description:   r.Description.String,
		IncomeDate:    r.IncomeDate.Format("2006-01-02"),
		PaymentMethod: ptrFromNull(r.PaymentMethod),
		CashAccountID: ptrFromNull(r.CashAccountID),
		Status:        r.Status,
		CreatedBy:     r.CreatedBy,
		CreatedByName: r.CreatedByName,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}

func toIncomeDTOFromList(r db.ListIncomesRow) IncomeDTO {
	return IncomeDTO{
		ID:            r.ID,
		BusinessID:    r.BusinessID,
		StoreID:       ptrFromNull(r.StoreID),
		CategoryID:    ptrFromNull(r.CategoryID),
		CategoryName:  ptrFromNull(r.CategoryName),
		IncomeNumber:  r.IncomeNumber,
		SourceType:    r.SourceType,
		Amount:        r.Amount,
		Description:   r.Description.String,
		IncomeDate:    r.IncomeDate.Format("2006-01-02"),
		PaymentMethod: ptrFromNull(r.PaymentMethod),
		CashAccountID: ptrFromNull(r.CashAccountID),
		Status:        r.Status,
		CreatedBy:     r.CreatedBy,
		CreatedByName: r.CreatedByName,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}

func toExpenseDTOFromGet(r db.GetExpenseByIDRow) ExpenseDTO {
	return ExpenseDTO{
		ID:            r.ID,
		BusinessID:    r.BusinessID,
		StoreID:       ptrFromNull(r.StoreID),
		CategoryID:    r.CategoryID,
		CategoryName:  r.CategoryName,
		ExpenseNumber: r.ExpenseNumber,
		Amount:        r.Amount,
		Description:   r.Description.String,
		ExpenseDate:   r.ExpenseDate.Format("2006-01-02"),
		PaymentMethod: ptrFromNull(r.PaymentMethod),
		CashAccountID: ptrFromNull(r.CashAccountID),
		AttachmentURL: ptrFromNull(r.AttachmentUrl),
		Status:        r.Status,
		CreatedBy:     r.CreatedBy,
		CreatedByName: r.CreatedByName,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}

func toExpenseDTOFromList(r db.ListExpensesRow) ExpenseDTO {
	return ExpenseDTO{
		ID:            r.ID,
		BusinessID:    r.BusinessID,
		StoreID:       ptrFromNull(r.StoreID),
		CategoryID:    r.CategoryID,
		CategoryName:  r.CategoryName,
		ExpenseNumber: r.ExpenseNumber,
		Amount:        r.Amount,
		Description:   r.Description.String,
		ExpenseDate:   r.ExpenseDate.Format("2006-01-02"),
		PaymentMethod: ptrFromNull(r.PaymentMethod),
		CashAccountID: ptrFromNull(r.CashAccountID),
		AttachmentURL: ptrFromNull(r.AttachmentUrl),
		Status:        r.Status,
		CreatedBy:     r.CreatedBy,
		CreatedByName: r.CreatedByName,
		CreatedAt:     r.CreatedAt,
		UpdatedAt:     r.UpdatedAt,
	}
}
