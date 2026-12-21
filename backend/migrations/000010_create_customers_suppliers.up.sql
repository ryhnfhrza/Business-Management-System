CREATE TABLE IF NOT EXISTS customers (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    customer_code VARCHAR(30) NULL,
    name VARCHAR(150) NOT NULL,
    phone VARCHAR(30) NULL,
    email VARCHAR(255) NULL,
    address TEXT NULL,
    notes TEXT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_customers_business_id_id (business_id, id),
    UNIQUE KEY uq_customers_business_code (business_id, customer_code),
    KEY idx_customers_business_active_name (business_id, is_active, name),
    KEY idx_customers_business_phone (business_id, phone),
    KEY idx_customers_business_created (business_id, created_at),
    CONSTRAINT fk_customers_business_id FOREIGN KEY (business_id) REFERENCES businesses (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS suppliers (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    supplier_code VARCHAR(30) NULL,
    name VARCHAR(150) NOT NULL,
    contact_person VARCHAR(150) NULL,
    phone VARCHAR(30) NULL,
    email VARCHAR(255) NULL,
    address TEXT NULL,
    notes TEXT NULL,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_suppliers_business_id_id (business_id, id),
    UNIQUE KEY uq_suppliers_business_code (business_id, supplier_code),
    KEY idx_suppliers_business_active_name (business_id, is_active, name),
    KEY idx_suppliers_business_phone (business_id, phone),
    KEY idx_suppliers_business_created (business_id, created_at),
    CONSTRAINT fk_suppliers_business_id FOREIGN KEY (business_id) REFERENCES businesses (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE sales
    ADD KEY idx_sales_business_customer (business_id, customer_id),
    ADD CONSTRAINT fk_sales_business_customer FOREIGN KEY (business_id, customer_id) REFERENCES customers (business_id, id);

INSERT IGNORE INTO permissions (id, code, description) VALUES
('10000000-0000-0000-0000-000000000029', 'customer.view', 'Melihat data dan pencarian pelanggan'),
('10000000-0000-0000-0000-000000000030', 'customer.create', 'Menambah data pelanggan baru'),
('10000000-0000-0000-0000-000000000031', 'customer.update', 'Mengubah data pelanggan'),
('10000000-0000-0000-0000-000000000032', 'customer.manage_status', 'Mengaktifkan atau menonaktifkan pelanggan'),
('10000000-0000-0000-0000-000000000033', 'supplier.view', 'Melihat data pemasok'),
('10000000-0000-0000-0000-000000000034', 'supplier.create', 'Menambah data pemasok baru'),
('10000000-0000-0000-0000-000000000035', 'supplier.update', 'Mengubah data pemasok'),
('10000000-0000-0000-0000-000000000036', 'supplier.manage_status', 'Mengaktifkan atau menonaktifkan pemasok');

-- Grant all new permissions to existing OWNER roles
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'OWNER'
  AND p.code IN (
    'customer.view', 'customer.create', 'customer.update', 'customer.manage_status',
    'supplier.view', 'supplier.create', 'supplier.update', 'supplier.manage_status'
  );

-- Grant customer.view to existing CASHIER roles for POS customer lookup
INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'CASHIER'
  AND p.code = 'customer.view';
