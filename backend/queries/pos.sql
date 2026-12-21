-- name: SeedDefaultPaymentMethod :exec
INSERT IGNORE INTO payment_methods (id, business_id, code, name, status, created_at)
VALUES (?, ?, ?, ?, 'ACTIVE', ?);

-- name: ListPaymentMethodsByBusiness :many
SELECT id, business_id, code, name, status, created_at
FROM payment_methods
WHERE business_id = ? AND status = 'ACTIVE'
ORDER BY FIELD(code, 'CASH', 'QRIS', 'BANK_TRANSFER', 'DEBIT_CARD', 'E_WALLET', 'OTHER'), name ASC;

-- name: GetPaymentMethodByIDAndBusiness :one
SELECT id, business_id, code, name, status, created_at
FROM payment_methods
WHERE id = ? AND business_id = ?
LIMIT 1;

-- name: ListPOSProducts :many
SELECT
    p.id,
    p.business_id,
    p.category_id,
    c.name AS category_name,
    p.name,
    p.sku,
    p.barcode,
    p.image_url,
    p.selling_price,
    p.unit,
    p.minimum_stock,
    COALESCE(i.quantity, 0.000) AS stock_quantity
FROM products p
LEFT JOIN product_categories c ON c.id = p.category_id AND c.business_id = p.business_id
INNER JOIN stores s ON s.business_id = p.business_id AND ((sqlc.narg(store_id) IS NULL AND s.is_primary = TRUE) OR s.id = sqlc.narg(store_id))
INNER JOIN inventories i ON i.product_id = p.id AND i.store_id = s.id AND i.business_id = p.business_id
WHERE p.business_id = ?
  AND p.status = 'ACTIVE'
  AND (
    sqlc.narg(search) IS NULL
    OR p.name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.sku LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.barcode LIKE CONCAT('%', sqlc.narg(search), '%')
  )
  AND (sqlc.narg(category_id) IS NULL OR p.category_id = sqlc.narg(category_id))
ORDER BY p.name ASC
LIMIT ? OFFSET ?;

-- name: GetProductForCheckout :one
SELECT id, business_id, name, sku, unit, purchase_price, selling_price, status
FROM products
WHERE id = ? AND business_id = ?
LIMIT 1;

-- name: UpsertDocumentCounter :exec
INSERT INTO document_counters (business_id, document_type, counter_date, last_number, updated_at)
VALUES (?, ?, ?, 1, ?)
ON DUPLICATE KEY UPDATE
    last_number = last_number + 1,
    updated_at = VALUES(updated_at);

-- name: GetDocumentCounterForUpdate :one
SELECT last_number
FROM document_counters
WHERE business_id = ? AND document_type = ? AND counter_date = ?
LIMIT 1
FOR UPDATE;

-- name: GetSaleByIdempotencyKey :one
SELECT id, business_id, store_id, cashier_id, transaction_number, subtotal, discount_amount,
       tax_percentage_snapshot, tax_amount, grand_total, notes, status, idempotency_key,
       request_hash, voided_at, voided_by, void_reason, created_at, updated_at
FROM sales
WHERE business_id = ? AND idempotency_key = ?
LIMIT 1;

