package domain

import (
	"testing"
	"time"
)

func TestProtectedNecessary(t *testing.T) {
	// F_нужн = 18200 · (10/14) = 13000
	if got := ProtectedNecessary(rub(18200), 10.0/14.0); got != rub(13000) {
		t.Errorf("F_нужн = %s, want 13000.00 ₽", got)
	}
}

func TestSprintsUntil(t *testing.T) {
	t0 := date(2026, 6, 16)
	cases := []struct {
		name     string
		deadline time.Time
		want     int
	}{
		{"96 дней / 14 → 7", date(2026, 9, 20), 7},
		{"ровно 14 → 1", date(2026, 6, 30), 1},
		{"15 → 2", date(2026, 7, 1), 2},
		{"в прошлом → 1", date(2026, 6, 1), 1},
		{"сегодня → 1", t0, 1},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := SprintsUntil(c.deadline, t0, 14); got != c.want {
				t.Errorf("SprintsUntil = %d, want %d", got, c.want)
			}
		})
	}
}

func TestProtectedSubscriptions(t *testing.T) {
	t0 := date(2026, 6, 16)
	end := date(2026, 6, 25)
	subs := []SubscriptionDue{
		{Amount: rub(399), NextDue: date(2026, 6, 18)}, // в горизонте
		{Amount: rub(300), NextDue: date(2026, 6, 24)}, // в горизонте
		{Amount: rub(999), NextDue: date(2026, 7, 2)},  // за горизонтом → не считаем
		{Amount: rub(111), NextDue: date(2026, 6, 16)}, // == t0 → не считаем (полуинтервал)
	}
	if got := ProtectedSubscriptions(subs, t0, end); got != rub(699) {
		t.Errorf("F_подп = %s, want 699.00 ₽", got)
	}
}

func TestProtectedGoals(t *testing.T) {
	t0 := date(2026, 6, 16)
	goals := []GoalPaceInput{
		{Target: rub(100000), Accumulated: rub(20000), Deadline: date(2026, 9, 20)}, // k=7
	}
	// темп = 80000/7 = 11428.57; F_цели = 11428.57 · 10/14 = 8163.27 (точно до копейки;
	// в манифесте §9 округлено до 8163 ₽)
	if got := ProtectedGoals(goals, t0, 14, 10.0/14.0); got != rub(8163.27) {
		t.Errorf("F_цели = %s, want 8163.27 ₽", got)
	}
}

func TestProtectedGoals_OverfundedSkipped(t *testing.T) {
	t0 := date(2026, 6, 16)
	goals := []GoalPaceInput{
		{Target: rub(10000), Accumulated: rub(12000), Deadline: date(2026, 9, 20)}, // перевыполнено → 0
		{Target: rub(10000), Accumulated: rub(10000), Deadline: date(2026, 9, 20)}, // ровно → 0
	}
	if got := ProtectedGoals(goals, t0, 14, 1.0); got != 0 {
		t.Errorf("сверх цели не копим: F_цели = %s, want 0", got)
	}
}

func TestProtectedDebts(t *testing.T) {
	t0 := date(2026, 6, 16)
	debts := []DebtPaceInput{
		{Owed: rub(14000), Maturity: date(2026, 8, 11)}, // 56 дней → k=4 → темп 3500; ·1 = 3500
	}
	if got := ProtectedDebts(debts, t0, 14, 1.0); got != rub(3500) {
		t.Errorf("F_долг = %s, want 3500.00 ₽", got)
	}
	if got := ProtectedDebts(nil, t0, 14, 1.0); got != 0 {
		t.Errorf("нет долгов → 0, got %s", got)
	}
}
