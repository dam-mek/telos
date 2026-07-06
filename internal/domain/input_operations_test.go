package domain

import (
	"errors"
	"testing"
)

func TestExpenseValidate(t *testing.T) {
	valid := Expense{SubcategoryID: 3, Date: date(2026, 6, 22), Amount: rub(1500)}
	if err := valid.Validate(); err != nil {
		t.Errorf("валидная трата: %v", err)
	}

	tests := []struct {
		name string
		e    Expense
		want error
	}{
		{"нулевая сумма", Expense{SubcategoryID: 3, Date: date(2026, 6, 22), Amount: 0}, ErrNonPositiveAmount},
		{"отрицательная сумма", Expense{SubcategoryID: 3, Date: date(2026, 6, 22), Amount: rub(-1)}, ErrNonPositiveAmount},
		{"нет подкатегории", Expense{Date: date(2026, 6, 22), Amount: rub(1500)}, ErrInvalidReference},
		{"нет даты", Expense{SubcategoryID: 3, Amount: rub(1500)}, ErrMissingDate},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if err := tt.e.Validate(); !errors.Is(err, tt.want) {
				t.Errorf("got %v, want %v", err, tt.want)
			}
		})
	}
}

func TestGoalContributionValidate(t *testing.T) {
	if err := (GoalContribution{GoalID: 1, Date: date(2026, 6, 22), Amount: rub(5000)}).Validate(); err != nil {
		t.Errorf("валидный взнос: %v", err)
	}
	if err := (GoalContribution{GoalID: 0, Date: date(2026, 6, 22), Amount: rub(5000)}).Validate(); !errors.Is(err, ErrInvalidReference) {
		t.Errorf("без цели → ErrInvalidReference, got %v", err)
	}
}

func TestGoalValidate(t *testing.T) {
	valid := Goal{Name: "MacBook", Target: rub(100000), CreatedAt: date(2026, 4, 3)}
	if err := valid.Validate(); err != nil {
		t.Errorf("валидная цель: %v", err)
	}
	if err := (Goal{Target: rub(100000), CreatedAt: date(2026, 4, 3)}).Validate(); !errors.Is(err, ErrEmptyName) {
		t.Errorf("без имени → ErrEmptyName, got %v", err)
	}
	if err := (Goal{Name: "X", Target: 0, CreatedAt: date(2026, 4, 3)}).Validate(); !errors.Is(err, ErrNonPositiveTarget) {
		t.Errorf("нулевая цель → ErrNonPositiveTarget, got %v", err)
	}
}

func TestOperationTxnValidate(t *testing.T) {
	// Все операции-транзакции валидируются через общий validateTxn: сумма>0, ссылка>0, дата задана.
	tests := []struct {
		name string
		err  error
		got  error
	}{
		{"постоянный доход — ок", nil, PermanentIncome{SubcategoryID: 2, Date: date(2026, 6, 15), Amount: rub(50000)}.Validate()},
		{"постоянный доход — нет суммы", ErrNonPositiveAmount, PermanentIncome{SubcategoryID: 2, Date: date(2026, 6, 15)}.Validate()},
		{"постоянный доход — нет подкатегории", ErrInvalidReference, PermanentIncome{Date: date(2026, 6, 15), Amount: rub(50000)}.Validate()},
		{"постоянный доход — нет даты", ErrMissingDate, PermanentIncome{SubcategoryID: 2, Amount: rub(50000)}.Validate()},
		{"переменный доход — ок", nil, VariableIncome{SubcategoryID: 3, Date: date(2026, 6, 16), Amount: rub(1200)}.Validate()},
		{"переменный доход — нет ссылки", ErrInvalidReference, VariableIncome{Date: date(2026, 6, 16), Amount: rub(1200)}.Validate()},
		{"списание подписки — ок", nil, SubscriptionPayment{SubscriptionID: 1, Date: date(2026, 6, 16), Amount: rub(999)}.Validate()},
		{"списание подписки — нет суммы", ErrNonPositiveAmount, SubscriptionPayment{SubscriptionID: 1, Date: date(2026, 6, 16)}.Validate()},
		{"возврат займа — ок", nil, LoanRepayment{LoanID: 4, Date: date(2026, 6, 20), Amount: rub(3000)}.Validate()},
		{"возврат займа — нет даты", ErrMissingDate, LoanRepayment{LoanID: 4, Amount: rub(3000)}.Validate()},
		{"возврат долга — ок", nil, DebtRepayment{BorrowedMoneyID: 5, Date: date(2026, 6, 21), Amount: rub(7000)}.Validate()},
		{"возврат долга — нет ссылки", ErrInvalidReference, DebtRepayment{Date: date(2026, 6, 21), Amount: rub(7000)}.Validate()},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if !errors.Is(tt.got, tt.err) {
				t.Errorf("got %v, want %v", tt.got, tt.err)
			}
		})
	}
}

