package pos

import (
	"context"
	"database/sql"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	apperrors "business-management-saas/backend/pkg/errors"
)

func applyPromoInTx(
	ctx context.Context,
	tx *sql.Tx,
	businessID string,
	storeID string,
	timezone string,
	promoCode *string,
	subtotal int64,
	currentDiscount int64,
	taxPct decimal.Decimal,
) (sql.NullString, sql.NullString, int64, int64, int64, error) {
	if promoCode == nil || strings.TrimSpace(*promoCode) == "" || currentDiscount != 0 {
		return sql.NullString{}, sql.NullString{}, 0, 0, 0, nil
	}

	pCode := strings.ToUpper(strings.TrimSpace(*promoCode))
	var pID, pType, pDays, pStart, pEnd string
	var pStoreID sql.NullString
	var pVal, pMin int64
	var pMax, pLim sql.NullInt64
	var pUsed int
	var pActive bool

	if err := tx.QueryRowContext(ctx, `
		SELECT id, store_id, promo_type, discount_value, min_purchase, max_discount, COALESCE(applicable_days, ''),
			DATE_FORMAT(start_date, '%Y-%m-%d'), DATE_FORMAT(end_date, '%Y-%m-%d'), usage_limit, used_count, is_active
		FROM promotions WHERE business_id = ? AND code = ? FOR UPDATE
	`, businessID, pCode).Scan(&pID, &pStoreID, &pType, &pVal, &pMin, &pMax, &pDays, &pStart, &pEnd, &pLim, &pUsed, &pActive); err != nil {
		return sql.NullString{}, sql.NullString{}, 0, 0, 0, apperrors.ValidationError("Kode voucher tidak valid")
	}

	if pStoreID.Valid && pStoreID.String != storeID {
		return sql.NullString{}, sql.NullString{}, 0, 0, 0, apperrors.New(422, "PROMO_STORE_MISMATCH", "Kode voucher tidak berlaku untuk cabang ini")
	}

	loc, locErr := time.LoadLocation(timezone)
	if locErr != nil {
		loc = time.UTC
	}
	todayLocal := time.Now().In(loc)
	todayStr := todayLocal.Format("2006-01-02")
	if !pActive || todayStr < pStart || todayStr > pEnd || subtotal < pMin || (pLim.Valid && pUsed >= int(pLim.Int64)) {
		return sql.NullString{}, sql.NullString{}, 0, 0, 0, apperrors.New(422, "PROMO_INVALID", "Kode voucher tidak memenuhi syarat atau sudah kedaluwarsa")
	}

	if pDays != "" {
		todayWeekday := strconv.Itoa(int(todayLocal.Weekday()))
		dayAllowed := false
		for _, d := range strings.Split(pDays, ",") {
			if strings.TrimSpace(d) == todayWeekday {
				dayAllowed = true
				break
			}
		}
		if !dayAllowed {
			return sql.NullString{}, sql.NullString{}, 0, 0, 0, apperrors.New(422, "PROMO_DAY_MISMATCH", "Kode voucher tidak berlaku pada hari ini")
		}
	}

	var promoDisc int64
	if pType == "PERCENTAGE" {
		promoDisc = (subtotal*pVal + 50) / 100
		if pMax.Valid && pMax.Int64 > 0 && promoDisc > pMax.Int64 {
			promoDisc = pMax.Int64
		}
	} else {
		promoDisc = pVal
	}
	if promoDisc > subtotal {
		promoDisc = subtotal
	}

	if _, err := tx.ExecContext(ctx, `UPDATE promotions SET used_count = used_count + 1 WHERE id = ?`, pID); err != nil {
		return sql.NullString{}, sql.NullString{}, 0, 0, 0, apperrors.InternalError(err)
	}

	disc, tax, grand, err := ComputeTransactionTotals(subtotal, "FIXED", decimal.NewFromInt(promoDisc), taxPct)
	if err != nil {
		return sql.NullString{}, sql.NullString{}, 0, 0, 0, apperrors.ValidationError(err.Error())
	}

	return sql.NullString{String: pID, Valid: true}, sql.NullString{String: pCode, Valid: true}, disc, tax, grand, nil
}

