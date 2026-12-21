CREATE TABLE IF NOT EXISTS purchases (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    supplier_id CHAR(36) NOT NULL,
    purchase_number VARCHAR(50) NOT NULL,
    purchase_date DATE NOT NULL,
    status VARCHAR(30) NOT NULL DEFAULT 'DRAFT',
    payment_status VARCHAR(30) NOT NULL DEFAULT 'UNPAID',
    subtotal BIGINT NOT NULL DEFAULT 0,
    grand_total BIGINT NOT NULL DEFAULT 0,
    paid_amount BIGINT NOT NULL DEFAULT 0,
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    cancelled_at DATETIME(3) NULL,
    cancelled_by CHAR(36) NULL,
    cancel_reason TEXT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_purchases_business_id_id (business_id, id),
    UNIQUE KEY uq_purchases_business_number (business_id, purchase_number),
    KEY idx_purchases_business_supplier (business_id, supplier_id),
    KEY idx_purchases_business_status (business_id, status),
    KEY idx_purchases_business_date (business_id, purchase_date),
    CONSTRAINT fk_purchases_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_purchases_store_id FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_purchases_supplier_id FOREIGN KEY (business_id, supplier_id) REFERENCES suppliers (business_id, id),
    CONSTRAINT fk_purchases_created_by FOREIGN KEY (created_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS purchase_items (
    id CHAR(36) NOT NULL,
    purchase_id CHAR(36) NOT NULL,
    product_id CHAR(36) NOT NULL,
    product_name_snapshot VARCHAR(150) NOT NULL,
    sku_snapshot VARCHAR(100) NULL,
    unit_snapshot VARCHAR(50) NOT NULL,
    quantity DECIMAL(18,3) NOT NULL,
    received_quantity DECIMAL(18,3) NOT NULL DEFAULT 0.000,
    unit_cost BIGINT NOT NULL,
    subtotal BIGINT NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_purchase_items_purchase_id (purchase_id),
    KEY idx_purchase_items_product_id (product_id),
    CONSTRAINT chk_purchase_items_quantity CHECK (quantity > 0),
    CONSTRAINT chk_purchase_items_received CHECK (received_quantity >= 0),
    CONSTRAINT chk_purchase_items_unit_cost CHECK (unit_cost >= 0),
    CONSTRAINT fk_purchase_items_purchase_id FOREIGN KEY (purchase_id) REFERENCES purchases (id),
    CONSTRAINT fk_purchase_items_product_id FOREIGN KEY (product_id) REFERENCES products (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS purchase_receipts (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    purchase_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    receipt_number VARCHAR(50) NOT NULL,
    received_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    notes TEXT NULL,
    received_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_purchase_receipts_business_number (business_id, receipt_number),
    KEY idx_purchase_receipts_purchase_id (purchase_id),
    CONSTRAINT fk_purchase_receipts_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_purchase_receipts_purchase_id FOREIGN KEY (business_id, purchase_id) REFERENCES purchases (business_id, id),
    CONSTRAINT fk_purchase_receipts_received_by FOREIGN KEY (received_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS purchase_receipt_items (
    id CHAR(36) NOT NULL,
    receipt_id CHAR(36) NOT NULL,
    purchase_item_id CHAR(36) NOT NULL,
    product_id CHAR(36) NOT NULL,
    quantity_received DECIMAL(18,3) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_purchase_receipt_items_receipt_id (receipt_id),
    CONSTRAINT chk_purchase_receipt_items_qty CHECK (quantity_received > 0),
    CONSTRAINT fk_purchase_receipt_items_receipt_id FOREIGN KEY (receipt_id) REFERENCES purchase_receipts (id),
    CONSTRAINT fk_purchase_receipt_items_item_id FOREIGN KEY (purchase_item_id) REFERENCES purchase_items (id),
    CONSTRAINT fk_purchase_receipt_items_product_id FOREIGN KEY (product_id) REFERENCES products (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS purchase_payments (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    purchase_id CHAR(36) NOT NULL,
    payment_date DATE NOT NULL,
    amount BIGINT NOT NULL,
    payment_method VARCHAR(30) NOT NULL,
    reference_number VARCHAR(100) NULL,
    notes TEXT NULL,
    created_by CHAR(36) NOT NULL,
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    KEY idx_purchase_payments_purchase_id (business_id, purchase_id),
    CONSTRAINT chk_purchase_payments_amount CHECK (amount > 0),
    CONSTRAINT fk_purchase_payments_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_purchase_payments_purchase_id FOREIGN KEY (business_id, purchase_id) REFERENCES purchases (business_id, id),
    CONSTRAINT fk_purchase_payments_created_by FOREIGN KEY (created_by) REFERENCES users (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

INSERT IGNORE INTO permissions (id, code, description) VALUES
('10000000-0000-0000-0000-000000000037', 'purchase.view', 'Melihat transaksi dan riwayat pembelian'),
('10000000-0000-0000-0000-000000000038', 'purchase.create', 'Membuat transaksi pembelian baru'),
('10000000-0000-0000-0000-000000000039', 'purchase.update', 'Mengubah transaksi pembelian draft'),
('10000000-0000-0000-0000-000000000040', 'purchase.receive', 'Mencatat penerimaan barang pembelian'),
('10000000-0000-0000-0000-000000000041', 'purchase.pay', 'Mencatat pembayaran pembelian ke supplier'),
('10000000-0000-0000-0000-000000000042', 'purchase.cancel', 'Membatalkan transaksi pembelian draft');

INSERT IGNORE INTO role_permissions (role_id, permission_id)
SELECT r.id, p.id
FROM roles r
CROSS JOIN permissions p
WHERE r.name = 'OWNER'
  AND p.code IN (
    'purchase.view', 'purchase.create', 'purchase.update',
    'purchase.receive', 'purchase.pay', 'purchase.cancel'
  );
