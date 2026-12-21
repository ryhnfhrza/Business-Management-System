CREATE TABLE IF NOT EXISTS product_categories (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    name VARCHAR(100) NOT NULL,
    description TEXT NULL,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_product_categories_business_name (business_id, name),
    UNIQUE KEY uq_product_categories_business_id_id (business_id, id),
    CONSTRAINT fk_product_categories_business_id FOREIGN KEY (business_id) REFERENCES businesses (id)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS products (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    category_id CHAR(36) NULL,
    name VARCHAR(150) NOT NULL,
    sku VARCHAR(100) NULL,
    barcode VARCHAR(100) NULL,
    description TEXT NULL,
    image_url VARCHAR(500) NULL,
    purchase_price BIGINT NOT NULL DEFAULT 0,
    selling_price BIGINT NOT NULL DEFAULT 0,
    unit VARCHAR(30) NOT NULL,
    minimum_stock DECIMAL(18,3) NOT NULL DEFAULT 0.000,
    status VARCHAR(20) NOT NULL DEFAULT 'ACTIVE',
    created_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_products_business_sku (business_id, sku),
    UNIQUE KEY uq_products_business_barcode (business_id, barcode),
    UNIQUE KEY uq_products_business_id_id (business_id, id),
    KEY idx_products_business_status (business_id, status),
    KEY idx_products_business_category (business_id, category_id),
    KEY idx_products_business_name (business_id, name),
    CONSTRAINT fk_products_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_products_category_business FOREIGN KEY (business_id, category_id) REFERENCES product_categories (business_id, id),
    CONSTRAINT chk_products_purchase_price CHECK (purchase_price >= 0),
    CONSTRAINT chk_products_selling_price CHECK (selling_price >= 0),
    CONSTRAINT chk_products_minimum_stock CHECK (minimum_stock >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;

CREATE TABLE IF NOT EXISTS inventories (
    id CHAR(36) NOT NULL,
    business_id CHAR(36) NOT NULL,
    store_id CHAR(36) NOT NULL,
    product_id CHAR(36) NOT NULL,
    quantity DECIMAL(18,3) NOT NULL DEFAULT 0.000,
    updated_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3) ON UPDATE CURRENT_TIMESTAMP(3),
    PRIMARY KEY (id),
    UNIQUE KEY uq_inventories_store_product (store_id, product_id),
    KEY idx_inventories_business_store (business_id, store_id),
    CONSTRAINT fk_inventories_business_id FOREIGN KEY (business_id) REFERENCES businesses (id),
    CONSTRAINT fk_inventories_store_id FOREIGN KEY (store_id) REFERENCES stores (id),
    CONSTRAINT fk_inventories_product_business FOREIGN KEY (business_id, product_id) REFERENCES products (business_id, id),
    CONSTRAINT chk_inventories_quantity CHECK (quantity >= 0)
) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci;
