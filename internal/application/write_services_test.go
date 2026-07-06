package application

import (
	"context"
	"errors"
	"testing"

	"telos/internal/domain"
)

func TestIncomeService(t *testing.T) {
	ctx := context.Background()

	t.Run("постоянный доход записывается", func(t *testing.T) {
		perm := &mockPermanentIncomeRepo{}
		svc := NewIncomeService(perm, &mockVariableIncomeRepo{})
		if _, err := svc.RecordPermanentIncome(ctx, domain.PermanentIncome{SubcategoryID: 2, Date: date(2026, 6, 15), Amount: rub(50000)}); err != nil {
			t.Fatal(err)
		}
		if perm.created.Amount != rub(50000) {
			t.Errorf("в репозиторий ушло %s, want 50000.00 ₽", perm.created.Amount)
		}
	})

	t.Run("переменный доход записывается", func(t *testing.T) {
		vari := &mockVariableIncomeRepo{}
		svc := NewIncomeService(&mockPermanentIncomeRepo{}, vari)
		if _, err := svc.RecordVariableIncome(ctx, domain.VariableIncome{SubcategoryID: 3, Date: date(2026, 6, 16), Amount: rub(1200)}); err != nil {
			t.Fatal(err)
		}
		if vari.created.Amount != rub(1200) {
			t.Errorf("в репозиторий ушло %s, want 1200.00 ₽", vari.created.Amount)
		}
	})

	t.Run("невалидный доход не доходит до репозитория", func(t *testing.T) {
		perm := &mockPermanentIncomeRepo{}
		svc := NewIncomeService(perm, &mockVariableIncomeRepo{})
		_, err := svc.RecordPermanentIncome(ctx, domain.PermanentIncome{SubcategoryID: 2, Date: date(2026, 6, 15), Amount: 0})
		if !errors.Is(err, domain.ErrNonPositiveAmount) {
			t.Errorf("got %v, want ErrNonPositiveAmount", err)
		}
		if perm.created.SubcategoryID != 0 {
			t.Error("при невалидной операции ничего не должно записываться")
		}
	})
}

func TestSubscriptionService(t *testing.T) {
	ctx := context.Background()

	t.Run("подписка создаётся", func(t *testing.T) {
		subs := &mockSubscriptionRepo{}
		svc := NewSubscriptionService(subs, &mockSubscriptionPaymentRepo{})
		if _, err := svc.CreateSubscription(ctx, domain.Subscription{Name: "Netflix", Amount: rub(999), Period: "P1M"}); err != nil {
			t.Fatal(err)
		}
		if subs.created.Name != "Netflix" {
			t.Errorf("подписка не записана: %+v", subs.created)
		}
	})

	t.Run("подписка без периода отвергается", func(t *testing.T) {
		subs := &mockSubscriptionRepo{}
		svc := NewSubscriptionService(subs, &mockSubscriptionPaymentRepo{})
		_, err := svc.CreateSubscription(ctx, domain.Subscription{Name: "Netflix", Amount: rub(999)})
		if !errors.Is(err, domain.ErrEmptyPeriod) {
			t.Errorf("got %v, want ErrEmptyPeriod", err)
		}
	})

	t.Run("списание записывается", func(t *testing.T) {
		pay := &mockSubscriptionPaymentRepo{}
		svc := NewSubscriptionService(&mockSubscriptionRepo{}, pay)
		if _, err := svc.RecordSubscriptionPayment(ctx, domain.SubscriptionPayment{SubscriptionID: 1, Date: date(2026, 6, 16), Amount: rub(999)}); err != nil {
			t.Fatal(err)
		}
		if pay.created.Amount != rub(999) {
			t.Errorf("списание не записано: %+v", pay.created)
		}
	})
}

func TestLoanService(t *testing.T) {
	ctx := context.Background()
	svc := NewLoanService(&mockLoanRepo{}, &mockBorrowedMoneyRepo{}, &mockLoanRepaymentRepo{}, &mockDebtRepaymentRepo{})

	t.Run("выданный заём создаётся", func(t *testing.T) {
		if _, err := svc.CreateLoan(ctx, domain.Loan{Date: date(2026, 6, 1), Amount: rub(10000), Debtor: "Петя"}); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("заём без должника отвергается", func(t *testing.T) {
		_, err := svc.CreateLoan(ctx, domain.Loan{Date: date(2026, 6, 1), Amount: rub(10000)})
		if !errors.Is(err, domain.ErrEmptyCounterparty) {
			t.Errorf("got %v, want ErrEmptyCounterparty", err)
		}
	})

	t.Run("взятый долг создаётся", func(t *testing.T) {
		if _, err := svc.CreateBorrowedMoney(ctx, domain.BorrowedMoney{Date: date(2026, 6, 1), Amount: rub(20000), Creditor: "банк"}); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("возврат займа записывается", func(t *testing.T) {
		if _, err := svc.RecordLoanRepayment(ctx, domain.LoanRepayment{LoanID: 1, Date: date(2026, 6, 20), Amount: rub(3000)}); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("возврат долга записывается", func(t *testing.T) {
		if _, err := svc.RecordDebtRepayment(ctx, domain.DebtRepayment{BorrowedMoneyID: 1, Date: date(2026, 6, 21), Amount: rub(7000)}); err != nil {
			t.Fatal(err)
		}
	})

	t.Run("невалидный возврат долга отвергается", func(t *testing.T) {
		_, err := svc.RecordDebtRepayment(ctx, domain.DebtRepayment{BorrowedMoneyID: 0, Date: date(2026, 6, 21), Amount: rub(7000)})
		if !errors.Is(err, domain.ErrInvalidReference) {
			t.Errorf("got %v, want ErrInvalidReference", err)
		}
	})
}

func TestTagService(t *testing.T) {
	ctx := context.Background()

	t.Run("тег создаётся", func(t *testing.T) {
		tags := &mockTagRepo{}
		svc := NewTagService(tags, &mockExpenseTagRepo{})
		if _, err := svc.CreateTag(ctx, domain.Tag{Name: "еда"}); err != nil {
			t.Fatal(err)
		}
		if tags.created.Name != "еда" {
			t.Errorf("тег не записан: %+v", tags.created)
		}
	})

	t.Run("тег без имени отвергается", func(t *testing.T) {
		svc := NewTagService(&mockTagRepo{}, &mockExpenseTagRepo{})
		if _, err := svc.CreateTag(ctx, domain.Tag{}); !errors.Is(err, domain.ErrEmptyName) {
			t.Errorf("got %v, want ErrEmptyName", err)
		}
	})

	t.Run("привязка к трате записывается", func(t *testing.T) {
		links := &mockExpenseTagRepo{}
		svc := NewTagService(&mockTagRepo{}, links)
		if _, err := svc.AttachTag(ctx, domain.ExpenseTag{ExpenseID: 1, TagID: 2}); err != nil {
			t.Fatal(err)
		}
		if links.attached.TagID != 2 {
			t.Errorf("привязка не записана: %+v", links.attached)
		}
	})

	t.Run("привязка без ссылок отвергается", func(t *testing.T) {
		links := &mockExpenseTagRepo{}
		svc := NewTagService(&mockTagRepo{}, links)
		_, err := svc.AttachTag(ctx, domain.ExpenseTag{ExpenseID: 1})
		if !errors.Is(err, domain.ErrInvalidReference) {
			t.Errorf("got %v, want ErrInvalidReference", err)
		}
		if links.attached.ExpenseID != 0 {
			t.Error("при невалидной привязке ничего не должно записываться")
		}
	})
}
