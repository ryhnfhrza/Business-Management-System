package enterprise

import (
	"context"
	"database/sql"
	"strings"
	"time"

	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/database"
	"business-management-saas/backend/pkg/database/db"
	apperrors "business-management-saas/backend/pkg/errors"
)

func (s *Service) GetActiveShift(ctx context.Context, businessID, storeID, cashierID string) (*CashierShiftDTO, error) {
	var sh CashierShiftDTO
	var actualCash, cashDiff sql.NullInt64
	var depositAcct sql.NullString
	var closedAt sql.NullTime

	err := s.db.QueryRowContext(ctx, `
		SELECT cs.id, cs.store_id, st.name, cs.cashier_id, u.name, cs.status, cs.opening_cash, cs.actual_cash, cs.cash_difference, cs.deposit_account_id, COALESCE(cs.notes, ''), cs.opened_at, cs.closed_at
		FROM cashier_shifts cs
		INNER JOIN stores st ON st.id = cs.store_id
		INNER JOIN users u ON u.id = cs.cashier_id
		WHERE cs.business_id = ? AND cs.store_id = ? AND cs.cashier_id = ? AND cs.status = 'OPEN'
		ORDER BY cs.opened_at DESC
		LIMIT 1
	`, businessID, storeID, cashierID).Scan(
		&sh.ID, &sh.StoreID, &sh.StoreName, &sh.CashierID, &sh.CashierName, &sh.Status,
		&sh.OpeningCash, &actualCash, &cashDiff, &depositAcct, &sh.Notes, &sh.OpenedAt, &closedAt,
	)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, apperrors.InternalError(err)
	}

	if err := s.populateLiveShiftSales(ctx, businessID, &sh); err != nil {
		return nil, err
	}
	return &sh, nil
}

func (s *Service) populateLiveShiftSales(ctx context.Context, businessID string, sh *CashierShiftDTO) error {
	return s.populateLiveShiftSalesTx(ctx, s.db, businessID, sh)
}

func (s *Service) populateLiveShiftSalesTx(ctx context.Context, executor db.DBTX, businessID string, sh *CashierShiftDTO) error {
	var cashSales, nonCashSales int64
	var trxCount int
	err := executor.QueryRowContext(ctx, `
		SELECT
			COUNT(DISTINCT sa.id),
			COALESCE(SUM(CASE WHEN pm.code = 'CASH' THEN p.amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN pm.code <> 'CASH' THEN p.amount ELSE 0 END), 0)
		FROM sales sa
		LEFT JOIN payments p ON p.sale_id = sa.id AND p.status = 'RECORDED'
		LEFT JOIN payment_methods pm ON pm.id = p.payment_method_id
		WHERE sa.business_id = ? AND sa.shift_id = ? AND sa.status = 'COMPLETED'
	`, businessID, sh.ID).Scan(&trxCount, &cashSales, &nonCashSales)
	if err != nil {
		return apperrors.InternalError(err)
	}
	sh.TransactionCount = trxCount
	sh.TotalCashSales = cashSales
	sh.TotalNonCashSales = nonCashSales

	var cashIn, cashDrop, cashOut int64
	if err := executor.QueryRowContext(ctx, `
		SELECT
			COALESCE(SUM(CASE WHEN movement_type = 'CASH_IN' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN movement_type = 'CASH_DROP' THEN amount ELSE 0 END), 0),
			COALESCE(SUM(CASE WHEN movement_type = 'CASH_OUT' THEN amount ELSE 0 END), 0)
		FROM shift_cash_movements
		WHERE business_id = ? AND shift_id = ?
	`, businessID, sh.ID).Scan(&cashIn, &cashDrop, &cashOut); err != nil {
		return apperrors.InternalError(err)
	}
	sh.TotalCashIn = cashIn
	sh.TotalCashDrop = cashDrop
	sh.TotalCashOut = cashOut
	sh.ExpectedCash = sh.OpeningCash + cashSales + cashIn - cashDrop - cashOut
	return nil
}

