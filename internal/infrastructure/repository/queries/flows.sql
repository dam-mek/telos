-- name: ListInflows :many
-- Все притоки из объединяющего VIEW (F = Ip ⊔ Iv ⊔ R ⊔ D, §2.3). Счёт один (|𝒜|=1),
-- поэтому фильтра по account нет — представление не разбито по счетам.
SELECT id, date, amount, kind
FROM all_inflows
ORDER BY date;

-- name: ListOutflows :many
-- Все оттоки из объединяющего VIEW (O = E ⊔ B ⊔ K ⊔ L ⊔ W, §2.3).
SELECT id, date, amount, kind
FROM all_outflows
ORDER BY date;
