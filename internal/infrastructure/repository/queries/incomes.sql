-- name: CreatePermanentIncome :one
INSERT INTO permanent_incomes (income_subcategory_id, date, amount, description)
VALUES ($1, $2, $3, $4)
RETURNING id, income_subcategory_id, date, amount, description;

-- name: CreateVariableIncome :one
INSERT INTO variable_incomes (income_subcategory_id, date, amount, description)
VALUES ($1, $2, $3, $4)
RETURNING id, income_subcategory_id, date, amount, description;
