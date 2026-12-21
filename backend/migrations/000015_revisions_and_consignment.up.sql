-- 1. Business profile & optional feature toggles
ALTER TABLE businesses
    ADD COLUMN business_model VARCHAR(40) NOT NULL DEFAULT 'RETAIL' AFTER category,
    ADD COLUMN enable_consignment BOOLEAN NOT NULL DEFAULT FALSE AFTER business_model,
    ADD COLUMN enable_batch_expiry BOOLEAN NOT NULL DEFAULT FALSE AFTER enable_consignment,
    ADD COLUMN auto_open_cash_drawer BOOLEAN NOT NULL DEFAULT FALSE AFTER enable_batch_expiry;

-- 2. Branch-specific promotions (NULL = all stores)
ALTER TABLE promotions
    ADD COLUMN store_id CHAR(36) NULL AFTER business_id,
    ADD CONSTRAINT fk_promotions_store FOREIGN KEY (store_id) REFERENCES stores (id);

-- 3. Shift cash movements (Cash Drop to Owner, Cash In, Petty Cash Out)
CREATE TABLE IF NOT EXISTS shift_cash_movements (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    shift_id CHAR(36) NOT NULL,
    movement_type VARCHAR(30) NOT NULL,
    amount BIGINT NOT NULL,
    target_account_id CHAR(36) NULL,
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_shift_cash_movements_shift (business_id, shift_id, created_at),
    CONSTRAINT fk_shift_cash_movements_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_shift_cash_movements_shift FOREIGN KEY (shift_id) REFERENCES cashier_shifts (id),
    CONSTRAINT fk_shift_cash_movements_account FOREIGN KEY (target_account_id) REFERENCES cash_accounts (id),
    CONSTRAINT fk_shift_cash_movements_user FOREIGN KEY (created_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 4. Optional Consignment Module
CREATE TABLE IF NOT EXISTS consignments (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    supplier_id CHAR(36) NOT NULL,
    consignment_number VARCHAR(50) NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'ACTIVE',
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_consignments_number (business_id, consignment_number),
    KEY idx_consignments_business_store (business_id, store_id, status),
    CONSTRAINT fk_consignments_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_consignments_store FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_consignments_supplier FOREIGN KEY (supplier_id) REFERENCES suppliers (id),
    CONSTRAINT fk_consignments_user FOREIGN KEY (created_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS consignment_items (
    id CHAR(36) NOT NULL,
    consignment_id CHAR(36) NOT NULL,
    product_id CHAR(36) NOT NULL,
    qty_received DECIMAL(18,3) NOT NULL,
    qty_sold DECIMAL(18,3) NOT NULL DEFAULT 0.000,
    qty_returned DECIMAL(18,3) NOT NULL DEFAULT 0.000,
    unit_cost BIGINT NOT NULL DEFAULT 0,
    subtotal_settled BIGINT NOT NULL DEFAULT 0,
    PRIMARY KEY (id),
    KEY idx_consignment_items_consignment (consignment_id),
    CONSTRAINT fk_consignment_items_consignment FOREIGN KEY (consignment_id) REFERENCES consignments (id) ON DELETE CASCADE,
    CONSTRAINT fk_consignment_items_product FOREIGN KEY (product_id) REFERENCES products (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 5. Custom permission overrides per membership
CREATE TABLE IF NOT EXISTS membership_permission_overrides (
    membership_id CHAR(36) NOT NULL,
    permission_code VARCHAR(100) NOT NULL,
    allowed BOOLEAN NOT NULL DEFAULT TRUE,
    PRIMARY KEY (membership_id, permission_code),
    CONSTRAINT fk_mpo_membership FOREIGN KEY (membership_id) REFERENCES memberships (id) ON DELETE CASCADE
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 6. Permissions for Consignment
INSERT IGNORE INTO permissions (id, code, description) VALUES
    ('f1e2d3c4-0001-4000-8000-000000000001', 'consignment.view', 'Melihat daftar barang konsinyasi'),
    ('f1e2d3c4-0002-4000-8000-000000000002', 'consignment.manage', 'Membuat, settlement, dan retur konsinyasi');

INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
JOIN permissions p ON p.code IN ('consignment.view', 'consignment.manage')
WHERE r.name IN ('OWNER', 'STORE_MANAGER', 'WAREHOUSE', 'FINANCE');
