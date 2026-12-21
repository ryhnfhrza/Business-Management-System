-- name: CreateCustomer :exec
INSERT INTO customers (
    id, business_id, customer_code, name, phone, email, address, notes, is_active, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetCustomerByID :one
SELECT id, business_id, customer_code, name, phone, email, address, notes, is_active, created_at, updated_at
FROM customers
WHERE id = ? AND business_id = ?
LIMIT 1;

-- name: GetCustomerForCheckout :one
SELECT id, business_id, name, phone, is_active
FROM customers
WHERE id = ? AND business_id = ?
LIMIT 1;

-- name: UpdateCustomer :exec
UPDATE customers
SET name = ?, phone = ?, email = ?, address = ?, notes = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: UpdateCustomerStatus :exec
UPDATE customers
SET is_active = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: ListCustomers :many
SELECT id, business_id, customer_code, name, phone, email, address, notes, is_active, created_at, updated_at
FROM customers
WHERE business_id = ?
  AND (sqlc.narg(is_active) IS NULL OR is_active = sqlc.narg(is_active))
  AND (sqlc.narg(start_at) IS NULL OR created_at >= sqlc.narg(start_at))
  AND (sqlc.narg(end_at) IS NULL OR created_at <= sqlc.narg(end_at))
  AND (
    sqlc.narg(search) IS NULL
    OR name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR phone LIKE CONCAT('%', sqlc.narg(search), '%')
    OR email LIKE CONCAT('%', sqlc.narg(search), '%')
    OR customer_code LIKE CONCAT('%', sqlc.narg(search), '%')
  )
ORDER BY
  CASE WHEN sqlc.narg(sort_by) = 'name_asc' THEN name END ASC,
  CASE WHEN sqlc.narg(sort_by) = 'name_desc' THEN name END DESC,
  CASE WHEN sqlc.narg(sort_by) = 'created_asc' THEN created_at END ASC,
  created_at DESC
LIMIT ? OFFSET ?;

-- name: CountCustomers :one
SELECT COUNT(*) AS total
FROM customers
WHERE business_id = ?
  AND (sqlc.narg(is_active) IS NULL OR is_active = sqlc.narg(is_active))
  AND (sqlc.narg(start_at) IS NULL OR created_at >= sqlc.narg(start_at))
  AND (sqlc.narg(end_at) IS NULL OR created_at <= sqlc.narg(end_at))
  AND (
    sqlc.narg(search) IS NULL
    OR name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR phone LIKE CONCAT('%', sqlc.narg(search), '%')
    OR email LIKE CONCAT('%', sqlc.narg(search), '%')
    OR customer_code LIKE CONCAT('%', sqlc.narg(search), '%')
  );

-- name: ListActiveCustomersForPOS :many
SELECT id, business_id, customer_code, name, phone, email
FROM customers
WHERE business_id = ?
  AND is_active = TRUE
  AND (
    sqlc.narg(search) IS NULL
    OR name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR phone LIKE CONCAT('%', sqlc.narg(search), '%')
    OR customer_code LIKE CONCAT('%', sqlc.narg(search), '%')
  )
ORDER BY name ASC
LIMIT ?;

-- name: ListSalesByCustomer :many
SELECT
    s.id,
    s.transaction_number,
    s.created_at,
    s.grand_total,
    s.status,
    u.name AS cashier_name,
    (SELECT COUNT(*) FROM sale_items si WHERE si.sale_id = s.id) AS item_count
FROM sales s
INNER JOIN users u ON u.id = s.cashier_id
WHERE s.business_id = ? AND s.customer_id = ?
ORDER BY s.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountSalesByCustomer :one
SELECT COUNT(*) AS total
FROM sales
WHERE business_id = ? AND customer_id = ?;

-- name: GetCustomerSummary :one
SELECT
    COALESCE(SUM(CASE WHEN status = 'COMPLETED' THEN 1 ELSE 0 END), 0) AS active_transactions_count,
    COALESCE(SUM(CASE WHEN status = 'VOIDED' THEN 1 ELSE 0 END), 0) AS voided_transactions_count,
    COALESCE(SUM(CASE WHEN status = 'COMPLETED' THEN grand_total ELSE 0 END), 0) AS total_active_spent,
    MAX(CASE WHEN status = 'COMPLETED' THEN created_at ELSE NULL END) AS last_transaction_at
FROM sales
WHERE business_id = ? AND customer_id = ?;

-- name: CreateSupplier :exec
INSERT INTO suppliers (
    id, business_id, supplier_code, name, contact_person, phone, email, address, notes, is_active, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetSupplierByID :one
SELECT id, business_id, supplier_code, name, contact_person, phone, email, address, notes, is_active, created_at, updated_at
FROM suppliers
WHERE id = ? AND business_id = ?
LIMIT 1;

-- name: UpdateSupplier :exec
UPDATE suppliers
SET name = ?, contact_person = ?, phone = ?, email = ?, address = ?, notes = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: UpdateSupplierStatus :exec
UPDATE suppliers
SET is_active = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: ListSuppliers :many
SELECT id, business_id, supplier_code, name, contact_person, phone, email, address, notes, is_active, created_at, updated_at
FROM suppliers
WHERE business_id = ?
  AND (sqlc.narg(is_active) IS NULL OR is_active = sqlc.narg(is_active))
  AND (sqlc.narg(start_at) IS NULL OR created_at >= sqlc.narg(start_at))
  AND (sqlc.narg(end_at) IS NULL OR created_at <= sqlc.narg(end_at))
  AND (
    sqlc.narg(search) IS NULL
    OR name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR contact_person LIKE CONCAT('%', sqlc.narg(search), '%')
    OR phone LIKE CONCAT('%', sqlc.narg(search), '%')
    OR email LIKE CONCAT('%', sqlc.narg(search), '%')
    OR supplier_code LIKE CONCAT('%', sqlc.narg(search), '%')
  )
ORDER BY
  CASE WHEN sqlc.narg(sort_by) = 'name_asc' THEN name END ASC,
  CASE WHEN sqlc.narg(sort_by) = 'name_desc' THEN name END DESC,
  CASE WHEN sqlc.narg(sort_by) = 'created_asc' THEN created_at END ASC,
  created_at DESC
LIMIT ? OFFSET ?;

-- name: CountSuppliers :one
SELECT COUNT(*) AS total
FROM suppliers
WHERE business_id = ?
  AND (sqlc.narg(is_active) IS NULL OR is_active = sqlc.narg(is_active))
  AND (sqlc.narg(start_at) IS NULL OR created_at >= sqlc.narg(start_at))
  AND (sqlc.narg(end_at) IS NULL OR created_at <= sqlc.narg(end_at))
  AND (
    sqlc.narg(search) IS NULL
    OR name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR contact_person LIKE CONCAT('%', sqlc.narg(search), '%')
    OR phone LIKE CONCAT('%', sqlc.narg(search), '%')
    OR email LIKE CONCAT('%', sqlc.narg(search), '%')
    OR supplier_code LIKE CONCAT('%', sqlc.narg(search), '%')
  );
