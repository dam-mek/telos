-- Telos — начальная схема (Бабломёт).
-- Источник модели: db_schema.dbml + set_notation_mapping.md.
-- Учтены решения ADR-001:
--   C1: goals.target остаётся NOT NULL (подушка хранит вычисленное cover_sprints·Q_нужн).
--   C2: carry перенесён с подкатегории на КАТЕГОРИЮ (совпадает с category-level бюджетом §6).
--   C3: UNIQUE(account_id, period_id) на account_snapshots (один снапшот на пару счёт-период).
--   C4: CHECK (amount > 0) на ВСЕ денежные операции (манифест §2.3).
-- Деньги: numeric(12,2) ₽ в БД; в Go представляются как int64 копейки (конверсия в слое store).

-- +goose Up

-- ─────────────────────────── ACCOUNT ───────────────────────────

CREATE TABLE accounts (
    id          serial        PRIMARY KEY,
    name        varchar       NOT NULL,
    currency    varchar       NOT NULL DEFAULT 'RUB',
    description text          NULL
);

CREATE TABLE periods (  -- спринты (L=14); операции собираются по дате, FK на periods у операций нет
    id        serial  PRIMARY KEY,
    number    integer NOT NULL UNIQUE,
    starts_on date    NOT NULL,
    ends_on   date    NOT NULL,
    CONSTRAINT period_dates_ordered CHECK (ends_on >= starts_on)
);

CREATE TABLE account_snapshots (
    id         serial        PRIMARY KEY,
    account_id integer       NOT NULL REFERENCES accounts(id),
    period_id  integer       NOT NULL REFERENCES periods(id),
    balance    numeric(12,2) NOT NULL,  -- подтверждённый банковский баланс на ends_on периода
    CONSTRAINT snapshot_one_per_account_period UNIQUE (account_id, period_id)  -- C3
);

-- ─────────────────────────── INCOMES ───────────────────────────

CREATE TABLE income_categories (
    id          serial  PRIMARY KEY,
    name        varchar NOT NULL,
    description text    NULL
);

CREATE TABLE permanent_income_subcategories (  -- зарплата, аренда от жильцов (с прогнозом)
    id                 serial        PRIMARY KEY,
    income_category_id integer       NOT NULL REFERENCES income_categories(id),
    name               varchar       NOT NULL,
    expected_on        date          NOT NULL,  -- ожидаемая дата поступления
    expected_amount    numeric(12,2) NOT NULL CHECK (expected_amount > 0),
    description        text          NULL
);

CREATE TABLE variable_income_subcategories (  -- кэшбэк, бонусы, подарки
    id                 serial  PRIMARY KEY,
    income_category_id integer NOT NULL REFERENCES income_categories(id),
    name               varchar NOT NULL,
    description        text    NULL
);

CREATE TABLE permanent_incomes (
    id                    serial        PRIMARY KEY,
    income_subcategory_id integer       NOT NULL REFERENCES permanent_income_subcategories(id),
    date                  date          NOT NULL,
    amount                numeric(12,2) NOT NULL CHECK (amount > 0),
    description           text          NULL
);

CREATE TABLE variable_incomes (
    id                    serial        PRIMARY KEY,
    income_subcategory_id integer       NOT NULL REFERENCES variable_income_subcategories(id),
    date                  date          NOT NULL,
    amount                numeric(12,2) NOT NULL CHECK (amount > 0),
    description           text          NULL
);

CREATE TABLE borrowed_money (  -- я взял в долг (приток); owed = amount − SUM(debt_repayments)
    id            serial        PRIMARY KEY,
    date          date          NOT NULL,
    amount        numeric(12,2) NOT NULL CHECK (amount > 0),
    creditor      varchar       NOT NULL,
    maturity_date date          NULL,
    description   text          NULL
);

CREATE TABLE debt_repayments (  -- я возвращаю взятый долг (отток)
    id                serial        PRIMARY KEY,
    borrowed_money_id integer       NOT NULL REFERENCES borrowed_money(id),
    date              date          NOT NULL,
    amount            numeric(12,2) NOT NULL CHECK (amount > 0)  -- C4
);

-- ─────────────────────────── EXPENSES ──────────────────────────

CREATE TABLE expense_categories (
    id          serial  PRIMARY KEY,
    name        varchar NOT NULL,
    necessity   integer NOT NULL,                          -- код необходимости (больше = необходимее)
    carry       varchar NOT NULL DEFAULT 'reset'           -- C2: политика переноса на КАТЕГОРИИ
                CHECK (carry IN ('reset', 'rollover')),
    description text    NULL
);

CREATE TABLE expense_subcategories (
    id                  serial  PRIMARY KEY,
    expense_category_id integer NOT NULL REFERENCES expense_categories(id),
    name                varchar NOT NULL,
    description         text    NULL
);

CREATE TABLE tags (
    id          serial  PRIMARY KEY,
    name        varchar NOT NULL,
    description text    NULL
);

CREATE TABLE expenses (
    id                     serial        PRIMARY KEY,
    expense_subcategory_id integer       NOT NULL REFERENCES expense_subcategories(id),
    date                   date          NOT NULL,
    amount                 numeric(12,2) NOT NULL CHECK (amount > 0),
    description            text          NULL
);

CREATE TABLE expense_tags (  -- теги M:N к тратам
    expense_id integer NOT NULL REFERENCES expenses(id),
    tag_id     integer NOT NULL REFERENCES tags(id),
    PRIMARY KEY (expense_id, tag_id)
);

CREATE TABLE subscriptions (
    id          serial        PRIMARY KEY,
    name        varchar       NOT NULL,
    amount      numeric(12,2) NOT NULL CHECK (amount > 0),
    period      varchar       NOT NULL,  -- ISO-8601, напр. P1M; режим absorb/accrue ВЫЧИСЛЯЕТСЯ
    description text          NULL
);

