package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"telos/internal/domain"
)

func TestRecordExpense(t *testing.T) {
	exp := &mockExpenseRepo{}
	svc := NewOperationsService(exp, &mockGoalContributionRepo{}, &mockGoalRepo{}, &mockOperationRepo{})

	t.Run("валидная трата записывается", func(t *testing.T) {
		_, err := svc.RecordExpense(context.Background(), domain.Expense{
			SubcategoryID: 3, Date: date(2026, 6, 22), Amount: rub(1500),
		})
		if err != nil {
			t.Fatal(err)
		}
		if exp.created.Amount != rub(1500) {
			t.Errorf("в репозиторий ушло %s, want 1500.00 ₽", exp.created.Amount)
		}
	})

	t.Run("невалидная не доходит до репозитория", func(t *testing.T) {
		_, err := svc.RecordExpense(context.Background(), domain.Expense{SubcategoryID: 3, Date: date(2026, 6, 22), Amount: 0})
		if !errors.Is(err, domain.ErrNonPositiveAmount) {
			t.Errorf("got %v, want ErrNonPositiveAmount", err)
		}
	})
}

func TestRecordGoalContribution_Invariant(t *testing.T) {
	ctx := context.Background()

	t.Run("в пределах цели — ок", func(t *testing.T) {
		goals := &mockGoalRepo{goal: domain.Goal{Target: rub(100000)}, accumulated: rub(20000)}
		contrib := &mockGoalContributionRepo{}
		svc := NewOperationsService(&mockExpenseRepo{}, contrib, goals, &mockOperationRepo{})
		_, err := svc.RecordGoalContribution(ctx, domain.GoalContribution{GoalID: 1, Date: date(2026, 6, 22), Amount: rub(5000)})
		if err != nil {
			t.Fatal(err)
		}
		if contrib.created.Amount != rub(5000) {
			t.Errorf("взнос не записан: %+v", contrib.created)
		}
	})

	t.Run("перекоп цели отвергается (s_g ≤ S_g)", func(t *testing.T) {
		goals := &mockGoalRepo{goal: domain.Goal{Target: rub(100000)}, accumulated: rub(98000)}
		contrib := &mockGoalContributionRepo{}
		svc := NewOperationsService(&mockExpenseRepo{}, contrib, goals, &mockOperationRepo{})
		// 98000 + 5000 = 103000 > 100000
		_, err := svc.RecordGoalContribution(ctx, domain.GoalContribution{GoalID: 1, Date: date(2026, 6, 22), Amount: rub(5000)})
		if !errors.Is(err, domain.ErrOverfundGoal) {
			t.Errorf("got %v, want ErrOverfundGoal", err)
		}
		if contrib.created.Amount != 0 {
			t.Error("при перекопе ничего не должно записываться")
		}
	})

	t.Run("невалидный взнос", func(t *testing.T) {
		svc := NewOperationsService(&mockExpenseRepo{}, &mockGoalContributionRepo{}, &mockGoalRepo{}, &mockOperationRepo{})
		_, err := svc.RecordGoalContribution(ctx, domain.GoalContribution{GoalID: 0, Date: date(2026, 6, 22), Amount: rub(5000)})
		if !errors.Is(err, domain.ErrInvalidReference) {
			t.Errorf("got %v, want ErrInvalidReference", err)
		}
	})
}

func TestCreateGoal(t *testing.T) {
	svc := NewOperationsService(&mockExpenseRepo{}, &mockGoalContributionRepo{}, &mockGoalRepo{}, &mockOperationRepo{})
	if _, err := svc.CreateGoal(context.Background(), domain.Goal{Name: "MacBook", Target: rub(100000), CreatedAt: date(2026, 4, 3)}); err != nil {
		t.Fatal(err)
	}
	if _, err := svc.CreateGoal(context.Background(), domain.Goal{Target: rub(100000), CreatedAt: date(2026, 4, 3)}); !errors.Is(err, domain.ErrEmptyName) {
		t.Errorf("got %v, want ErrEmptyName", err)
	}
}

func TestUpdateExpense(t *testing.T) {
	ctx := context.Background()

	t.Run("патч меняет только заданные поля", func(t *testing.T) {
		exp := &mockExpenseRepo{stored: domain.Expense{
			ID: 5, SubcategoryID: 3, Date: date(2026, 6, 22), Amount: rub(1500), Description: "обед",
		}}
		svc := NewOperationsService(exp, &mockGoalContributionRepo{}, &mockGoalRepo{}, &mockOperationRepo{})
		amount := rub(300)
		got, err := svc.UpdateExpense(ctx, 5, ExpensePatch{Amount: &amount})
		if err != nil {
			t.Fatal(err)
		}
		if got.Amount != rub(300) {
			t.Errorf("Amount = %s, want 300.00 ₽", got.Amount)
		}
		if got.SubcategoryID != 3 || got.Description != "обед" {
			t.Errorf("нетронутые поля изменились: %+v", got)
		}
	})

	t.Run("невалидный патч отвергается до записи", func(t *testing.T) {
		exp := &mockExpenseRepo{stored: domain.Expense{ID: 5, SubcategoryID: 3, Date: date(2026, 6, 22), Amount: rub(1500)}}
		svc := NewOperationsService(exp, &mockGoalContributionRepo{}, &mockGoalRepo{}, &mockOperationRepo{})
		bad := domain.Money(0)
		if _, err := svc.UpdateExpense(ctx, 5, ExpensePatch{Amount: &bad}); !errors.Is(err, domain.ErrNonPositiveAmount) {
			t.Errorf("got %v, want ErrNonPositiveAmount", err)
		}
	})

	t.Run("несуществующая трата — ErrNotFound", func(t *testing.T) {
		exp := &mockExpenseRepo{getErr: domain.ErrNotFound}
		svc := NewOperationsService(exp, &mockGoalContributionRepo{}, &mockGoalRepo{}, &mockOperationRepo{})
		if _, err := svc.UpdateExpense(ctx, 99, ExpensePatch{}); !errors.Is(err, domain.ErrNotFound) {
			t.Errorf("got %v, want ErrNotFound", err)
		}
	})
}

func TestListOperations_Defaults(t *testing.T) {
	ops := &mockOperationRepo{}
	svc := NewOperationsService(&mockExpenseRepo{}, &mockGoalContributionRepo{}, &mockGoalRepo{}, ops)
	if _, err := svc.ListOperations(context.Background(), time.Time{}, time.Time{}, 0); err != nil {
		t.Fatal(err)
	}
	if ops.from.IsZero() || ops.to.IsZero() {
		t.Error("нулевые границы должны расширяться до «всей истории»")
	}
	if ops.limit != 50 {
		t.Errorf("limit по умолчанию %d, want 50", ops.limit)
	}
}
