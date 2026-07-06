package domain

import "time"

// Carry — политика переноса остатка бюджета категории на границе спринта (манифест §6).
type Carry string

const (
	CarryReset    Carry = "reset"
	CarryRollover Carry = "rollover"
)

func (c Carry) Valid() bool { return c == CarryReset || c == CarryRollover }

// Account — счёт. Сейчас в системе он один (|𝒜| = 1, манифест §2.1).
type Account struct {
	ID          int
	Name        string
	Currency    string
	Description string
}

// Period — спринт (L = 14 дней). Операции относятся к периоду по дате, FK у операций нет.
type Period struct {
	ID       int
	Number   int
	StartsOn time.Time
	EndsOn   time.Time
}

// Contains сообщает, попадает ли дата операции в период: starts ≤ date ≤ ends.
func (p Period) Contains(date time.Time) bool {
	d := Day(date)
	return !d.Before(Day(p.StartsOn)) && !d.After(Day(p.EndsOn))
}

// Snapshot — сверенный с банком баланс на конец спринта; якорь восстановления баланса (§2.1, §11).
// Дату конца периода снапшот не хранит — её несёт связанный Period в SnapshotAnchor.
type Snapshot struct {
	ID        int
	AccountID int
	PeriodID  int
	Balance   Money
}

// SnapshotAnchor — снапшот вместе с его периодом. (§2.2).
type SnapshotAnchor struct {
	Snapshot Snapshot
	Period   Period
}

// FlowKind — источник операции в объединяющих VIEW (all_inflows / all_outflows).
type FlowKind string

// Flow — обезличенная операция притока или оттока: только дата и сумма (общие проекции §2.3).
type Flow struct {
	ID     int
	Date   time.Time
	Amount Money
	Kind   FlowKind
}

// Goal — цель накопления.
type Goal struct {
	ID        int
	Name      string
	Target    Money
	CreatedAt time.Time
	Deadline  *time.Time
	ClosedAt  *time.Time
}

// Loan — выданный заём (я дал в долг): отток на сумму amount (§2.8).
type Loan struct {
	ID          int
	Date        time.Time
	Amount      Money
	Debtor      string
	Description *string
}

// BorrowedMoney — взятый долг (я взял в долг): приток, создающий обязательство owed (§2.8).
type BorrowedMoney struct {
	ID           int
	Date         time.Time
	Amount       Money
	Creditor     string
	MaturityDate *time.Time
	Description  *string
}

// Subscription — конфиг подписки: имя, сумма списания, период ISO-8601 (напр. "P1M").
// Сами списания фиксируются как SubscriptionPayment; пока все подписки absorb (решение S, §7).
type Subscription struct {
	ID          int
	Name        string
	Amount      Money
	Period      string
	Description string
}

// Tag — метка для трат; связь с тратами M:N через ExpenseTag (§ expense_tags).
type Tag struct {
	ID          int
	Name        string
	Description string
}

// ExpenseCategory — категория трат: код необходимости и политика переноса (C2, §6).
// Subcategories заполняются репозиторием при чтении справочника (формы ввода).
type ExpenseCategory struct {
	ID            int
	Name          string
	Necessity     int
	Carry         Carry
	Description   string
	Subcategories []ExpenseSubcategory
}

// ExpenseSubcategory — подкатегория трат; траты ссылаются именно на неё (§2.3).
type ExpenseSubcategory struct {
	ID          int
	CategoryID  int
	Name        string
	Description string
}

// OperationDirection — направление операции журнала: приток или отток.
type OperationDirection string

const (
	OperationIn  OperationDirection = "in"
	OperationOut OperationDirection = "out"
)

// Operation — строка журнала: операция из объединяющего VIEW all_operations
// с направлением и человекочитаемой меткой источника (подкатегория, цель, контрагент …).
type Operation struct {
	ID        int
	Date      time.Time
	Amount    Money
	Kind      FlowKind
	Direction OperationDirection
	Label     string
}
