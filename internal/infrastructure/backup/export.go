package backup

import (
	"context"
	"fmt"
	"time"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/pgmoney"
)

// Export выгружает всё содержимое БД в структуру File (обратная операция к Import:
// round-trip Import → Export возвращает исходный файл). Читает по id — порядок стабилен
// и совпадает с порядком вставки.
func Export(ctx context.Context, q Querier) (File, error) {
	var f File

	// Счёт — единственный (|𝒜| = 1); ноль счетов — выгружать нечего.
	rows, err := q.Query(ctx, `SELECT name, currency, COALESCE(description, '') FROM accounts ORDER BY id`)
	if err != nil {
		return File{}, fmt.Errorf("счета: %w", err)
	}
	accounts := 0
	for rows.Next() {
		accounts++
		if accounts > 1 {
			rows.Close()
			return File{}, fmt.Errorf("в БД больше одного счёта — формат бэкапа рассчитан на |𝒜|=1")
		}
		if err := rows.Scan(&f.Account.Name, &f.Account.Currency, &f.Account.Description); err != nil {
			rows.Close()
			return File{}, err
		}
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		return File{}, err
	}
	if accounts == 0 {
		return File{}, fmt.Errorf("в БД нет счёта — выгружать нечего")
	}

	// Периоды и снапшоты (снапшот ссылается на период по number).
	if err := scanRows(ctx, q, `SELECT number, starts_on, ends_on FROM periods ORDER BY number`,
		func(scan scanner) error {
			var p Period
			var starts, ends time.Time
			if err := scan(&p.Number, &starts, &ends); err != nil {
				return err
			}
			p.StartsOn, p.EndsOn = NewDate(starts), NewDate(ends)
			f.Periods = append(f.Periods, p)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("периоды: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT p.number, s.balance FROM account_snapshots s JOIN periods p ON p.id = s.period_id ORDER BY p.number`,
		func(scan scanner) error {
			var s Snapshot
			var bal pgmoney.Money
			if err := scan(&s.Period, &bal); err != nil {
				return err
			}
			s.Balance = moneyRubles(bal)
			f.Snapshots = append(f.Snapshots, s)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("снапшоты: %w", err)
	}

	// Категории расходов с подкатегориями.
	catIndex := map[int]int{} // id категории → индекс в f.ExpenseCategories
	if err := scanRows(ctx, q,
		`SELECT id, name, necessity, carry, COALESCE(description, '') FROM expense_categories ORDER BY id`,
		func(scan scanner) error {
			var id int
			var c ExpenseCategory
			if err := scan(&id, &c.Name, &c.Necessity, &c.Carry, &c.Description); err != nil {
				return err
			}
			catIndex[id] = len(f.ExpenseCategories)
			f.ExpenseCategories = append(f.ExpenseCategories, c)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("категории расходов: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT expense_category_id, name FROM expense_subcategories ORDER BY id`,
		func(scan scanner) error {
			var catID int
			var name string
			if err := scan(&catID, &name); err != nil {
				return err
			}
			i, ok := catIndex[catID]
			if !ok {
				return fmt.Errorf("подкатегория %q ссылается на несуществующую категорию %d", name, catID)
			}
			f.ExpenseCategories[i].Subcategories = append(f.ExpenseCategories[i].Subcategories, name)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("подкатегории расходов: %w", err)
	}

	// Теги.
	if err := scanRows(ctx, q, `SELECT name FROM tags ORDER BY id`,
		func(scan scanner) error {
			var name string
			if err := scan(&name); err != nil {
				return err
			}
			f.Tags = append(f.Tags, name)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("теги: %w", err)
	}

	// Траты (подкатегория по имени) + теги трат одним проходом.
	expIndex := map[int]int{} // id траты → индекс в f.Expenses
	if err := scanRows(ctx, q,
		`SELECT e.id, e.date, e.amount, s.name, COALESCE(e.description, '')
		 FROM expenses e JOIN expense_subcategories s ON s.id = e.expense_subcategory_id
		 ORDER BY e.id`,
		func(scan scanner) error {
			var id int
			var d time.Time
			var amount pgmoney.Money
			var e Expense
			if err := scan(&id, &d, &amount, &e.Subcategory, &e.Description); err != nil {
				return err
			}
			e.Date, e.Amount = NewDate(d), moneyRubles(amount)
			expIndex[id] = len(f.Expenses)
			f.Expenses = append(f.Expenses, e)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("траты: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT et.expense_id, t.name FROM expense_tags et JOIN tags t ON t.id = et.tag_id
		 ORDER BY et.expense_id, et.tag_id`,
		func(scan scanner) error {
			var expID int
			var tag string
			if err := scan(&expID, &tag); err != nil {
				return err
			}
			i, ok := expIndex[expID]
			if !ok {
				return fmt.Errorf("тег %q ссылается на несуществующую трату %d", tag, expID)
			}
			f.Expenses[i].Tags = append(f.Expenses[i].Tags, tag)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("теги трат: %w", err)
	}

	// Категории доходов с подкатегориями обеих ветвей; затем факты доходов.
	incomeIndex := map[int]int{}
	if err := scanRows(ctx, q, `SELECT id, name FROM income_categories ORDER BY id`,
		func(scan scanner) error {
			var id int
			var c IncomeCategory
			if err := scan(&id, &c.Name); err != nil {
				return err
			}
			incomeIndex[id] = len(f.IncomeCategories)
			f.IncomeCategories = append(f.IncomeCategories, c)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("категории доходов: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT income_category_id, name, expected_on, expected_amount, COALESCE(description, '')
		 FROM permanent_income_subcategories ORDER BY id`,
		func(scan scanner) error {
			var catID int
			var p PermanentSub
			var on time.Time
			var amt pgmoney.Money
			if err := scan(&catID, &p.Name, &on, &amt, &p.Description); err != nil {
				return err
			}
			p.ExpectedOn, p.ExpectedAmount = NewDate(on), moneyRubles(amt)
			i, ok := incomeIndex[catID]
			if !ok {
				return fmt.Errorf("подкатегория %q ссылается на несуществующую категорию доходов %d", p.Name, catID)
			}
			f.IncomeCategories[i].Permanent = append(f.IncomeCategories[i].Permanent, p)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("постоянные подкатегории: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT income_category_id, name, COALESCE(description, '') FROM variable_income_subcategories ORDER BY id`,
		func(scan scanner) error {
			var catID int
			var v VariableSub
			if err := scan(&catID, &v.Name, &v.Description); err != nil {
				return err
			}
			i, ok := incomeIndex[catID]
			if !ok {
				return fmt.Errorf("подкатегория %q ссылается на несуществующую категорию доходов %d", v.Name, catID)
			}
			f.IncomeCategories[i].Variable = append(f.IncomeCategories[i].Variable, v)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("переменные подкатегории: %w", err)
	}
	// Доходы: постоянные, затем переменные (Import различает их по ветке подкатегории).
	appendIncome := func(scan scanner) error {
		var in Income
		var d time.Time
		var amt pgmoney.Money
		if err := scan(&d, &amt, &in.Subcategory, &in.Description); err != nil {
			return err
		}
		in.Date, in.Amount = NewDate(d), moneyRubles(amt)
		f.Incomes = append(f.Incomes, in)
		return nil
	}
	if err := scanRows(ctx, q,
		`SELECT i.date, i.amount, s.name, COALESCE(i.description, '')
		 FROM permanent_incomes i JOIN permanent_income_subcategories s ON s.id = i.income_subcategory_id
		 ORDER BY i.id`, appendIncome); err != nil {
		return File{}, fmt.Errorf("постоянные доходы: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT i.date, i.amount, s.name, COALESCE(i.description, '')
		 FROM variable_incomes i JOIN variable_income_subcategories s ON s.id = i.income_subcategory_id
		 ORDER BY i.id`, appendIncome); err != nil {
		return File{}, fmt.Errorf("переменные доходы: %w", err)
	}

	// Цели со взносами.
	goalIndex := map[int]int{}
	if err := scanRows(ctx, q,
		`SELECT id, name, target, created_at, deadline, closed_at, COALESCE(description, '')
		 FROM goals ORDER BY id`,
		func(scan scanner) error {
			var id int
			var g Goal
			var target pgmoney.Money
			var created time.Time
			var deadline, closed *time.Time
			if err := scan(&id, &g.Name, &target, &created, &deadline, &closed, &g.Description); err != nil {
				return err
			}
			g.Target, g.CreatedAt = moneyRubles(target), NewDate(created)
			g.Deadline, g.ClosedAt = datePtr(deadline), datePtr(closed)
			goalIndex[id] = len(f.Goals)
			f.Goals = append(f.Goals, g)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("цели: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT goal_id, date, amount FROM goal_contributions ORDER BY id`,
		func(scan scanner) error {
			var goalID int
			p, err := scanPayment(scan, &goalID)
			if err != nil {
				return err
			}
			i, ok := goalIndex[goalID]
			if !ok {
				return fmt.Errorf("взнос ссылается на несуществующую цель %d", goalID)
			}
			f.Goals[i].Contributions = append(f.Goals[i].Contributions, p)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("взносы в цели: %w", err)
	}

	// Подписки со списаниями.
	subIndex := map[int]int{}
	if err := scanRows(ctx, q,
		`SELECT id, name, amount, period, COALESCE(description, '') FROM subscriptions ORDER BY id`,
		func(scan scanner) error {
			var id int
			var u Subscription
			var amt pgmoney.Money
			if err := scan(&id, &u.Name, &amt, &u.Period, &u.Description); err != nil {
				return err
			}
			u.Amount = moneyRubles(amt)
			subIndex[id] = len(f.Subscriptions)
			f.Subscriptions = append(f.Subscriptions, u)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("подписки: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT subscription_id, date, amount FROM subscription_payments ORDER BY id`,
		func(scan scanner) error {
			var subID int
			p, err := scanPayment(scan, &subID)
			if err != nil {
				return err
			}
			i, ok := subIndex[subID]
			if !ok {
				return fmt.Errorf("списание ссылается на несуществующую подписку %d", subID)
			}
			f.Subscriptions[i].Payments = append(f.Subscriptions[i].Payments, p)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("списания подписок: %w", err)
	}

	// Займы с возвратами.
	loanIndex := map[int]int{}
	if err := scanRows(ctx, q,
		`SELECT id, date, amount, debtor, COALESCE(description, '') FROM loans ORDER BY id`,
		func(scan scanner) error {
			var id int
			var l Loan
			var d time.Time
			var amt pgmoney.Money
			if err := scan(&id, &d, &amt, &l.Debtor, &l.Description); err != nil {
				return err
			}
			l.Date, l.Amount = NewDate(d), moneyRubles(amt)
			loanIndex[id] = len(f.Loans)
			f.Loans = append(f.Loans, l)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("займы: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT loan_id, date, amount FROM loan_repayments ORDER BY id`,
		func(scan scanner) error {
			var loanID int
			p, err := scanPayment(scan, &loanID)
			if err != nil {
				return err
			}
			i, ok := loanIndex[loanID]
			if !ok {
				return fmt.Errorf("возврат ссылается на несуществующий заём %d", loanID)
			}
			f.Loans[i].Repayments = append(f.Loans[i].Repayments, p)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("возвраты займов: %w", err)
	}

	// Взятые долги с выплатами.
	borrowIndex := map[int]int{}
	if err := scanRows(ctx, q,
		`SELECT id, date, amount, creditor, maturity_date, COALESCE(description, '')
		 FROM borrowed_money ORDER BY id`,
		func(scan scanner) error {
			var id int
			var b Borrowed
			var d time.Time
			var maturity *time.Time
			var amt pgmoney.Money
			if err := scan(&id, &d, &amt, &b.Creditor, &maturity, &b.Description); err != nil {
				return err
			}
			b.Date, b.Amount, b.MaturityDate = NewDate(d), moneyRubles(amt), datePtr(maturity)
			borrowIndex[id] = len(f.BorrowedMoney)
			f.BorrowedMoney = append(f.BorrowedMoney, b)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("взятые долги: %w", err)
	}
	if err := scanRows(ctx, q,
		`SELECT borrowed_money_id, date, amount FROM debt_repayments ORDER BY id`,
		func(scan scanner) error {
			var borrowID int
			p, err := scanPayment(scan, &borrowID)
			if err != nil {
				return err
			}
			i, ok := borrowIndex[borrowID]
			if !ok {
				return fmt.Errorf("выплата ссылается на несуществующий долг %d", borrowID)
			}
			f.BorrowedMoney[i].Repayments = append(f.BorrowedMoney[i].Repayments, p)
			return nil
		}); err != nil {
		return File{}, fmt.Errorf("выплаты долгов: %w", err)
	}

	return f, nil
}

// ─────────────── хелперы сканирования ───────────────

type scanner func(dest ...any) error

// scanRows выполняет запрос и вызывает fn на каждой строке.
func scanRows(ctx context.Context, q Querier, sql string, fn func(scan scanner) error) error {
	rows, err := q.Query(ctx, sql)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		if err := fn(rows.Scan); err != nil {
			return err
		}
	}
	return rows.Err()
}

// scanPayment сканирует строку вида (parent_id, date, amount) во вложенный Payment.
func scanPayment(scan scanner, parentID *int) (Payment, error) {
	var d time.Time
	var amt pgmoney.Money
	if err := scan(parentID, &d, &amt); err != nil {
		return Payment{}, err
	}
	return Payment{Date: NewDate(d), Amount: moneyRubles(amt)}, nil
}

func moneyRubles(m pgmoney.Money) float64 { return toRubles(domain.Money(int64(m))) }

func datePtr(t *time.Time) *Date {
	if t == nil {
		return nil
	}
	d := NewDate(*t)
	return &d
}
