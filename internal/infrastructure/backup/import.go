package backup

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// Querier — минимум pgx, нужный импорту/экспорту; ему удовлетворяют pgx.Tx и *pgx.Conn.
type Querier interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// Import вставляет содержимое файла в БД в FK-порядке, разрешая ссылки по именам.
// Вызывать в транзакции на ПУСТОЙ БД (идемпотентность и очистка — забота вызывающего).
func Import(ctx context.Context, q Querier, f File) error {
	if err := validate(f); err != nil {
		return err
	}

	// Счёт и периоды.
	var accountID int
	if err := q.QueryRow(ctx,
		`INSERT INTO accounts (name, currency, description) VALUES ($1, $2, NULLIF($3, '')) RETURNING id`,
		f.Account.Name, f.Account.Currency, f.Account.Description).Scan(&accountID); err != nil {
		return fmt.Errorf("счёт: %w", err)
	}
	periodID := map[int]int{} // number → id
	for _, p := range f.Periods {
		var id int
		if err := q.QueryRow(ctx,
			`INSERT INTO periods (number, starts_on, ends_on) VALUES ($1, $2, $3) RETURNING id`,
			p.Number, p.StartsOn.Time, p.EndsOn.Time).Scan(&id); err != nil {
			return fmt.Errorf("период %d: %w", p.Number, err)
		}
		periodID[p.Number] = id
	}
	for _, s := range f.Snapshots {
		pid, ok := periodID[s.Period]
		if !ok {
			return fmt.Errorf("снапшот: период с number=%d не объявлен в periods", s.Period)
		}
		if _, err := q.Exec(ctx,
			`INSERT INTO account_snapshots (account_id, period_id, balance) VALUES ($1, $2, $3)`,
			accountID, pid, toMoney(s.Balance)); err != nil {
			return fmt.Errorf("снапшот периода %d: %w", s.Period, err)
		}
	}

	// Категории расходов и подкатегории (имена подкатегорий глобально уникальны — validate).
	subcatID := map[string]int{}
	for _, c := range f.ExpenseCategories {
		var catID int
		if err := q.QueryRow(ctx,
			`INSERT INTO expense_categories (name, necessity, carry, description)
			 VALUES ($1, $2, $3, NULLIF($4, '')) RETURNING id`,
			c.Name, c.Necessity, c.Carry, c.Description).Scan(&catID); err != nil {
			return fmt.Errorf("категория %q: %w", c.Name, err)
		}
		for _, sub := range c.Subcategories {
			var id int
			if err := q.QueryRow(ctx,
				`INSERT INTO expense_subcategories (expense_category_id, name) VALUES ($1, $2) RETURNING id`,
				catID, sub).Scan(&id); err != nil {
				return fmt.Errorf("подкатегория %q: %w", sub, err)
			}
			subcatID[sub] = id
		}
	}

	// Теги.
	tagID := map[string]int{}
	for _, name := range f.Tags {
		var id int
		if err := q.QueryRow(ctx, `INSERT INTO tags (name) VALUES ($1) RETURNING id`, name).Scan(&id); err != nil {
			return fmt.Errorf("тег %q: %w", name, err)
		}
		tagID[name] = id
	}

	// Траты + связи с тегами.
	for i, e := range f.Expenses {
		sid, ok := subcatID[e.Subcategory]
		if !ok {
			return fmt.Errorf("трата #%d (%s): подкатегория %q не объявлена", i+1, e.Date.Format(dateLayout), e.Subcategory)
		}
		var id int
		if err := q.QueryRow(ctx,
			`INSERT INTO expenses (expense_subcategory_id, date, amount, description)
			 VALUES ($1, $2, $3, NULLIF($4, '')) RETURNING id`,
			sid, e.Date.Time, toMoney(e.Amount), e.Description).Scan(&id); err != nil {
			return fmt.Errorf("трата #%d (%s): %w", i+1, e.Date.Format(dateLayout), err)
		}
		for _, tag := range e.Tags {
			tid, ok := tagID[tag]
			if !ok {
				return fmt.Errorf("трата #%d (%s): тег %q не объявлен в tags", i+1, e.Date.Format(dateLayout), tag)
			}
			if _, err := q.Exec(ctx, `INSERT INTO expense_tags (expense_id, tag_id) VALUES ($1, $2)`, id, tid); err != nil {
				return fmt.Errorf("тег %q у траты #%d: %w", tag, i+1, err)
			}
		}
	}

	// Категории доходов; вид подкатегории — структурный (permanent/variable).
	permID, varID := map[string]int{}, map[string]int{}
	for _, c := range f.IncomeCategories {
		var catID int
		if err := q.QueryRow(ctx, `INSERT INTO income_categories (name) VALUES ($1) RETURNING id`, c.Name).Scan(&catID); err != nil {
			return fmt.Errorf("категория доходов %q: %w", c.Name, err)
		}
		for _, p := range c.Permanent {
			var id int
			if err := q.QueryRow(ctx,
				`INSERT INTO permanent_income_subcategories (income_category_id, name, expected_on, expected_amount, description)
				 VALUES ($1, $2, $3, $4, NULLIF($5, '')) RETURNING id`,
				catID, p.Name, p.ExpectedOn.Time, toMoney(p.ExpectedAmount), p.Description).Scan(&id); err != nil {
				return fmt.Errorf("постоянная подкатегория %q: %w", p.Name, err)
			}
			permID[p.Name] = id
		}
		for _, v := range c.Variable {
			var id int
			if err := q.QueryRow(ctx,
				`INSERT INTO variable_income_subcategories (income_category_id, name, description)
				 VALUES ($1, $2, NULLIF($3, '')) RETURNING id`,
				catID, v.Name, v.Description).Scan(&id); err != nil {
				return fmt.Errorf("переменная подкатегория %q: %w", v.Name, err)
			}
			varID[v.Name] = id
		}
	}

	// Доходы: таблица выбирается по ветке, в которой объявлена подкатегория.
	for i, in := range f.Incomes {
		switch {
		case permID[in.Subcategory] != 0:
			if _, err := q.Exec(ctx,
				`INSERT INTO permanent_incomes (income_subcategory_id, date, amount, description)
				 VALUES ($1, $2, $3, NULLIF($4, ''))`,
				permID[in.Subcategory], in.Date.Time, toMoney(in.Amount), in.Description); err != nil {
				return fmt.Errorf("доход #%d (%s): %w", i+1, in.Date.Format(dateLayout), err)
			}
		case varID[in.Subcategory] != 0:
			if _, err := q.Exec(ctx,
				`INSERT INTO variable_incomes (income_subcategory_id, date, amount, description)
				 VALUES ($1, $2, $3, NULLIF($4, ''))`,
				varID[in.Subcategory], in.Date.Time, toMoney(in.Amount), in.Description); err != nil {
				return fmt.Errorf("доход #%d (%s): %w", i+1, in.Date.Format(dateLayout), err)
			}
		default:
			return fmt.Errorf("доход #%d (%s): подкатегория %q не объявлена ни в permanent, ни в variable",
				i+1, in.Date.Format(dateLayout), in.Subcategory)
		}
	}

	// Цели со взносами.
	for _, g := range f.Goals {
		var deadline, closedAt any
		if g.Deadline != nil {
			deadline = g.Deadline.Time
		}
		if g.ClosedAt != nil {
			closedAt = g.ClosedAt.Time
		}
		var id int
		if err := q.QueryRow(ctx,
			`INSERT INTO goals (name, target, created_at, deadline, closed_at, description)
			 VALUES ($1, $2, $3, $4, $5, NULLIF($6, '')) RETURNING id`,
			g.Name, toMoney(g.Target), g.CreatedAt.Time, deadline, closedAt, g.Description).Scan(&id); err != nil {
			return fmt.Errorf("цель %q: %w", g.Name, err)
		}
		for _, k := range g.Contributions {
			if _, err := q.Exec(ctx,
				`INSERT INTO goal_contributions (goal_id, date, amount) VALUES ($1, $2, $3)`,
				id, k.Date.Time, toMoney(k.Amount)); err != nil {
				return fmt.Errorf("взнос в цель %q (%s): %w", g.Name, k.Date.Format(dateLayout), err)
			}
		}
	}

	// Подписки со списаниями.
	for _, u := range f.Subscriptions {
		var id int
		if err := q.QueryRow(ctx,
			`INSERT INTO subscriptions (name, amount, period, description)
			 VALUES ($1, $2, $3, NULLIF($4, '')) RETURNING id`,
			u.Name, toMoney(u.Amount), u.Period, u.Description).Scan(&id); err != nil {
			return fmt.Errorf("подписка %q: %w", u.Name, err)
		}
		for _, p := range u.Payments {
			if _, err := q.Exec(ctx,
				`INSERT INTO subscription_payments (subscription_id, date, amount) VALUES ($1, $2, $3)`,
				id, p.Date.Time, toMoney(p.Amount)); err != nil {
				return fmt.Errorf("списание %q (%s): %w", u.Name, p.Date.Format(dateLayout), err)
			}
		}
	}

	// Займы (я дал) с возвратами мне.
	for _, l := range f.Loans {
		var id int
		if err := q.QueryRow(ctx,
			`INSERT INTO loans (date, amount, debtor, description)
			 VALUES ($1, $2, $3, NULLIF($4, '')) RETURNING id`,
			l.Date.Time, toMoney(l.Amount), l.Debtor, l.Description).Scan(&id); err != nil {
			return fmt.Errorf("заём %q: %w", l.Debtor, err)
		}
		for _, r := range l.Repayments {
			if _, err := q.Exec(ctx,
				`INSERT INTO loan_repayments (loan_id, date, amount) VALUES ($1, $2, $3)`,
				id, r.Date.Time, toMoney(r.Amount)); err != nil {
				return fmt.Errorf("возврат займа %q (%s): %w", l.Debtor, r.Date.Format(dateLayout), err)
			}
		}
	}

	// Взятые долги с моими выплатами.
	for _, b := range f.BorrowedMoney {
		var maturity any
		if b.MaturityDate != nil {
			maturity = b.MaturityDate.Time
		}
		var id int
		if err := q.QueryRow(ctx,
			`INSERT INTO borrowed_money (date, amount, creditor, maturity_date, description)
			 VALUES ($1, $2, $3, $4, NULLIF($5, '')) RETURNING id`,
			b.Date.Time, toMoney(b.Amount), b.Creditor, maturity, b.Description).Scan(&id); err != nil {
			return fmt.Errorf("долг %q: %w", b.Creditor, err)
		}
		for _, r := range b.Repayments {
			if _, err := q.Exec(ctx,
				`INSERT INTO debt_repayments (borrowed_money_id, date, amount) VALUES ($1, $2, $3)`,
				id, r.Date.Time, toMoney(r.Amount)); err != nil {
				return fmt.Errorf("выплата долга %q (%s): %w", b.Creditor, r.Date.Format(dateLayout), err)
			}
		}
	}

	return nil
}

