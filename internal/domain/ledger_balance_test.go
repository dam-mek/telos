package domain

import (
	"errors"
	"testing"
)

func TestFilterFlows_HalfOpenInterval(t *testing.T) {
	flows := []Flow{
		{ID: 1, Date: date(2026, 6, 11), Amount: rub(100)}, // == after → исключить
		{ID: 2, Date: date(2026, 6, 12), Amount: rub(200)}, // в интервале
		{ID: 3, Date: date(2026, 6, 25), Amount: rub(300)}, // == until → включить
		{ID: 4, Date: date(2026, 6, 26), Amount: rub(400)}, // > until → исключить
	}
	got := FilterFlows(flows, date(2026, 6, 11), date(2026, 6, 25))
	if len(got) != 2 {
		t.Fatalf("ожидали 2 операции в (after, until], получили %d", len(got))
	}
	if got[0].ID != 2 || got[1].ID != 3 {
		t.Errorf("отфильтрованы не те операции: %+v", got)
	}
}

func TestRestoreBalance(t *testing.T) {
	opening := rub(30000)
	inflows := []Flow{{Amount: rub(50000)}}
	outflows := []Flow{{Amount: rub(5000)}, {Amount: rub(8000)}}
	// 30000 + 50000 − 5000 − 8000 = 67000
	if got := RestoreBalance(opening, inflows, outflows); got != rub(67000) {
		t.Errorf("RestoreBalance = %s, want 67000.00 ₽", got)
	}
}

func TestLatestSnapshotAsOf(t *testing.T) {
	snaps := []SnapshotAnchor{
		{Snapshot: Snapshot{ID: 1, Balance: rub(10000)}, Period: Period{EndsOn: date(2026, 5, 28)}},
		{Snapshot: Snapshot{ID: 2, Balance: rub(30000)}, Period: Period{EndsOn: date(2026, 6, 11)}},
		{Snapshot: Snapshot{ID: 3, Balance: rub(67000)}, Period: Period{EndsOn: date(2026, 6, 25)}},
	}

	t.Run("выбирает последний не позже t", func(t *testing.T) {
		got, err := LatestSnapshotAsOf(snaps, date(2026, 6, 20))
		if err != nil {
			t.Fatal(err)
		}
		if got.Snapshot.ID != 2 {
			t.Errorf("выбран снапшот %d, ожидали 2", got.Snapshot.ID)
		}
	})

	t.Run("граница ends == t включается", func(t *testing.T) {
		got, err := LatestSnapshotAsOf(snaps, date(2026, 6, 25))
		if err != nil {
			t.Fatal(err)
		}
		if got.Snapshot.ID != 3 {
			t.Errorf("выбран снапшот %d, ожидали 3", got.Snapshot.ID)
		}
	})

	t.Run("нет снапшота до t → ErrNoSnapshot", func(t *testing.T) {
		_, err := LatestSnapshotAsOf(snaps, date(2026, 5, 1))
		if !errors.Is(err, ErrNoSnapshot) {
			t.Errorf("ожидали ErrNoSnapshot, получили %v", err)
		}
	})
}

func TestLatestSnapshotBefore(t *testing.T) {
	snaps := []SnapshotAnchor{
		{Snapshot: Snapshot{ID: 1, Balance: rub(30000)}, Period: Period{EndsOn: date(2026, 6, 11)}},
		{Snapshot: Snapshot{ID: 2, Balance: rub(67000)}, Period: Period{EndsOn: date(2026, 6, 25)}},
	}
	// якорь для периода, начинающегося 2026-06-12 — это снапшот с ends < 2026-06-12
	got, err := LatestSnapshotBefore(snaps, date(2026, 6, 12))
	if err != nil {
		t.Fatal(err)
	}
	if got.Snapshot.ID != 1 {
		t.Errorf("выбран якорь %d, ожидали 1", got.Snapshot.ID)
	}

	if _, err := LatestSnapshotBefore(snaps, date(2026, 6, 1)); !errors.Is(err, ErrNoSnapshot) {
		t.Errorf("ожидали ErrNoSnapshot для базового периода, получили %v", err)
	}
}

func TestReconcile(t *testing.T) {
	t.Run("сошлось", func(t *testing.T) {
		r := Reconcile(rub(67000), rub(67000))
		if !r.OK() {
			t.Errorf("ожидали OK, diff=%s", r.Diff)
		}
	})
	t.Run("забытая трата 500", func(t *testing.T) {
		r := Reconcile(rub(67000), rub(66500))
		if r.OK() {
			t.Error("ожидали расхождение")
		}
		if r.Diff != rub(-500) {
			t.Errorf("diff = %s, want -500.00 ₽", r.Diff)
		}
	})
}