-- name: CreateSale :exec
INSERT INTO sales (
    id, business_id, store_id, cashier_id, customer_id, transaction_number,
    subtotal, discount_amount, tax_percentage_snapshot, tax_amount, grand_total,
    notes, status, idempotency_key, request_hash, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreateSaleItem :exec
INSERT INTO sale_items (
    id, sale_id, product_id, product_name_snapshot, sku_snapshot, unit_snapshot,
    quantity, selling_price_snapshot, cost_price_snapshot, discount_amount, subtotal, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreatePayment :exec
INSERT INTO payments (
    id, business_id, sale_id, payment_method_id, amount, cash_received, change_amount,
    reference_number, notes, status, received_by, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetSaleByIDAndBusiness :one
SELECT
    s.id,
    s.business_id,
    s.store_id,
    st.name AS store_name,
    b.name AS business_name,
    b.address AS business_address,
    b.phone AS business_phone,
    s.cashier_id,
    u.name AS cashier_name,
    s.customer_id,
    cu.name AS customer_name,
    cu.phone AS customer_phone,
    s.transaction_number,
    s.subtotal,
    s.discount_amount,
    s.tax_percentage_snapshot,
    s.tax_amount,
    s.grand_total,
    s.notes,
    s.status,
    s.voided_at,
    s.voided_by,
    vu.name AS voided_by_name,
    s.void_reason,
    s.created_at,
    s.updated_at
FROM sales s
INNER JOIN businesses b ON b.id = s.business_id
INNER JOIN stores st ON st.id = s.store_id
INNER JOIN users u ON u.id = s.cashier_id
LEFT JOIN customers cu ON cu.id = s.customer_id AND cu.business_id = s.business_id
LEFT JOIN users vu ON vu.id = s.voided_by
WHERE s.id = ? AND s.business_id = ?
LIMIT 1;

-- name: GetSaleForUpdate :one
SELECT id, business_id, store_id, cashier_id, transaction_number, status
FROM sales
WHERE id = ? AND business_id = ?
LIMIT 1
FOR UPDATE;

-- name: ListSaleItemsBySaleID :many
SELECT
    id, sale_id, product_id, product_name_snapshot, sku_snapshot, unit_snapshot,
    quantity, selling_price_snapshot, cost_price_snapshot, discount_amount, subtotal,
    is_restocked, created_at
FROM sale_items
WHERE sale_id = ?
ORDER BY created_at ASC, id ASC;

-- name: ListPaymentsBySaleID :many
SELECT
    p.id, p.business_id, p.sale_id, p.payment_method_id,
    pm.code AS payment_method_code,
    pm.name AS payment_method_name,
    p.amount, p.cash_received, p.change_amount,
    p.reference_number, p.notes, p.status, p.received_by, p.created_at
FROM payments p
INNER JOIN payment_methods pm ON pm.id = p.payment_method_id
WHERE p.sale_id = ? AND p.business_id = ?
ORDER BY p.created_at ASC, p.id ASC;

-- name: ListSalesByBusiness :many
SELECT
    s.id,
    s.business_id,
    s.store_id,
    s.cashier_id,
    u.name AS cashier_name,
    s.customer_id,
    cu.name AS customer_name,
    s.transaction_number,
    s.subtotal,
    s.discount_amount,
    s.tax_percentage_snapshot,
    s.tax_amount,
    s.grand_total,
    s.status,
    s.created_at,
    (SELECT COUNT(*) FROM sale_items si WHERE si.sale_id = s.id) AS item_count
FROM sales s
INNER JOIN users u ON u.id = s.cashier_id
LEFT JOIN customers cu ON cu.id = s.customer_id AND cu.business_id = s.business_id
WHERE s.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR s.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(cashier_id) IS NULL OR s.cashier_id = sqlc.narg(cashier_id))
  AND (sqlc.narg(status) IS NULL OR s.status = sqlc.narg(status))
  AND (sqlc.narg(search) IS NULL OR s.transaction_number LIKE CONCAT('%', sqlc.narg(search), '%'))
  AND (sqlc.narg(start_at) IS NULL OR s.created_at >= sqlc.narg(start_at))
  AND (sqlc.narg(end_at) IS NULL OR s.created_at <= sqlc.narg(end_at))
ORDER BY
  CASE WHEN sqlc.narg(sort_dir) = 'asc' THEN s.created_at END ASC,
  s.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountSalesByBusiness :one
SELECT COUNT(*) AS total
FROM sales s
WHERE s.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR s.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(cashier_id) IS NULL OR s.cashier_id = sqlc.narg(cashier_id))
  AND (sqlc.narg(status) IS NULL OR s.status = sqlc.narg(status))
  AND (sqlc.narg(search) IS NULL OR s.transaction_number LIKE CONCAT('%', sqlc.narg(search), '%'))
  AND (sqlc.narg(start_at) IS NULL OR s.created_at >= sqlc.narg(start_at))
  AND (sqlc.narg(end_at) IS NULL OR s.created_at <= sqlc.narg(end_at));

-- name: VoidSale :exec
UPDATE sales
SET status = 'VOIDED', voided_at = ?, voided_by = ?, void_reason = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: VoidPaymentsBySaleID :exec
UPDATE payments
SET status = 'VOIDED'
WHERE sale_id = ? AND business_id = ?;

-- name: UpdateSaleItemRestocked :exec
UPDATE sale_items
SET is_restocked = ?
WHERE id = ? AND sale_id = ?;
