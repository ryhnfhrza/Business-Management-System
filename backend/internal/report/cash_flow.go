package report

import (
	"context"
	"time"

	apperrors "business-management-saas/backend/pkg/errors"
)

type CashFlowAccountDTO struct {
	ID             string `json:"id"`
	Name           string `json:"name"`
	AccountType    string `json:"account_type"`
	StoreName      string `json:"store_name"`
	CurrentBalance int64  `json:"current_balance"`
}

type CashFlowDailyPoint struct {
	Date    string `json:"date"`
	Inflow  int64  `json:"inflow"`
	Outflow int64  `json:"outflow"`
	NetFlow int64  `json:"net_flow"`
}

type CashFlowReportResponse struct {
	StartDate         string               `json:"start_date"`
	EndDate           string               `json:"end_date"`
	SalesCashInflow   int64                `json:"sales_cash_inflow"`
	SalesNonCash      int64                `json:"sales_non_cash_inflow"`
	OtherIncomeInflow int64                `json:"other_income_inflow"`
	TotalInflow       int64                `json:"total_inflow"`
	ExpenseOutflow    int64                `json:"expense_outflow"`
	PurchaseOutflow   int64                `json:"purchase_outflow"`
	TotalOutflow      int64                `json:"total_outflow"`
	NetCashFlow       int64                `json:"net_cash_flow"`
	TotalAccountSaldo int64                `json:"total_account_balance"`
	Accounts          []CashFlowAccountDTO `json:"accounts"`
	DailySeries       []CashFlowDailyPoint `json:"daily_series"`
}