func applyLoyaltyRedeemInTx(
	ctx context.Context,
	tx *sql.Tx,
	businessID string,
	customerID *string,
	redeemReq int,
	subtotal int64,
	currentDiscount int64,
	taxPct decimal.Decimal,
) (int, int64, int64, int64, int64, error) {
	if redeemReq <= 0 || customerID == nil || strings.TrimSpace(*customerID) == "" {
		return 0, 0, currentDiscount, 0, 0, nil
	}

	var curPts int
	var redeemVal int64 = 100
	var loyaltyEnabled = true
	_ = tx.QueryRowContext(ctx, `SELECT is_enabled, redeem_value_per_point FROM loyalty_settings WHERE business_id = ?`, businessID).Scan(&loyaltyEnabled, &redeemVal)
	if !loyaltyEnabled {
		return 0, 0, 0, 0, 0, apperrors.ValidationError("Program poin loyalitas sedang nonaktif")
	}

	if err := tx.QueryRowContext(ctx, `SELECT loyalty_points FROM customers WHERE id = ? AND business_id = ? FOR UPDATE`, strings.TrimSpace(*customerID), businessID).Scan(&curPts); err != nil {
		return 0, 0, 0, 0, 0, apperrors.NotFound("Pelanggan tidak ditemukan")
	}
	if curPts < redeemReq {
		return 0, 0, 0, 0, 0, apperrors.New(422, "INSUFFICIENT_POINTS", "Poin pelanggan tidak mencukupi")
	}

	pointsDiscount := int64(redeemReq) * redeemVal
	combinedDisc := currentDiscount + pointsDiscount
	if combinedDisc > subtotal {
		combinedDisc = subtotal
		pointsDiscount = subtotal - currentDiscount
	}

	disc, tax, grand, err := ComputeTransactionTotals(subtotal, "FIXED", decimal.NewFromInt(combinedDisc), taxPct)
	if err != nil {
		return 0, 0, 0, 0, 0, apperrors.ValidationError(err.Error())
	}
	return redeemReq, pointsDiscount, disc, tax, grand, nil
}