func (s *Service) OpenShift(ctx context.Context, businessID, storeID, cashierID string, req OpenShiftRequest, ip string) (*CashierShiftDTO, error) {
	if req.OpeningCash < 0 {
		return nil, apperrors.ValidationError("Modal awal laci tidak boleh negatif")
	}
	existing, err := s.GetActiveShift(ctx, businessID, storeID, cashierID)
	if err != nil {
		return nil, err
	}
	if existing != nil {
		return nil, apperrors.New(409, "SHIFT_ALREADY_OPEN", "Anda masih memiliki shift terbuka di cabang ini")
	}

	id := uuid.NewString()
	now := time.Now().UTC()
	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO cashier_shifts (id, business_id, store_id, cashier_id, status, opening_cash, expected_cash, notes, opened_at)
			VALUES (?, ?, ?, ?, 'OPEN', ?, ?, ?, ?)
		`, id, businessID, storeID, cashierID, req.OpeningCash, req.OpeningCash, strings.TrimSpace(req.Notes), now); err != nil {
			return apperrors.InternalError(err)
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: cashierID, Action: "SHIFT_OPENED",
			EntityType: "cashier_shift", EntityID: id,
			NewValue: map[string]any{"store_id": storeID, "opening_cash": req.OpeningCash}, IPAddress: ip,
		})
	})
	if err != nil {
		return nil, err
	}
	return s.GetActiveShift(ctx, businessID, storeID, cashierID)
}

func (s *Service) CloseShift(ctx context.Context, businessID, shiftID, actorUserID string, req CloseShiftRequest, ip string) (CashierShiftDTO, error) {
	if req.ActualCash < 0 {
		return CashierShiftDTO{}, apperrors.ValidationError("Uang fisik aktual tidak boleh negatif")
	}

	var sh CashierShiftDTO
	var diff int64
	now := time.Now().UTC()
	var depositNull sql.NullString
	if strings.TrimSpace(req.DepositAccountID) != "" {
		depositNull = sql.NullString{String: strings.TrimSpace(req.DepositAccountID), Valid: true}
	}

	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		err := tx.QueryRowContext(ctx, `
			SELECT cs.id, cs.store_id, st.name, cs.cashier_id, u.name, cs.status, cs.opening_cash, cs.opened_at
			FROM cashier_shifts cs
			INNER JOIN stores st ON st.id = cs.store_id
			INNER JOIN users u ON u.id = cs.cashier_id
			WHERE cs.id = ? AND cs.business_id = ?
			FOR UPDATE
		`, shiftID, businessID).Scan(&sh.ID, &sh.StoreID, &sh.StoreName, &sh.CashierID, &sh.CashierName, &sh.Status, &sh.OpeningCash, &sh.OpenedAt)
		if err == sql.ErrNoRows {
			return apperrors.NotFound("Shift kasir tidak ditemukan")
		}
		if err != nil {
			return apperrors.InternalError(err)
		}

		if tc, ok := authorization.GetTenantContext(ctx); ok {
			if _, err := authorization.ResolveStore(ctx, tx, businessID, actorUserID, tc.RoleName, sh.StoreID, false); err != nil {
				return err
			}
		}

		if sh.Status != "OPEN" {
			return apperrors.New(422, "SHIFT_ALREADY_CLOSED", "Shift sudah ditutup sebelumnya")
		}

		if err := s.populateLiveShiftSalesTx(ctx, tx, businessID, &sh); err != nil {
			return err
		}

		diff = req.ActualCash - sh.ExpectedCash

		if _, err := tx.ExecContext(ctx, `
			UPDATE cashier_shifts
			SET status = 'CLOSED', expected_cash = ?, actual_cash = ?, cash_difference = ?,
				total_cash_sales = ?, total_non_cash_sales = ?, transaction_count = ?,
				deposit_account_id = ?, notes = CONCAT(COALESCE(notes, ''), ?), closed_at = ?, closed_by = ?
			WHERE id = ? AND business_id = ?
		`, sh.ExpectedCash, req.ActualCash, diff, sh.TotalCashSales, sh.TotalNonCashSales, sh.TransactionCount,
			depositNull, " | Tutup shift: "+strings.TrimSpace(req.Notes), now, actorUserID, shiftID, businessID); err != nil {
			return apperrors.InternalError(err)
		}

		// Record cash drawer deposit into cash_accounts if selected
		if depositNull.Valid && req.ActualCash > 0 {
			var acctBal int64
			if err := tx.QueryRowContext(ctx, `SELECT current_balance FROM cash_accounts WHERE id = ? AND business_id = ? FOR UPDATE`, depositNull.String, businessID).Scan(&acctBal); err != nil {
				return apperrors.NotFound("Akun setoran tidak ditemukan")
			}
			if _, err := tx.ExecContext(ctx, `UPDATE cash_accounts SET current_balance = current_balance + ?, updated_at = ? WHERE id = ?`, req.ActualCash, now, depositNull.String); err != nil {
				return apperrors.InternalError(err)
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO account_mutations (id, business_id, account_id, mutation_type, amount, balance_before, balance_after, reference_type, reference_id, notes, created_by, created_at)
				VALUES (?, ?, ?, 'IN', ?, ?, ?, 'SHIFT_DEPOSIT', ?, ?, ?, ?)
			`, uuid.NewString(), businessID, depositNull.String, req.ActualCash, acctBal, acctBal+req.ActualCash, shiftID, "Setoran tutup shift "+sh.CashierName, actorUserID, now); err != nil {
				return apperrors.InternalError(err)
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: actorUserID, Action: "SHIFT_CLOSED",
			EntityType: "cashier_shift", EntityID: shiftID,
			NewValue:  map[string]any{"expected_cash": sh.ExpectedCash, "actual_cash": req.ActualCash, "difference": diff},
			IPAddress: ip,
		})
	})
	if err != nil {
		return CashierShiftDTO{}, err
	}

	sh.Status = "CLOSED"
	sh.ActualCash = &req.ActualCash
	sh.CashDifference = &diff
	sh.ClosedAt = &now
	return sh, nil
}