CREATE TABLE subscription_payments (
    id              serial        PRIMARY KEY,
    subscription_id integer       NOT NULL REFERENCES subscriptions(id),
    date            date          NOT NULL,
    amount          numeric(12,2) NOT NULL CHECK (amount > 0)  -- C4
);

CREATE TABLE goals (
    id          serial        PRIMARY KEY,
    name        varchar       NOT NULL,
    target      numeric(12,2) NOT NULL CHECK (target > 0),  -- C1: подушка хранит cover_periods·Q_нужн
    created_at  date          NOT NULL,
    deadline    date          NULL,                          -- NULL → подушка (цель без дедлайна)
    closed_at   date          NULL,
    description text          NULL
);

CREATE TABLE goal_contributions (  -- накоплено s_g = SUM(amount); отток
    id      serial        PRIMARY KEY,
    goal_id integer       NOT NULL REFERENCES goals(id),
    date    date          NOT NULL,
    amount  numeric(12,2) NOT NULL CHECK (amount > 0)  -- C4
);

CREATE TABLE loans (  -- я дал в долг (отток); out = amount − SUM(loan_repayments)
    id          serial        PRIMARY KEY,
    date        date          NOT NULL,
    amount      numeric(12,2) NOT NULL CHECK (amount > 0),
    debtor      varchar       NOT NULL,
    description text          NULL
);

CREATE TABLE loan_repayments (  -- мне вернули долг (приток)
    id      serial        PRIMARY KEY,
    loan_id integer       NOT NULL REFERENCES loans(id),
    date    date          NOT NULL,
    amount  numeric(12,2) NOT NULL CHECK (amount > 0)  -- C4
);

-- ──────────────────── ИНДЕКСЫ (период по дате §4.8, агрегаты) ────────────────────

CREATE INDEX idx_expenses_date              ON expenses(date);
CREATE INDEX idx_permanent_incomes_date     ON permanent_incomes(date);
CREATE INDEX idx_variable_incomes_date      ON variable_incomes(date);
CREATE INDEX idx_subscription_payments_date ON subscription_payments(date);
CREATE INDEX idx_goal_contributions_date    ON goal_contributions(date);
CREATE INDEX idx_loan_repayments_date       ON loan_repayments(date);
CREATE INDEX idx_debt_repayments_date       ON debt_repayments(date);
CREATE INDEX idx_loans_date                 ON loans(date);
CREATE INDEX idx_borrowed_money_date        ON borrowed_money(date);

CREATE INDEX idx_expenses_subcategory       ON expenses(expense_subcategory_id);
CREATE INDEX idx_goal_contributions_goal    ON goal_contributions(goal_id);
CREATE INDEX idx_loan_repayments_loan       ON loan_repayments(loan_id);
CREATE INDEX idx_debt_repayments_borrowed   ON debt_repayments(borrowed_money_id);
CREATE INDEX idx_subscription_payments_sub  ON subscription_payments(subscription_id);

-- ──────────────────── VIEWS: притоки / оттоки (set_notation §3) ────────────────────
-- O = E ⊔ B ⊔ K ⊔ L ⊔ W ;  ключ строки — (kind, id), id не уникален между таблицами.

CREATE VIEW all_outflows AS
    SELECT
        id, date, amount, 'expense'        AS kind
    FROM expenses
    UNION ALL
      SELECT id, date, amount, 'subscription'   AS kind FROM subscription_payments
    UNION ALL
      SELECT id, date, amount, 'goal'           AS kind FROM goal_contributions
    UNION ALL
      SELECT id, date, amount, 'loan'           AS kind FROM loans
    UNION ALL
      SELECT id, date, amount, 'debt_repayment' AS kind FROM debt_repayments;

-- F = Ip ⊔ Iv ⊔ R ⊔ D ; borrowed_money физически увеличивает баланс, но создаёт обязательство owed(d).
CREATE VIEW all_inflows AS
      SELECT id, date, amount, 'permanent_income' AS kind FROM permanent_incomes
    UNION ALL
      SELECT id, date, amount, 'variable_income'  AS kind FROM variable_incomes
    UNION ALL
      SELECT id, date, amount, 'loan_repayment'   AS kind FROM loan_repayments
    UNION ALL
      SELECT id, date, amount, 'borrowed'         AS kind FROM borrowed_money;

-- +goose Down

DROP VIEW IF EXISTS all_inflows;
DROP VIEW IF EXISTS all_outflows;

DROP TABLE IF EXISTS loan_repayments;
DROP TABLE IF EXISTS loans;
DROP TABLE IF EXISTS goal_contributions;
DROP TABLE IF EXISTS goals;
DROP TABLE IF EXISTS subscription_payments;
DROP TABLE IF EXISTS subscriptions;
DROP TABLE IF EXISTS expense_tags;
DROP TABLE IF EXISTS expenses;
DROP TABLE IF EXISTS tags;
DROP TABLE IF EXISTS expense_subcategories;
DROP TABLE IF EXISTS expense_categories;
DROP TABLE IF EXISTS debt_repayments;
DROP TABLE IF EXISTS borrowed_money;
DROP TABLE IF EXISTS variable_incomes;
DROP TABLE IF EXISTS permanent_incomes;
DROP TABLE IF EXISTS variable_income_subcategories;
DROP TABLE IF EXISTS permanent_income_subcategories;
DROP TABLE IF EXISTS income_categories;
DROP TABLE IF EXISTS account_snapshots;
DROP TABLE IF EXISTS periods;
DROP TABLE IF EXISTS accounts;
