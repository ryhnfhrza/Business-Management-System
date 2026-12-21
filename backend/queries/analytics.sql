-- name: GetProductPerformanceList :many
SELECT
    si.product_id,
    MAX(si.product_name_snapshot) AS product_name,
    COALESCE(MAX(si.sku_snapshot), '') AS sku,
    COALESCE(MAX(c.name), 'Tanpa Kategori') AS category_name,
    COALESCE(SUM(si.quantity), 0.000) AS quantity_sold,
    COALESCE(SUM(si.subtotal), 0) AS total_sales,
    COUNT(DISTINCT s.id) AS transaction_count
FROM sale_items si
INNER JOIN sales s ON s.id = si.sale_id
LEFT JOIN products p ON p.id = si.product_id AND p.business_id = s.business_id
LEFT JOIN product_categories c ON c.id = p.category_id AND c.business_id = p.business_id
WHERE s.business_id = ?
  AND s.status = 'COMPLETED'
  AND s.created_at >= ?
  AND s.created_at <= ?
  AND (sqlc.narg(store_id) IS NULL OR s.store_id = sqlc.narg(store_id))
GROUP BY si.product_id
ORDER BY total_sales DESC, quantity_sold DESC;

-- name: GetSalesByCategory :many
SELECT
    COALESCE(c.id, '') AS category_id,
    COALESCE(c.name, 'Tanpa Kategori') AS category_name,
    COALESCE(SUM(si.quantity), 0.000) AS quantity_sold,
    COALESCE(SUM(si.subtotal), 0) AS total_sales,
    COUNT(DISTINCT s.id) AS transaction_count
FROM sale_items si
INNER JOIN sales s ON s.id = si.sale_id
LEFT JOIN products p ON p.id = si.product_id AND p.business_id = s.business_id
LEFT JOIN product_categories c ON c.id = p.category_id AND c.business_id = p.business_id
WHERE s.business_id = ?
  AND s.status = 'COMPLETED'
  AND s.created_at >= ?
  AND s.created_at <= ?
  AND (sqlc.narg(store_id) IS NULL OR s.store_id = sqlc.narg(store_id))
GROUP BY c.id, c.name
ORDER BY total_sales DESC;

-- name: GetPurchaseAnalyticsSummary :one
SELECT
    COUNT(*) AS total_transactions,
    COALESCE(SUM(grand_total), 0) AS total_purchase,
    COALESCE(SUM(paid_amount), 0) AS total_payments,
    COALESCE(SUM(grand_total - paid_amount), 0) AS outstanding_balance
FROM purchases
WHERE business_id = ?
  AND status != 'CANCELLED'
  AND purchase_date >= ?
  AND purchase_date <= ?
  AND (sqlc.narg(store_id) IS NULL OR store_id = sqlc.narg(store_id));

-- name: GetPurchaseItemsAnalyticsTotals :one
SELECT
    COALESCE(SUM(pi.quantity), 0.000) AS total_items_purchased,
    COALESCE(SUM(pi.received_quantity), 0.000) AS total_goods_received
FROM purchase_items pi
INNER JOIN purchases p ON p.id = pi.purchase_id
WHERE p.business_id = ?
  AND p.status != 'CANCELLED'
  AND p.purchase_date >= ?
  AND p.purchase_date <= ?
  AND (sqlc.narg(store_id) IS NULL OR p.store_id = sqlc.narg(store_id));

-- name: GetPurchaseBySupplierAnalytics :many
SELECT
    s.id AS supplier_id,
    s.name AS supplier_name,
    COUNT(p.id) AS transaction_count,
    COALESCE(SUM(p.grand_total), 0) AS total_purchase,
    COALESCE(SUM(p.paid_amount), 0) AS total_paid
FROM purchases p
INNER JOIN suppliers s ON s.id = p.supplier_id AND s.business_id = p.business_id
WHERE p.business_id = ?
  AND p.status != 'CANCELLED'
  AND p.purchase_date >= ?
  AND p.purchase_date <= ?
  AND (sqlc.narg(store_id) IS NULL OR p.store_id = sqlc.narg(store_id))
GROUP BY s.id, s.name
ORDER BY total_purchase DESC;

-- name: GetPurchaseByStoreAnalytics :many
SELECT
    st.id AS store_id,
    st.name AS store_name,
    COUNT(p.id) AS transaction_count,
    COALESCE(SUM(p.grand_total), 0) AS total_purchase,
    COALESCE(SUM(p.paid_amount), 0) AS total_paid
FROM purchases p
INNER JOIN stores st ON st.id = p.store_id
WHERE p.business_id = ?
  AND p.status != 'CANCELLED'
  AND p.purchase_date >= ?
  AND p.purchase_date <= ?
GROUP BY st.id, st.name
ORDER BY total_purchase DESC;

-- name: GetMostPurchasedProducts :many
SELECT
    pi.product_id,
    MAX(pi.product_name_snapshot) AS product_name,
    COALESCE(MAX(pi.sku_snapshot), '') AS sku,
    COALESCE(SUM(pi.quantity), 0.000) AS quantity_purchased,
    COALESCE(SUM(pi.received_quantity), 0.000) AS quantity_received,
    COALESCE(SUM(pi.subtotal), 0) AS total_cost
