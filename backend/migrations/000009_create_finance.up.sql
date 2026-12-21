CREATE TABLE IF NOT EXISTS income_categories (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    name VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_income_categories_business_name (business_id, name),
    UNIQUE KEY uq_income_categories_business_id_id (business_id, id),
    CONSTRAINT fk_income_categories_business_id FOREIGN KEY (business_id) REFERENCES businesses (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS incomes (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NULL,
    category_id CHAR(36) NULL,
    income_number VARCHAR(50) NOT NULL,
    source_type VARCHAR(20) NOT NULL DEFAULT 'MANUAL',
    amount BIGINT NOT NULL,
    description TEXT NULL,
    income_date DATE NOT NULL,
    payment_method VARCHAR(30) NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_incomes_business_number (business_id, income_number),
    KEY idx_incomes_business_date (business_id, income_date),
    KEY idx_incomes_business_status (business_id, status),
    CONSTRAINT fk_incomes_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_incomes_store_id FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_incomes_category_business FOREIGN KEY (business_id, category_id) REFERENCES income_categories (business_id, id),
    CONSTRAINT fk_incomes_created_by FOREIGN KEY (created_by) REFERENCES users (id),
    CONSTRAINT chk_incomes_amount CHECK (amount > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS expense_categories (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    name VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_expense_categories_business_name (business_id, name),
    UNIQUE KEY uq_expense_categories_business_id_id (business_id, id),
    CONSTRAINT fk_expense_categories_business_id FOREIGN KEY (business_id) REFERENCES businesses (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS expenses (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NULL,
    category_id CHAR(36) NOT NULL,
    expense_number VARCHAR(50) NOT NULL,
    amount BIGINT NOT NULL,
    description TEXT NULL,
    expense_date DATE NOT NULL,
    payment_method VARCHAR(30) NULL,
    attachment_url VARCHAR(500) NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_expenses_business_number (business_id, expense_number),
    KEY idx_expenses_business_date (business_id, expense_date),
    KEY idx_expenses_business_status (business_id, status),
    CONSTRAINT fk_expenses_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_expenses_store_id FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_expenses_category_business FOREIGN KEY (business_id, category_id) REFERENCES expense_categories (business_id, id),
    CONSTRAINT fk_expenses_created_by FOREIGN KEY (created_by) REFERENCES users (id),
    CONSTRAINT chk_expenses_amount CHECK (amount > 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO income_categories (id, business_id, name, status)
SELECT UUID(), b.id, c.name, 'ACTIVE'
FROM businesses b
CROSS JOIN (
    SELECT 'Other Income' AS name
    UNION ALL SELECT 'Service Income'
    UNION ALL SELECT 'Additional Income'
    UNION ALL SELECT 'Other'
) c;

INSERT IGNORE INTO expense_categories (id, business_id, name, status)
SELECT UUID(), b.id, c.name, 'ACTIVE'
FROM businesses b
CROSS JOIN (
    SELECT 'Operational' AS name
    UNION ALL SELECT 'Salary'
    UNION ALL SELECT 'Electricity'
    UNION ALL SELECT 'Internet'
    UNION ALL SELECT 'Rent'
    UNION ALL SELECT 'Transportation'
    UNION ALL SELECT 'Marketing'
    UNION ALL SELECT 'Maintenance'
    UNION ALL SELECT 'Other'
) c;
