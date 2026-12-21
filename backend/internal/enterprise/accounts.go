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

func (s *Service) ListAccounts(ctx context.Context, businessID string) ([]CashAccountDTO, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT ca.id, ca.business_id, ca.store_id, COALESCE(st.name, 'Pusat / Semua Cabang'), ca.name, ca.account_type, COALESCE(ca.account_number, ''), ca.current_balance, ca.is_active, ca.created_at
		FROM cash_accounts ca
		LEFT JOIN stores st ON st.id = ca.store_id
		WHERE ca.business_id = ?
		ORDER BY ca.is_active DESC, ca.account_type ASC, ca.name ASC
	`, businessID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]CashAccountDTO, 0)
	for rows.Next() {
		var it CashAccountDTO
		var storeID sql.NullString
		if err := rows.Scan(&it.ID, &it.BusinessID, &storeID, &it.StoreName, &it.Name, &it.AccountType, &it.AccountNumber, &it.CurrentBalance, &it.IsActive, &it.CreatedAt); err != nil {
			return nil, apperrors.InternalError(err)
		}
		if storeID.Valid {
			v := storeID.String
			it.StoreID = &v
		}
		out = append(out, it)
	}
	return out, nil
}

func (s *Service) CreateAccount(ctx context.Context, businessID, userID string, req CreateCashAccountRequest, ip string) (CashAccountDTO, error) {
	name := strings.TrimSpace(req.Name)
	acctType := strings.ToUpper(strings.TrimSpace(req.AccountType))
	if len(name) < 2 || len(name) > 120 {
		return CashAccountDTO{}, apperrors.ValidationError("Nama akun harus antara 2 hingga 120 karakter")
	}
	if len(strings.TrimSpace(req.AccountNumber)) > 80 {
		return CashAccountDTO{}, apperrors.ValidationError("Nomor rekening maksimal 80 karakter")
	}
	switch acctType {
	case "CASH", "BANK", "E_WALLET", "QRIS":
	default:
		return CashAccountDTO{}, apperrors.ValidationError("Tipe akun harus CASH, BANK, E_WALLET, atau QRIS")
	}
	if req.OpeningBalance < 0 {
		return CashAccountDTO{}, apperrors.ValidationError("Saldo awal tidak boleh negatif")
	}

	var storeNull sql.NullString
	if sid := strings.TrimSpace(req.StoreID); sid != "" {
		var exists int
		if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM stores WHERE id = ? AND business_id = ?`, sid, businessID).Scan(&exists); err != nil {
			return CashAccountDTO{}, apperrors.InternalError(err)
		}
		if exists == 0 {
			return CashAccountDTO{}, apperrors.NotFound("Cabang tidak ditemukan pada bisnis ini")
		}
		storeNull = sql.NullString{String: sid, Valid: true}
	}

	id := uuid.NewString()
	now := time.Now().UTC()
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO cash_accounts (id, business_id, store_id, name, account_type, account_number, current_balance, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, TRUE, ?, ?)
		`, id, businessID, storeNull, name, acctType, strings.TrimSpace(req.AccountNumber), req.OpeningBalance, now, now); err != nil {
			return apperrors.InternalError(err)
		}
		if req.OpeningBalance > 0 {
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO account_mutations (id, business_id, account_id, mutation_type, amount, balance_before, balance_after, reference_type, notes, created_by, created_at)
				VALUES (?, ?, ?, 'IN', ?, 0, ?, 'OPENING_BALANCE', 'Saldo awal akun', ?, ?)
			`, uuid.NewString(), businessID, id, req.OpeningBalance, req.OpeningBalance, userID, now); err != nil {
				return apperrors.InternalError(err)
			}
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: userID, Action: "CASH_ACCOUNT_CREATED",
			EntityType: "cash_account", EntityID: id,
			NewValue:  map[string]any{"name": name, "type": acctType, "opening_balance": req.OpeningBalance},
			IPAddress: ip,
		})
	})
	if err != nil {
		return CashAccountDTO{}, err
	}
	return CashAccountDTO{
		ID: id, BusinessID: businessID, Name: name, AccountType: acctType,
		AccountNumber: strings.TrimSpace(req.AccountNumber), CurrentBalance: req.OpeningBalance, IsActive: true, CreatedAt: now,
	}, nil
}

