package enterprise

import (
	"context"
	"database/sql"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/internal/authorization"
	"business-management-saas/backend/pkg/database"
	apperrors "business-management-saas/backend/pkg/errors"
)

// --- Inventory Batches & Expiry Dates ---

func (s *Service) ListBatches(ctx context.Context, businessID, storeID string) ([]InventoryBatchDTO, error) {
	var storeNull sql.NullString
	if strings.TrimSpace(storeID) != "" {
		storeNull = sql.NullString{String: strings.TrimSpace(storeID), Valid: true}
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT ib.id, ib.store_id, st.name, ib.product_id, pr.name, COALESCE(pr.sku, ''), pr.unit,
			ib.batch_number, DATE_FORMAT(ib.expiry_date, '%Y-%m-%d'), ib.quantity, COALESCE(ib.notes, '')
		FROM inventory_batches ib
		INNER JOIN stores st ON st.id = ib.store_id
		INNER JOIN products pr ON pr.id = ib.product_id
		WHERE ib.business_id = ? AND (? IS NULL OR ib.store_id = ?)
		ORDER BY ib.expiry_date ASC, pr.name ASC
	`, businessID, storeNull, storeNull)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	today := time.Now().UTC().Add(7 * time.Hour).Truncate(24 * time.Hour)
	out := make([]InventoryBatchDTO, 0)
	for rows.Next() {
		var b InventoryBatchDTO
		if err := rows.Scan(&b.ID, &b.StoreID, &b.StoreName, &b.ProductID, &b.ProductName, &b.SKU, &b.Unit, &b.BatchNumber, &b.ExpiryDate, &b.Quantity, &b.Notes); err != nil {
			return nil, apperrors.InternalError(err)
		}
		if exp, err := time.Parse("2006-01-02", b.ExpiryDate); err == nil {
			days := int(exp.Sub(today).Hours() / 24)
			b.DaysToExpiry = days
			switch {
			case days < 0:
				b.ExpiryStatus = "EXPIRED"
			case days <= 30:
				b.ExpiryStatus = "EXPIRING_SOON"
			default:
				b.ExpiryStatus = "SAFE"
			}
		}
		out = append(out, b)
	}
	return out, nil
}

func (s *Service) CreateBatch(ctx context.Context, businessID, storeID, userID string, req CreateBatchRequest, ip string) (InventoryBatchDTO, error) {
	if strings.TrimSpace(req.ProductID) == "" || strings.TrimSpace(req.BatchNumber) == "" {
		return InventoryBatchDTO{}, apperrors.ValidationError("Produk dan nomor batch wajib diisi")
	}
	if len(strings.TrimSpace(req.BatchNumber)) > 80 {
		return InventoryBatchDTO{}, apperrors.ValidationError("Nomor batch maksimal 80 karakter")
	}
	var prodExists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM products WHERE id = ? AND business_id = ?`, strings.TrimSpace(req.ProductID), businessID).Scan(&prodExists); err != nil {
		return InventoryBatchDTO{}, apperrors.InternalError(err)
	}
	if prodExists == 0 {
		return InventoryBatchDTO{}, apperrors.NotFound("Produk tidak ditemukan pada bisnis ini")
	}
	if _, err := time.Parse("2006-01-02", req.ExpiryDate); err != nil {
		return InventoryBatchDTO{}, apperrors.ValidationError("Format tanggal kedaluwarsa harus YYYY-MM-DD")
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO inventory_batches (id, business_id, store_id, product_id, batch_number, expiry_date, quantity, notes, created_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
		`, id, businessID, storeID, req.ProductID, strings.TrimSpace(req.BatchNumber), req.ExpiryDate, req.Quantity, strings.TrimSpace(req.Notes), userID, now, now); err != nil {
			return apperrors.InternalError(err)
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: userID, Action: "BATCH_CREATED",
			EntityType: "inventory_batch", EntityID: id,
			NewValue: map[string]any{"batch_number": req.BatchNumber, "expiry_date": req.ExpiryDate, "quantity": req.Quantity}, IPAddress: ip,
		})
	})
	if err != nil {
		return InventoryBatchDTO{}, err
	}
	return InventoryBatchDTO{ID: id, StoreID: storeID, ProductID: req.ProductID, BatchNumber: req.BatchNumber, ExpiryDate: req.ExpiryDate, Quantity: req.Quantity}, nil
}

// --- Branch Cashier Schedules & Branch Staff Status (Store Manager) ---

func (s *Service) ListBranchStaff(ctx context.Context, businessID, storeID string) ([]BranchStaffDTO, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT DISTINCT m.id, u.id, u.name, u.email, r.name, m.status
		FROM memberships m
		INNER JOIN users u ON u.id = m.user_id
		INNER JOIN membership_roles mr ON mr.membership_id = m.id
		INNER JOIN roles r ON r.id = mr.role_id
		INNER JOIN user_store_access usa ON usa.business_id = m.business_id AND usa.user_id = m.user_id
		WHERE m.business_id = ? AND usa.store_id = ? AND r.name = 'CASHIER'
		ORDER BY u.name ASC
	`, businessID, storeID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]BranchStaffDTO, 0)
	for rows.Next() {
		var it BranchStaffDTO
		if err := rows.Scan(&it.MembershipID, &it.UserID, &it.Name, &it.Email, &it.Role, &it.Status); err != nil {
			return nil, apperrors.InternalError(err)
		}
		out = append(out, it)
	}
	return out, nil
}

