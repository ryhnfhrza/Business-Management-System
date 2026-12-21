-- name: CreateProduct :exec
INSERT INTO products (
    id, business_id, category_id, name, sku, barcode, description, image_url,
    purchase_price, selling_price, unit, minimum_stock, status, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreateInventory :exec
INSERT INTO inventories (id, business_id, store_id, product_id, quantity, updated_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: GetProductByIDAndBusiness :one
SELECT
    p.id,
    p.business_id,
    p.category_id,
    c.name AS category_name,
    p.name,
    p.sku,
    p.barcode,
    p.description,
    p.image_url,
    p.purchase_price,
    p.selling_price,
    p.unit,
    p.minimum_stock,
    p.status,
    p.created_at,
    p.updated_at,
    COALESCE(i.quantity, 0.000) AS stock_quantity
FROM products p
LEFT JOIN product_categories c ON c.id = p.category_id AND c.business_id = p.business_id
LEFT JOIN stores s ON s.business_id = p.business_id AND s.is_primary = TRUE
LEFT JOIN inventories i ON i.product_id = p.id AND i.store_id = s.id AND i.business_id = p.business_id
WHERE p.id = ? AND p.business_id = ?
LIMIT 1;

-- name: ListProductsByBusiness :many
SELECT
    p.id,
    p.business_id,
    p.category_id,
    c.name AS category_name,
    p.name,
    p.sku,
    p.barcode,
    p.description,
    p.image_url,
    p.purchase_price,
    p.selling_price,
    p.unit,
    p.minimum_stock,
    p.status,
    p.created_at,
    p.updated_at,
    COALESCE(i.quantity, 0.000) AS stock_quantity
FROM products p
LEFT JOIN product_categories c ON c.id = p.category_id AND c.business_id = p.business_id
LEFT JOIN stores s ON s.business_id = p.business_id AND s.is_primary = TRUE
LEFT JOIN inventories i ON i.product_id = p.id AND i.store_id = s.id AND i.business_id = p.business_id
WHERE p.business_id = ?
  AND (
    sqlc.narg(search) IS NULL
    OR p.name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.sku LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.barcode LIKE CONCAT('%', sqlc.narg(search), '%')
  )
  AND (sqlc.narg(category_id) IS NULL OR p.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(status) IS NULL OR p.status = sqlc.narg(status))
ORDER BY
  CASE WHEN sqlc.narg(sort_by) = 'name_desc' THEN p.name END DESC,
  CASE WHEN sqlc.narg(sort_by) = 'price_asc' THEN p.selling_price END ASC,
  CASE WHEN sqlc.narg(sort_by) = 'price_desc' THEN p.selling_price END DESC,
  CASE WHEN sqlc.narg(sort_by) = 'newest' THEN p.created_at END DESC,
  p.name ASC
LIMIT ? OFFSET ?;

-- name: CountProductsByBusiness :one
SELECT COUNT(*) AS total
FROM products p
WHERE p.business_id = ?
  AND (
    sqlc.narg(search) IS NULL
    OR p.name LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.sku LIKE CONCAT('%', sqlc.narg(search), '%')
    OR p.barcode LIKE CONCAT('%', sqlc.narg(search), '%')
  )
  AND (sqlc.narg(category_id) IS NULL OR p.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(status) IS NULL OR p.status = sqlc.narg(status));

-- name: UpdateProduct :exec
UPDATE products
SET
    category_id = ?,
    name = ?,
    sku = ?,
    barcode = ?,
    description = ?,
    image_url = ?,
    purchase_price = ?,
    selling_price = ?,
    unit = ?,
    minimum_stock = ?,
    status = ?,
    updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: DeactivateProduct :exec
UPDATE products
SET status = 'INACTIVE', updated_at = ?
WHERE id = ? AND business_id = ?;
