-- name: CreateExpense :one
INSERT INTO expenses (expense_subcategory_id, date, amount, description)
VALUES ($1, $2, $3, $4)
RETURNING id, expense_subcategory_id, date, amount, description;

-- name: GetExpense :one
SELECT id, expense_subcategory_id, date, amount, description
FROM expenses
WHERE id = $1;

-- name: UpdateExpense :one
UPDATE expenses
SET expense_subcategory_id = $2, date = $3, amount = $4, description = $5
WHERE id = $1
RETURNING id, expense_subcategory_id, date, amount, description;

-- name: DeleteExpense :execrows
-- Один стейтмент (CTE) — связи expense_tags и сама трата удаляются атомарно.
WITH deleted_tags AS (
    DELETE FROM expense_tags WHERE expense_id = $1
)
DELETE FROM expenses WHERE id = $1;

-- name: AttachExpenseTag :one
INSERT INTO expense_tags (expense_id, tag_id)
VALUES ($1, $2)
RETURNING expense_id, tag_id;

-- name: CreateTag :one
INSERT INTO tags (name, description)
VALUES ($1, $2)
RETURNING id, name, description;
