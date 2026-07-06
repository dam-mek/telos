//go:build integration

package repository

import (
	"context"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"

	"telos/internal/domain"
)

// Агрегатные запросы панелей C/B глобальны (|𝒜|=1, VIEW без account_id), поэтому сценарий
// строится на пустой БД: TRUNCATE внутри транзакции теста, откат вернёт данные на место.
func truncateAll(t *testing.T, ctx context.Context, tx pgx.Tx) {
	t.Helper()
	if _, err := tx.Exec(ctx, `TRUNCATE
		accounts, periods, account_snapshots,
		income_categories, permanent_income_subcategories, variable_income_subcategories,
		permanent_incomes, variable_incomes,
		borrowed_money, debt_repayments,
		expense_categories, expense_subcategories, expenses, tags, expense_tags,
		subscriptions, subscription_payments,
		goals, goal_contributions, loans, loan_repayments
		CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}
}

// §9-сценарий: t0 = 2026-06-26, текущий спринт 2026-06-22..2026-07-05 (H=10, η=10/14),
// прошлый спринт завершён и даёт нормы: Q_нужн = 18200, свободные R_c = 4000/5000/6000/3000.
type scenario struct {
	account int
	t0      time.Time
}

func seedScenario(t *testing.T, ctx context.Context, tx pgx.Tx, repos *Repositories) scenario {
	t.Helper()
	truncateAll(t, ctx, tx)

	exec := func(sql string, args ...any) int {
		t.Helper()
		var id int
		if err := tx.QueryRow(ctx, sql+" RETURNING id", args...).Scan(&id); err != nil {
			t.Fatalf("%v\nSQL: %s", err, sql)
		}
		return id
	}

	acct, err := repos.Accounts.Create(ctx, domain.Account{Name: "Основной", Currency: "RUB"})
	if err != nil {
		t.Fatal(err)
	}

	p1 := exec(`INSERT INTO periods (number, starts_on, ends_on) VALUES (1, $1, $2)`, day(2026, 6, 8), day(2026, 6, 21))
	exec(`INSERT INTO periods (number, starts_on, ends_on) VALUES (2, $1, $2)`, day(2026, 6, 22), day(2026, 7, 5))
	exec(`INSERT INTO account_snapshots (account_id, period_id, balance) VALUES ($1, $2, 37000)`, acct.ID, p1)

	// Категории: 2 необходимые (≥ ν*=50) и 4 свободные.
	newCat := func(name string, necessity int, carry, sub string) int {
		cat := exec(`INSERT INTO expense_categories (name, necessity, carry) VALUES ($1, $2, $3)`, name, necessity, carry)
		return exec(`INSERT INTO expense_subcategories (expense_category_id, name) VALUES ($1, $2)`, cat, sub)
	}
	rent := newCat("Аренда", 100, "reset", "Аренда квартиры")
	food := newCat("Еда", 90, "reset", "Продукты")
	taxi := newCat("Транспорт", 40, "reset", "Такси")
	cafe := newCat("Кафе", 30, "reset", "Кафе")
	fun := newCat("Развлечения", 20, "rollover", "Кино")
	misc := newCat("Прочее", 10, "reset", "Прочее")

	spend := func(sub int, d time.Time, amount float64) {
		exec(`INSERT INTO expenses (expense_subcategory_id, date, amount) VALUES ($1, $2, $3)`, sub, d, amount)
	}
	// Прошлый спринт → нормы.
	spend(rent, day(2026, 6, 9), 10000)
	spend(food, day(2026, 6, 12), 8200)
	spend(taxi, day(2026, 6, 13), 4000)
	spend(cafe, day(2026, 6, 14), 5000)
	spend(fun, day(2026, 6, 15), 6000)
	spend(misc, day(2026, 6, 16), 3000)
	// Текущий спринт → x_c и оттоки после якоря (Σ 6500).
	spend(taxi, day(2026, 6, 23), 1500)
	spend(fun, day(2026, 6, 24), 2000)
	spend(cafe, day(2026, 6, 25), 2500)
	spend(misc, day(2026, 6, 26), 500)

	// Приток текущего спринта (+250) и прогноз зарплаты (панель B).
	bonusCat := exec(`INSERT INTO income_categories (name) VALUES ('Бонусы')`)
	cb := exec(`INSERT INTO variable_income_subcategories (income_category_id, name) VALUES ($1, 'Кэшбэк')`, bonusCat)
	exec(`INSERT INTO variable_incomes (income_subcategory_id, date, amount) VALUES ($1, $2, 250)`, cb, day(2026, 6, 24))
	workCat := exec(`INSERT INTO income_categories (name) VALUES ('Работа')`)
	exec(`INSERT INTO permanent_income_subcategories (income_category_id, name, expected_on, expected_amount)
	      VALUES ($1, 'Зарплата', $2, 90000)`, workCat, day(2026, 7, 5))

	// Цель MacBook: 83 из 170 дней позади; s_g = 20000 (взносы до якоря и в прошлом спринте).
	mb := exec(`INSERT INTO goals (name, target, created_at, deadline) VALUES ('MacBook', 100000, $1, $2)`,
		day(2026, 4, 4), day(2026, 9, 21))
	exec(`INSERT INTO goal_contributions (goal_id, date, amount) VALUES ($1, $2, 15000)`, mb, day(2026, 5, 15))
	exec(`INSERT INTO goal_contributions (goal_id, date, amount) VALUES ($1, $2, 5000)`, mb, day(2026, 6, 18))

	// Подписки: обе месячные, ближайшие списания в горизонте (28.06 и 04.07) → F_подп = 699.
	yp := exec(`INSERT INTO subscriptions (name, amount, period) VALUES ('Яндекс Плюс', 399, 'P1M')`)
	exec(`INSERT INTO subscription_payments (subscription_id, date, amount) VALUES ($1, $2, 399)`, yp, day(2026, 5, 28))
	cloud := exec(`INSERT INTO subscriptions (name, amount, period) VALUES ('Облако', 300, 'P1M')`)
	exec(`INSERT INTO subscription_payments (subscription_id, date, amount) VALUES ($1, $2, 300)`, cloud, day(2026, 6, 4))

	// Мой долг: 10000 − 2000 = owed 8000 к 20.07 (k=2, темп 4000).
	bm := exec(`INSERT INTO borrowed_money (date, amount, creditor, maturity_date) VALUES ($1, 10000, 'Петя', $2)`,
		day(2026, 6, 10), day(2026, 7, 20))
	exec(`INSERT INTO debt_repayments (borrowed_money_id, date, amount) VALUES ($1, $2, 2000)`, bm, day(2026, 6, 15))

	// Дебиторка: Вася должен 3000.
	exec(`INSERT INTO loans (date, amount, debtor) VALUES ($1, 3000, 'Вася')`, day(2026, 6, 20))

	return scenario{account: acct.ID, t0: day(2026, 6, 26)}
}

func TestLoadAdequacyInput_Scenario(t *testing.T) {
	ctx, tx, repos := openTx(t)
	sc := seedScenario(t, ctx, tx, repos)

	in, err := repos.Adequacy.LoadAdequacyInput(ctx, sc.account, sc.t0)
	if err != nil {
		t.Fatal(err)
	}

	// Баланс §2.2: 37000 (якорь) − 6500 (траты текущего спринта) + 250 (кэшбэк).
	if want := rub(30750); in.Balance != want {
		t.Errorf("Balance = %s, want %s", in.Balance, want)
	}
	if in.RemainingDays != 10 || in.SprintDays != 14 {
		t.Errorf("H = %d, L = %d, want 10 и 14", in.RemainingDays, in.SprintDays)
	}
	if want := rub(18200); in.QNeed != want {
		t.Errorf("Q_нужн = %s, want %s", in.QNeed, want)
	}
	if want := rub(18000); in.FreeNormSum != want {
		t.Errorf("Σ R_c своб = %s, want %s", in.FreeNormSum, want)
	}

	// Свободные категории с нормами и фактом текущего спринта.
	want := map[string][2]domain.Money{
		"Транспорт":   {rub(4000), rub(1500)},
		"Кафе":        {rub(5000), rub(2500)},
		"Развлечения": {rub(6000), rub(2000)},
		"Прочее":      {rub(3000), rub(500)},
	}
	if len(in.Categories) != len(want) {
		t.Fatalf("свободных категорий %d, want %d: %+v", len(in.Categories), len(want), in.Categories)
	}
	for _, c := range in.Categories {
		w, ok := want[c.Name]
		if !ok {
			t.Errorf("лишняя категория %q (необходимые не должны попадать в панель A)", c.Name)
			continue
		}
		if c.RC != w[0] || c.Spent != w[1] {
			t.Errorf("%s: R_c = %s / x_c = %s, want %s / %s", c.Name, c.RC, c.Spent, w[0], w[1])
		}
		if c.PrevBudget != 0 || c.PrevSpent != 0 {
			t.Errorf("%s: перенос rollover должен быть отключён в v0.3.1", c.Name)
		}
	}

	if len(in.Subscriptions) != 2 {
		t.Fatalf("подписок %d, want 2 (обе с платежами)", len(in.Subscriptions))
	}
	if d := in.Subscriptions[0].NextDue; !d.Equal(day(2026, 6, 28)) {
		t.Errorf("τ_u Яндекс Плюс = %s, want 2026-06-28 (последний платёж + P1M)", d.Format("2006-01-02"))
	}
	if len(in.Goals) != 1 || in.Goals[0].Accumulated != rub(20000) {
		t.Errorf("цели: %+v, want MacBook c s_g = 20000", in.Goals)
	}
	if len(in.Debts) != 1 || in.Debts[0].Owed != rub(8000) {
		t.Errorf("долги: %+v, want owed 8000", in.Debts)
	}

	// w̄ за 2 спринта (28 дней до t0): 36200 + 6500 + 5000 + 2000 + 3000 + 300 = 53000 ₽,
	// 5300000 коп / 28 дн = 189285.71… → 189286 коп/день (округление до копейки).
	if wantW := domain.Money(189286); in.AvgDailyOutflow != wantW {
		t.Errorf("w̄ = %d коп/день, want %d", in.AvgDailyOutflow, wantW)
	}

	// Сквозная проверка защищённых оттоков (§4) с точностью до копейки:
	// F_нужн = 13000.00, F_подп = 699.00, F_цели = 8163.27, F_долг = 2857.14.
	fNeed, fSubs, fGoals, fDebt := domain.ComputeProtected(in)
	if fNeed != rub(13000) || fSubs != rub(699) {
		t.Errorf("F_нужн = %s, F_подп = %s, want 13000.00 ₽ и 699.00 ₽", fNeed, fSubs)
	}
	if fGoals != domain.Money(816327) || fDebt != domain.Money(285714) {
		t.Errorf("F_цели = %s, F_долг = %s, want 8163.27 ₽ и 2857.14 ₽", fGoals, fDebt)
	}
}

func TestLoadPanelBInput_Scenario(t *testing.T) {
	ctx, tx, repos := openTx(t)
	sc := seedScenario(t, ctx, tx, repos)

	in, err := repos.Commitments.LoadPanelBInput(ctx, sc.account, sc.t0)
	if err != nil {
		t.Fatal(err)
	}

	// A_своб = 30750.00 − 13000.00 − 699.00 − 8163.27 − 2857.14 = 6030.59 ₽ (см. adequacy-тест).
	if want := domain.Money(603059); in.FreeAvailable != want {
		t.Errorf("A_своб = %s, want %s", in.FreeAvailable, want)
	}
	if len(in.Goals) != 1 || in.Goals[0].Name != "MacBook" || in.Goals[0].Deadline == nil {
		t.Errorf("цели: %+v, want MacBook с дедлайном", in.Goals)
	}
	if len(in.Debts) != 1 || in.Debts[0].Owed != rub(8000) || in.Debts[0].Maturity == nil {
		t.Errorf("долги: %+v, want Петя owed 8000 c maturity", in.Debts)
	}
	if len(in.Subscriptions) != 2 {
		t.Errorf("подписок %d, want 2", len(in.Subscriptions))
	}
	if len(in.Receivables) != 1 || in.Receivables[0].Debtor != "Вася" || in.Receivables[0].Outstanding != rub(3000) {
		t.Errorf("дебиторка: %+v, want Вася 3000", in.Receivables)
	}
	if len(in.Expected) != 1 || in.Expected[0].ExpectedAmount != rub(90000) {
		t.Errorf("ожидаемые доходы: %+v, want Зарплата 90000", in.Expected)
	}

	// Панель B собирается без ошибок и даёт ожидаемые светофоры (§7).
	b := domain.ComputePanelB(in)
	if len(b.Goals) != 1 || b.Goals[0].Status != domain.StatusRed {
		t.Errorf("MacBook: %+v, want 🔴 (сильно отстаём от линейного плана)", b.Goals)
	}
	if len(b.Subscriptions) != 2 || !b.Subscriptions[0].Remind {
		t.Errorf("подписки: %+v, want 🔔 у Яндекс Плюс (списание через 2 дня ≤ δ=3)", b.Subscriptions)
	}
}
