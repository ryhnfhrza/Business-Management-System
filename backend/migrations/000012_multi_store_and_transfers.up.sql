CREATE TABLE IF NOT EXISTS user_store_access (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    user_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_user_store_access (business_id, user_id, store_id),
    KEY idx_user_store_access_user (business_id, user_id),
    CONSTRAINT fk_usa_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_usa_user_id FOREIGN KEY (user_id) REFERENCES users (id),
    CONSTRAINT fk_usa_store_id FOREIGN KEY (store_id) REFERENCES stores (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- Backfill existing CASHIER memberships with access to their business's primary store
INSERT IGNORE INTO user_store_access (id, business_id, user_id, store_id, created_at)
SELECT UUID(), m.business_id, m.user_id, s.id, UTC_TIMESTAMP(3)
FROM memberships m
INNER JOIN membership_roles mr ON mr.membership_id = m.id
INNER JOIN roles r ON r.id = mr.role_id AND r.name = 'CASHIER'
INNER JOIN stores s ON s.business_id = m.business_id AND s.is_primary = TRUE;

CREATE TABLE IF NOT EXISTS stock_transfers (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    from_store_id CHAR(36) NOT NULL,
    to_store_id CHAR(36) NOT NULL,
    transfer_number VARCHAR(50) NOT NULL,
    transfer_date DATE NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'DRAFT',
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    dispatched_by CHAR(36) NULL,
    dispatched_at DATETIME(3) NULL,
    received_by CHAR(36) NULL,
    received_at DATETIME(3) NULL,
    cancelled_by CHAR(36) NULL,
    cancelled_at DATETIME(3) NULL,
    cancel_reason TEXT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_stock_transfers_business_number (business_id, transfer_number),
    KEY idx_stock_transfers_business_status (business_id, status),
    KEY idx_stock_transfers_from_store (business_id, from_store_id),
    KEY idx_stock_transfers_to_store (business_id, to_store_id),
    CONSTRAINT fk_st_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_st_from_store FOREIGN KEY (from_store_id) REFERENCES stores (id),
    CONSTRAINT fk_st_to_store FOREIGN KEY (to_store_id) REFERENCES stores (id),
    CONSTRAINT fk_st_created_by FOREIGN KEY (created_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS stock_transfer_items (
    id CHAR(36) NOT NULL,
    transfer_id CHAR(36) NOT NULL,
    product_id CHAR(36) NOT NULL,
    product_name_snapshot VARCHAR(150) NOT NULL,
    sku_snapshot VARCHAR(100) NULL,
    unit_snapshot VARCHAR(50) NOT NULL,
    quantity DECIMAL(18,3) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_sti_transfer_id (transfer_id),
    CONSTRAINT chk_sti_quantity CHECK (quantity > 0),
    CONSTRAINT fk_sti_transfer_id FOREIGN KEY (transfer_id) REFERENCES stock_transfers (id),
    CONSTRAINT fk_sti_product_id FOREIGN KEY (product_id) REFERENCES products (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO permissions (id, code, description) VALUES
('10000000-0000-0000-0000-000000000043', 'transfer.view', 'Melihat daftar dan detail transfer stok antar toko'),
('10000000-0000-0000-0000-000000000044', 'transfer.create', 'Membuat transfer stok antar toko'),
('10000000-0000-0000-0000-000000000045', 'transfer.manage', 'Mengirim, menerima, dan membatalkan transfer stok');

INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'OWNER'
  AND p.code IN ('transfer.view', 'transfer.create', 'transfer.manage');
