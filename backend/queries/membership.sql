-- name: CreateMembership :exec
INSERT INTO memberships (id, business_id, user_id, status, created_at, updated_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: GetActiveMembership :one
SELECT
    m.id,
    m.business_id,
    m.user_id,
    m.status,
    r.id AS role_id,
    r.name AS role_name
FROM memberships m
INNER JOIN businesses b ON b.id = m.business_id
INNER JOIN membership_roles mr ON mr.membership_id = m.id
INNER JOIN roles r ON r.id = mr.role_id
WHERE m.business_id = ? AND m.user_id = ? AND m.status = 'ACTIVE' AND b.status = 'ACTIVE'
LIMIT 1;

-- name: GetMembershipByIDAndBusiness :one
SELECT
    m.id,
    m.business_id,
    m.user_id,
    m.status,
    r.id AS role_id,
    r.name AS role_name
FROM memberships m
INNER JOIN membership_roles mr ON mr.membership_id = m.id
INNER JOIN roles r ON r.id = mr.role_id
WHERE m.id = ? AND m.business_id = ?
LIMIT 1;

-- name: UpdateMembershipStatus :exec
UPDATE memberships
SET status = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: ListMembersByBusinessID :many
SELECT
    m.id AS membership_id,
    m.business_id,
    m.user_id,
    m.status AS membership_status,
    m.created_at,
    u.name AS user_name,
    u.email AS user_email,
    u.must_change_password,
    r.name AS role_name
FROM memberships m
INNER JOIN users u ON u.id = m.user_id
INNER JOIN membership_roles mr ON mr.membership_id = m.id
INNER JOIN roles r ON r.id = mr.role_id
WHERE m.business_id = ?
ORDER BY m.created_at ASC;

-- name: CreateRole :exec
INSERT INTO roles (id, business_id, name, description, is_system, created_at)
VALUES (?, ?, ?, ?, ?, ?);

-- name: GetRoleByBusinessAndName :one
SELECT id, business_id, name, description, is_system, created_at
FROM roles
WHERE business_id = ? AND name = ?
LIMIT 1;

-- name: ListAllPermissions :many
SELECT id, code, description
FROM permissions;

-- name: AssignPermissionToRole :exec
INSERT INTO role_permissions (role_id, permission_id)
VALUES (?, ?);

-- name: AssignRoleToMembership :exec
INSERT INTO membership_roles (membership_id, role_id)
VALUES (?, ?);

-- name: ListPermissionsByMembershipID :many
SELECT DISTINCT p.code
FROM membership_roles mr
INNER JOIN role_permissions rp ON rp.role_id = mr.role_id
INNER JOIN permissions p ON p.id = rp.permission_id
WHERE mr.membership_id = ?;
