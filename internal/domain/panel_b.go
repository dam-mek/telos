package domain

import "time"

// Панель B — цели, подписки, долги, дебиторка, ожидаемые доходы (манифест §7).
// Калькулятор чистый: на вход уже выведенные из журнала величины (s_g, owed, out, τ_u).

// ─────────────── Вход ───────────────

type GoalBInput struct {
	Name        string
	Target      Money
	Accumulated Money      // s_g
	CreatedAt   time.Time  // t_g^0
	Deadline    *time.Time // nil → подушка
}

type DebtBInput struct {
	Creditor   string
	Amount     Money
	Owed       Money // owed(d) = amount − Σ выплат
	BorrowedOn time.Time
	Maturity   *time.Time // nil → дата возврата не назначена
}

type SubscriptionBInput struct {
	Name    string
	Amount  Money
	NextDue time.Time // τ_u — ближайшее списание
}

type ReceivableBInput struct {
	Debtor      string
	Outstanding Money // out(ℓ)
}

type ExpectedIncomeBInput struct {
	Name           string
	ExpectedOn     time.Time
	ExpectedAmount Money
}

type PanelBInput struct {
	T0            time.Time
	SprintDays    int   // L
	ReminderDays  int   // δ
	FreeAvailable Money // A_своб — для проверки покрытия подписок
	Goals         []GoalBInput
	Debts         []DebtBInput
	Subscriptions []SubscriptionBInput
	Receivables   []ReceivableBInput
	Expected      []ExpectedIncomeBInput
}

// ─────────────── Выход ───────────────

type GoalLine struct {
	Name        string
	Target      Money
	Accumulated Money
	Plan        Money // «идеальная» сумма к сегодня (для подушки = Target)
	Delta       Money // s_g − Plan
	Status      Status
	IsCushion   bool
}

type DebtLine struct {
	Creditor    string
	Owed        Money
	Plan        Money // сколько «следовало» уже выплатить
	Delta       Money
	Status      Status
	HasMaturity bool // false → дата возврата не назначена (требует внимания)
	Remind      bool // до maturity_date ≤ δ дней
}

type SubscriptionAlert struct {
	Name      string
	Amount    Money
	NextDue   time.Time
	DaysUntil int
	Remind    bool // списание в пределах δ дней
	Covered   bool // есть чем покрыть (Amount ≤ A_своб)
}

type ReceivableLine struct {
	Debtor      string
	Outstanding Money
}

type ExpectedIncomeLine struct {
	Name           string
	ExpectedOn     time.Time
	DaysUntil      int
	ExpectedAmount Money
}

type PanelB struct {
	Goals         []GoalLine
	Debts         []DebtLine
	Subscriptions []SubscriptionAlert
	Receivables   []ReceivableLine
	Expected      []ExpectedIncomeLine
}

// ComputePanelB собирает панель B из выведенных величин (§7).
func ComputePanelB(in PanelBInput) PanelB {
	var b PanelB

	for _, g := range in.Goals {
		if g.Deadline == nil { // подушка: по достижению суммы
			b.Goals = append(b.Goals, GoalLine{
				Name: g.Name, Target: g.Target, Accumulated: g.Accumulated,
				Plan: g.Target, Delta: g.Accumulated - g.Target,
				Status: CushionStatus(g.Accumulated, g.Target), IsCushion: true,
			})
			continue
		}
		pace := GoalPace(GoalPaceInput{Target: g.Target, Accumulated: g.Accumulated, Deadline: *g.Deadline}, in.T0, in.SprintDays)
		plan, delta, st := LinearScheduleStatus(g.Target, g.Accumulated, g.CreatedAt, *g.Deadline, in.T0, pace)
		b.Goals = append(b.Goals, GoalLine{
			Name: g.Name, Target: g.Target, Accumulated: g.Accumulated,
			Plan: plan, Delta: delta, Status: st,
		})
	}

	for _, d := range in.Debts {
		if d.Maturity == nil { // дата не назначена — помечаем (§4)
			b.Debts = append(b.Debts, DebtLine{
				Creditor: d.Creditor, Owed: d.Owed, Status: StatusRed, HasMaturity: false,
			})
			continue
		}
		repaid := d.Amount - d.Owed
		pace := DebtPace(DebtPaceInput{Owed: d.Owed, Maturity: *d.Maturity}, in.T0, in.SprintDays)
		plan, delta, st := LinearScheduleStatus(d.Amount, repaid, d.BorrowedOn, *d.Maturity, in.T0, pace)
		b.Debts = append(b.Debts, DebtLine{
			Creditor: d.Creditor, Owed: d.Owed, Plan: plan, Delta: delta, Status: st,
			HasMaturity: true, Remind: withinReminder(in.T0, *d.Maturity, in.ReminderDays),
		})
	}

	for _, s := range in.Subscriptions {
		du := DaysBetween(in.T0, s.NextDue)
		b.Subscriptions = append(b.Subscriptions, SubscriptionAlert{
			Name: s.Name, Amount: s.Amount, NextDue: s.NextDue, DaysUntil: du,
			Remind:  du >= 0 && du <= in.ReminderDays,
			Covered: s.Amount <= in.FreeAvailable,
		})
	}

	for _, r := range in.Receivables {
		if r.Outstanding > 0 { // показываем только непогашенное
			b.Receivables = append(b.Receivables, ReceivableLine{Debtor: r.Debtor, Outstanding: r.Outstanding})
		}
	}

	for _, e := range in.Expected {
		b.Expected = append(b.Expected, ExpectedIncomeLine{
			Name: e.Name, ExpectedOn: e.ExpectedOn,
			DaysUntil: DaysBetween(in.T0, e.ExpectedOn), ExpectedAmount: e.ExpectedAmount,
		})
	}

	return b
}

// withinReminder — событие в пределах δ дней вперёд (0 ≤ дней до даты ≤ δ).
func withinReminder(t0, date time.Time, delta int) bool {
	d := DaysBetween(t0, date)
	return d >= 0 && d <= delta
}