func (s *Service) UpdateBranchCashierStatus(ctx context.Context, businessID, storeID, actorUserID, membershipID, status, ip string) error {
	st := strings.ToUpper(strings.TrimSpace(status))
	if st != "ACTIVE" && st != "INACTIVE" {
		return apperrors.ValidationError("Status harus ACTIVE atau INACTIVE")
	}
	// Ensure target membership is a CASHIER assigned to storeID
	var count int
	err := s.db.QueryRowContext(ctx, `
		SELECT COUNT(*)
		FROM memberships m
		INNER JOIN membership_roles mr ON mr.membership_id = m.id
		INNER JOIN roles r ON r.id = mr.role_id
		INNER JOIN user_store_access usa ON usa.business_id = m.business_id AND usa.user_id = m.user_id
		WHERE m.id = ? AND m.business_id = ? AND usa.store_id = ? AND r.name = 'CASHIER'
	`, membershipID, businessID, storeID).Scan(&count)
	if err != nil {
		return apperrors.InternalError(err)
	}
	if count == 0 {
		return apperrors.NotFound("Kasir cabang tidak ditemukan")
	}

	return database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `UPDATE memberships SET status = ?, updated_at = ? WHERE id = ? AND business_id = ?`, st, time.Now().UTC(), membershipID, businessID); err != nil {
			return apperrors.InternalError(err)
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: actorUserID, Action: "BRANCH_CASHIER_STATUS_UPDATED",
			EntityType: "membership", EntityID: membershipID,
			NewValue: map[string]any{"store_id": storeID, "status": st}, IPAddress: ip,
		})
	})
}

func (s *Service) ListSchedules(ctx context.Context, businessID, storeID string) ([]CashierScheduleDTO, error) {
	var storeNull sql.NullString
	if strings.TrimSpace(storeID) != "" {
		storeNull = sql.NullString{String: strings.TrimSpace(storeID), Valid: true}
	}
	rows, err := s.db.QueryContext(ctx, `
		SELECT cs.id, cs.store_id, st.name, cs.user_id, u.name, DATE_FORMAT(cs.shift_date, '%Y-%m-%d'),
			cs.shift_name, cs.start_time, cs.end_time, cs.status, COALESCE(cs.notes, '')
		FROM cashier_schedules cs
		INNER JOIN stores st ON st.id = cs.store_id
		INNER JOIN users u ON u.id = cs.user_id
		WHERE cs.business_id = ? AND (? IS NULL OR cs.store_id = ?)
		ORDER BY cs.shift_date DESC, cs.start_time ASC
		LIMIT 100
	`, businessID, storeNull, storeNull)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]CashierScheduleDTO, 0)
	for rows.Next() {
		var it CashierScheduleDTO
		if err := rows.Scan(&it.ID, &it.StoreID, &it.StoreName, &it.UserID, &it.UserName, &it.ShiftDate, &it.ShiftName, &it.StartTime, &it.EndTime, &it.Status, &it.Notes); err != nil {
			return nil, apperrors.InternalError(err)
		}
		out = append(out, it)
	}
	return out, nil
}

func (s *Service) CreateSchedule(ctx context.Context, businessID, storeID, actorUserID string, req CreateScheduleRequest) (CashierScheduleDTO, error) {
	if strings.TrimSpace(req.UserID) == "" || strings.TrimSpace(req.ShiftName) == "" {
		return CashierScheduleDTO{}, apperrors.ValidationError("Kasir dan nama shift wajib diisi")
	}
	if len(strings.TrimSpace(req.ShiftName)) > 50 {
		return CashierScheduleDTO{}, apperrors.ValidationError("Nama shift maksimal 50 karakter")
	}
	if len(strings.TrimSpace(req.StartTime)) > 10 || len(strings.TrimSpace(req.EndTime)) > 10 {
		return CashierScheduleDTO{}, apperrors.ValidationError("Format jam shift maksimal 10 karakter")
	}
	var memberExists int
	if err := s.db.QueryRowContext(ctx, `SELECT COUNT(*) FROM memberships WHERE business_id = ? AND user_id = ? AND status = 'ACTIVE'`, businessID, strings.TrimSpace(req.UserID)).Scan(&memberExists); err != nil {
		return CashierScheduleDTO{}, apperrors.InternalError(err)
	}
	if memberExists == 0 {
		return CashierScheduleDTO{}, apperrors.NotFound("Kasir aktif tidak ditemukan pada bisnis ini")
	}
	if _, err := time.Parse("2006-01-02", req.ShiftDate); err != nil {
		return CashierScheduleDTO{}, apperrors.ValidationError("Format tanggal shift harus YYYY-MM-DD")
	}
	id := uuid.NewString()
	now := time.Now().UTC()
	if _, err := s.db.ExecContext(ctx, `
		INSERT INTO cashier_schedules (id, business_id, store_id, user_id, shift_date, shift_name, start_time, end_time, status, notes, created_by, created_at, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?, 'SCHEDULED', ?, ?, ?, ?)
	`, id, businessID, storeID, req.UserID, req.ShiftDate, strings.TrimSpace(req.ShiftName), strings.TrimSpace(req.StartTime), strings.TrimSpace(req.EndTime), strings.TrimSpace(req.Notes), actorUserID, now, now); err != nil {
		return CashierScheduleDTO{}, apperrors.InternalError(err)
	}
	return CashierScheduleDTO{
		ID: id, StoreID: storeID, UserID: req.UserID, ShiftDate: req.ShiftDate,
		ShiftName: req.ShiftName, StartTime: req.StartTime, EndTime: req.EndTime, Status: "SCHEDULED",
	}, nil
}

