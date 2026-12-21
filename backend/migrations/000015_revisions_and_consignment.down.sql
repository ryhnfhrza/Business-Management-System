DELETE FROM role_permissions WHERE permission_id IN ('f1e2d3c4-0001-4000-8000-000000000001', 'f1e2d3c4-0002-4000-8000-000000000002');
DELETE FROM permissions WHERE code IN ('consignment.view', 'consignment.manage');

DROP TABLE IF EXISTS membership_permission_overrides;
DROP TABLE IF EXISTS consignment_items;
DROP TABLE IF EXISTS consignments;
DROP TABLE IF EXISTS shift_cash_movements;

ALTER TABLE promotions
    DROP FOREIGN KEY fk_promotions_store,
    DROP COLUMN store_id;

ALTER TABLE businesses
    DROP COLUMN auto_open_cash_drawer,
    DROP COLUMN enable_batch_expiry,
    DROP COLUMN enable_consignment,
    DROP COLUMN business_model;
