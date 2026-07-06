package domain

import (
	"context"
	"time"
)

// Репозиторные интерфейсы (порты). Объявлены в domain, реализуются в infrastructure/repository,
// потребляются application. Зависимости направлены внутрь: domain не знает о pgx/SQL.

// AccountRepository — доступ к счетам.
type AccountRepository interface {
	Get(ctx context.Context, id int) (Account, error)
	List(ctx context.Context) ([]Account, error)
	Create(ctx context.Context, a Account) (Account, error)
}

// PeriodRepository — доступ к спринтам.
type PeriodRepository interface {
	Get(ctx context.Context, id int) (Period, error)
	// ByDate возвращает период, содержащий дату (starts ≤ date ≤ ends, §4.8).
	ByDate(ctx context.Context, date time.Time) (Period, error)
	List(ctx context.Context) ([]Period, error)
}

// SnapshotRepository — доступ к снапшотам баланса.
type SnapshotRepository interface {
	// ListByAccount возвращает все снапшоты счёта вместе с их периодами (JOIN, см. SnapshotAnchor).
	ListByAccount(ctx context.Context, accountID int) ([]SnapshotAnchor, error)
	// GetByAccountPeriod возвращает снапшот на пару (счёт, период); ErrNoSnapshot, если нет.
	GetByAccountPeriod(ctx context.Context, accountID, periodID int) (Snapshot, error)
	Create(ctx context.Context, s Snapshot) (Snapshot, error)
}

// FlowRepository — притоки и оттоки из объединяющих VIEW (all_inflows / all_outflows, §2.3).
type FlowRepository interface {
	Inflows(ctx context.Context, accountID int) ([]Flow, error)
	Outflows(ctx context.Context, accountID int) ([]Flow, error)
}

// AdequacyRepository собирает весь вход калькулятора достатка (баланс, нормы R_c, Q_нужн,
// подписки, цели, долги, факты трат) на дату asOf. Тяжёлые агрегаты (квантили percentile_disc,
// баланс) считаются SQL-ом; калькулятор остаётся чистым (§3–§6).
type AdequacyRepository interface {
	LoadAdequacyInput(ctx context.Context, accountID int, asOf time.Time) (AdequacyInput, error)
}

// CommitmentRepository собирает вход панели B: цели (s_g), долги (owed), дебиторку (out),
// подписки (τ_u), ожидаемые доходы — уже выведенные из журнала (§7).
type CommitmentRepository interface {
	LoadPanelBInput(ctx context.Context, accountID int, asOf time.Time) (PanelBInput, error)
}

// ExpenseRepository — траты: запись, чтение и правка/удаление (сценарий журнала §11).
type ExpenseRepository interface {
	Create(ctx context.Context, e Expense) (Expense, error)
	Get(ctx context.Context, id int) (Expense, error)
	Update(ctx context.Context, e Expense) (Expense, error)
	// Delete удаляет трату вместе со связями expense_tags; ErrNotFound, если записи нет.
	Delete(ctx context.Context, id int) error
}

// GoalContributionRepository — запись взносов в цели.
type GoalContributionRepository interface {
	Create(ctx context.Context, k GoalContribution) (GoalContribution, error)
}

// GoalRepository — цели: чтение (для инварианта s_g ≤ S_g) и создание.
type GoalRepository interface {
	Get(ctx context.Context, id int) (Goal, error)
	// Accumulated возвращает s_g = Σ взносов по цели (set_notation §3).
	Accumulated(ctx context.Context, goalID int) (Money, error)
	Create(ctx context.Context, g Goal) (Goal, error)
}

// PermanentIncomeRepository — запись фактических постоянных доходов.
type PermanentIncomeRepository interface {
	Create(ctx context.Context, i PermanentIncome) (PermanentIncome, error)
}

// VariableIncomeRepository — запись фактических переменных доходов.
type VariableIncomeRepository interface {
	Create(ctx context.Context, i VariableIncome) (VariableIncome, error)
}

// SubscriptionRepository — конфиги подписок.
type SubscriptionRepository interface {
	Create(ctx context.Context, s Subscription) (Subscription, error)
}

// SubscriptionPaymentRepository — фактические списания по подпискам.
type SubscriptionPaymentRepository interface {
	Create(ctx context.Context, p SubscriptionPayment) (SubscriptionPayment, error)
}

// LoanRepository — выданные займы (я дал в долг).
type LoanRepository interface {
	Create(ctx context.Context, l Loan) (Loan, error)
}

// BorrowedMoneyRepository — взятые долги (я взял в долг).
type BorrowedMoneyRepository interface {
	Create(ctx context.Context, b BorrowedMoney) (BorrowedMoney, error)
}

// LoanRepaymentRepository — возвраты выданных мной займов.
type LoanRepaymentRepository interface {
	Create(ctx context.Context, r LoanRepayment) (LoanRepayment, error)
}

// DebtRepaymentRepository — мои возвраты взятых долгов.
type DebtRepaymentRepository interface {
	Create(ctx context.Context, r DebtRepayment) (DebtRepayment, error)
}

// TagRepository — конфиги меток.
type TagRepository interface {
	Create(ctx context.Context, t Tag) (Tag, error)
	List(ctx context.Context) ([]Tag, error)
}

// ExpenseCategoryRepository — справочник категорий трат с вложенными подкатегориями (формы ввода).
type ExpenseCategoryRepository interface {
	List(ctx context.Context) ([]ExpenseCategory, error)
}

// OperationRepository — журнал: лента операций из VIEW all_operations, свежие сверху.
type OperationRepository interface {
	List(ctx context.Context, from, to time.Time, limit int) ([]Operation, error)
}

// ExpenseTagRepository — связи «трата ↔ метка» (M:N).
type ExpenseTagRepository interface {
	Attach(ctx context.Context, t ExpenseTag) (ExpenseTag, error)
}
