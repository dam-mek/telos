package application

import (
	"context"
	"errors"
	"math"
	"testing"

	"telos/internal/domain"
)

func TestDashboardService(t *testing.T) {
	// Вход из §9, отдаётся через замоканный репозиторий (БД не нужна).
	repo := &mockAdequacyRepo{input: domain.AdequacyInput{
		Balance:       rub(37000),
		T0:            date(2026, 6, 16),
		SprintEnd:     date(2026, 6, 25),
		RemainingDays: 10,
		SprintDays:    14,
		Eta:           10.0 / 14.0,
		QNeed:         rub(18200),
		Subscriptions: []domain.SubscriptionDue{
			{Amount: rub(399), NextDue: date(2026, 6, 18)},
			{Amount: rub(300), NextDue: date(2026, 6, 24)},
		},
		Goals:       []domain.GoalPaceInput{{Target: rub(100000), Accumulated: rub(20000), Deadline: date(2026, 9, 20)}},
		FreeNormSum: rub(18000),
		Categories: []domain.CategoryInput{
			{Name: "Кафе", RC: rub(5000), Spent: rub(2500), Carry: domain.CarryReset},
		},
	}}
	svc := NewDashboardService(repo)

	c, a, err := svc.Dashboard(context.Background(), acc, date(2026, 6, 16))
	if err != nil {
		t.Fatal(err)
	}
	if c.FreePool != rub(15137.73) { // точно до копейки (§9 округляет до 15138 ₽)
		t.Errorf("A_своб = %s, want 15137.73 ₽", c.FreePool)
	}
	if math.Abs(c.Rho-1.1774) > 1e-3 {
		t.Errorf("ρ = %v, want ≈1.177", c.Rho)
	}
	if len(a.Categories) != 1 || a.Categories[0].DailyAllowance != rub(338.69) {
		t.Errorf("панель A: Кафе можно/день = %v, want 338.69 ₽", a.Categories)
	}
}

func TestDashboardService_RepoError(t *testing.T) {
	boom := errors.New("db down")
	svc := NewDashboardService(&mockAdequacyRepo{err: boom})
	if _, _, err := svc.Dashboard(context.Background(), acc, date(2026, 6, 16)); !errors.Is(err, boom) {
		t.Errorf("ошибка репозитория должна пробрасываться, got %v", err)
	}
}
