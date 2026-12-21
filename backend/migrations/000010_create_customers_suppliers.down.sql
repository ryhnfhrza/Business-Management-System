DELETE rp FROM role_permissions rp
INNER JOIN permissions p ON p.id = rp.permission_id
WHERE p.code IN (
    'customer.view', 'customer.create', 'customer.update', 'customer.manage_status',
    'supplier.view', 'supplier.create', 'supplier.update', 'supplier.manage_status'
);

DELETE FROM permissions
WHERE code IN (
    'customer.view', 'customer.create', 'customer.update', 'customer.manage_status',
    'supplier.view', 'supplier.create', 'supplier.update', 'supplier.manage_status'
);

ALTER TABLE sales
    DROP FOREIGN KEY fk_sales_business_customer,
    DROP INDEX idx_sales_business_customer;

DROP TABLE IF EXISTS suppliers;
DROP TABLE IF EXISTS customers;
