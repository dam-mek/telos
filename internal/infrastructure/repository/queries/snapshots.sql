-- name: ListSnapshotsByAccount :many
-- Снапшоты счёта вместе с их периодами (SnapshotAnchor): JOIN, упорядочены по концу периода.
SELECT
    s.id, s.account_id, s.period_id, s.balance,
    p.id AS period_id_pk, p.number AS period_number,
    p.starts_on AS period_starts_on, p.ends_on AS period_ends_on
FROM account_snapshots s
JOIN periods p ON p.id = s.period_id
WHERE s.account_id = $1
ORDER BY p.ends_on;

-- name: GetSnapshotByAccountPeriod :one
SELECT id, account_id, period_id, balance
FROM account_snapshots
WHERE account_id = $1 AND period_id = $2;

-- name: CreateSnapshot :one
INSERT INTO account_snapshots (account_id, period_id, balance)
VALUES ($1, $2, $3)
RETURNING id, account_id, period_id, balance;
