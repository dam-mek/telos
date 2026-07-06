-- Агрегаты панелей C и B (манифест §3–§8). Тяжёлые вычисления (квантили, суммы по периодам)
-- живут в SQL; чистый калькулятор domain получает уже готовые числа через AdequacyInput/PanelBInput.

-- name: CategoryNorms :many
-- Нормы R_c = percentile_disc(p*) по суммам трат категории за ЗАВЕРШЁННЫЕ периоды
-- (ends_on < before, т.е. до начала текущего спринта). Периоды без трат считаются нулём —
-- CROSS JOIN категорий с периодами, иначе квантиль смещается вверх (§3).
WITH completed AS (
    SELECT id, starts_on, ends_on
    FROM periods
    WHERE ends_on < sqlc.arg(before)::date
), sums AS (
    SELECT c.id AS category_id, p.id AS period_id, COALESCE(SUM(e.amount), 0) AS total
    FROM expense_categories c
    CROSS JOIN completed p
    LEFT JOIN expense_subcategories s ON s.expense_category_id = c.id
    LEFT JOIN expenses e ON e.expense_subcategory_id = s.id
        AND e.date BETWEEN p.starts_on AND p.ends_on
    GROUP BY c.id, p.id
), norms AS (
    SELECT category_id,
           percentile_disc(sqlc.arg(quantile)::float8) WITHIN GROUP (ORDER BY total) AS rc
    FROM sums
    GROUP BY category_id
)
SELECT c.id, c.name, c.carry, c.necessity,
       COALESCE(n.rc, 0)::numeric(12,2) AS rc
FROM expense_categories c
LEFT JOIN norms n ON n.category_id = c.id
ORDER BY c.necessity DESC, c.id;

-- name: NecessaryQuantile :one
-- Q_нужн(p*) — квантиль СУММАРНЫХ трат по необходимым категориям (necessity ≥ ν*) за
-- завершённые периоды (§4). Без истории (нет завершённых периодов) — 0.
WITH completed AS (
    SELECT id, starts_on, ends_on
    FROM periods
    WHERE ends_on < sqlc.arg(before)::date
), sums AS (
    SELECT p.id AS period_id, COALESCE(SUM(e.amount), 0) AS total
    FROM completed p
    LEFT JOIN expenses e ON e.date BETWEEN p.starts_on AND p.ends_on
        AND e.expense_subcategory_id IN (
            SELECT s.id
            FROM expense_subcategories s
            JOIN expense_categories c ON c.id = s.expense_category_id
            WHERE c.necessity >= sqlc.arg(threshold)::int
        )
    GROUP BY p.id
)
SELECT COALESCE(
    (SELECT percentile_disc(sqlc.arg(quantile)::float8) WITHIN GROUP (ORDER BY total) FROM sums),
    0)::numeric(12,2) AS q_need;

-- name: CategorySpentBetween :many
-- Факт трат x_c по каждой категории за интервал [from_date, until_date] (обычно: начало
-- текущего спринта … asOf). Категории без трат возвращаются с нулём.
SELECT c.id AS category_id, COALESCE(SUM(e.amount), 0)::numeric(12,2) AS spent
FROM expense_categories c
LEFT JOIN expense_subcategories s ON s.expense_category_id = c.id
LEFT JOIN expenses e ON e.expense_subcategory_id = s.id
    AND e.date BETWEEN sqlc.arg(from_date)::date AND sqlc.arg(until_date)::date
GROUP BY c.id;

-- name: SumOutflowsBetween :one
-- Сумма всех оттоков в полуинтервале (after, until] — для среднего дневного оттока w̄ (§8).
SELECT COALESCE(SUM(amount), 0)::numeric(12,2) AS total
FROM all_outflows
WHERE date > sqlc.arg(after)::date AND date <= sqlc.arg(until)::date;

-- name: ListOpenGoalsWithAccumulated :many
-- Открытые цели с s_g = Σ взносов до asOf включительно (§2.6). Подушка — deadline IS NULL.
SELECT g.id, g.name, g.target, g.created_at, g.deadline,
       COALESCE((SELECT SUM(k.amount) FROM goal_contributions k
                 WHERE k.goal_id = g.id AND k.date <= sqlc.arg(as_of)::date), 0)::numeric(12,2) AS accumulated
FROM goals g
WHERE g.closed_at IS NULL AND g.created_at <= sqlc.arg(as_of)::date
ORDER BY g.id;

-- name: ListDebtsWithOwed :many
-- Мои долги с owed(d) = amount − Σ выплат до asOf (§2.8). Погашенные (owed ≤ 0) отсекает Go-слой.
SELECT b.id, b.date, b.amount, b.creditor, b.maturity_date,
       (b.amount - COALESCE((SELECT SUM(w.amount) FROM debt_repayments w
                             WHERE w.borrowed_money_id = b.id AND w.date <= sqlc.arg(as_of)::date), 0))::numeric(12,2) AS owed
FROM borrowed_money b
WHERE b.date <= sqlc.arg(as_of)::date
ORDER BY b.id;

-- name: ListLoansWithOutstanding :many
-- Дебиторка: out(ℓ) = amount − Σ возвратов до asOf (§2.8).
SELECT l.id, l.date, l.amount, l.debtor,
       (l.amount - COALESCE((SELECT SUM(r.amount) FROM loan_repayments r
                             WHERE r.loan_id = l.id AND r.date <= sqlc.arg(as_of)::date), 0))::numeric(12,2) AS outstanding
FROM loans l
WHERE l.date <= sqlc.arg(as_of)::date
ORDER BY l.id;

-- name: ListSubscriptionsWithLastPayment :many
-- Подписки с датой последнего списания: τ_u = последний платёж + period считает Go-слой (§2.7).
SELECT u.id, u.name, u.amount, u.period,
       (SELECT MAX(p.date) FROM subscription_payments p
        WHERE p.subscription_id = u.id AND p.date <= sqlc.arg(as_of)::date)::date AS last_paid
FROM subscriptions u
ORDER BY u.id;

-- name: ListExpectedIncomes :many
-- Ожидаемые постоянные доходы (панель B, информативно; в B не входят — §2.5).
SELECT name, expected_on, expected_amount
FROM permanent_income_subcategories
WHERE expected_on >= sqlc.arg(as_of)::date
ORDER BY expected_on;
