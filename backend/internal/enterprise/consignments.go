package enterprise

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/shopspring/decimal"

	"business-management-saas/backend/internal/audit"
	"business-management-saas/backend/pkg/database"
	apperrors "business-management-saas/backend/pkg/errors"
)

func (s *Service) ListConsignments(ctx context.Context, businessID, storeID string) ([]ConsignmentDTO, error) {
	var storeNull sql.NullString
	if strings.TrimSpace(storeID) != "" {
		storeNull = sql.NullString{String: strings.TrimSpace(storeID), Valid: true}
	}

	rows, err := s.db.QueryContext(ctx, `
		SELECT c.id, c.store_id, st.name, c.supplier_id, sup.name, c.consignment_number, c.status,
			COALESCE(c.notes, ''), u.name, c.created_at
		FROM consignments c
		INNER JOIN stores st ON st.id = c.store_id
		INNER JOIN suppliers sup ON sup.id = c.supplier_id
		INNER JOIN users u ON u.id = c.created_by
		WHERE c.business_id = ? AND (? IS NULL OR c.store_id = ?)
		ORDER BY c.created_at DESC
		LIMIT 100
	`, businessID, storeNull, storeNull)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	out := make([]ConsignmentDTO, 0)
	for rows.Next() {
		var it ConsignmentDTO
		if err := rows.Scan(
			&it.ID, &it.StoreID, &it.StoreName, &it.SupplierID, &it.SupplierName,
			&it.ConsignmentNumber, &it.Status, &it.Notes, &it.CreatedByName, &it.CreatedAt,
		); err != nil {
			return nil, apperrors.InternalError(err)
		}
		items, err := s.listConsignmentItems(ctx, it.ID)
		if err != nil {
			return nil, err
		}
		it.Items = items
		out = append(out, it)
	}
	return out, nil
}