func linkShiftAndAwardPointsInTx(
	ctx context.Context,
	tx *sql.Tx,
	businessID, storeID, userID, saleID string,
	reqShiftID *string,
	customerIDNull, promoIDNull, promoCodeNull sql.NullString,
	subtotal, discountAmount int64,
	pointsRedeemed int,
	pointsDiscount int64,
	now time.Time,
) error {
	var shiftIDNull sql.NullString
	if reqShiftID != nil && strings.TrimSpace(*reqShiftID) != "" {
		shiftIDNull = sql.NullString{String: strings.TrimSpace(*reqShiftID), Valid: true}
	} else {
		var openShiftID string
		if err := tx.QueryRowContext(ctx, `SELECT id FROM cashier_shifts WHERE business_id = ? AND store_id = ? AND cashier_id = ? AND status = 'OPEN' ORDER BY opened_at DESC LIMIT 1`, businessID, storeID, userID).Scan(&openShiftID); err == nil {
			shiftIDNull = sql.NullString{String: openShiftID, Valid: true}
		}
	}

	var pointsEarned int
	if customerIDNull.Valid {
		var earnPerPt int64 = 10000
		var silverMin, goldMin, platMin = 100, 500, 1500
		var loyaltyEnabled = true
		_ = tx.QueryRowContext(ctx, `SELECT is_enabled, earn_amount_per_point, silver_min_points, gold_min_points, platinum_min_points FROM loyalty_settings WHERE business_id = ?`, businessID).Scan(&loyaltyEnabled, &earnPerPt, &silverMin, &goldMin, &platMin)
		if loyaltyEnabled && earnPerPt > 0 {
			pointsEarned = int((subtotal - discountAmount) / earnPerPt)
		}
		if pointsRedeemed > 0 || pointsEarned > 0 {
			if _, err := tx.ExecContext(ctx, `
				UPDATE customers
				SET loyalty_points = loyalty_points - ? + ?,
					lifetime_points = lifetime_points + ?,
					loyalty_tier = CASE
						WHEN lifetime_points + ? >= ? THEN 'PLATINUM'
						WHEN lifetime_points + ? >= ? THEN 'GOLD'
						WHEN lifetime_points + ? >= ? THEN 'SILVER'
						ELSE 'BRONZE'
					END
				WHERE id = ? AND business_id = ?
			`, pointsRedeemed, pointsEarned, pointsEarned, pointsEarned, platMin, pointsEarned, goldMin, pointsEarned, silverMin, customerIDNull.String, businessID); err != nil {
				return apperrors.InternalError(err)
			}
			if pointsRedeemed > 0 {
				_, _ = tx.ExecContext(ctx, `INSERT INTO customer_point_logs (id, business_id, customer_id, sale_id, log_type, points, notes, created_by, created_at) VALUES (?, ?, ?, ?, 'REDEEM', ?, 'Penukaran poin di POS', ?, ?)`, uuid.NewString(), businessID, customerIDNull.String, saleID, -pointsRedeemed, userID, now)
			}
			if pointsEarned > 0 {
				_, _ = tx.ExecContext(ctx, `INSERT INTO customer_point_logs (id, business_id, customer_id, sale_id, log_type, points, notes, created_by, created_at) VALUES (?, ?, ?, ?, 'EARN', ?, 'Perolehan poin transaksi POS', ?, ?)`, uuid.NewString(), businessID, customerIDNull.String, saleID, pointsEarned, userID, now)
			}
		}
	}

	if shiftIDNull.Valid || promoIDNull.Valid || pointsEarned > 0 || pointsRedeemed > 0 {
		if _, err := tx.ExecContext(ctx, `
			UPDATE sales SET shift_id = ?, promo_id = ?, promo_code_snapshot = ?, points_earned = ?, points_redeemed = ?, points_discount = ?
			WHERE id = ?
		`, shiftIDNull, promoIDNull, promoCodeNull, pointsEarned, pointsRedeemed, pointsDiscount, saleID); err != nil {
			return apperrors.InternalError(err)
		}
	}
	return nil
}

func reversePromoAndPointsOnVoidInTx(
	ctx context.Context,
	tx *sql.Tx,
	businessID, saleID, trxNumber, actorUserID string,
	now time.Time,
) {
	var voidPromoID, voidCustID sql.NullString
	var voidPtsEarned, voidPtsRedeemed int
	if err := tx.QueryRowContext(ctx, `SELECT promo_id, customer_id, points_earned, points_redeemed FROM sales WHERE id = ?`, saleID).Scan(&voidPromoID, &voidCustID, &voidPtsEarned, &voidPtsRedeemed); err == nil {
		if voidPromoID.Valid {
			_, _ = tx.ExecContext(ctx, `UPDATE promotions SET used_count = GREATEST(0, used_count - 1) WHERE id = ?`, voidPromoID.String)
		}
		if voidCustID.Valid && (voidPtsEarned > 0 || voidPtsRedeemed > 0) {
			netDelta := voidPtsRedeemed - voidPtsEarned
			_, _ = tx.ExecContext(ctx, `
				UPDATE customers
				SET loyalty_points = GREATEST(0, loyalty_points + ?),
					lifetime_points = GREATEST(0, lifetime_points - ?)
				WHERE id = ? AND business_id = ?
			`, netDelta, voidPtsEarned, voidCustID.String, businessID)
			_, _ = tx.ExecContext(ctx, `
				INSERT INTO customer_point_logs (id, business_id, customer_id, sale_id, log_type, points, notes, created_by, created_at)
				VALUES (?, ?, ?, ?, 'ADJUST', ?, ?, ?, ?)
			`, uuid.NewString(), businessID, voidCustID.String, saleID, netDelta, "Pembatalan poin karena void "+trxNumber, actorUserID, now)
		}
	}
}
