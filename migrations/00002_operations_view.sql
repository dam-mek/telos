-- Telos — журнал операций: объединяющее VIEW с направлением и человекочитаемой меткой.
-- Расширяет all_inflows/all_outflows для ленты журнала (бот 📜, веб).
-- Ключ строки — (kind, id): id не уникален между таблицами.

-- +goose Up

CREATE VIEW all_operations AS
      SELECT e.id, e.date, e.amount,
             'expense'::varchar AS kind, 'out'::varchar AS direction, s.name AS label
      FROM expenses e JOIN expense_subcategories s ON s.id = e.expense_subcategory_id
    UNION ALL
      SELECT p.id, p.date, p.amount, 'subscription', 'out', su.name
      FROM subscription_payments p JOIN subscriptions su ON su.id = p.subscription_id
    UNION ALL
      SELECT k.id, k.date, k.amount, 'goal', 'out', g.name
      FROM goal_contributions k JOIN goals g ON g.id = k.goal_id
    UNION ALL
      SELECT l.id, l.date, l.amount, 'loan', 'out', l.debtor
      FROM loans l
    UNION ALL
      SELECT d.id, d.date, d.amount, 'debt_repayment', 'out', b.creditor
      FROM debt_repayments d JOIN borrowed_money b ON b.id = d.borrowed_money_id
    UNION ALL
      SELECT i.id, i.date, i.amount, 'permanent_income', 'in', ps.name
      FROM permanent_incomes i JOIN permanent_income_subcategories ps ON ps.id = i.income_subcategory_id
    UNION ALL
      SELECT v.id, v.date, v.amount, 'variable_income', 'in', vs.name
      FROM variable_incomes v JOIN variable_income_subcategories vs ON vs.id = v.income_subcategory_id
    UNION ALL
      SELECT r.id, r.date, r.amount, 'loan_repayment', 'in', lo.debtor
      FROM loan_repayments r JOIN loans lo ON lo.id = r.loan_id
    UNION ALL
      SELECT bm.id, bm.date, bm.amount, 'borrowed', 'in', bm.creditor
      FROM borrowed_money bm;

-- +goose Down

DROP VIEW IF EXISTS all_operations;
