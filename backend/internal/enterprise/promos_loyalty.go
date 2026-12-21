package enterprise

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/pkg/database"
	apperrors "business-management-saas/backend/pkg/errors"
)

func (s *Service) ListPromotions(ctx context.Context, businessID string, activeOnly bool) ([]PromotionDTO, error) {
	query := `
		SELECT p.id, p.store_id, COALESCE(st.name, ''), p.code, p.name, p.promo_type, p.discount_value, p.min_purchase, p.max_discount,
			p.bundle_product_id, COALESCE(pr.name, ''), p.bundle_min_qty, p.bundle_price,
			COALESCE(p.applicable_days, ''), DATE_FORMAT(p.start_date, '%Y-%m-%d'), DATE_FORMAT(p.end_date, '%Y-%m-%d'),
			p.usage_limit, p.used_count, p.is_active
		FROM promotions p
		LEFT JOIN stores st ON st.id = p.store_id
		LEFT JOIN products pr ON pr.id = p.bundle_product_id
		WHERE p.business_id = ?
	`
	if activeOnly {
		query += ` AND p.is_active = TRUE`
	}
	query += ` ORDER BY p.is_active DESC, p.created_at DESC`

	rows, err := s.db.QueryContext(ctx, query, businessID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]PromotionDTO, 0)
	for rows.Next() {
		var it PromotionDTO
		var storeID, code, bProdID, bMinQty sql.NullString
		var maxDisc, bPrice sql.NullInt64
		var usageLim sql.NullInt64
		if err := rows.Scan(
			&it.ID, &storeID, &it.StoreName, &code, &it.Name, &it.PromoType, &it.DiscountValue, &it.MinPurchase, &maxDisc,
			&bProdID, &it.BundleProduct, &bMinQty, &bPrice,
			&it.ApplicableDays, &it.StartDate, &it.EndDate, &usageLim, &it.UsedCount, &it.IsActive,
		); err != nil {
			return nil, apperrors.InternalError(err)
		}
		if storeID.Valid {
			v := storeID.String
			it.StoreID = &v
		}
		if code.Valid {
			v := code.String
			it.Code = &v
		}
		if maxDisc.Valid {
			v := maxDisc.Int64
			it.MaxDiscount = &v
		}
		if bProdID.Valid {
			v := bProdID.String
			it.BundleProductID = &v
		}
		if bMinQty.Valid {
			v := bMinQty.String
			it.BundleMinQty = &v
		}
		if bPrice.Valid {
			v := bPrice.Int64
			it.BundlePrice = &v
		}
		if usageLim.Valid {
			v := int(usageLim.Int64)
			it.UsageLimit = &v
		}
		out = append(out, it)
	}
	return out, nil
}