func TestSubscriptionValidate(t *testing.T) {
	valid := Subscription{Name: "Netflix", Amount: rub(999), Period: "P1M"}
	if err := valid.Validate(); err != nil {
		t.Errorf("валидная подписка: %v", err)
	}
	if err := (Subscription{Amount: rub(999), Period: "P1M"}).Validate(); !errors.Is(err, ErrEmptyName) {
		t.Errorf("без имени → ErrEmptyName, got %v", err)
	}
	if err := (Subscription{Name: "X", Period: "P1M"}).Validate(); !errors.Is(err, ErrNonPositiveAmount) {
		t.Errorf("нулевая сумма → ErrNonPositiveAmount, got %v", err)
	}
	if err := (Subscription{Name: "X", Amount: rub(999)}).Validate(); !errors.Is(err, ErrEmptyPeriod) {
		t.Errorf("без периода → ErrEmptyPeriod, got %v", err)
	}
}

func TestTagValidate(t *testing.T) {
	if err := (Tag{Name: "еда"}).Validate(); err != nil {
		t.Errorf("валидный тег: %v", err)
	}
	if err := (Tag{}).Validate(); !errors.Is(err, ErrEmptyName) {
		t.Errorf("без имени → ErrEmptyName, got %v", err)
	}
}

func TestExpenseTagValidate(t *testing.T) {
	if err := (ExpenseTag{ExpenseID: 1, TagID: 2}).Validate(); err != nil {
		t.Errorf("валидная привязка: %v", err)
	}
	if err := (ExpenseTag{ExpenseID: 0, TagID: 2}).Validate(); !errors.Is(err, ErrInvalidReference) {
		t.Errorf("без траты → ErrInvalidReference, got %v", err)
	}
	if err := (ExpenseTag{ExpenseID: 1, TagID: 0}).Validate(); !errors.Is(err, ErrInvalidReference) {
		t.Errorf("без тега → ErrInvalidReference, got %v", err)
	}
}

func TestLoanValidate(t *testing.T) {
	valid := Loan{Date: date(2026, 6, 1), Amount: rub(10000), Debtor: "Петя"}
	if err := valid.Validate(); err != nil {
		t.Errorf("валидный заём: %v", err)
	}
	if err := (Loan{Amount: rub(10000), Debtor: "Петя"}).Validate(); !errors.Is(err, ErrMissingDate) {
		t.Errorf("без даты → ErrMissingDate, got %v", err)
	}
	if err := (Loan{Date: date(2026, 6, 1), Amount: rub(10000)}).Validate(); !errors.Is(err, ErrEmptyCounterparty) {
		t.Errorf("без должника → ErrEmptyCounterparty, got %v", err)
	}
}

func TestBorrowedMoneyValidate(t *testing.T) {
	valid := BorrowedMoney{Date: date(2026, 6, 1), Amount: rub(20000), Creditor: "банк"}
	if err := valid.Validate(); err != nil {
		t.Errorf("валидный долг: %v", err)
	}
	if err := (BorrowedMoney{Date: date(2026, 6, 1), Amount: rub(20000)}).Validate(); !errors.Is(err, ErrEmptyCounterparty) {
		t.Errorf("без кредитора → ErrEmptyCounterparty, got %v", err)
	}
	if err := (BorrowedMoney{Amount: rub(20000), Creditor: "банк"}).Validate(); !errors.Is(err, ErrMissingDate) {
		t.Errorf("без даты → ErrMissingDate, got %v", err)
	}
}

func TestCheckGoalAccumulation(t *testing.T) {
	target := rub(100000)
	if err := CheckGoalAccumulation(rub(50000), target); err != nil {
		t.Errorf("в пределах цели: %v", err)
	}
	if err := CheckGoalAccumulation(target, target); err != nil {
		t.Errorf("ровно цель допустима: %v", err)
	}
	if err := CheckGoalAccumulation(rub(100001), target); !errors.Is(err, ErrOverfundGoal) {
		t.Errorf("сверх цели → ErrOverfundGoal, got %v", err)
	}
	if err := CheckGoalAccumulation(rub(-1), target); !errors.Is(err, ErrNegativeAccumulation) {
		t.Errorf("отрицательное → ErrNegativeAccumulation, got %v", err)
	}
}
