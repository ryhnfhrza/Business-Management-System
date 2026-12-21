DELETE rp FROM role_permissions rp
INNER JOIN permissions p ON p.id = rp.permission_id
WHERE p.code IN ('transfer.view', 'transfer.create', 'transfer.manage');

DELETE FROM permissions
WHERE code IN ('transfer.view', 'transfer.create', 'transfer.manage');

DROP TABLE IF EXISTS stock_transfer_items;
DROP TABLE IF EXISTS stock_transfers;
DROP TABLE IF EXISTS user_store_access;