func (s *Service) CreatePromotion(ctx context.Context, businessID, userID string, req CreatePromotionRequest, ip string) (PromotionDTO, error) {
	name := strings.TrimSpace(req.Name)
	pType := strings.ToUpper(strings.TrimSpace(req.PromoType))
	if len(name) < 2 || len(name) > 150 {
		return PromotionDTO{}, apperrors.ValidationError("Nama promo harus antara 2 hingga 150 karakter")
	}
	if len(strings.TrimSpace(req.Code)) > 50 {
		return PromotionDTO{}, apperrors.ValidationError("Kode voucher maksimal 50 karakter")
	}
	switch pType {
	case "PERCENTAGE", "FIXED", "BUNDLE":
	default:
		return PromotionDTO{}, apperrors.ValidationError("Tipe promo harus PERCENTAGE, FIXED, atau BUNDLE")
	}
	if _, err := time.Parse("2006-01-02", req.StartDate); err != nil {
		return PromotionDTO{}, apperrors.ValidationError("Format start_date harus YYYY-MM-DD")
	}
	if _, err := time.Parse("2006-01-02", req.EndDate); err != nil {
		return PromotionDTO{}, apperrors.ValidationError("Format end_date harus YYYY-MM-DD")
	}

	var codeNull sql.NullString
	if c := strings.ToUpper(strings.TrimSpace(req.Code)); c != "" {
		codeNull = sql.NullString{String: c, Valid: true}
	}
	var maxDiscNull, bPriceNull sql.NullInt64
	if req.MaxDiscount != nil && *req.MaxDiscount > 0 {
		maxDiscNull = sql.NullInt64{Int64: *req.MaxDiscount, Valid: true}
	}
	if req.BundlePrice != nil && *req.BundlePrice > 0 {
		bPriceNull = sql.NullInt64{Int64: *req.BundlePrice, Valid: true}
	}
	var bProdNull, bQtyNull sql.NullString
	if strings.TrimSpace(req.BundleProductID) != "" {
		bProdNull = sql.NullString{String: strings.TrimSpace(req.BundleProductID), Valid: true}
	}
	if strings.TrimSpace(req.BundleMinQty) != "" {
		bQtyNull = sql.NullString{String: strings.TrimSpace(req.BundleMinQty), Valid: true}
	}
	var limitNull sql.NullInt64
	if req.UsageLimit != nil && *req.UsageLimit > 0 {
		limitNull = sql.NullInt64{Int64: int64(*req.UsageLimit), Valid: true}
	}

	var storeNull sql.NullString
	if sid := strings.TrimSpace(req.StoreID); sid != "" {
		storeNull = sql.NullString{String: sid, Valid: true}
	}

	id := uuid.NewString()
	now := time.Now().UTC()
	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO promotions (id, business_id, store_id, code, name, promo_type, discount_value, min_purchase, max_discount, bundle_product_id, bundle_min_qty, bundle_price, applicable_days, start_date, end_date, usage_limit, used_count, is_active, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, TRUE, ?, ?)
		`, id, businessID, storeNull, codeNull, name, pType, req.DiscountValue, req.MinPurchase, maxDiscNull, bProdNull, bQtyNull, bPriceNull, strings.TrimSpace(req.ApplicableDays), req.StartDate, req.EndDate, limitNull, now, now); err != nil {
			if strings.Contains(strings.ToLower(err.Error()), "duplicate") {
				return apperrors.New(409, "DUPLICATE_RESOURCE", "Kode voucher sudah digunakan")
			}
			return apperrors.InternalError(err)
		}
		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: userID, Action: "PROMO_CREATED",
			EntityType: "promotion", EntityID: id,
			NewValue: map[string]any{"name": name, "code": codeNull.String, "type": pType}, IPAddress: ip,
		})
	})
	if err != nil {
		return PromotionDTO{}, err
	}
	return PromotionDTO{
		ID: id, Name: name, PromoType: pType, DiscountValue: req.DiscountValue,
		MinPurchase: req.MinPurchase, ApplicableDays: strings.TrimSpace(req.ApplicableDays),
		StartDate: req.StartDate, EndDate: req.EndDate, IsActive: true,
	}, nil
}

func (s *Service) TogglePromotion(ctx context.Context, businessID, promoID string, active bool) error {
	res, err := s.db.ExecContext(ctx, `UPDATE promotions SET is_active = ?, updated_at = ? WHERE id = ? AND business_id = ?`, active, time.Now().UTC(), promoID, businessID)
	if err != nil {
		return apperrors.InternalError(err)
	}
	aff, _ := res.RowsAffected()
	if aff == 0 {
		return apperrors.NotFound("Promo tidak ditemukan")
	}
	return nil
}

func (s *Service) ValidatePromo(ctx context.Context, businessID string, req ValidatePromoRequest) (ValidatePromoResponse, error) {
	code := strings.ToUpper(strings.TrimSpace(req.Code))
	if code == "" {
		return ValidatePromoResponse{}, apperrors.ValidationError("Kode promo wajib diisi")
	}

	var p PromotionDTO
	var promoStoreID sql.NullString
	var maxDisc sql.NullInt64
	var usageLim sql.NullInt64
	err := s.db.QueryRowContext(ctx, `
		SELECT id, store_id, COALESCE(code, ''), name, promo_type, discount_value, min_purchase, max_discount,
			COALESCE(applicable_days, ''), DATE_FORMAT(start_date, '%Y-%m-%d'), DATE_FORMAT(end_date, '%Y-%m-%d'),
			usage_limit, used_count, is_active
		FROM promotions
		WHERE business_id = ? AND code = ?
		LIMIT 1
	`, businessID, code).Scan(
		&p.ID, &promoStoreID, &code, &p.Name, &p.PromoType, &p.DiscountValue, &p.MinPurchase, &maxDisc,
		&p.ApplicableDays, &p.StartDate, &p.EndDate, &usageLim, &p.UsedCount, &p.IsActive,
	)
	if err == sql.ErrNoRows {
		return ValidatePromoResponse{}, apperrors.NotFound("Kode voucher tidak ditemukan")
	}
	if err != nil {
		return ValidatePromoResponse{}, apperrors.InternalError(err)
	}
	if promoStoreID.Valid && strings.TrimSpace(req.StoreID) != "" && promoStoreID.String != strings.TrimSpace(req.StoreID) {
		return ValidatePromoResponse{}, apperrors.New(422, "PROMO_STORE_MISMATCH", "Kode voucher ini tidak berlaku untuk cabang yang sedang aktif")
	}
	if !p.IsActive {
		return ValidatePromoResponse{}, apperrors.New(422, "PROMO_INACTIVE", "Promo sudah dinonaktifkan")
	}

	var tz string
	_ = s.db.QueryRowContext(ctx, `SELECT timezone FROM businesses WHERE id = ?`, businessID).Scan(&tz)
	loc, locErr := time.LoadLocation(tz)
	if locErr != nil {
		loc = time.UTC
	}
	todayLocal := time.Now().In(loc)
	todayStr := todayLocal.Format("2006-01-02")
	if todayStr < p.StartDate || todayStr > p.EndDate {
		return ValidatePromoResponse{}, apperrors.New(422, "PROMO_EXPIRED", fmt.Sprintf("Promo berlaku %s s/d %s", p.StartDate, p.EndDate))
	}
	if p.ApplicableDays != "" {
		todayWeekday := strconv.Itoa(int(todayLocal.Weekday())) // 0=Sun..6=Sat
		allowed := false
		for _, d := range strings.Split(p.ApplicableDays, ",") {
			if strings.TrimSpace(d) == todayWeekday {
				allowed = true
				break
			}
		}
		if !allowed {
			return ValidatePromoResponse{}, apperrors.New(422, "PROMO_DAY_MISMATCH", "Promo tidak berlaku pada hari ini")
		}
	}
	if usageLim.Valid && p.UsedCount >= int(usageLim.Int64) {
		return ValidatePromoResponse{}, apperrors.New(422, "PROMO_LIMIT_REACHED", "Kuota penggunaan voucher sudah habis")
	}
	if req.Subtotal < p.MinPurchase {
		return ValidatePromoResponse{}, apperrors.New(422, "MIN_PURCHASE_NOT_MET", fmt.Sprintf("Minimal belanja Rp %d untuk promo ini", p.MinPurchase))
	}

	var discount int64
	switch p.PromoType {
	case "PERCENTAGE":
		discount = (req.Subtotal*p.DiscountValue + 50) / 100
		if maxDisc.Valid && maxDisc.Int64 > 0 && discount > maxDisc.Int64 {
			discount = maxDisc.Int64
		}
	case "FIXED":
		discount = p.DiscountValue
	case "BUNDLE":
		discount = p.DiscountValue
	}
	if discount > req.Subtotal {
		discount = req.Subtotal
	}

	return ValidatePromoResponse{
		PromotionID:    p.ID,
		Code:           code,
		Name:           p.Name,
		PromoType:      p.PromoType,
		DiscountAmount: discount,
	}, nil
}

// --- Loyalty Settings & Member Points ---

func (s *Service) GetLoyaltySettings(ctx context.Context, businessID string) (LoyaltySettingsDTO, error) {
	var st LoyaltySettingsDTO
	err := s.db.QueryRowContext(ctx, `
		SELECT business_id, is_enabled, earn_amount_per_point, redeem_value_per_point, silver_min_points, gold_min_points, platinum_min_points
		FROM loyalty_settings
		WHERE business_id = ?
	`, businessID).Scan(&st.BusinessID, &st.IsEnabled, &st.EarnAmountPerPoint, &st.RedeemValuePerPoint, &st.SilverMinPoints, &st.GoldMinPoints, &st.PlatinumMinPoints)
	if err == sql.ErrNoRows {
		return LoyaltySettingsDTO{
			BusinessID:          businessID,
			IsEnabled:           true,
			EarnAmountPerPoint:  10000,
			RedeemValuePerPoint: 100,
			SilverMinPoints:     100,
			GoldMinPoints:       500,
			PlatinumMinPoints:   1500,
		}, nil
	}
	if err != nil {
		return LoyaltySettingsDTO{}, apperrors.InternalError(err)
	}
	return st, nil
}

func (s *Service) UpdateLoyaltySettings(ctx context.Context, businessID, userID string, req LoyaltySettingsDTO, ip string) (LoyaltySettingsDTO, error) {
	if req.EarnAmountPerPoint <= 0 || req.RedeemValuePerPoint < 0 {
		return LoyaltySettingsDTO{}, apperrors.ValidationError("Konfigurasi nilai poin tidak valid")
	}
	now := time.Now().UTC()
	_, err := s.db.ExecContext(ctx, `
		INSERT INTO loyalty_settings (business_id, is_enabled, earn_amount_per_point, redeem_value_per_point, silver_min_points, gold_min_points, platinum_min_points, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON DUPLICATE KEY UPDATE
			is_enabled = VALUES(is_enabled),
			earn_amount_per_point = VALUES(earn_amount_per_point),
			redeem_value_per_point = VALUES(redeem_value_per_point),
			silver_min_points = VALUES(silver_min_points),
			gold_min_points = VALUES(gold_min_points),
			platinum_min_points = VALUES(platinum_min_points),
			updated_at = VALUES(updated_at)
	`, businessID, req.IsEnabled, req.EarnAmountPerPoint, req.RedeemValuePerPoint, req.SilverMinPoints, req.GoldMinPoints, req.PlatinumMinPoints, now)
	if err != nil {
		return LoyaltySettingsDTO{}, apperrors.InternalError(err)
	}
	req.BusinessID = businessID
	return req, nil
}

func (s *Service) ListLoyaltyMembers(ctx context.Context, businessID string) ([]CustomerLoyaltyDTO, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, COALESCE(phone, ''), loyalty_points, lifetime_points, loyalty_tier
		FROM customers
		WHERE business_id = ? AND is_active = TRUE
		ORDER BY lifetime_points DESC, name ASC
		LIMIT 100
	`, businessID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]CustomerLoyaltyDTO, 0)
	for rows.Next() {
		var c CustomerLoyaltyDTO
		if err := rows.Scan(&c.CustomerID, &c.CustomerName, &c.Phone, &c.LoyaltyPoints, &c.LifetimePoints, &c.LoyaltyTier); err != nil {
			return nil, apperrors.InternalError(err)
		}
		out = append(out, c)
	}
	return out, nil
}
