-- Grant customer.create to existing CASHIER roles so cashiers can register customers from POS
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'CASHIER'
  AND p.code = 'customer.create';

-- Create WAREHOUSE, FINANCE, and STORE_MANAGER system roles for all existing businesses
INSERT IGNORE INTO roles (id, business_id, name, description, is_system, created_at)
SELECT UUID(), b.id, 'WAREHOUSE', 'Pengamat & admin stok gudang (inventori, pembelian, transfer stok)', TRUE, UTC_TIMESTAMP(3)
FROM businesses b;

INSERT IGNORE INTO roles (id, business_id, name, description, is_system, created_at)
SELECT UUID(), b.id, 'FINANCE', 'Manajemen keuangan (pemasukan, pengeluaran, laporan & ekspor keuangan)', TRUE, UTC_TIMESTAMP(3)
FROM businesses b;

INSERT IGNORE INTO roles (id, business_id, name, description, is_system, created_at)
SELECT UUID(), b.id, 'STORE_MANAGER', 'Kepala cabang (operasional cabang, void transaksi, stok, dan laporan cabang)', TRUE, UTC_TIMESTAMP(3)
FROM businesses b;

-- Assign WAREHOUSE permissions
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'WAREHOUSE'
  AND p.code IN (
    'business.view', 'store.view',
    'product.view', 'product.create', 'product.update',
    'inventory.view', 'inventory.stock_in', 'inventory.stock_out', 'inventory.adjust',
    'supplier.view', 'purchase.view', 'purchase.create', 'purchase.receive',
    'transfer.view', 'transfer.create', 'transfer.manage'
  );

-- Assign FINANCE permissions
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'FINANCE'
  AND p.code IN (
    'business.view', 'store.view', 'dashboard.view', 'report.view',
    'finance.view', 'income.create', 'income.update', 'income.void',
    'expense.create', 'expense.update', 'expense.void',
    'purchase.view', 'purchase.pay',
    'transaction.view_all', 'audit.view', 'supplier.view', 'customer.view'
  );

-- Assign STORE_MANAGER permissions
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'STORE_MANAGER'
  AND p.code IN (
    'business.view', 'store.view', 'dashboard.view', 'report.view',
    'product.view',
    'inventory.view', 'inventory.stock_in', 'inventory.stock_out', 'inventory.adjust',
    'pos.create', 'transaction.view_own', 'transaction.view_all', 'transaction.void',
    'customer.view', 'customer.create', 'customer.update',
    'supplier.view', 'purchase.view', 'purchase.create', 'purchase.receive',
    'transfer.view', 'transfer.create', 'transfer.manage'
  );
