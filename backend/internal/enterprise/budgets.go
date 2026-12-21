package enterprise

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/pkg/database"
	apperrors "business-management-saas/backend/pkg/errors"
)

func (s *Service) ListBudgets(ctx context.Context, businessID, month, storeFilter string) ([]StoreBudgetDTO, error) {
	if strings.TrimSpace(month) == "" {
		month = time.Now().UTC().Add(7 * time.Hour).Format("2006-01")
	}
	monthStart := month + "-01"
	parsedMonth, err := time.Parse("2006-01-02", monthStart)
	if err != nil {
		return nil, apperrors.ValidationError("Format bulan harus YYYY-MM")
	}
	// Convert WIB month boundaries to UTC for sales.created_at
	wib := time.FixedZone("WIB", 7*3600)
	startLocal := time.Date(parsedMonth.Year(), parsedMonth.Month(), 1, 0, 0, 0, 0, wib)
	endLocal := startLocal.AddDate(0, 1, 0).Add(-time.Millisecond)
	startDateStr := startLocal.Format("2006-01-02")
	endDateStr := endLocal.Format("2006-01-02")

	var storeNull sql.NullString
	if strings.TrimSpace(storeFilter) != "" {
		storeNull = sql.NullString{String: strings.TrimSpace(storeFilter), Valid: true}
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT
			COALESCE(sb.id, '') AS budget_id,
			st.id AS store_id,
			st.name AS store_name,
			st.code AS store_code,
			COALESCE(sb.revenue_target, 0) AS revenue_target,
			COALESCE(sb.expense_budget, 0) AS expense_budget,
			COALESCE(sb.notes, '') AS notes,
			COALESCE((
				SELECT SUM(sa.subtotal - sa.discount_amount)
				FROM sales sa
				WHERE sa.business_id = st.business_id
				  AND sa.store_id = st.id
				  AND sa.status = 'COMPLETED'
				  AND sa.created_at >= ? AND sa.created_at <= ?
			), 0) AS actual_revenue,
			COALESCE((
				SELECT SUM(ex.amount)
				FROM expenses ex
				WHERE ex.business_id = st.business_id
				  AND ex.store_id = st.id
				  AND ex.status = 'ACTIVE'
				  AND ex.expense_date >= ? AND ex.expense_date <= ?
			), 0) AS actual_expense
		FROM stores st
		LEFT JOIN store_budgets sb
			ON sb.business_id = st.business_id AND sb.store_id = st.id AND sb.budget_month = ?
		WHERE st.business_id = ? AND st.status = 'ACTIVE'
		  AND (? IS NULL OR st.id = ?)
		ORDER BY st.is_primary DESC, st.name ASC
	`, startLocal.UTC(), endLocal.UTC(), startDateStr, endDateStr, month, businessID, storeNull, storeNull)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]StoreBudgetDTO, 0)
	for rows.Next() {
		var b StoreBudgetDTO
		b.BudgetMonth = month
		if err := rows.Scan(&b.ID, &b.StoreID, &b.StoreName, &b.StoreCode, &b.RevenueTarget, &b.ExpenseBudget, &b.Notes, &b.ActualRevenue, &b.ActualExpense); err != nil {
			return nil, apperrors.InternalError(err)
		}
		if b.RevenueTarget > 0 {
			b.RevenueAchievePct = float64(b.ActualRevenue) * 100.0 / float64(b.RevenueTarget)
		}
		if b.ExpenseBudget > 0 {
			b.ExpenseUsagePct = float64(b.ActualExpense) * 100.0 / float64(b.ExpenseBudget)
		}
		out = append(out, b)
	}
	return out, nil
}

func (s *Service) UpsertBudget(ctx context.Context, businessID, userID string, req UpsertStoreBudgetRequest, ip string) error {
	if strings.TrimSpace(req.StoreID) == "" {
		return apperrors.ValidationError("Cabang wajib dipilih")
	}
	var storeExists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM stores WHERE id = ? AND business_id = ?`, strings.TrimSpace(req.StoreID), businessID).Scan(&storeExists); err != nil {
		return apperrors.InternalError(err)
	}
	if storeExists == 0 {
		return apperrors.NotFound("Cabang tidak ditemukan pada bisnis ini")
	}
	if _, err := time.Parse("2006-01", req.BudgetMonth); err != nil {
		return apperrors.ValidationError("Format bulan harus YYYY-MM")
	}
	if req.RevenueTarget < 0 || req.ExpenseBudget < 0 {
		return apperrors.ValidationError("Target dan anggaran tidak boleh negatif")
	}

	now := time.Now().UTC()
	id := uuid.NewString()
	return database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO store_budgets (id, business_id, store_id, budget_month, revenue_target, expense_budget, notes, created_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
			ON DUPLICATE KEY UPDATE
				revenue_target = VALUES(revenue_target),
				expense_budget = VALUES(expense_budget),
				notes = VALUES(notes),
				updated_at = VALUES(updated_at)
		`, id, businessID, req.StoreID, req.BudgetMonth, req.RevenueTarget, req.ExpenseBudget, strings.TrimSpace(req.Notes), userID, now, now); err != nil {
			return apperrors.InternalError(err)
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: userID, Action: "BUDGET_UPSERTED",
			EntityType: "store_budget", EntityID: id,
			NewValue: map[string]any{"store_id": req.StoreID, "budget_month": req.BudgetMonth, "revenue_target": req.RevenueTarget, "expense_budget": req.ExpenseBudget}, IPAddress: ip,
		})
	})
}
