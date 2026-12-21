CREATE TABLE IF NOT EXISTS document_counters (
    business_id CHAR(36) NOT NULL,
    document_type VARCHAR(20) NOT NULL,
    counter_date DATE NOT NULL,
    last_number INT NOT NULL DEFAULT 0,
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (business_id, document_type, counter_date),
    CONSTRAINT fk_document_counters_business_id FOREIGN KEY (business_id) REFERENCES businesses (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS payment_methods (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    code VARCHAR(30) NOT NULL,
    name VARCHAR(100) NOT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_payment_methods_business_code (business_id, code),
    UNIQUE KEY uq_payment_methods_business_id_id (business_id, id),
    CONSTRAINT fk_payment_methods_business_id FOREIGN KEY (business_id) REFERENCES businesses (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS sales (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    cashier_id CHAR(36) NOT NULL,
    customer_id CHAR(36) NULL,
    transaction_number VARCHAR(50) NOT NULL,
    subtotal BIGINT NOT NULL,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    tax_percentage_snapshot DECIMAL(5,2) NOT NULL DEFAULT 0.00,
    tax_amount BIGINT NOT NULL DEFAULT 0,
    grand_total BIGINT NOT NULL,
    notes TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'COMPLETED',
    idempotency_key VARCHAR(100) NOT NULL,
    request_hash VARCHAR(64) NOT NULL,
    voided_at DATETIME(3) NULL,
    voided_by CHAR(36) NULL,
    void_reason TEXT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_sales_business_trx_number (business_id, transaction_number),
    UNIQUE KEY uq_sales_business_idempotency (business_id, idempotency_key),
    UNIQUE KEY uq_sales_business_id_id (business_id, id),
    KEY idx_sales_business_created (business_id, created_at),
    KEY idx_sales_store_created (store_id, created_at),
    KEY idx_sales_cashier_created (business_id, cashier_id, created_at),
    CONSTRAINT fk_sales_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_sales_store_id FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_sales_cashier_id FOREIGN KEY (cashier_id) REFERENCES users (id),
    CONSTRAINT fk_sales_voided_by FOREIGN KEY (voided_by) REFERENCES users (id),
    CONSTRAINT chk_sales_subtotal CHECK (subtotal >= 0),
    CONSTRAINT chk_sales_discount CHECK (discount_amount >= 0),
    CONSTRAINT chk_sales_tax CHECK (tax_amount >= 0),
    CONSTRAINT chk_sales_grand_total CHECK (grand_total >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS sale_items (
    id CHAR(36) NOT NULL,
    sale_id CHAR(36) NOT NULL,
    product_id CHAR(36) NOT NULL,
    product_name_snapshot VARCHAR(150) NOT NULL,
    sku_snapshot VARCHAR(100) NULL,
    unit_snapshot VARCHAR(30) NOT NULL,
    quantity DECIMAL(18,3) NOT NULL,
    selling_price_snapshot BIGINT NOT NULL,
    cost_price_snapshot BIGINT NOT NULL,
    discount_amount BIGINT NOT NULL DEFAULT 0,
    subtotal BIGINT NOT NULL,
    is_restocked BOOLEAN NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_sale_items_sale_id (sale_id),
    CONSTRAINT fk_sale_items_sale_id FOREIGN KEY (sale_id) REFERENCES sales (id),
    CONSTRAINT fk_sale_items_product_id FOREIGN KEY (product_id) REFERENCES products (id),
    CONSTRAINT chk_sale_items_qty CHECK (quantity > 0),
    CONSTRAINT chk_sale_items_selling_price CHECK (selling_price_snapshot >= 0),
    CONSTRAINT chk_sale_items_cost_price CHECK (cost_price_snapshot >= 0),
    CONSTRAINT chk_sale_items_discount CHECK (discount_amount >= 0),
    CONSTRAINT chk_sale_items_subtotal CHECK (subtotal >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS payments (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    sale_id CHAR(36) NOT NULL,
    payment_method_id CHAR(36) NOT NULL,
    amount BIGINT NOT NULL,
    cash_received BIGINT NULL,
    change_amount BIGINT NOT NULL DEFAULT 0,
    reference_number VARCHAR(100) NULL,
    notes TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'RECORDED',
    received_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_payments_sale_id (sale_id),
    CONSTRAINT fk_payments_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_payments_sale_business FOREIGN KEY (business_id, sale_id) REFERENCES sales (business_id, id),
    CONSTRAINT fk_payments_method_business FOREIGN KEY (business_id, payment_method_id) REFERENCES payment_methods (business_id, id),
    CONSTRAINT fk_payments_received_by FOREIGN KEY (received_by) REFERENCES users (id),
    CONSTRAINT chk_payments_amount CHECK (amount > 0),
    CONSTRAINT chk_payments_change CHECK (change_amount >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO payment_methods (id, business_id, code, name, status)
SELECT UUID(), b.id, pm.code, pm.name, 'ACTIVE'
FROM businesses b
CROSS JOIN (
    SELECT 'CASH' AS code, 'Tunai (Cash)' AS name
    UNION ALL SELECT 'BANK_TRANSFER', 'Transfer Bank'
    UNION ALL SELECT 'QRIS', 'QRIS'
    UNION ALL SELECT 'DEBIT_CARD', 'Kartu Debit'
    UNION ALL SELECT 'E_WALLET', 'E-Wallet'
    UNION ALL SELECT 'OTHER', 'Lainnya'
) pm;
