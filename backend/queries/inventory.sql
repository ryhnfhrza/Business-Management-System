-- name: GetInventoryForUpdate :one
SELECT
    i.id,
    i.business_id,
    i.store_id,
    i.product_id,
    i.quantity,
    p.name AS product_name,
    p.status AS product_status
FROM inventories i
INNER JOIN products p ON p.id = i.product_id AND p.business_id = i.business_id
WHERE i.business_id = ? AND i.store_id = ? AND i.product_id = ?
LIMIT 1
FOR UPDATE;

-- name: UpdateInventoryQuantity :exec
UPDATE inventories
SET quantity = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: CreateStockMovement :exec
INSERT INTO stock_movements (
    id, business_id, store_id, product_id, movement_type,
    quantity, quantity_before, quantity_after,
    reference_type, reference_id, notes, created_by, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetInventorySummary :one
SELECT
    COUNT(p.id) AS total_products,
    COALESCE(SUM(CASE WHEN i.quantity > 0 THEN 1 ELSE 0 END), 0) AS in_stock_count,
    COALESCE(SUM(CASE WHEN i.quantity <= p.minimum_stock THEN 1 ELSE 0 END), 0) AS low_stock_count,
    COALESCE(SUM(CASE WHEN i.quantity = 0 THEN 1 ELSE 0 END), 0) AS out_of_stock_count
FROM products p
INNER JOIN stores s ON s.business_id = p.business_id AND ((sqlc.narg(store_id) IS NULL AND s.is_primary = TRUE) OR s.id = sqlc.narg(store_id))
INNER JOIN inventories i ON i.product_id = p.id AND i.store_id = s.id AND i.business_id = p.business_id
WHERE p.business_id = ? AND p.status = 'ACTIVE';

-- name: ListInventories :many
SELECT
    i.id,
    i.business_id,
    i.store_id,
    i.product_id,
    p.name AS product_name,
    p.sku,
    p.barcode,
    p.unit,
    p.minimum_stock,
    p.status AS product_status,
    i.quantity,
    i.updated_at
FROM inventories i
INNER JOIN products p ON p.id = i.product_id AND p.business_id = i.business_id
INNER JOIN stores s ON s.id = i.store_id AND s.business_id = i.business_id AND ((sqlc.narg(store_id) IS NULL AND s.is_primary = TRUE) OR s.id = sqlc.narg(store_id))
WHERE i.business_id = ?
  AND p.status = 'ACTIVE'
  AND (
    sqlc.narg(search) IS NULL
    OR p.name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.sku LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.barcode LIKE CONCAT('%', sqlc.narg(search), '%')
  )
  AND (sqlc.narg(low_stock_only) IS NULL OR sqlc.narg(low_stock_only) = FALSE OR i.quantity <= p.minimum_stock)
ORDER BY p.name ASC
LIMIT ? OFFSET ?;

-- name: CountInventories :one
SELECT COUNT(*) AS total
FROM inventories i
INNER JOIN products p ON p.id = i.product_id AND p.business_id = i.business_id
INNER JOIN stores s ON s.id = i.store_id AND s.business_id = i.business_id AND ((sqlc.narg(store_id) IS NULL AND s.is_primary = TRUE) OR s.id = sqlc.narg(store_id))
WHERE i.business_id = ?
  AND p.status = 'ACTIVE'
  AND (
    sqlc.narg(search) IS NULL
    OR p.name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.sku LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.barcode LIKE CONCAT('%', sqlc.narg(search), '%')
  )
  AND (sqlc.narg(low_stock_only) IS NULL OR sqlc.narg(low_stock_only) = FALSE OR i.quantity <= p.minimum_stock);

-- name: GetInventoryByProduct :one
SELECT
    i.id,
    i.business_id,
    i.store_id,
    i.product_id,
    p.name AS product_name,
    p.sku,
    p.barcode,
    p.unit,
    p.minimum_stock,
    p.status AS product_status,
    i.quantity,
    i.updated_at
FROM inventories i
INNER JOIN products p ON p.id = i.product_id AND p.business_id = i.business_id
INNER JOIN stores s ON s.id = i.store_id AND s.business_id = i.business_id AND ((sqlc.narg(store_id) IS NULL AND s.is_primary = TRUE) OR s.id = sqlc.narg(store_id))
WHERE i.business_id = ? AND i.product_id = ?
LIMIT 1;

-- name: ListStockMovements :many
SELECT
    sm.id,
    sm.business_id,
    sm.store_id,
    sm.product_id,
    p.name AS product_name,
    p.sku,
    p.unit,
    sm.movement_type,
    sm.quantity,
    sm.quantity_before,
    sm.quantity_after,
    sm.reference_type,
    sm.reference_id,
    sm.notes,
    sm.created_by,
    u.name AS created_by_name,
    sm.created_at
FROM stock_movements sm
INNER JOIN products p ON p.id = sm.product_id AND p.business_id = sm.business_id
INNER JOIN users u ON u.id = sm.created_by
WHERE sm.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR sm.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(product_id) IS NULL OR sm.product_id = sqlc.narg(product_id))
  AND (sqlc.narg(movement_type) IS NULL OR sm.movement_type = sqlc.narg(movement_type))
  AND (sqlc.narg(start_at) IS NULL OR sm.created_at >= sqlc.narg(start_at))
  AND (sqlc.narg(end_at) IS NULL OR sm.created_at <= sqlc.narg(end_at))
  AND (
    sqlc.narg(search) IS NULL
    OR p.name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.sku LIKE CONCAT('%', sqlc.narg(search), '%')
  )
ORDER BY
  CASE WHEN sqlc.narg(sort_dir) = 'asc' THEN sm.created_at END ASC,
  sm.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountStockMovements :one
SELECT COUNT(*) AS total
FROM stock_movements sm
INNER JOIN products p ON p.id = sm.product_id AND p.business_id = sm.business_id
WHERE sm.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR sm.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(product_id) IS NULL OR sm.product_id = sqlc.narg(product_id))
  AND (sqlc.narg(movement_type) IS NULL OR sm.movement_type = sqlc.narg(movement_type))
  AND (sqlc.narg(start_at) IS NULL OR sm.created_at >= sqlc.narg(start_at))
  AND (sqlc.narg(end_at) IS NULL OR sm.created_at <= sqlc.narg(end_at))
  AND (
    sqlc.narg(search) IS NULL
    OR p.name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.sku LIKE CONCAT('%', sqlc.narg(search), '%')
  );
