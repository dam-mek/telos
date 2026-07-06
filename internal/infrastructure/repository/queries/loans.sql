-- name: CreateLoan :one
-- Я дал в долг (отток).
INSERT INTO loans (date, amount, debtor, description)
VALUES ($1, $2, $3, $4)
RETURNING id, date, amount, debtor, description;

-- name: CreateLoanRepayment :one
-- Мне вернули выданный заём (приток).
INSERT INTO loan_repayments (loan_id, date, amount)
VALUES ($1, $2, $3)
RETURNING id, loan_id, date, amount;

-- name: CreateBorrowedMoney :one
-- Я взял в долг (приток), создаёт обязательство owed.
INSERT INTO borrowed_money (date, amount, creditor, maturity_date, description)
VALUES ($1, $2, $3, $4, $5)
RETURNING id, date, amount, creditor, maturity_date, description;

-- name: CreateDebtRepayment :one
-- Я возвращаю взятый долг (отток).
INSERT INTO debt_repayments (borrowed_money_id, date, amount)
VALUES ($1, $2, $3)
RETURNING id, borrowed_money_id, date, amount;
