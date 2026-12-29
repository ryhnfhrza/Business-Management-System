-- name: SeedDefaultIncomeCategory :exec
INSERT IGNORE INTO income_categories (id, business_id, name, status, created_at)
VALUES (?, ?, ?, 'ACTIVE', ?);

-- name: SeedDefaultExpenseCategory :exec
INSERT IGNORE INTO expense_categories (id, business_id, name, status, created_at)
VALUES (?, ?, ?, 'ACTIVE', ?);

-- name: ListIncomeCategories :many
SELECT id, business_id, name, status, created_at
FROM income_categories
WHERE business_id = ?
ORDER BY name ASC;

-- name: GetIncomeCategoryByID :one
SELECT id, business_id, name, status, created_at
FROM income_categories
WHERE id = ? AND business_id = ?
LIMIT 1;

-- name: CreateIncomeCategory :exec
INSERT INTO income_categories (id, business_id, name, status, created_at)
VALUES (?, ?, ?, 'ACTIVE', ?);

-- name: UpdateIncomeCategory :exec
UPDATE income_categories
SET name = ?, status = ?
WHERE id = ? AND business_id = ?;

-- name: ListExpenseCategories :many
SELECT id, business_id, name, status, created_at
FROM expense_categories
WHERE business_id = ?
ORDER BY name ASC;

-- name: GetExpenseCategoryByID :one
SELECT id, business_id, name, status, created_at
FROM expense_categories
WHERE id = ? AND business_id = ?
LIMIT 1;

-- name: CreateExpenseCategory :exec
INSERT INTO expense_categories (id, business_id, name, status, created_at)
VALUES (?, ?, ?, 'ACTIVE', ?);

-- name: UpdateExpenseCategory :exec
UPDATE expense_categories
SET name = ?, status = ?
WHERE id = ? AND business_id = ?;

-- name: CreateIncome :exec
INSERT INTO incomes (
    id, business_id, store_id, category_id, income_number, source_type,
    amount, description, income_date, payment_method, status, created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, 'MANUAL', ?, ?, ?, ?, 'ACTIVE', ?, ?, ?);

-- name: GetIncomeByID :one
SELECT
    i.id, i.business_id, i.store_id, i.category_id, ic.name AS category_name,
    i.income_number, i.source_type, i.amount, i.description, i.income_date,
    i.payment_method, i.cash_account_id, i.status, i.created_by, u.name AS created_by_name, i.created_at, i.updated_at
FROM incomes i
LEFT JOIN income_categories ic ON ic.id = i.category_id AND ic.business_id = i.business_id
INNER JOIN users u ON u.id = i.created_by
WHERE i.id = ? AND i.business_id = ?
LIMIT 1;

-- name: ListIncomes :many
SELECT
    i.id, i.business_id, i.store_id, i.category_id, ic.name AS category_name,
    i.income_number, i.source_type, i.amount, i.description, i.income_date,
    i.payment_method, i.cash_account_id, i.status, i.created_by, u.name AS created_by_name, i.created_at, i.updated_at
FROM incomes i
LEFT JOIN income_categories ic ON ic.id = i.category_id AND ic.business_id = i.business_id
INNER JOIN users u ON u.id = i.created_by
WHERE i.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR i.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(category_id) IS NULL OR i.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(status) IS NULL OR i.status = sqlc.narg(status))
  AND (sqlc.narg(start_date) IS NULL OR i.income_date >= sqlc.narg(start_date))
  AND (sqlc.narg(end_date) IS NULL OR i.income_date <= sqlc.narg(end_date))
  AND (
    sqlc.narg(search) IS NULL
    OR i.income_number LIKE CONCAT('%', sqlc.narg(search), '%')
    OR i.description LIKE CONCAT('%', sqlc.narg(search), '%')
  )
