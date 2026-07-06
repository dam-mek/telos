package domain

import "time"

// Сущности ввода (write-path) и их доменная валидация.
// Сумма всегда строго положительна (манифест §2.3); направление задаётся типом операции.

// Expense — трата, ссылается на подкатегорию расхода (§2.3).
// ID заполняется БД при создании; нужен клиентам для привязки тегов и правки из журнала.
type Expense struct {
	ID            int
	SubcategoryID int
	Date          time.Time
	Amount        Money
	Description   string
}

func (e Expense) Validate() error {
	if e.Amount <= 0 {
		return ErrNonPositiveAmount
	}
	if e.SubcategoryID <= 0 {
		return ErrInvalidReference
	}
	if e.Date.IsZero() {
		return ErrMissingDate
	}
	return nil
}

// GoalContribution — взнос в цель (отток); накоплено s_g = Σ взносов (§2.6).
type GoalContribution struct {
	GoalID      int
	Date        time.Time
	Amount      Money
	Description string
}

func (k GoalContribution) Validate() error {
	if k.Amount <= 0 {
		return ErrNonPositiveAmount
	}
	if k.GoalID <= 0 {
		return ErrInvalidReference
	}
	if k.Date.IsZero() {
		return ErrMissingDate
	}
	return nil
}

// Validate проверяет конфиг цели перед созданием.
func (g Goal) Validate() error {
	if g.Name == "" {
		return ErrEmptyName
	}
	if g.Target <= 0 {
		return ErrNonPositiveTarget
	}
	if g.CreatedAt.IsZero() {
		return ErrMissingDate
	}
	return nil
}

// CheckGoalAccumulation проверяет инвариант целостности §11: 0 ≤ s_g ≤ S_g.
// Накопленное не может быть отрицательным и не может превышать целевую сумму.
func CheckGoalAccumulation(accumulated, target Money) error {
	if accumulated < 0 {
		return ErrNegativeAccumulation
	}
	if accumulated > target {
		return ErrOverfundGoal
	}
	return nil
}

// validateTxn — общая валидация операции-транзакции (приток/отток, ссылающийся на родителя):
// сумма строго положительна (§2.3), ссылка задана, дата указана.
func validateTxn(refID int, amount Money, d time.Time) error {
	if amount <= 0 {
		return ErrNonPositiveAmount
	}
	if refID <= 0 {
		return ErrInvalidReference
	}
	if d.IsZero() {
		return ErrMissingDate
	}
	return nil
}

// PermanentIncome — фактическое поступление постоянного дохода (приток, §2.4).
type PermanentIncome struct {
	SubcategoryID int
	Date          time.Time
	Amount        Money
	Description   string
}

func (i PermanentIncome) Validate() error { return validateTxn(i.SubcategoryID, i.Amount, i.Date) }

// VariableIncome — фактическое поступление переменного дохода (приток, §2.4).
type VariableIncome struct {
	SubcategoryID int
	Date          time.Time
	Amount        Money
	Description   string
}

func (i VariableIncome) Validate() error { return validateTxn(i.SubcategoryID, i.Amount, i.Date) }

// SubscriptionPayment — фактическое списание по подписке (отток, §7).
type SubscriptionPayment struct {
	SubscriptionID int
	Date           time.Time
	Amount         Money
}

func (p SubscriptionPayment) Validate() error { return validateTxn(p.SubscriptionID, p.Amount, p.Date) }

// LoanRepayment — возврат мне выданного займа (приток, гасит дебиторку out, §2.8).
type LoanRepayment struct {
	LoanID int
	Date   time.Time
	Amount Money
}

func (r LoanRepayment) Validate() error { return validateTxn(r.LoanID, r.Amount, r.Date) }

// DebtRepayment — мой возврат взятого долга (отток, гасит обязательство owed, §2.8).
type DebtRepayment struct {
	BorrowedMoneyID int
	Date            time.Time
	Amount          Money
}

func (r DebtRepayment) Validate() error { return validateTxn(r.BorrowedMoneyID, r.Amount, r.Date) }

// ExpenseTag — связь «трата ↔ метка» (M:N, § expense_tags).
type ExpenseTag struct {
	ExpenseID int
	TagID     int
}

func (t ExpenseTag) Validate() error {
	if t.ExpenseID <= 0 || t.TagID <= 0 {
		return ErrInvalidReference
	}
	return nil
}

// Validate проверяет конфиг подписки перед созданием.
func (s Subscription) Validate() error {
	if s.Name == "" {
		return ErrEmptyName
	}
	if s.Amount <= 0 {
		return ErrNonPositiveAmount
	}
	if s.Period == "" {
		return ErrEmptyPeriod
	}
	if _, _, _, err := parseISOPeriod(s.Period); err != nil {
		return ErrInvalidPeriod
	}
	return nil
}

// Validate проверяет конфиг тега перед созданием.
func (t Tag) Validate() error {
	if t.Name == "" {
		return ErrEmptyName
	}
	return nil
}

// Validate проверяет выданный заём (я дал в долг, §2.8).
func (l Loan) Validate() error {
	if l.Amount <= 0 {
		return ErrNonPositiveAmount
	}
	if l.Date.IsZero() {
		return ErrMissingDate
	}
	if l.Debtor == "" {
		return ErrEmptyCounterparty
	}
	return nil
}

// Validate проверяет взятый долг (я взял в долг, §2.8).
func (b BorrowedMoney) Validate() error {
	if b.Amount <= 0 {
		return ErrNonPositiveAmount
	}
	if b.Date.IsZero() {
		return ErrMissingDate
	}
	if b.Creditor == "" {
		return ErrEmptyCounterparty
	}
	return nil
}
