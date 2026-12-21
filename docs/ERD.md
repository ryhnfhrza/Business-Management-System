# ENTITY RELATIONSHIP DIAGRAM (ERD)
# Business Management SaaS
### POS, Inventory, and Financial Management Platform

**Document Version:** 1.0  
**Status:** Database Design Specification  
**Database Engine:** MySQL 8.x  
**Storage Engine:** InnoDB  
**Based On:** [DATABASE_DESIGN.md](./DATABASE_DESIGN.md)

---

Diagram berikut menggambarkan hubungan tabel inti versi 1.0.

## 1. Core ERD

```mermaid
erDiagram
    USERS ||--o{ SESSIONS : creates
    USERS ||--o{ MEMBERSHIPS : has
    TENANTS ||--|| BUSINESSES : owns
    BUSINESSES ||--o{ MEMBERSHIPS : contains
    BUSINESSES ||--o{ STORES : has

    BUSINESSES ||--o{ ROLES : defines
    ROLES ||--o{ ROLE_PERMISSIONS : contains
    PERMISSIONS ||--o{ ROLE_PERMISSIONS : assigned
    MEMBERSHIPS ||--o{ MEMBERSHIP_ROLES : assigned
    ROLES ||--o{ MEMBERSHIP_ROLES : assigned

    BUSINESSES ||--o{ PRODUCT_CATEGORIES : defines
    BUSINESSES ||--o{ PRODUCTS : owns
    PRODUCT_CATEGORIES o|--o{ PRODUCTS : categorizes

    STORES ||--o{ INVENTORIES : holds
    PRODUCTS ||--o{ INVENTORIES : tracked
    INVENTORIES ||--o{ STOCK_MOVEMENTS : records
    PRODUCTS ||--o{ STOCK_MOVEMENTS : moves
    STORES ||--o{ STOCK_MOVEMENTS : records

    BUSINESSES ||--o{ SALES : owns
    STORES ||--o{ SALES : receives
    USERS ||--o{ SALES : operates
    SALES ||--|{ SALE_ITEMS : contains
    PRODUCTS ||--o{ SALE_ITEMS : references

    SALES ||--o{ PAYMENTS : paid_by
    PAYMENT_METHODS ||--o{ PAYMENTS : uses

    BUSINESSES ||--o{ INCOME_CATEGORIES : defines
    BUSINESSES ||--o{ INCOMES : records
    INCOME_CATEGORIES o|--o{ INCOMES : categorizes

    BUSINESSES ||--o{ EXPENSE_CATEGORIES : defines
    BUSINESSES ||--o{ EXPENSES : records
    EXPENSE_CATEGORIES o|--o{ EXPENSES : categorizes

    BUSINESSES ||--o{ CUSTOMERS : has
    CUSTOMERS o|--o{ SALES : purchases

    USERS ||--o{ AUDIT_LOGS : performs
    BUSINESSES ||--o{ AUDIT_LOGS : tracks
```

Catatan:
- Relasi yang menggunakan `o|` menunjukkan foreign key opsional.
- Diagram tidak menampilkan seluruh kolom dan constraint.
- Tabel pembelian dan supplier dijelaskan pada bagian pengembangan lanjutan di [DATABASE_DESIGN.md](./DATABASE_DESIGN.md).

## 2. Product and Inventory ERD

```mermaid
erDiagram
    BUSINESSES ||--o{ PRODUCT_CATEGORIES : has
    BUSINESSES ||--o{ PRODUCTS : owns
    PRODUCT_CATEGORIES o|--o{ PRODUCTS : groups

    PRODUCTS ||--o{ INVENTORIES : tracked
    STORES ||--o{ INVENTORIES : stores

    PRODUCTS ||--o{ STOCK_MOVEMENTS : records
    STORES ||--o{ STOCK_MOVEMENTS : records

    INVENTORIES {
        char id PK
        char business_id FK
        char store_id FK
        char product_id FK
        decimal quantity
        datetime updated_at
    }

    STOCK_MOVEMENTS {
        char id PK
        char business_id FK
        char store_id FK
        char product_id FK
        varchar movement_type
        decimal quantity
        decimal quantity_before
        decimal quantity_after
        varchar reference_type
        char reference_id
        char created_by FK
        datetime created_at
    }
```

## 3. POS and Transaction ERD

```mermaid
erDiagram
    BUSINESSES ||--o{ SALES : owns
    STORES ||--o{ SALES : receives
    USERS ||--o{ SALES : handles
    CUSTOMERS o|--o{ SALES : belongs_to

    SALES ||--|{ SALE_ITEMS : contains
    PRODUCTS ||--o{ SALE_ITEMS : references

    SALES ||--o{ PAYMENTS : receives
    PAYMENT_METHODS ||--o{ PAYMENTS : uses

    SALES {
        char id PK
        char business_id FK
        char store_id FK
        char cashier_id FK
        char customer_id FK
        varchar transaction_number
        bigint subtotal
        bigint discount_amount
        decimal tax_percentage_snapshot
        bigint tax_amount
        bigint grand_total
        varchar status
        datetime created_at
    }

    SALE_ITEMS {
        char id PK
        char sale_id FK
        char product_id FK
        varchar product_name_snapshot
        varchar sku_snapshot
        decimal quantity
        bigint selling_price_snapshot
        bigint cost_price_snapshot
        bigint discount_amount
        bigint subtotal
        boolean is_restocked
    }

    PAYMENTS {
        char id PK
        char business_id FK
        char sale_id FK
        char payment_method_id FK
        bigint amount
        bigint cash_received
        bigint change_amount
        varchar reference_number
        varchar status
    }
```

