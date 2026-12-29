-- name: GetSalesAggregation :one
SELECT
    COUNT(*) AS total_transactions,
    COALESCE(SUM(CASE WHEN status = 'COMPLETED' THEN 1 ELSE 0 END), 0) AS completed_count,
    COALESCE(SUM(CASE WHEN status = 'VOIDED' THEN 1 ELSE 0 END), 0) AS voided_count,
    COALESCE(SUM(CASE WHEN status = 'COMPLETED' THEN subtotal ELSE 0 END), 0) AS gross_subtotal,
    COALESCE(SUM(CASE WHEN status = 'COMPLETED' THEN discount_amount ELSE 0 END), 0) AS total_discount,
    COALESCE(SUM(CASE WHEN status = 'COMPLETED' THEN (subtotal - discount_amount) ELSE 0 END), 0) AS net_sales,
    COALESCE(SUM(CASE WHEN status = 'COMPLETED' THEN tax_amount ELSE 0 END), 0) AS total_tax,
    COALESCE(SUM(CASE WHEN status = 'COMPLETED' THEN grand_total ELSE 0 END), 0) AS grand_total
FROM sales
WHERE business_id = ?
  AND created_at >= ?
  AND created_at <= ?
  AND (sqlc.narg(store_id) IS NULL OR store_id = sqlc.narg(store_id))
  AND (sqlc.narg(cashier_id) IS NULL OR cashier_id = sqlc.narg(cashier_id));

-- name: GetTotalItemsSold :one
SELECT COALESCE(SUM(si.quantity), 0.000) AS total_items_sold
FROM sale_items si
INNER JOIN sales s ON s.id = si.sale_id
WHERE s.business_id = ?
  AND s.status = 'COMPLETED'
  AND s.created_at >= ?
  AND s.created_at <= ?
  AND (sqlc.narg(store_id) IS NULL OR s.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(cashier_id) IS NULL OR s.cashier_id = sqlc.narg(cashier_id));

-- name: GetOtherIncomeTotal :one
SELECT
    COUNT(*) AS total_count,
    COALESCE(SUM(amount), 0) AS total_amount
FROM incomes
WHERE business_id = ?
  AND status = 'ACTIVE'
  AND income_date >= ?
  AND income_date <= ?
  AND (sqlc.narg(store_id) IS NULL OR store_id = sqlc.narg(store_id))
  AND (sqlc.narg(category_id) IS NULL OR category_id = sqlc.narg(category_id));

-- name: GetExpensesTotal :one
SELECT
    COUNT(*) AS total_count,
    COALESCE(SUM(amount), 0) AS total_amount
FROM expenses
WHERE business_id = ?
  AND status = 'ACTIVE'
  AND expense_date >= ?
  AND expense_date <= ?
  AND (sqlc.narg(store_id) IS NULL OR store_id = sqlc.narg(store_id))
  AND (sqlc.narg(category_id) IS NULL OR category_id = sqlc.narg(category_id));

-- name: GetSalesByPaymentMethod :many
SELECT
    pm.code AS payment_method_code,
    pm.name AS payment_method_name,
    COUNT(p.id) AS payment_count,
    COALESCE(SUM(p.amount), 0) AS total_amount
FROM payments p
INNER JOIN sales s ON s.id = p.sale_id AND s.business_id = p.business_id
INNER JOIN payment_methods pm ON pm.id = p.payment_method_id
WHERE p.business_id = ?
  AND p.status = 'RECORDED'
  AND s.status = 'COMPLETED'
  AND s.created_at >= ?
  AND s.created_at <= ?
  AND (sqlc.narg(store_id) IS NULL OR s.store_id = sqlc.narg(store_id))
GROUP BY pm.id, pm.code, pm.name
ORDER BY total_amount DESC;

-- name: GetTopSellingProducts :many
SELECT
    si.product_id,
    si.product_name_snapshot AS product_name,
    si.sku_snapshot AS sku,
    COALESCE(SUM(si.quantity), 0.000) AS quantity_sold,
    COALESCE(SUM(si.subtotal), 0) AS total_sales
FROM sale_items si
INNER JOIN sales s ON s.id = si.sale_id
WHERE s.business_id = ?
  AND s.status = 'COMPLETED'
  AND s.created_at >= ?
  AND s.created_at <= ?
  AND (sqlc.narg(store_id) IS NULL OR s.store_id = sqlc.narg(store_id))
GROUP BY si.product_id, si.product_name_snapshot, si.sku_snapshot
ORDER BY total_sales DESC, quantity_sold DESC
LIMIT ?;

-- name: GetSalesForTrend :many
SELECT
    created_at,
    (subtotal - discount_amount) AS net_sales,
    grand_total
FROM sales
WHERE business_id = ?
  AND status = 'COMPLETED'
  AND created_at >= ?
  AND created_at <= ?
  AND (sqlc.narg(store_id) IS NULL OR store_id = sqlc.narg(store_id))
ORDER BY created_at ASC;

-- name: GetIncomeBreakdownByCategory :many
SELECT
    COALESCE(ic.id, '') AS category_id,
    COALESCE(ic.name, 'Tanpa Kategori') AS category_name,
    COUNT(i.id) AS entry_count,
    COALESCE(SUM(i.amount), 0) AS total_amount
FROM incomes i
LEFT JOIN income_categories ic ON ic.id = i.category_id AND ic.business_id = i.business_id
WHERE i.business_id = ?
  AND i.status = 'ACTIVE'
  AND i.income_date >= ?
  AND i.income_date <= ?
GROUP BY ic.id, ic.name
ORDER BY total_amount DESC;

-- name: GetExpenseBreakdownByCategory :many
SELECT
    ec.id AS category_id,
    ec.name AS category_name,
    COUNT(e.id) AS entry_count,
    COALESCE(SUM(e.amount), 0) AS total_amount
FROM expenses e
INNER JOIN expense_categories ec ON ec.id = e.category_id AND ec.business_id = e.business_id
WHERE e.business_id = ?
  AND e.status = 'ACTIVE'
  AND e.expense_date >= ?
  AND e.expense_date <= ?
  AND (sqlc.narg(store_id) IS NULL OR e.store_id = sqlc.narg(store_id))
GROUP BY ec.id, ec.name
ORDER BY total_amount DESC;

-- name: ListAuditLogsByBusiness :many
SELECT
    a.id, a.business_id, a.user_id, u.name AS user_name,
    a.action, a.entity_type, a.entity_id,
    COALESCE(CAST(a.old_value AS CHAR), '') AS old_value,
    COALESCE(CAST(a.new_value AS CHAR), '') AS new_value,
    a.ip_address, a.created_at
FROM audit_logs a
INNER JOIN users u ON u.id = a.user_id
WHERE a.business_id = ?
  AND (sqlc.narg(action) IS NULL OR a.action = sqlc.narg(action))
  AND (sqlc.narg(entity_type) IS NULL OR a.entity_type = sqlc.narg(entity_type))
ORDER BY a.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountAuditLogsByBusiness :one
SELECT COUNT(*) AS total
FROM audit_logs
WHERE business_id = ?
  AND (sqlc.narg(action) IS NULL OR action = sqlc.narg(action))
  AND (sqlc.narg(entity_type) IS NULL OR entity_type = sqlc.narg(entity_type));