FROM purchase_items pi
INNER JOIN purchases p ON p.id = pi.purchase_id
WHERE p.business_id = ?
  AND p.status != 'CANCELLED'
  AND p.purchase_date >= ?
  AND p.purchase_date <= ?
  AND (sqlc.narg(store_id) IS NULL OR p.store_id = sqlc.narg(store_id))
GROUP BY pi.product_id
ORDER BY total_cost DESC, quantity_purchased DESC
LIMIT 15;

-- name: GetCustomerAnalyticsSummary :one
SELECT
    COUNT(*) AS total_customers,
    COALESCE(SUM(CASE WHEN is_active = TRUE THEN 1 ELSE 0 END), 0) AS active_customers,
    COALESCE(SUM(CASE WHEN created_at >= ? AND created_at <= ? THEN 1 ELSE 0 END), 0) AS new_customers
FROM customers
WHERE business_id = ?;

-- name: GetTopCustomersAnalytics :many
SELECT
    c.id AS customer_id,
    c.name AS customer_name,
    COALESCE(c.phone, '') AS phone,
    COUNT(s.id) AS transaction_count,
    COALESCE(SUM(s.subtotal - s.discount_amount), 0) AS total_net_sales,
    MAX(s.created_at) AS last_transaction_at
FROM sales s
INNER JOIN customers c ON c.id = s.customer_id AND c.business_id = s.business_id
WHERE s.business_id = ?
  AND s.status = 'COMPLETED'
  AND s.created_at >= ?
  AND s.created_at <= ?
  AND (sqlc.narg(store_id) IS NULL OR s.store_id = sqlc.narg(store_id))
GROUP BY c.id, c.name, c.phone
ORDER BY total_net_sales DESC, transaction_count DESC
LIMIT 20;

-- name: GetStoreSalesComparison :many
SELECT
    st.id AS store_id,
    st.name AS store_name,
    st.code AS store_code,
    COUNT(CASE WHEN s.status = 'COMPLETED' THEN 1 ELSE NULL END) AS transaction_count,
    COALESCE(SUM(CASE WHEN s.status = 'COMPLETED' THEN (s.subtotal - s.discount_amount) ELSE 0 END), 0) AS net_sales
FROM stores st
LEFT JOIN sales s ON s.store_id = st.id AND s.business_id = st.business_id AND s.created_at >= ? AND s.created_at <= ?
WHERE st.business_id = ?
GROUP BY st.id, st.name, st.code
ORDER BY net_sales DESC;

-- name: GetStoreItemsSoldComparison :many
SELECT
    s.store_id,
    COALESCE(SUM(si.quantity), 0.000) AS total_products_sold
FROM sale_items si
INNER JOIN sales s ON s.id = si.sale_id
WHERE s.business_id = ?
  AND s.status = 'COMPLETED'
  AND s.created_at >= ?
  AND s.created_at <= ?
GROUP BY s.store_id;

-- name: GetStoreIncomeComparison :many
SELECT
    store_id,
    COALESCE(SUM(amount), 0) AS other_income
FROM incomes
WHERE business_id = ?
  AND status = 'ACTIVE'
  AND store_id IS NOT NULL
  AND income_date >= ?
  AND income_date <= ?
GROUP BY store_id;

-- name: GetStoreExpenseComparison :many
SELECT
    store_id,
    COALESCE(SUM(amount), 0) AS total_expenses
FROM expenses
WHERE business_id = ?
  AND status = 'ACTIVE'
  AND store_id IS NOT NULL
  AND expense_date >= ?
  AND expense_date <= ?
GROUP BY store_id;

-- name: GetCashierPerformance :many
SELECT
    u.id AS cashier_id,
    u.name AS cashier_name,
    COUNT(CASE WHEN s.status = 'COMPLETED' THEN 1 ELSE NULL END) AS completed_count,
    COUNT(CASE WHEN s.status = 'VOIDED' THEN 1 ELSE NULL END) AS voided_count,
    COALESCE(SUM(CASE WHEN s.status = 'COMPLETED' THEN (s.subtotal - s.discount_amount) ELSE 0 END), 0) AS total_net_sales
FROM sales s
INNER JOIN users u ON u.id = s.cashier_id
WHERE s.business_id = ?
  AND s.created_at >= ?
  AND s.created_at <= ?
  AND (sqlc.narg(store_id) IS NULL OR s.store_id = sqlc.narg(store_id))
GROUP BY u.id, u.name
ORDER BY total_net_sales DESC;

-- name: GetCurrentStockAnalytics :many
SELECT
    i.product_id,
    p.name AS product_name,
    COALESCE(p.sku, '') AS sku,
    COALESCE(c.name, 'Tanpa Kategori') AS category_name,
    st.id AS store_id,
    st.name AS store_name,
    p.unit,
    i.quantity,
    p.minimum_stock
FROM inventories i
INNER JOIN products p ON p.id = i.product_id AND p.business_id = i.business_id
INNER JOIN stores st ON st.id = i.store_id
LEFT JOIN product_categories c ON c.id = p.category_id AND c.business_id = p.business_id
WHERE i.business_id = ?
  AND p.status = 'ACTIVE'
  AND (sqlc.narg(store_id) IS NULL OR i.store_id = sqlc.narg(store_id))
ORDER BY p.name ASC, st.name ASC;