## 4. Finance ERD

```mermaid
erDiagram
    BUSINESSES ||--o{ INCOME_CATEGORIES : has
    BUSINESSES ||--o{ INCOMES : records
    INCOME_CATEGORIES o|--o{ INCOMES : categorizes

    BUSINESSES ||--o{ EXPENSE_CATEGORIES : has
    BUSINESSES ||--o{ EXPENSES : records
    EXPENSE_CATEGORIES o|--o{ EXPENSES : categorizes

    INCOMES {
        char id PK
        char business_id FK
        char store_id FK
        char category_id FK
        varchar income_number
        bigint amount
        varchar source_type
        date income_date
        varchar status
    }

    EXPENSES {
        char id PK
        char business_id FK
        char store_id FK
        char category_id FK
        varchar expense_number
        bigint amount
        varchar description
        date expense_date
        varchar payment_method
        varchar status
    }
```

## 5. Purchasing & Supplier ERD

```mermaid
erDiagram
    BUSINESSES ||--o{ SUPPLIERS : has
    BUSINESSES ||--o{ PURCHASES : owns
    STORES ||--o{ PURCHASES : receives
    SUPPLIERS ||--o{ PURCHASES : supplies
    PURCHASES ||--|{ PURCHASE_ITEMS : contains
    PRODUCTS ||--o{ PURCHASE_ITEMS : references
    PURCHASES ||--o{ PURCHASE_RECEIPTS : receives
    PURCHASE_RECEIPTS ||--|{ PURCHASE_RECEIPT_ITEMS : details
    PURCHASES ||--o{ PURCHASE_PAYMENTS : paid_by
```

## 6. Multi-Store, Transfer & Access ERD

```mermaid
erDiagram
    BUSINESSES ||--o{ USER_STORE_ACCESS : scopes
    USERS ||--o{ USER_STORE_ACCESS : assigned
    STORES ||--o{ USER_STORE_ACCESS : accessible

    MEMBERSHIPS ||--o{ MEMBERSHIP_PERMISSION_OVERRIDES : overrides

    BUSINESSES ||--o{ STOCK_TRANSFERS : owns
    STORES ||--o{ STOCK_TRANSFERS : sends
    STORES ||--o{ STOCK_TRANSFERS : receives
    STOCK_TRANSFERS ||--|{ STOCK_TRANSFER_ITEMS : contains
    PRODUCTS ||--o{ STOCK_TRANSFER_ITEMS : moves
```

## 7. Operational, Cash, Loyalty & Consignment ERD

```mermaid
erDiagram
    BUSINESSES ||--o{ CASH_ACCOUNTS : owns
    STORES o|--o{ CASH_ACCOUNTS : scopes
    CASH_ACCOUNTS ||--o{ ACCOUNT_MUTATIONS : records

    BUSINESSES ||--o{ STORE_BUDGETS : plans
    STORES ||--o{ STORE_BUDGETS : budgeted

    STORES ||--o{ CASHIER_SHIFTS : runs
    USERS ||--o{ CASHIER_SHIFTS : operates
    CASHIER_SHIFTS o|--o{ SALES : groups
    CASHIER_SHIFTS ||--o{ SHIFT_CASH_MOVEMENTS : logs
    CASH_ACCOUNTS o|--o{ SHIFT_CASH_MOVEMENTS : targets

    STORES ||--o{ CASHIER_SCHEDULES : schedules
    USERS ||--o{ CASHIER_SCHEDULES : assigned

    BUSINESSES ||--o{ PROMOTIONS : offers
    STORES o|--o{ PROMOTIONS : limits
    PRODUCTS o|--o{ PROMOTIONS : bundles
    PROMOTIONS o|--o{ SALES : applied_to

    BUSINESSES ||--|| LOYALTY_SETTINGS : configures
    CUSTOMERS ||--o{ CUSTOMER_POINT_LOGS : earns_redeems

    STORES ||--o{ INVENTORY_BATCHES : tracks
    PRODUCTS ||--o{ INVENTORY_BATCHES : batches

    BUSINESSES ||--o{ CONSIGNMENTS : records
    STORES ||--o{ CONSIGNMENTS : holds
    SUPPLIERS ||--o{ CONSIGNMENTS : consigns
    CONSIGNMENTS ||--|{ CONSIGNMENT_ITEMS : contains
    PRODUCTS ||--o{ CONSIGNMENT_ITEMS : references
```