func (s *service) GetCashFlowReport(ctx context.Context, businessID, storeID, period, startDate, endDate string) (*CashFlowReportResponse, error) {
	rng, loc, err := s.resolveBusinessRange(ctx, businessID, period, startDate, endDate)
	if err != nil {
		return nil, err
	}
	_, offsetSec := time.Now().In(loc).Zone()

	storeNull, err := s.resolveStoreFilter(ctx, businessID, storeID)
	if err != nil {
		return nil, err
	}

	var salesCash, salesNonCash int64
	if err := s.sqlDB.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN pm.code = 'CASH' THEN p.amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN pm.code <> 'CASH' THEN p.amount ELSE 0 END), 0)
		FROM sales sa
		INNER JOIN payments p ON p.sale_id = sa.id AND p.status = 'RECORDED'
		INNER JOIN payment_methods pm ON pm.id = p.payment_method_id
		WHERE sa.business_id = ? AND sa.status = 'COMPLETED'
		  AND sa.transaction_date >= ? AND sa.transaction_date <= ?
		  AND (? IS NULL OR sa.store_id = ?)
	`, businessID, rng.StartUTC, rng.EndUTC, storeNull, storeNull).Scan(&salesCash, &salesNonCash); err != nil {
		return nil, apperrors.InternalError(err)
	}

	startStr := rng.StartDate.Format("2006-01-02")
	endStr := rng.EndDate.Format("2006-01-02")

	var otherIncome int64
	if err := s.sqlDB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM incomes
		WHERE business_id = ? AND status = 'ACTIVE'
		  AND income_date >= ? AND income_date <= ?
	`, businessID, startStr, endStr).Scan(&otherIncome); err != nil {
		return nil, apperrors.InternalError(err)
	}

	var expenseOutflow int64
	if err := s.sqlDB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(amount), 0)
		FROM expenses
		WHERE business_id = ? AND status = 'ACTIVE'
		  AND expense_date >= ? AND expense_date <= ?
	`, businessID, startStr, endStr).Scan(&expenseOutflow); err != nil {
		return nil, apperrors.InternalError(err)
	}

	var purchaseOutflow int64
	if err := s.sqlDB.QueryRowContext(ctx, `
		SELECT COALESCE(SUM(pp.amount), 0)
		FROM purchase_payments pp
		INNER JOIN purchases pu ON pu.id = pp.purchase_id
		WHERE pu.business_id = ?
		  AND pp.payment_date >= ? AND pp.payment_date <= ?
		  AND (? IS NULL OR pu.store_id = ?)
	`, businessID, startStr, endStr, storeNull, storeNull).Scan(&purchaseOutflow); err != nil {
		return nil, apperrors.InternalError(err)
	}

	rows, err := s.sqlDB.QueryContext(ctx, `
		SELECT ca.id, ca.name, ca.account_type, COALESCE(st.name, 'Pusat / Bisnis'), ca.current_balance
		FROM cash_accounts ca
		LEFT JOIN stores st ON st.id = ca.store_id
		WHERE ca.business_id = ? AND ca.is_active = TRUE
		  AND (? IS NULL OR ca.store_id IS NULL OR ca.store_id = ?)
		ORDER BY ca.account_type ASC, ca.name ASC
	`, businessID, storeNull, storeNull)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	accounts := make([]CashFlowAccountDTO, 0)
	var totalSaldo int64
	for rows.Next() {
		var a CashFlowAccountDTO
		if err := rows.Scan(&a.ID, &a.Name, &a.AccountType, &a.StoreName, &a.CurrentBalance); err != nil {
			return nil, apperrors.InternalError(err)
		}
		totalSaldo += a.CurrentBalance
		accounts = append(accounts, a)
	}

	inflowByDay := map[string]int64{}
	outflowByDay := map[string]int64{}

	sRows, err := s.sqlDB.QueryContext(ctx, `
		SELECT DATE_FORMAT(DATE_ADD(sa.transaction_date, INTERVAL ? SECOND), '%Y-%m-%d') AS d, COALESCE(SUM(sa.grand_total), 0)
		FROM sales sa
		WHERE sa.business_id = ? AND sa.status = 'COMPLETED'
		  AND sa.transaction_date >= ? AND sa.transaction_date <= ?
		  AND (? IS NULL OR sa.store_id = ?)
		GROUP BY d
	`, offsetSec, businessID, rng.StartUTC, rng.EndUTC, storeNull, storeNull)
	if err == nil {
		defer func() { _ = sRows.Close() }()
		for sRows.Next() {
			var d string
			var amt int64
			if sRows.Scan(&d, &amt) == nil {
				inflowByDay[d] += amt
			}
		}
	}

	iRows, err := s.sqlDB.QueryContext(ctx, `
		SELECT DATE_FORMAT(income_date, '%Y-%m-%d') AS d, COALESCE(SUM(amount), 0)
		FROM incomes
		WHERE business_id = ? AND status = 'ACTIVE'
		  AND income_date >= ? AND income_date <= ?
		GROUP BY d
	`, businessID, startStr, endStr)
	if err == nil {
		defer func() { _ = iRows.Close() }()
		for iRows.Next() {
			var d string
			var amt int64
			if iRows.Scan(&d, &amt) == nil {
				inflowByDay[d] += amt
			}
		}
	}

	eRows, err := s.sqlDB.QueryContext(ctx, `
		SELECT DATE_FORMAT(expense_date, '%Y-%m-%d') AS d, COALESCE(SUM(amount), 0)
		FROM expenses
		WHERE business_id = ? AND status = 'ACTIVE'
		  AND expense_date >= ? AND expense_date <= ?
		GROUP BY d
	`, businessID, startStr, endStr)
	if err == nil {
		defer func() { _ = eRows.Close() }()
		for eRows.Next() {
			var d string
			var amt int64
			if eRows.Scan(&d, &amt) == nil {
				outflowByDay[d] += amt
			}
		}
	}

	pRows, err := s.sqlDB.QueryContext(ctx, `
		SELECT DATE_FORMAT(pp.payment_date, '%Y-%m-%d') AS d, COALESCE(SUM(pp.amount), 0)
		FROM purchase_payments pp
		INNER JOIN purchases pu ON pu.id = pp.purchase_id
		WHERE pu.business_id = ?
		  AND pp.payment_date >= ? AND pp.payment_date <= ?
		  AND (? IS NULL OR pu.store_id = ?)
		GROUP BY d
	`, businessID, startStr, endStr, storeNull, storeNull)
	if err == nil {
		defer func() { _ = pRows.Close() }()
		for pRows.Next() {
			var d string
			var amt int64
			if pRows.Scan(&d, &amt) == nil {
				outflowByDay[d] += amt
			}
		}
	}

	var series []CashFlowDailyPoint
	for cur := rng.StartDate; !cur.After(rng.EndDate); cur = cur.AddDate(0, 0, 1) {
		ds := cur.Format("2006-01-02")
		in := inflowByDay[ds]
		out := outflowByDay[ds]
		if in != 0 || out != 0 {
			series = append(series, CashFlowDailyPoint{
				Date:    ds,
				Inflow:  in,
				Outflow: out,
				NetFlow: in - out,
			})
		}
	}

	totalInflow := salesCash + salesNonCash + otherIncome
	totalOutflow := expenseOutflow + purchaseOutflow

	return &CashFlowReportResponse{
		StartDate:         startStr,
		EndDate:           endStr,
		SalesCashInflow:   salesCash,
		SalesNonCash:      salesNonCash,
		OtherIncomeInflow: otherIncome,
		TotalInflow:       totalInflow,
		ExpenseOutflow:    expenseOutflow,
		PurchaseOutflow:   purchaseOutflow,
		TotalOutflow:      totalOutflow,
		NetCashFlow:       totalInflow - totalOutflow,
		TotalAccountSaldo: totalSaldo,
		Accounts:          accounts,
		DailySeries:       series,
	}, nil
}