func (s *Service) UpdateScheduleStatus(ctx context.Context, businessID, scheduleID, actorUserID, status, ip string) error {
	st := strings.ToUpper(strings.TrimSpace(status))
	switch st {
	case "SCHEDULED", "COMPLETED", "ABSENT":
	default:
		return apperrors.ValidationError("Status jadwal harus SCHEDULED, COMPLETED, atau ABSENT")
	}

	return database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		var storeID, currentStatus string
		err := tx.QueryRowContext(ctx, `
			SELECT store_id, status
			FROM cashier_schedules
			WHERE id = ? AND business_id = ?
			FOR UPDATE
		`, scheduleID, businessID).Scan(&storeID, &currentStatus)
		if err == sql.ErrNoRows {
			return apperrors.NotFound("Jadwal tidak ditemukan")
		}
		if err != nil {
			return apperrors.InternalError(err)
		}

		if tc, ok := authorization.GetTenantContext(ctx); ok {
			if _, err := authorization.ResolveStore(ctx, tx, businessID, actorUserID, tc.RoleName, storeID, false); err != nil {
				return err
			}
		}

		if currentStatus != "SCHEDULED" || st == currentStatus {
			return apperrors.New(422, "INVALID_STATUS_TRANSITION", "Status jadwal hanya dapat diubah dari SCHEDULED ke COMPLETED atau ABSENT")
		}

		if _, err := tx.ExecContext(ctx, `UPDATE cashier_schedules SET status = ?, updated_at = ? WHERE id = ? AND business_id = ?`, st, time.Now().UTC(), scheduleID, businessID); err != nil {
			return apperrors.InternalError(err)
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID,
			UserID:     actorUserID,
			Action:     "SCHEDULE_STATUS_UPDATED",
			EntityType: "cashier_schedule",
			EntityID:   scheduleID,
			OldValue:   map[string]any{"status": currentStatus},
			NewValue:   map[string]any{"status": st, "store_id": storeID},
			IPAddress:  ip,
		})
	})
}

// --- Receipt File Upload Helper ---

func SaveReceiptUpload(r *http.Request, businessID string) (string, error) {
	if err := r.ParseMultipartForm(5 << 20); err != nil {
		return "", apperrors.ValidationError("Ukuran file maksimal 5MB")
	}
	file, header, err := r.FormFile("file")
	if err != nil {
		return "", apperrors.ValidationError("File bukti nota wajib diunggah")
	}
	defer func() { _ = file.Close() }()

	ext := strings.ToLower(filepath.Ext(header.Filename))
	switch ext {
	case ".jpg", ".jpeg", ".png", ".webp", ".pdf":
	default:
		return "", apperrors.ValidationError("Format file harus JPG, PNG, WEBP, atau PDF")
	}

	sniff := make([]byte, 512)
	n, _ := file.Read(sniff)
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return "", apperrors.InternalError(err)
	}
	mimeType := http.DetectContentType(sniff[:n])
	switch mimeType {
	case "image/jpeg", "image/png", "image/webp", "application/pdf":
	default:
		return "", apperrors.ValidationError("Isi file harus berupa gambar JPG/PNG/WEBP atau PDF yang valid")
	}

	dir := filepath.Join("uploads", "receipts", businessID)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", apperrors.InternalError(err)
	}

	filename := fmt.Sprintf("%s%s", uuid.NewString(), ext)
	dstPath := filepath.Join(dir, filename)
	dst, err := os.Create(dstPath)
	if err != nil {
		return "", apperrors.InternalError(err)
	}
	defer func() { _ = dst.Close() }()

	if _, err := io.Copy(dst, io.LimitReader(file, 5<<20)); err != nil {
		return "", apperrors.InternalError(err)
	}

	return fmt.Sprintf("/api/v1/uploads/receipts/%s", filename), nil
}
