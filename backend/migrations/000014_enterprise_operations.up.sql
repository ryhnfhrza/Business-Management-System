-- 1. Cash & Bank Accounts
CREATE TABLE IF NOT EXISTS cash_accounts (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NULL,
    name VARCHAR(120) NOT NULL,
    account_type VARCHAR(30) NOT NULL DEFAULT 'CASH',
    account_number VARCHAR(80) NULL,
    current_balance BIGINT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_cash_accounts_business (business_id, is_active),
    CONSTRAINT fk_cash_accounts_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_cash_accounts_store FOREIGN KEY (store_id) REFERENCES stores (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS account_mutations (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    account_id CHAR(36) NOT NULL,
    mutation_type VARCHAR(30) NOT NULL,
    amount BIGINT NOT NULL,
    balance_before BIGINT NOT NULL,
    balance_after BIGINT NOT NULL,
    reference_type VARCHAR(40) NULL,
    reference_id CHAR(36) NULL,
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_account_mutations_account (business_id, account_id, created_at),
    CONSTRAINT fk_account_mutations_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_account_mutations_account FOREIGN KEY (account_id) REFERENCES cash_accounts (id),
    CONSTRAINT fk_account_mutations_user FOREIGN KEY (created_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE incomes
    ADD COLUMN cash_account_id CHAR(36) NULL AFTER payment_method;

ALTER TABLE expenses
    ADD COLUMN cash_account_id CHAR(36) NULL AFTER payment_method;

-- 2. Branch Revenue Targets & Expense Budgets
CREATE TABLE IF NOT EXISTS store_budgets (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    budget_month CHAR(7) NOT NULL,
    revenue_target BIGINT NOT NULL DEFAULT 0,
    expense_budget BIGINT NOT NULL DEFAULT 0,
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_store_budgets_month (business_id, store_id, budget_month),
    CONSTRAINT fk_store_budgets_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_store_budgets_store FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_store_budgets_user FOREIGN KEY (created_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 3. Cashier Shifts & Cash Drawer Reconciliation
CREATE TABLE IF NOT EXISTS cashier_shifts (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    cashier_id CHAR(36) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'OPEN',
    opening_cash BIGINT NOT NULL DEFAULT 0,
    expected_cash BIGINT NOT NULL DEFAULT 0,
    actual_cash BIGINT NULL,
    cash_difference BIGINT NULL,
    total_cash_sales BIGINT NOT NULL DEFAULT 0,
    total_non_cash_sales BIGINT NOT NULL DEFAULT 0,
    transaction_count INT NOT NULL DEFAULT 0,
    deposit_account_id CHAR(36) NULL,
    notes TEXT NULL,
    opened_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    closed_at DATETIME(3) NULL,
    closed_by CHAR(36) NULL,
    PRIMARY KEY (id),
    KEY idx_cashier_shifts_store_status (business_id, store_id, status),
    KEY idx_cashier_shifts_cashier (business_id, cashier_id, opened_at),
    CONSTRAINT fk_cashier_shifts_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_cashier_shifts_store FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_cashier_shifts_cashier FOREIGN KEY (cashier_id) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE sales
    ADD COLUMN shift_id CHAR(36) NULL AFTER customer_id;

-- 4. Promotions, Vouchers, Bundles & Day-of-Week Promos
CREATE TABLE IF NOT EXISTS promotions (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    code VARCHAR(50) NULL,
    name VARCHAR(150) NOT NULL,
    promo_type VARCHAR(30) NOT NULL,
    discount_value BIGINT NOT NULL DEFAULT 0,
    min_purchase BIGINT NOT NULL DEFAULT 0,
    max_discount BIGINT NULL,
    bundle_product_id CHAR(36) NULL,
    bundle_min_qty DECIMAL(18,3) NULL,
    bundle_price BIGINT NULL,
    applicable_days VARCHAR(30) NULL,
    start_date DATE NOT NULL,
    end_date DATE NOT NULL,
    usage_limit INT NULL,
    used_count INT NOT NULL DEFAULT 0,
    is_active BOOLEAN NOT NULL DEFAULT TRUE,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_promotions_business_code (business_id, code),
    KEY idx_promotions_business_active (business_id, is_active, start_date, end_date),
    CONSTRAINT fk_promotions_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_promotions_bundle_product FOREIGN KEY (bundle_product_id) REFERENCES products (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE sales
    ADD COLUMN promo_id CHAR(36) NULL AFTER shift_id,
    ADD COLUMN promo_code_snapshot VARCHAR(50) NULL AFTER promo_id;

-- 5. Customer Loyalty Tiers & Points
CREATE TABLE IF NOT EXISTS loyalty_settings (
    business_id CHAR(36) NOT NULL,
    is_enabled BOOLEAN NOT NULL DEFAULT TRUE,
    earn_amount_per_point BIGINT NOT NULL DEFAULT 10000,
    redeem_value_per_point BIGINT NOT NULL DEFAULT 100,
    silver_min_points INT NOT NULL DEFAULT 100,
    gold_min_points INT NOT NULL DEFAULT 500,
    platinum_min_points INT NOT NULL DEFAULT 1500,
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (business_id),
    CONSTRAINT fk_loyalty_settings_business FOREIGN KEY (business_id) REFERENCES businesses (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE customers
    ADD COLUMN loyalty_points INT NOT NULL DEFAULT 0 AFTER notes,
    ADD COLUMN lifetime_points INT NOT NULL DEFAULT 0 AFTER loyalty_points,
    ADD COLUMN loyalty_tier VARCHAR(20) NOT NULL DEFAULT 'BRONZE' AFTER lifetime_points;

CREATE TABLE IF NOT EXISTS customer_point_logs (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    customer_id CHAR(36) NOT NULL,
    sale_id CHAR(36) NULL,
    log_type VARCHAR(20) NOT NULL,
    points INT NOT NULL,
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_customer_point_logs (business_id, customer_id, created_at),
    CONSTRAINT fk_cpl_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_cpl_customer FOREIGN KEY (customer_id) REFERENCES customers (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

ALTER TABLE sales
    ADD COLUMN points_earned INT NOT NULL DEFAULT 0 AFTER promo_code_snapshot,
    ADD COLUMN points_redeemed INT NOT NULL DEFAULT 0 AFTER points_earned,
    ADD COLUMN points_discount BIGINT NOT NULL DEFAULT 0 AFTER points_redeemed;

-- 6. Inventory Batches & Expiry Dates
CREATE TABLE IF NOT EXISTS inventory_batches (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    product_id CHAR(36) NOT NULL,
    batch_number VARCHAR(80) NOT NULL,
    expiry_date DATE NOT NULL,
    quantity DECIMAL(18,3) NOT NULL DEFAULT 0.000,
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_inventory_batches_expiry (business_id, store_id, expiry_date),
    CONSTRAINT fk_ib_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_ib_store FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_ib_product FOREIGN KEY (product_id) REFERENCES products (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 7. Branch Cashier Schedules (for Store Manager & Owner)
CREATE TABLE IF NOT EXISTS cashier_schedules (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    user_id CHAR(36) NOT NULL,
    shift_date DATE NOT NULL,
    shift_name VARCHAR(50) NOT NULL,
    start_time VARCHAR(10) NOT NULL,
    end_time VARCHAR(10) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'SCHEDULED',
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_cashier_schedules_store_date (business_id, store_id, shift_date),
    CONSTRAINT fk_cs_business FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_cs_store FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_cs_user FOREIGN KEY (user_id) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

-- 8. Enterprise Permissions & Role Grants
INSERT IGNORE INTO permissions (id, code, description) VALUES
('10000000-0000-0000-0000-000000000046', 'account.view', 'Melihat akun kas & rekening bank'),
('10000000-0000-0000-0000-000000000047', 'account.manage', 'Mengelola saldo dan mutasi akun kas & bank'),
('10000000-0000-0000-0000-000000000048', 'budget.view', 'Melihat target omzet dan anggaran cabang'),
('10000000-0000-0000-0000-000000000049', 'budget.manage', 'Mengatur target omzet dan anggaran cabang'),
('10000000-0000-0000-0000-000000000050', 'shift.manage', 'Membuka dan menutup shift kasir serta setoran laci'),
('10000000-0000-0000-0000-000000000051', 'promo.view', 'Melihat daftar promo dan voucher'),
('10000000-0000-0000-0000-000000000052', 'promo.manage', 'Membuat dan mengubah promo, voucher, dan paket'),
('10000000-0000-0000-0000-000000000053', 'loyalty.manage', 'Mengatur poin member dan tier loyalitas'),
('10000000-0000-0000-0000-000000000054', 'batch.view', 'Melihat batch dan tanggal kedaluwarsa stok'),
('10000000-0000-0000-0000-000000000055', 'batch.manage', 'Mencatat dan mengelola batch kedaluwarsa stok'),
('10000000-0000-0000-0000-000000000056', 'branch_staff.manage', 'Mengelola jadwal dan status kasir cabang');

INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'OWNER' AND p.id >= '10000000-0000-0000-0000-000000000046';

INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'FINANCE' AND p.code IN ('account.view', 'account.manage', 'budget.view', 'budget.manage');

INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'WAREHOUSE' AND p.code IN ('batch.view', 'batch.manage');

INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'STORE_MANAGER' AND p.code IN ('shift.manage', 'promo.view', 'budget.view', 'batch.view', 'batch.manage', 'branch_staff.manage');

INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id FROM roles r CROSS JOIN permissions p
WHERE r.name = 'CASHIER' AND p.code IN ('shift.manage', 'promo.view');
