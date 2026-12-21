-- name: CreateTenant :exec
INSERT INTO tenants (id, name, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?);

-- name: CreateBusiness :exec
INSERT INTO businesses (id, tenant_id, name, category, description, phone, email, address, currency, timezone, tax_percentage, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetBusinessByID :one
SELECT id, tenant_id, name, category, description, phone, email, address, logo_url, currency, timezone, tax_percentage, status, created_at, updated_at
FROM businesses
WHERE id = ?
LIMIT 1;

-- name: UpdateBusiness :exec
UPDATE businesses
SET name = ?, category = ?, description = ?, phone = ?, email = ?, address = ?, tax_percentage = ?, updated_at = ?
WHERE id = ?;

-- name: ListUserBusinesses :many
SELECT
    b.id,
    b.tenant_id,
    b.name,
    b.category,
    b.currency,
    b.timezone,
    b.tax_percentage,
    b.status,
    r.name AS role_name,
    s.id AS primary_store_id,
    s.name AS primary_store_name
FROM memberships m
INNER JOIN businesses b ON b.id = m.business_id
INNER JOIN membership_roles mr ON mr.membership_id = m.id
INNER JOIN roles r ON r.id = mr.role_id
LEFT JOIN stores s ON s.business_id = b.id AND s.is_primary = TRUE
WHERE m.user_id = ? AND m.status = 'ACTIVE' AND b.status = 'ACTIVE'
ORDER BY m.created_at ASC;

-- name: CreateStore :exec
INSERT INTO stores (id, business_id, name, code, address, phone, timezone, is_primary, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetPrimaryStoreByBusinessID :one
SELECT id, business_id, name, code, address, phone, timezone, is_primary, status, created_at, updated_at
FROM stores
WHERE business_id = ? AND is_primary = TRUE
LIMIT 1;

-- name: ListStoresByBusinessID :many
SELECT id, business_id, name, code, address, phone, timezone, is_primary, status, created_at, updated_at
FROM stores
WHERE business_id = ?
ORDER BY is_primary DESC, created_at ASC;

-- name: GetStoreByIDAndBusiness :one
SELECT id, business_id, name, code, address, phone, timezone, is_primary, status, created_at, updated_at
FROM stores
WHERE id = ? AND business_id = ?
LIMIT 1;

-- name: UpdateStore :exec
UPDATE stores
SET name = ?, address = ?, phone = ?, updated_at = ?
WHERE id = ? AND business_id = ?;
