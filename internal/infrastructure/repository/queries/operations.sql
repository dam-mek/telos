-- name: ListOperations :many
-- Журнал: операции (притоки и оттоки) из VIEW all_operations, свежие сверху.
SELECT id, date, amount, kind, direction, label
FROM all_operations
WHERE date >= $1 AND date <= $2
ORDER BY date DESC, kind, id DESC
LIMIT $3;
