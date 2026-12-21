-- name: CreatePurchase :exec
INSERT INTO purchases (
    id, business_id, store_id, supplier_id, purchase_number, purchase_date,
    status, payment_status, subtotal, grand_total, paid_amount, notes, created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 0, ?, ?, ?, ?);

-- name: CreatePurchaseItem :exec
INSERT INTO purchase_items (
    id, purchase_id, product_id, product_name_snapshot, sku_snapshot, unit_snapshot,
    quantity, received_quantity, unit_cost, subtotal, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, 0.000, ?, ?, ?, ?);

-- name: DeletePurchaseItemsByPurchaseID :exec
DELETE FROM purchase_items WHERE purchase_id = ?;

-- name: UpdatePurchase :exec
UPDATE purchases
SET supplier_id = ?, purchase_date = ?, subtotal = ?, grand_total = ?, payment_status = ?, notes = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: CancelPurchase :exec
UPDATE purchases
SET status = 'CANCELLED', cancelled_at = ?, cancelled_by = ?, cancel_reason = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: GetPurchaseByID :one
SELECT
    p.id, p.business_id, p.store_id, p.supplier_id,
    s.name AS supplier_name, s.supplier_code, s.phone AS supplier_phone,
    p.purchase_number, p.purchase_date, p.status, p.payment_status,
    p.subtotal, p.grand_total, p.paid_amount, p.notes,
    p.created_by, u.name AS created_by_name,
    p.cancelled_at, p.cancelled_by, p.cancel_reason,
    p.created_at, p.updated_at
FROM purchases p
INNER JOIN suppliers s ON s.id = p.supplier_id AND s.business_id = p.business_id
INNER JOIN users u ON u.id = p.created_by
WHERE p.id = ? AND p.business_id = ?
LIMIT 1;

-- name: GetPurchaseForUpdate :one
SELECT id, business_id, store_id, supplier_id, purchase_number, status, payment_status, grand_total, paid_amount
FROM purchases
WHERE id = ? AND business_id = ?
LIMIT 1
FOR UPDATE;

-- name: ListPurchases :many
SELECT
    p.id, p.business_id, p.store_id, p.supplier_id,
    s.name AS supplier_name,
    p.purchase_number, p.purchase_date, p.status, p.payment_status,
    p.subtotal, p.grand_total, p.paid_amount,
    p.created_by, u.name AS created_by_name,
    p.created_at, p.updated_at,
    (SELECT COUNT(*) FROM purchase_items pi WHERE pi.purchase_id = p.id) AS item_count
FROM purchases p
INNER JOIN suppliers s ON s.id = p.supplier_id AND s.business_id = p.business_id
INNER JOIN users u ON u.id = p.created_by
WHERE p.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR p.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(supplier_id) IS NULL OR p.supplier_id = sqlc.narg(supplier_id))
  AND (sqlc.narg(status) IS NULL OR p.status = sqlc.narg(status))
  AND (sqlc.narg(start_date) IS NULL OR p.purchase_date >= sqlc.narg(start_date))
  AND (sqlc.narg(end_date) IS NULL OR p.purchase_date <= sqlc.narg(end_date))
  AND (sqlc.narg(search) IS NULL OR p.purchase_number LIKE CONCAT('%', sqlc.narg(search), '%'))
ORDER BY p.purchase_date DESC, p.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountPurchases :one
SELECT COUNT(*) AS total
FROM purchases p
WHERE p.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR p.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(supplier_id) IS NULL OR p.supplier_id = sqlc.narg(supplier_id))
  AND (sqlc.narg(status) IS NULL OR p.status = sqlc.narg(status))
  AND (sqlc.narg(start_date) IS NULL OR p.purchase_date >= sqlc.narg(start_date))
  AND (sqlc.narg(end_date) IS NULL OR p.purchase_date <= sqlc.narg(end_date))
  AND (sqlc.narg(search) IS NULL OR p.purchase_number LIKE CONCAT('%', sqlc.narg(search), '%'));

-- name: GetSupplierPurchaseSummary :one
SELECT
    COUNT(CASE WHEN status != 'CANCELLED' THEN 1 ELSE NULL END) AS total_purchases_count,
    COALESCE(SUM(CASE WHEN status != 'CANCELLED' THEN grand_total ELSE 0 END), 0) AS total_purchase_amount,
    COALESCE(SUM(CASE WHEN status != 'CANCELLED' THEN paid_amount ELSE 0 END), 0) AS total_paid_amount
FROM purchases
WHERE business_id = ? AND supplier_id = ?;

-- name: ListPurchaseItems :many
SELECT
    id, purchase_id, product_id, product_name_snapshot, sku_snapshot, unit_snapshot,
    quantity, received_quantity, unit_cost, subtotal, created_at, updated_at
FROM purchase_items
WHERE purchase_id = ?
ORDER BY created_at ASC, id ASC;

-- name: UpdatePurchaseItemReceived :exec
UPDATE purchase_items
SET received_quantity = ?, updated_at = ?
WHERE id = ? AND purchase_id = ?;

-- name: UpdatePurchaseStatus :exec
UPDATE purchases
SET status = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: CreatePurchaseReceipt :exec
INSERT INTO purchase_receipts (
    id, business_id, purchase_id, store_id, receipt_number, received_at, notes, received_by, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreatePurchaseReceiptItem :exec
INSERT INTO purchase_receipt_items (
    id, receipt_id, purchase_item_id, product_id, quantity_received, created_at
) VALUES (?, ?, ?, ?, ?, ?);

-- name: ListPurchaseReceipts :many
SELECT
    pr.id, pr.business_id, pr.purchase_id, pr.store_id, pr.receipt_number,
    pr.received_at, pr.notes, pr.received_by, u.name AS received_by_name, pr.created_at
FROM purchase_receipts pr
INNER JOIN users u ON u.id = pr.received_by
WHERE pr.purchase_id = ? AND pr.business_id = ?
ORDER BY pr.received_at DESC, pr.created_at DESC;

-- name: ListPurchaseReceiptItems :many
SELECT
    pri.id, pri.receipt_id, pri.purchase_item_id, pri.product_id,
    pi.product_name_snapshot, pi.sku_snapshot, pi.unit_snapshot,
    pri.quantity_received, pri.created_at
FROM purchase_receipt_items pri
INNER JOIN purchase_items pi ON pi.id = pri.purchase_item_id
WHERE pri.receipt_id = ?
ORDER BY pri.created_at ASC;

-- name: CreatePurchasePayment :exec
INSERT INTO purchase_payments (
    id, business_id, purchase_id, payment_date, amount, payment_method, reference_number, notes, created_by, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: ListPurchasePayments :many
SELECT
    pp.id, pp.business_id, pp.purchase_id, pp.payment_date, pp.amount,
    pp.payment_method, pp.reference_number, pp.notes,
    pp.created_by, u.name AS created_by_name, pp.created_at
FROM purchase_payments pp
INNER JOIN users u ON u.id = pp.created_by
WHERE pp.purchase_id = ? AND pp.business_id = ?
ORDER BY pp.payment_date DESC, pp.created_at DESC;

-- name: UpdatePurchasePaidAmount :exec
UPDATE purchases
SET paid_amount = ?, payment_status = ?, updated_at = ?
WHERE id = ? AND business_id = ?;
