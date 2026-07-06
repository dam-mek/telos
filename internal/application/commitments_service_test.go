package application

import (
	"context"
	"errors"
	"testing"

	"telos/internal/domain"
)

func TestCommitmentsService(t *testing.T) {
	repo := &mockCommitmentRepo{input: domain.PanelBInput{
		T0:           date(2026, 6, 25),
		SprintDays:   14,
		ReminderDays: 3,
		Goals: []domain.GoalBInput{
			{Name: "Непредвиденное", Target: rub(109200), Accumulated: rub(50000), Deadline: nil},
		},
		Subscriptions: []domain.SubscriptionBInput{
			{Name: "Яндекс Плюс", Amount: rub(399), NextDue: date(2026, 6, 27)},
		},
	}}
	svc := NewCommitmentsService(repo)

	b, err := svc.PanelB(context.Background(), acc, date(2026, 6, 25))
	if err != nil {
		t.Fatal(err)
	}
	if len(b.Goals) != 1 || b.Goals[0].Status != domain.StatusYellow {
		t.Errorf("подушка должна быть 🟡 (50000 < 109200): %+v", b.Goals)
	}
	if len(b.Subscriptions) != 1 || !b.Subscriptions[0].Remind {
		t.Errorf("подписка через 2 дня должна напоминать: %+v", b.Subscriptions)
	}
}

func TestCommitmentsService_RepoError(t *testing.T) {
	boom := errors.New("db down")
	svc := NewCommitmentsService(&mockCommitmentRepo{err: boom})
	if _, err := svc.PanelB(context.Background(), acc, date(2026, 6, 25)); !errors.Is(err, boom) {
		t.Errorf("ошибка репозитория должна пробрасываться, got %v", err)
	}
}
