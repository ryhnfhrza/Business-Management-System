-- name: CreateStoreFull :exec
INSERT INTO stores (
    id, business_id, name, code, address, phone, timezone, is_primary, status, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: UpdateStoreFull :exec
UPDATE stores
SET name = ?, code = ?, address = ?, phone = ?, timezone = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: UpdateStoreStatus :exec
UPDATE stores
SET status = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: ClearPrimaryStoreByBusiness :exec
UPDATE stores
SET is_primary = FALSE, updated_at = ?
WHERE business_id = ? AND is_primary = TRUE;

-- name: SetPrimaryStore :exec
UPDATE stores
SET is_primary = TRUE, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: InitInventoriesForNewStore :exec
INSERT IGNORE INTO inventories (id, business_id, store_id, product_id, quantity, updated_at)
SELECT UUID(), p.business_id, ?, p.id, 0.000, ?
FROM products p
WHERE p.business_id = ?;

-- name: InitInventoriesForNewProductAllStores :exec
INSERT IGNORE INTO inventories (id, business_id, store_id, product_id, quantity, updated_at)
SELECT UUID(), s.business_id, s.id, ?, 0.000, ?
FROM stores s
WHERE s.business_id = ?;

-- name: ListStoresForUser :many
SELECT s.id, s.business_id, s.name, s.code, s.address, s.phone, s.timezone, s.is_primary, s.status, s.created_at, s.updated_at
FROM stores s
INNER JOIN user_store_access usa ON usa.store_id = s.id AND usa.business_id = s.business_id
WHERE s.business_id = ? AND usa.user_id = ?
ORDER BY s.is_primary DESC, s.created_at ASC;

-- name: GrantUserStoreAccess :exec
INSERT IGNORE INTO user_store_access (id, business_id, user_id, store_id, created_at)
VALUES (?, ?, ?, ?, ?);

-- name: RevokeAllUserStoreAccess :exec
DELETE FROM user_store_access
WHERE business_id = ? AND user_id = ?;

-- name: HasUserStoreAccess :one
SELECT COUNT(*) AS cnt
FROM user_store_access
WHERE business_id = ? AND user_id = ? AND store_id = ?;

-- name: ListUserStoreAccessIDs :many
SELECT store_id
FROM user_store_access
WHERE business_id = ? AND user_id = ?;

-- name: CreateStockTransfer :exec
INSERT INTO stock_transfers (
    id, business_id, from_store_id, to_store_id, transfer_number, transfer_date,
    status, notes, created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?);

-- name: CreateStockTransferItem :exec
INSERT INTO stock_transfer_items (
    id, transfer_id, product_id, product_name_snapshot, sku_snapshot, unit_snapshot, quantity, created_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?);

-- name: GetStockTransferByID :one
SELECT
    t.id, t.business_id, t.from_store_id, fs.name AS from_store_name,
    t.to_store_id, ts.name AS to_store_name,
    t.transfer_number, t.transfer_date, t.status, t.notes,
    t.created_by, cu.name AS created_by_name,
    t.dispatched_by, t.dispatched_at,
    t.received_by, t.received_at,
    t.cancelled_by, t.cancelled_at, t.cancel_reason,
    t.created_at, t.updated_at
FROM stock_transfers t
INNER JOIN stores fs ON fs.id = t.from_store_id
INNER JOIN stores ts ON ts.id = t.to_store_id
INNER JOIN users cu ON cu.id = t.created_by
WHERE t.id = ? AND t.business_id = ?
LIMIT 1;

-- name: GetStockTransferForUpdate :one
SELECT id, business_id, from_store_id, to_store_id, transfer_number, status
FROM stock_transfers
WHERE id = ? AND business_id = ?
LIMIT 1
FOR UPDATE;

-- name: ListStockTransferItems :many
SELECT id, transfer_id, product_id, product_name_snapshot, sku_snapshot, unit_snapshot, quantity, created_at
FROM stock_transfer_items
WHERE transfer_id = ?
ORDER BY created_at ASC, id ASC;

-- name: ListStockTransfers :many
SELECT
    t.id, t.business_id, t.from_store_id, fs.name AS from_store_name,
    t.to_store_id, ts.name AS to_store_name,
    t.transfer_number, t.transfer_date, t.status, t.notes,
    t.created_by, cu.name AS created_by_name,
    t.created_at, t.updated_at,
    (SELECT COUNT(*) FROM stock_transfer_items sti WHERE sti.transfer_id = t.id) AS item_count
FROM stock_transfers t
INNER JOIN stores fs ON fs.id = t.from_store_id
INNER JOIN stores ts ON ts.id = t.to_store_id
INNER JOIN users cu ON cu.id = t.created_by
WHERE t.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR t.from_store_id = sqlc.narg(store_id) OR t.to_store_id = sqlc.narg(store_id))
  AND (sqlc.narg(status) IS NULL OR t.status = sqlc.narg(status))
  AND (sqlc.narg(search) IS NULL OR t.transfer_number LIKE CONCAT('%', sqlc.narg(search), '%'))
ORDER BY t.transfer_date DESC, t.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountStockTransfers :one
SELECT COUNT(*) AS total
FROM stock_transfers t
WHERE t.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR t.from_store_id = sqlc.narg(store_id) OR t.to_store_id = sqlc.narg(store_id))
  AND (sqlc.narg(status) IS NULL OR t.status = sqlc.narg(status))
  AND (sqlc.narg(search) IS NULL OR t.transfer_number LIKE CONCAT('%', sqlc.narg(search), '%'));

-- name: UpdateStockTransferDispatched :exec
UPDATE stock_transfers
SET status = 'IN_TRANSIT', dispatched_by = ?, dispatched_at = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: UpdateStockTransferReceived :exec
UPDATE stock_transfers
SET status = 'COMPLETED', received_by = ?, received_at = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: UpdateStockTransferCancelled :exec
UPDATE stock_transfers
SET status = 'CANCELLED', cancelled_by = ?, cancelled_at = ?, cancel_reason = ?, updated_at = ?
WHERE id = ? AND business_id = ?;
