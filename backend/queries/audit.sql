-- name: CreateAuditLog :exec
INSERT INTO audit_logs (id, business_id, user_id, action, entity_type, entity_id, old_value, new_value, ip_address, created_at)
VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?);