func (s *Service) ListShifts(ctx context.Context, businessID, storeID string) ([]CashierShiftDTO, error) {
	var storeNull sql.NullString
	if strings.TrimSpace(storeID) != "" {
		storeNull = sql.NullString{String: strings.TrimSpace(storeID), Valid: true}
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT cs.id, cs.store_id, st.name, cs.cashier_id, u.name, cs.status, cs.opening_cash, cs.expected_cash, cs.actual_cash, cs.cash_difference, cs.total_cash_sales, cs.total_non_cash_sales, cs.transaction_count, cs.deposit_account_id, COALESCE(cs.notes, ''), cs.opened_at, cs.closed_at
		FROM cashier_shifts cs
		INNER JOIN stores st ON st.id = cs.store_id
		INNER JOIN users u ON u.id = cs.cashier_id
		WHERE cs.business_id = ? AND (? IS NULL OR cs.store_id = ?)
		ORDER BY cs.opened_at DESC
		LIMIT 100
	`, businessID, storeNull, storeNull)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]CashierShiftDTO, 0)
	for rows.Next() {
		var sh CashierShiftDTO
		var actual, diff sql.NullInt64
		var dep sql.NullString
		var closedAt sql.NullTime
		if err := rows.Scan(
			&sh.ID, &sh.StoreID, &sh.StoreName, &sh.CashierID, &sh.CashierName, &sh.Status,
			&sh.OpeningCash, &sh.ExpectedCash, &actual, &diff, &sh.TotalCashSales, &sh.TotalNonCashSales,
			&sh.TransactionCount, &dep, &sh.Notes, &sh.OpenedAt, &closedAt,
		); err != nil {
			return nil, apperrors.InternalError(err)
		}
		if actual.Valid {
			v := actual.Int64
			sh.ActualCash = &v
		}
		if diff.Valid {
			v := diff.Int64
			sh.CashDifference = &v
		}
		if dep.Valid {
			v := dep.String
			sh.DepositAccountID = &v
		}
		if closedAt.Valid {
			v := closedAt.Time
			sh.ClosedAt = &v
		}
		if sh.Status == "OPEN" {
			_ = s.populateLiveShiftSales(ctx, businessID, &sh)
		}
		out = append(out, sh)
	}
	return out, nil
}

func (s *Service) ListShiftCashMovements(ctx context.Context, businessID, shiftID string) ([]ShiftCashMovementDTO, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT m.id, m.shift_id, m.movement_type, m.amount, m.target_account_id, COALESCE(ca.name, ''),
			COALESCE(m.notes, ''), u.name, m.created_at
		FROM shift_cash_movements m
		LEFT JOIN cash_accounts ca ON ca.id = m.target_account_id
		INNER JOIN users u ON u.id = m.created_by
		WHERE m.business_id = ? AND m.shift_id = ?
		ORDER BY m.created_at DESC
	`, businessID, shiftID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]ShiftCashMovementDTO, 0)
	for rows.Next() {
		var it ShiftCashMovementDTO
		var acctID sql.NullString
		if err := rows.Scan(&it.ID, &it.ShiftID, &it.MovementType, &it.Amount, &acctID, &it.TargetAccountName, &it.Notes, &it.CreatedByName, &it.CreatedAt); err != nil {
			return nil, apperrors.InternalError(err)
		}
		if acctID.Valid {
			v := acctID.String
			it.TargetAccountID = &v
		}
		out = append(out, it)
	}
	return out, nil
}

