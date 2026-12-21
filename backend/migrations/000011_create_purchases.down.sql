DELETE rp FROM role_permissions rp
INNER JOIN permissions p ON p.id = rp.permission_id
WHERE p.code IN (
    'purchase.view', 'purchase.create', 'purchase.update',
    'purchase.receive', 'purchase.pay', 'purchase.cancel'
);

DELETE FROM permissions
WHERE code IN (
    'purchase.view', 'purchase.create', 'purchase.update',
    'purchase.receive', 'purchase.pay', 'purchase.cancel'
);

DROP TABLE IF EXISTS purchase_payments;
DROP TABLE IF EXISTS purchase_receipt_items;
DROP TABLE IF EXISTS purchase_receipts;
DROP TABLE IF EXISTS purchase_items;
DROP TABLE IF EXISTS purchases;
