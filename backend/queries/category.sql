-- name: CreateCategory :exec
INSERT INTO product_categories (id, business_id, name, description, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?);

-- name: GetCategoryByIDAndBusiness :one
SELECT
    c.id,
    c.business_id,
    c.name,
    c.description,
    c.status,
    c.created_at,
    c.updated_at,
    COUNT(p.id) AS product_count
FROM product_categories c
LEFT JOIN products p ON p.category_id = c.id AND p.business_id = c.business_id
WHERE c.id = ? AND c.business_id = ?
GROUP BY c.id
LIMIT 1;

-- name: ListCategoriesByBusiness :many
SELECT
    c.id,
    c.business_id,
    c.name,
    c.description,
    c.status,
    c.created_at,
    c.updated_at,
    COUNT(p.id) AS product_count
FROM product_categories c
LEFT JOIN products p ON p.category_id = c.id AND p.business_id = c.business_id
WHERE c.business_id = ?
  AND (sqlc.narg(search) IS NULL OR c.name LIKE CONCAT('%', sqlc.narg(search), '%'))
  AND (sqlc.narg(status) IS NULL OR c.status = sqlc.narg(status))
GROUP BY c.id
ORDER BY c.name ASC
LIMIT ? OFFSET ?;

-- name: CountCategoriesByBusiness :one
SELECT COUNT(*) AS total
FROM product_categories
WHERE business_id = ?
  AND (sqlc.narg(search) IS NULL OR name LIKE CONCAT('%', sqlc.narg(search), '%'))
  AND (sqlc.narg(status) IS NULL OR status = sqlc.narg(status));

-- name: UpdateCategory :exec
UPDATE product_categories
SET name = ?, description = ?, status = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: DeactivateCategory :exec
UPDATE product_categories
SET status = 'INACTIVE', updated_at = ?
WHERE id = ? AND business_id = ?;