ORDER BY i.income_date DESC, i.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountIncomes :one
SELECT COUNT(*) AS total
FROM incomes i
WHERE i.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR i.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(category_id) IS NULL OR i.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(status) IS NULL OR i.status = sqlc.narg(status))
  AND (sqlc.narg(start_date) IS NULL OR i.income_date >= sqlc.narg(start_date))
  AND (sqlc.narg(end_date) IS NULL OR i.income_date <= sqlc.narg(end_date))
  AND (
    sqlc.narg(search) IS NULL
    OR i.income_number LIKE CONCAT('%', sqlc.narg(search), '%')
    OR i.description LIKE CONCAT('%', sqlc.narg(search), '%')
  );

-- name: UpdateIncome :exec
UPDATE incomes
SET category_id = ?, amount = ?, description = ?, income_date = ?, payment_method = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: VoidIncome :exec
UPDATE incomes
SET status = 'VOIDED', updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: CreateExpense :exec
INSERT INTO expenses (
    id, business_id, store_id, category_id, expense_number,
    amount, description, expense_date, payment_method, attachment_url, status, created_by, created_at, updated_at
) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, 'ACTIVE', ?, ?, ?);

-- name: GetExpenseByID :one
SELECT
    e.id, e.business_id, e.store_id, e.category_id, ec.name AS category_name,
    e.expense_number, e.amount, e.description, e.expense_date,
    e.payment_method, e.cash_account_id, e.attachment_url, e.status, e.created_by, u.name AS created_by_name, e.created_at, e.updated_at
FROM expenses e
INNER JOIN expense_categories ec ON ec.id = e.category_id AND ec.business_id = e.business_id
INNER JOIN users u ON u.id = e.created_by
WHERE e.id = ? AND e.business_id = ?
LIMIT 1;

-- name: ListExpenses :many
SELECT
    e.id, e.business_id, e.store_id, e.category_id, ec.name AS category_name,
    e.expense_number, e.amount, e.description, e.expense_date,
    e.payment_method, e.cash_account_id, e.attachment_url, e.status, e.created_by, u.name AS created_by_name, e.created_at, e.updated_at
FROM expenses e
INNER JOIN expense_categories ec ON ec.id = e.category_id AND ec.business_id = e.business_id
INNER JOIN users u ON u.id = e.created_by
WHERE e.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR e.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(category_id) IS NULL OR e.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(status) IS NULL OR e.status = sqlc.narg(status))
  AND (sqlc.narg(start_date) IS NULL OR e.expense_date >= sqlc.narg(start_date))
  AND (sqlc.narg(end_date) IS NULL OR e.expense_date <= sqlc.narg(end_date))
  AND (
    sqlc.narg(search) IS NULL
    OR e.expense_number LIKE CONCAT('%', sqlc.narg(search), '%')
    OR e.description LIKE CONCAT('%', sqlc.narg(search), '%')
  )
ORDER BY e.expense_date DESC, e.created_at DESC
LIMIT ? OFFSET ?;

-- name: CountExpenses :one
SELECT COUNT(*) AS total
FROM expenses e
WHERE e.business_id = ?
  AND (sqlc.narg(store_id) IS NULL OR e.store_id = sqlc.narg(store_id))
  AND (sqlc.narg(category_id) IS NULL OR e.category_id = sqlc.narg(category_id))
  AND (sqlc.narg(status) IS NULL OR e.status = sqlc.narg(status))
  AND (sqlc.narg(start_date) IS NULL OR e.expense_date >= sqlc.narg(start_date))
  AND (sqlc.narg(end_date) IS NULL OR e.expense_date <= sqlc.narg(end_date))
  AND (
    sqlc.narg(search) IS NULL
    OR e.expense_number LIKE CONCAT('%', sqlc.narg(search), '%')
    OR e.description LIKE CONCAT('%', sqlc.narg(search), '%')
  );

-- name: UpdateExpense :exec
UPDATE expenses
SET category_id = ?, amount = ?, description = ?, expense_date = ?, payment_method = ?, attachment_url = ?, updated_at = ?
WHERE id = ? AND business_id = ?;

-- name: VoidExpense :exec
UPDATE expenses
SET status = 'VOIDED', updated_at = ?
WHERE id = ? AND business_id = ?;
