-- name: GetAccount :one
SELECT id, name, currency, description
FROM accounts
WHERE id = $1;

-- name: ListAccounts :many
SELECT id, name, currency, description
FROM accounts
ORDER BY id;

-- name: CreateAccount :one
INSERT INTO accounts (name, currency, description)
VALUES ($1, $2, $3)
RETURNING id, name, currency, description;
