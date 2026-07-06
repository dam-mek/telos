package application

import (
	"context"
	"errors"
	"testing"

	"telos/internal/domain"
)

const acc = 1

func TestBalanceAsOf(t *testing.T) {
	ctx := context.Background()

	snaps := &mockSnapshotRepo{anchors: []domain.SnapshotAnchor{
		{Snapshot: domain.Snapshot{ID: 1, AccountID: acc, PeriodID: 1, Balance: rub(30000)}, Period: domain.Period{EndsOn: date(2026, 6, 11)}},
	}}
	flows := &mockFlowRepo{
		inflows: []domain.Flow{
			{ID: 9, Date: date(2026, 6, 5), Amount: rub(99999)},   // до якоря → исключить
			{ID: 10, Date: date(2026, 6, 15), Amount: rub(50000)}, // зарплата
		},
		outflows: []domain.Flow{
			{ID: 20, Date: date(2026, 6, 16), Amount: rub(5000)}, // трата
			{ID: 21, Date: date(2026, 6, 20), Amount: rub(8000)}, // взнос в цель
			{ID: 22, Date: date(2026, 6, 30), Amount: rub(1111)}, // после t → исключить
		},
	}
	svc := NewLedgerService(snaps, flows, &mockPeriodRepo{})

	// 30000 + 50000 − 5000 − 8000 = 67000
	got, err := svc.BalanceAsOf(ctx, acc, date(2026, 6, 25))
	if err != nil {
		t.Fatal(err)
	}
	if got != rub(67000) {
		t.Errorf("BalanceAsOf = %s, want 67000.00 ₽", got)
	}
}

func TestBalanceAsOf_NoSnapshot(t *testing.T) {
	svc := NewLedgerService(&mockSnapshotRepo{}, &mockFlowRepo{}, &mockPeriodRepo{})
	_, err := svc.BalanceAsOf(context.Background(), acc, date(2026, 6, 25))
	if !errors.Is(err, domain.ErrNoSnapshot) {
		t.Errorf("ожидали ErrNoSnapshot, получили %v", err)
	}
}

func TestBalanceAsOf_RepoError(t *testing.T) {
	boom := errors.New("db down")
	svc := NewLedgerService(&mockSnapshotRepo{err: boom}, &mockFlowRepo{}, &mockPeriodRepo{})
	_, err := svc.BalanceAsOf(context.Background(), acc, date(2026, 6, 25))
	if !errors.Is(err, boom) {
		t.Errorf("ошибка репозитория должна пробрасываться, получили %v", err)
	}
}

