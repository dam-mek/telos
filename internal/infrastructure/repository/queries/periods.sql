-- name: GetPeriod :one
SELECT id, number, starts_on, ends_on
FROM periods
WHERE id = $1;

-- name: GetPeriodByDate :one
-- Период, содержащий дату (starts ≤ date ≤ ends, §4.8).
SELECT id, number, starts_on, ends_on
FROM periods
WHERE $1::date BETWEEN starts_on AND ends_on;

-- name: ListPeriods :many
SELECT id, number, starts_on, ends_on
FROM periods
ORDER BY number;