// validate — проверки согласованности файла ДО первого INSERT, с понятными ошибками.
func validate(f File) error {
	if f.Account.Name == "" {
		return fmt.Errorf("account.name обязателен")
	}
	if f.Account.Currency == "" {
		return fmt.Errorf("account.currency обязателен (например RUB)")
	}
	if len(f.Periods) == 0 {
		return fmt.Errorf("нужен хотя бы один период (periods)")
	}

	seenNum := map[int]bool{}
	for _, p := range f.Periods {
		if seenNum[p.Number] {
			return fmt.Errorf("период number=%d объявлен дважды", p.Number)
		}
		seenNum[p.Number] = true
		if p.EndsOn.Before(p.StartsOn.Time) {
			return fmt.Errorf("период %d: ends_on раньше starts_on", p.Number)
		}
	}

	seenSub := map[string]string{} // подкатегория → категория
	for _, c := range f.ExpenseCategories {
		if c.Carry != "reset" && c.Carry != "rollover" {
			return fmt.Errorf("категория %q: carry должен быть reset или rollover, получен %q", c.Name, c.Carry)
		}
		for _, sub := range c.Subcategories {
			if owner, dup := seenSub[sub]; dup {
				return fmt.Errorf("подкатегория %q объявлена и в %q, и в %q — имена подкатегорий должны быть уникальны (по ним ссылаются траты)",
					sub, owner, c.Name)
			}
			seenSub[sub] = c.Name
		}
	}

	seenIncomeSub := map[string]bool{}
	for _, c := range f.IncomeCategories {
		for _, p := range c.Permanent {
			if seenIncomeSub[p.Name] {
				return fmt.Errorf("подкатегория дохода %q объявлена дважды", p.Name)
			}
			seenIncomeSub[p.Name] = true
		}
		for _, v := range c.Variable {
			if seenIncomeSub[v.Name] {
				return fmt.Errorf("подкатегория дохода %q объявлена дважды", v.Name)
			}
			seenIncomeSub[v.Name] = true
		}
	}

	seenTag := map[string]bool{}
	for _, t := range f.Tags {
		if seenTag[t] {
			return fmt.Errorf("тег %q объявлен дважды", t)
		}
		seenTag[t] = true
	}
	return nil
}