func (s *Service) listConsignmentItems(ctx context.Context, consignmentID string) ([]ConsignmentItemDTO, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT ci.id, ci.product_id, p.name, COALESCE(p.sku, ''), p.unit,
			ci.qty_received, ci.qty_sold, ci.qty_returned, ci.unit_cost, ci.subtotal_settled
		FROM consignment_items ci
		INNER JOIN products p ON p.id = ci.product_id
		WHERE ci.consignment_id = ?
	`, consignmentID)
	if err != nil {
		return nil, apperrors.InternalError(err)
	}
	defer func() { _ = rows.Close() }()

	items := make([]ConsignmentItemDTO, 0)
	for rows.Next() {
		var it ConsignmentItemDTO
		if err := rows.Scan(
			&it.ID, &it.ProductID, &it.ProductName, &it.SKU, &it.Unit,
			&it.QtyReceived, &it.QtySold, &it.QtyReturned, &it.UnitCost, &it.SubtotalSettled,
		); err != nil {
			return nil, apperrors.InternalError(err)
		}
		items = append(items, it)
	}
	return items, nil
}

func (s *Service) CreateConsignment(ctx context.Context, businessID, storeID, userID string, req CreateConsignmentRequest, ip string) (ConsignmentDTO, error) {
	if strings.TrimSpace(req.SupplierID) == "" {
		return ConsignmentDTO{}, apperrors.ValidationError("Supplier wajib dipilih")
	}
	if len(req.Items) == 0 {
		return ConsignmentDTO{}, apperrors.ValidationError("Minimal 1 item konsinyasi wajib diisi")
	}

	var supID string
	if err := s.db.QueryRowContext(ctx, `SELECT id FROM suppliers WHERE id = ? AND business_id = ?`, req.SupplierID, businessID).Scan(&supID); err != nil {
		if err == sql.ErrNoRows {
			return ConsignmentDTO{}, apperrors.NotFound("Supplier tidak ditemukan")
		}
		return ConsignmentDTO{}, apperrors.InternalError(err)
	}

	id := uuid.NewString()
	now := time.Now().UTC()
	csgNumber := fmt.Sprintf("CSG-%s-%s", now.Format("20060102"), strings.ToUpper(id[:4]))

	err := database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		if _, err := tx.ExecContext(ctx, `
			INSERT INTO consignments (id, business_id, store_id, supplier_id, consignment_number, status, notes, created_by, created_at, updated_at)
			VALUES (?, ?, ?, ?, ?, 'ACTIVE', ?, ?, ?, ?)
		`, id, businessID, storeID, req.SupplierID, csgNumber, strings.TrimSpace(req.Notes), userID, now, now); err != nil {
			return apperrors.InternalError(err)
		}

		for _, item := range req.Items {
			qty, err := strconv.ParseFloat(strings.TrimSpace(item.Quantity), 64)
			if err != nil || qty <= 0 {
				return apperrors.ValidationError("Kuantitas konsinyasi harus lebih dari 0")
			}
			if item.UnitCost < 0 {
				return apperrors.ValidationError("Harga modal konsinyasi tidak boleh negatif")
			}

			itemID := uuid.NewString()
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO consignment_items (id, consignment_id, product_id, qty_received, qty_sold, qty_returned, unit_cost, subtotal_settled)
				VALUES (?, ?, ?, ?, 0, 0, ?, 0)
			`, itemID, id, item.ProductID, fmt.Sprintf("%.3f", qty), item.UnitCost); err != nil {
				return apperrors.InternalError(err)
			}

			var invID string
			var curQty float64
			err = tx.QueryRowContext(ctx, `
				SELECT id, CAST(quantity AS DOUBLE) FROM inventories WHERE business_id = ? AND store_id = ? AND product_id = ? FOR UPDATE
			`, businessID, storeID, item.ProductID).Scan(&invID, &curQty)
			if err == sql.ErrNoRows {
				invID = uuid.NewString()
				curQty = 0
				if _, err := tx.ExecContext(ctx, `
					INSERT INTO inventories (id, business_id, store_id, product_id, quantity, updated_at)
					VALUES (?, ?, ?, ?, ?, ?)
				`, invID, businessID, storeID, item.ProductID, fmt.Sprintf("%.3f", qty), now); err != nil {
					return apperrors.InternalError(err)
				}
			} else if err != nil {
				return apperrors.InternalError(err)
			} else {
				newQty := curQty + qty
				if _, err := tx.ExecContext(ctx, `
					UPDATE inventories SET quantity = ?, updated_at = ? WHERE id = ?
				`, fmt.Sprintf("%.3f", newQty), now, invID); err != nil {
					return apperrors.InternalError(err)
				}
			}

			afterQty := curQty + qty
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO stock_movements (id, business_id, store_id, product_id, movement_type, quantity, quantity_before, quantity_after, reference_type, reference_id, notes, created_by, created_at)
				VALUES (?, ?, ?, ?, 'STOCK_IN', ?, ?, ?, 'consignment', ?, ?, ?, ?)
			`, uuid.NewString(), businessID, storeID, item.ProductID, fmt.Sprintf("%.3f", qty), fmt.Sprintf("%.3f", curQty), fmt.Sprintf("%.3f", afterQty), id, "Konsinyasi masuk: "+csgNumber, userID, now); err != nil {
				return apperrors.InternalError(err)
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: userID, Action: "CONSIGNMENT_CREATED",
			EntityType: "consignment", EntityID: id,
			NewValue: map[string]any{"consignment_number": csgNumber, "store_id": storeID}, IPAddress: ip,
		})
	})
	if err != nil {
		return ConsignmentDTO{}, err
	}

	list, err := s.ListConsignments(ctx, businessID, storeID)
	if err == nil {
		for _, c := range list {
			if c.ID == id {
				return c, nil
			}
		}
	}
	return ConsignmentDTO{ID: id, StoreID: storeID, SupplierID: req.SupplierID, ConsignmentNumber: csgNumber, Status: "ACTIVE", CreatedAt: now}, nil
}

func (s *Service) SettleConsignment(ctx context.Context, businessID, consignmentID, userID string, req SettleConsignmentRequest, ip string) (ConsignmentDTO, error) {
	var storeID, csgNumber, status string
	err := s.db.QueryRowContext(ctx, `
		SELECT store_id, consignment_number, status FROM consignments WHERE id = ? AND business_id = ?
	`, consignmentID, businessID).Scan(&storeID, &csgNumber, &status)
	if err == sql.ErrNoRows {
		return ConsignmentDTO{}, apperrors.NotFound("Data konsinyasi tidak ditemukan")
	}
	if err != nil {
		return ConsignmentDTO{}, apperrors.InternalError(err)
	}
	if status != "ACTIVE" {
		return ConsignmentDTO{}, apperrors.New(422, "CONSIGNMENT_NOT_ACTIVE", "Konsinyasi sudah selesai diselesaikan")
	}

	now := time.Now().UTC()
	var totalPayment int64

	err = database.WithTx(ctx, s.db, func(tx *sql.Tx) error {
		for _, in := range req.Items {
			soldDelta, _ := strconv.ParseFloat(strings.TrimSpace(in.QtySold), 64)
			retDelta, _ := strconv.ParseFloat(strings.TrimSpace(in.QtyReturned), 64)
			if soldDelta < 0 || retDelta < 0 {
				return apperrors.ValidationError("Kuantitas terjual/retur tidak boleh negatif")
			}
			if soldDelta == 0 && retDelta == 0 {
				continue
			}

			var productID string
			var qtyRec, qtySold, qtyRet float64
			var unitCost, subSettled int64
			err := tx.QueryRowContext(ctx, `
				SELECT product_id, CAST(qty_received AS DOUBLE), CAST(qty_sold AS DOUBLE), CAST(qty_returned AS DOUBLE), unit_cost, subtotal_settled
				FROM consignment_items WHERE id = ? AND consignment_id = ? FOR UPDATE
			`, in.ItemID, consignmentID).Scan(&productID, &qtyRec, &qtySold, &qtyRet, &unitCost, &subSettled)
			if err != nil {
				return apperrors.NotFound("Item konsinyasi tidak ditemukan")
			}

			remaining := qtyRec - qtySold - qtyRet
			if soldDelta+retDelta > remaining+0.0001 {
				return apperrors.ValidationError("Jumlah terjual + retur melebihi sisa konsinyasi")
			}

			soldDec, err := decimal.NewFromString(strings.TrimSpace(in.QtySold))
			if err != nil {
				soldDec = decimal.Zero
			}
			addSettled := soldDec.Mul(decimal.NewFromInt(unitCost)).Round(0).IntPart()
			totalPayment += addSettled

			if _, err := tx.ExecContext(ctx, `
				UPDATE consignment_items
				SET qty_sold = ?, qty_returned = ?, subtotal_settled = ?
				WHERE id = ?
			`, fmt.Sprintf("%.3f", qtySold+soldDelta), fmt.Sprintf("%.3f", qtyRet+retDelta), subSettled+addSettled, in.ItemID); err != nil {
				return apperrors.InternalError(err)
			}

			if retDelta > 0 {
				var invID string
				var curQty float64
				if err := tx.QueryRowContext(ctx, `
					SELECT id, CAST(quantity AS DOUBLE) FROM inventories WHERE business_id = ? AND store_id = ? AND product_id = ? FOR UPDATE
				`, businessID, storeID, productID).Scan(&invID, &curQty); err == nil {
					afterQty := curQty - retDelta
					if afterQty < 0 {
						afterQty = 0
					}
					if _, err := tx.ExecContext(ctx, `UPDATE inventories SET quantity = ?, updated_at = ? WHERE id = ?`, fmt.Sprintf("%.3f", afterQty), now, invID); err != nil {
						return apperrors.InternalError(err)
					}
					if _, err := tx.ExecContext(ctx, `
						INSERT INTO stock_movements (id, business_id, store_id, product_id, movement_type, quantity, quantity_before, quantity_after, reference_type, reference_id, notes, created_by, created_at)
						VALUES (?, ?, ?, ?, 'STOCK_OUT', ?, ?, ?, 'consignment', ?, ?, ?, ?)
					`, uuid.NewString(), businessID, storeID, productID, fmt.Sprintf("%.3f", retDelta), fmt.Sprintf("%.3f", curQty), fmt.Sprintf("%.3f", afterQty), consignmentID, "Retur konsinyasi: "+csgNumber, userID, now); err != nil {
						return apperrors.InternalError(err)
					}
				}
			}
		}

		if strings.TrimSpace(req.CashAccountID) != "" && totalPayment > 0 {
			var curBal int64
			if err := tx.QueryRowContext(ctx, `SELECT current_balance FROM cash_accounts WHERE id = ? AND business_id = ? FOR UPDATE`, strings.TrimSpace(req.CashAccountID), businessID).Scan(&curBal); err != nil {
				return apperrors.NotFound("Akun kas/bank tidak ditemukan")
			}
			newBal := curBal - totalPayment
			if _, err := tx.ExecContext(ctx, `UPDATE cash_accounts SET current_balance = ?, updated_at = ? WHERE id = ?`, newBal, now, strings.TrimSpace(req.CashAccountID)); err != nil {
				return apperrors.InternalError(err)
			}
			if _, err := tx.ExecContext(ctx, `
				INSERT INTO account_mutations (id, business_id, account_id, mutation_type, amount, balance_before, balance_after, reference_type, reference_id, notes, created_by, created_at)
				VALUES (?, ?, ?, 'CONSIGNMENT_SETTLEMENT', ?, ?, ?, 'consignment', ?, ?, ?, ?)
			`, uuid.NewString(), businessID, strings.TrimSpace(req.CashAccountID), -totalPayment, curBal, newBal, consignmentID, "Settlement konsinyasi: "+csgNumber, userID, now); err != nil {
				return apperrors.InternalError(err)
			}
		}

		var openItems int
		if err := tx.QueryRowContext(ctx, `
			SELECT COUNT(*) FROM consignment_items WHERE consignment_id = ? AND (qty_received - qty_sold - qty_returned) > 0.0005
		`, consignmentID).Scan(&openItems); err != nil {
			return apperrors.InternalError(err)
		}
		if openItems == 0 {
			if _, err := tx.ExecContext(ctx, `UPDATE consignments SET status = 'SETTLED', updated_at = ? WHERE id = ?`, now, consignmentID); err != nil {
				return apperrors.InternalError(err)
			}
		}

		return s.auditSvc.Record(ctx, tx, audit.Entry{
			BusinessID: businessID, UserID: userID, Action: "CONSIGNMENT_SETTLED",
			EntityType: "consignment", EntityID: consignmentID,
			NewValue: map[string]any{"total_payment": totalPayment, "notes": strings.TrimSpace(req.Notes)}, IPAddress: ip,
		})
	})
	if err != nil {
		return ConsignmentDTO{}, err
	}

	list, err := s.ListConsignments(ctx, businessID, storeID)
	if err == nil {
		for _, c := range list {
			if c.ID == consignmentID {
				return c, nil
			}
		}
	}
	return ConsignmentDTO{ID: consignmentID, StoreID: storeID, ConsignmentNumber: csgNumber}, nil
}