func (s *Service) RecordShiftCashMovement(ctx context.Context, businessID, shiftID, actorUserID string, req RecordShiftCashMovementRequest, ip string) (ShiftCashMovementDTO, error) {
	mType := strings.ToUpper(strings.TrimSpace(req.MovementType))
	switch mType {
	case "CASH_DROP", "CASH_IN", "CASH_OUT":
	default:
		return ShiftCashMovementDTO{}, apperrors.ValidationError("movement_type harus CASH_DROP, CASH_IN, atau CASH_OUT")
	}
	if req.Amount <= 0 {
		return ShiftCashMovementDTO{}, apperrors.ValidationError("Nominal harus lebih dari 0")
	}

	var acctNull sql.NullString
	if strings.TrimSpace(req.TargetAccountID) != "" {
		acctNull = sql.NullString{String: strings.TrimSpace(req.TargetAccountID), Valid: true}
	}

	id := uuid.NewString()
	now := time.Now().UTC()
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		var storeID, status string
		if err := tx.QueryRowContext(ctx, `SELECT store_id, status FROM cashier_shifts WHERE id = ? AND business_id = ? FOR UPDATE`, shiftID, businessID).Scan(&storeID, &status); err != nil {
			if err == sql.ErrNoRows {
				return apperrors.NotFound("Shift kasir tidak ditemukan")
			}
			return apperrors.InternalError(err)
		}

		if tc, ok := authorization.GetTenantContext(ctx); ok {
			if _, err := authorization.ResolveStore(ctx, tx, businessID, actorUserID, tc.RoleName, storeID, false); err != nil {
				return err
			}
		}

		if status != "OPEN" {
			return apperrors.New(422, "SHIFT_ALREADY_CLOSED", "Mutasi kas hanya bisa dicatat saat shift OPEN")
		}

		if _, err := tx.ExecContext(ctx, `
			INSERT INTO shift_cash_movements (id, business_id, shift_id, movement_type, amount, target_account_id, notes, created_by, created_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, id, businessID, shiftID, mType, req.Amount, acctNull, strings.TrimSpace(req.Notes), actorUserID, now); err != nil {
			return apperrors.InternalError(err)
		}

		if mType == "CASH_DROP" && acctNull.Valid {
			var curBal int64
			if err := tx.QueryRowContext(ctx, `SELECT current_balance FROM cash_accounts WHERE id = ? AND business_id = ? FOR UPDATE`, acctNull.String, businessID).Scan(&curBal); err != nil {
				return apperrors.NotFound("Akun kas/bank tujuan tidak ditemukan")
			}
			newBal := curBal + req.Amount
			if _, err := tx.ExecContext(ctx, `UPDATE cash_accounts SET current_balance = ?, updated_at = ? WHERE id = ?`, newBal, now, acctNull.String); err != nil {
				return apperrors.InternalError(err)
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO account_mutations (id, business_id, account_id, mutation_type, amount, balance_before, balance_after, reference_type, reference_id, notes, created_by, created_at)
				VALUES (?, ?, ?, 'SHIFT_DROP', ?, ?, ?, 'cashier_shift', ?, ?, ?, ?)
			`, uuid.NewString(), businessID, acctNull.String, req.Amount, curBal, newBal, shiftID, strings.TrimSpace(req.Notes), actorUserID, now); err != nil {
				return apperrors.InternalError(err)
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: actorUserID, Action: "SHIFT_CASH_MOVEMENT",
			EntityType: "cashier_shift", EntityID: shiftID,
			NewValue: map[string]any{"movement_type": mType, "amount": req.Amount, "notes": strings.TrimSpace(req.Notes)}, IPAddress: ip,
		})
	})
	if err != nil {
		return ShiftCashMovementDTO{}, err
	}

	items, err := s.ListShiftCashMovements(ctx, businessID, shiftID)
	if err != nil || len(items) == 0 {
		return ShiftCashMovementDTO{ID: id, ShiftID: shiftID, MovementType: mType, Amount: req.Amount, Notes: strings.TrimSpace(req.Notes), CreatedAt: now}, nil
	}
	return items[0], nil
}