func TestReconcilePeriod(t *testing.T) {
	ctx := context.Background()
	periods := &mockPeriodRepo{periods: []domain.Period{
		{ID: 1, Number: 1, StartsOn: date(2026, 5, 29), EndsOn: date(2026, 6, 11)},
		{ID: 2, Number: 2, StartsOn: date(2026, 6, 12), EndsOn: date(2026, 6, 25)},
	}}
	flows := &mockFlowRepo{
		inflows:  []domain.Flow{{Date: date(2026, 6, 15), Amount: rub(50000)}},
		outflows: []domain.Flow{{Date: date(2026, 6, 16), Amount: rub(5000)}, {Date: date(2026, 6, 20), Amount: rub(8000)}},
	}
	// якорь — снапшот P1 (ends 06-11, баланс 30000); журнал P2 даёт 30000+50000−5000−8000 = 67000.

	t.Run("журнал сошёлся с банком", func(t *testing.T) {
		snaps := &mockSnapshotRepo{anchors: []domain.SnapshotAnchor{
			{Snapshot: domain.Snapshot{ID: 1, AccountID: acc, PeriodID: 1, Balance: rub(30000)}, Period: domain.Period{EndsOn: date(2026, 6, 11)}},
			{Snapshot: domain.Snapshot{ID: 2, AccountID: acc, PeriodID: 2, Balance: rub(67000)}, Period: domain.Period{EndsOn: date(2026, 6, 25)}},
		}}
		svc := NewLedgerService(snaps, flows, periods)
		r, err := svc.ReconcilePeriod(ctx, acc, 2)
		if err != nil {
			t.Fatal(err)
		}
		if !r.OK() {
			t.Errorf("ожидали сходимость, diff=%s restored=%s confirmed=%s", r.Diff, r.Restored, r.Confirmed)
		}
	})

	t.Run("забытая трата 500 ловится сверкой", func(t *testing.T) {
		snaps := &mockSnapshotRepo{anchors: []domain.SnapshotAnchor{
			{Snapshot: domain.Snapshot{ID: 1, AccountID: acc, PeriodID: 1, Balance: rub(30000)}, Period: domain.Period{EndsOn: date(2026, 6, 11)}},
			{Snapshot: domain.Snapshot{ID: 2, AccountID: acc, PeriodID: 2, Balance: rub(66500)}, Period: domain.Period{EndsOn: date(2026, 6, 25)}}, // банк меньше
		}}
		svc := NewLedgerService(snaps, flows, periods)
		r, err := svc.ReconcilePeriod(ctx, acc, 2)
		if err != nil {
			t.Fatal(err)
		}
		if r.OK() {
			t.Error("сверка должна была поймать расхождение")
		}
		if r.Diff != rub(-500) {
			t.Errorf("diff = %s, want -500.00 ₽ (размер пропуска)", r.Diff)
		}
	})

	t.Run("базовый период без предыдущего снапшота", func(t *testing.T) {
		snaps := &mockSnapshotRepo{anchors: []domain.SnapshotAnchor{
			{Snapshot: domain.Snapshot{ID: 1, AccountID: acc, PeriodID: 1, Balance: rub(30000)}, Period: domain.Period{EndsOn: date(2026, 6, 11)}},
		}}
		svc := NewLedgerService(snaps, flows, periods)
		r, err := svc.ReconcilePeriod(ctx, acc, 1)
		if err != nil {
			t.Fatal(err)
		}
		if r.HasAnchor {
			t.Error("у базового периода не должно быть якоря для сверки")
		}
	})
}

func TestTakeSnapshot(t *testing.T) {
	ctx := context.Background()
	periods := &mockPeriodRepo{periods: []domain.Period{
		{ID: 1, Number: 1, StartsOn: date(2026, 5, 29), EndsOn: date(2026, 6, 11)},
		{ID: 2, Number: 2, StartsOn: date(2026, 6, 12), EndsOn: date(2026, 6, 25)},
	}}
	flows := &mockFlowRepo{
		inflows:  []domain.Flow{{Date: date(2026, 6, 15), Amount: rub(50000)}},
		outflows: []domain.Flow{{Date: date(2026, 6, 16), Amount: rub(5000)}, {Date: date(2026, 6, 20), Amount: rub(8000)}},
	}
	// якорь P1 = 30000; журнал P2 даёт 30000+50000−5000−8000 = 67000.
	snaps := &mockSnapshotRepo{anchors: []domain.SnapshotAnchor{
		{Snapshot: domain.Snapshot{ID: 1, AccountID: acc, PeriodID: 1, Balance: rub(30000)}, Period: domain.Period{EndsOn: date(2026, 6, 11)}},
	}}
	svc := NewLedgerService(snaps, flows, periods)

	snap, recon, err := svc.TakeSnapshot(ctx, acc, 2, rub(67000))
	if err != nil {
		t.Fatal(err)
	}
	if !recon.OK() {
		t.Errorf("ожидали сходимость при снятии, diff=%s", recon.Diff)
	}
	if snap.Balance != rub(67000) || snap.PeriodID != 2 {
		t.Errorf("снапшот сохранён неверно: %+v", snap)
	}
	if len(snaps.anchors) != 2 {
		t.Errorf("снапшот не добавлен в репозиторий: %d записей", len(snaps.anchors))
	}
}