func (s *Service) TransferBetweenAccounts(ctx context.Context, businessID, userID string, req TransferAccountRequest, ip string) error {
	if req.FromAccountID == "" || req.ToAccountID == "" || req.FromAccountID == req.ToAccountID {
		return apperrors.ValidationError("Pilih akun asal dan tujuan yang berbeda")
	}
	if req.Amount <= 0 {
		return apperrors.ValidationError("Nominal transfer harus lebih dari 0")
	}

	now := time.Now().UTC()
	return database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		var fromBal, toBal int64
		if err := tx.QueryRowContext(ctx, `SELECT current_balance FROM cash_accounts WHERE id = ? AND business_id = ? FOR UPDATE`, req.FromAccountID, businessID).Scan(&fromBal); err != nil {
			return apperrors.NotFound("Akun asal tidak ditemukan")
		}
		if err := tx.QueryRowContext(ctx, `SELECT current_balance FROM cash_accounts WHERE id = ? AND business_id = ? FOR UPDATE`, req.ToAccountID, businessID).Scan(&toBal); err != nil {
			return apperrors.NotFound("Akun tujuan tidak ditemukan")
		}
		if fromBal < req.Amount {
			return apperrors.New(422, "INSUFFICIENT_BALANCE", "Saldo akun asal tidak mencukupi")
		}

		if _, err := tx.ExecContext(ctx, `UPDATE cash_accounts SET current_balance = current_balance - ?, updated_at = ? WHERE id = ?`, req.Amount, now, req.FromAccountID); err != nil {
			return apperrors.InternalError(err)
		}
		if _, err := tx.ExecContext(ctx, `UPDATE cash_accounts SET current_balance = current_balance + ?, updated_at = ? WHERE id = ?`, req.Amount, now, req.ToAccountID); err != nil {
			return apperrors.InternalError(err)
		}

		notes := strings.TrimSpace(req.Notes)
		if notes == "" {
			notes = "Transfer antar akun kas/bank"
		}
		refID := uuid.NewString()
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO account_mutations (id, business_id, account_id, mutation_type, amount, balance_before, balance_after, reference_type, reference_id, notes, created_by, created_at)
			VALUES (?, ?, ?, 'TRANSFER_OUT', ?, ?, ?, 'TRANSFER', ?, ?, ?, ?),
			       (?, ?, ?, 'TRANSFER_IN', ?, ?, ?, 'TRANSFER', ?, ?, ?, ?)
		`,
			uuid.NewString(), businessID, req.FromAccountID, req.Amount, fromBal, fromBal-req.Amount, refID, notes, userID, now,
			uuid.NewString(), businessID, req.ToAccountID, req.Amount, toBal, toBal+req.Amount, refID, notes, userID, now,
		); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: userID, Action: "ACCOUNT_TRANSFER",
			EntityType: "cash_account", EntityID: req.FromAccountID,
			NewValue: map[string]any{"to_account_id": req.ToAccountID, "amount": req.Amount}, IPAddress: ip,
		})
	})
}

func (s *Service) ListAccountMutations(ctx context.Context, businessID, accountID string) ([]AccountMutationDTO, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT am.id, am.account_id, am.mutation_type, am.amount, am.balance_before, am.balance_after, COALESCE(am.reference_type, ''), COALESCE(am.notes, ''), u.name, am.created_at
		FROM account_mutations am
		INNER JOIN users u ON u.id = am.created_by
		WHERE am.business_id = ? AND am.account_id = ?
		ORDER BY am.created_at DESC
		LIMIT 100
	`, businessID, accountID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]AccountMutationDTO, 0)
	for rows.Next() {
		var m AccountMutationDTO
		if err := rows.Scan(&m.ID, &m.AccountID, &m.MutationType, &m.Amount, &m.BalanceBefore, &m.BalanceAfter, &m.ReferenceType, &m.Notes, &m.CreatedByName, &m.CreatedAt); err != nil {
			return nil, apperrors.InternalError(err)
		}
		out = append(out, m)
	}
	return out, nil
}
