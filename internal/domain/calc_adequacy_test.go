package domain

import (
	"math"
	"testing"
)

func TestFreePoolAndAdequacy(t *testing.T) {
	// §9: 37000 − 13000 − 699 − 8163 − 0 = 15138
	free := FreePool(rub(37000), rub(13000), rub(699), rub(8163), 0)
	if free != rub(15138) {
		t.Fatalf("A_своб = %s, want 15138.00 ₽", free)
	}
	// R_норма = (10/14) · 18000 = 12857.14 (точно; в §9 округлено до 12857 ₽)
	norm := NormBudget(rub(18000), 10.0/14.0)
	if norm != rub(12857.14) {
		t.Fatalf("R_норма = %s, want 12857.14 ₽", norm)
	}
	// ρ = 15138 / 12857 ≈ 1.18
	if rho := Adequacy(free, norm); math.Abs(rho-1.1774) > 1e-3 {
		t.Errorf("ρ = %v, want ≈1.177", rho)
	}
}

func TestAdequacy_ZeroNorm(t *testing.T) {
	if got := Adequacy(rub(100), 0); got != 0 {
		t.Errorf("при нулевой норме ρ = %v, want 0", got)
	}
}

func TestRolloverBudget(t *testing.T) {
	rho := 1.0
	t.Run("reset не переносит", func(t *testing.T) {
		if got := RolloverBudget(rho, rub(5000), CarryReset, rub(6000), rub(2000)); got != rub(5000) {
			t.Errorf("reset = %s, want 5000.00 ₽", got)
		}
	})
	t.Run("rollover прибавляет недотраченное", func(t *testing.T) {
		// 5000 + max(0, 6000−2000) = 9000
		if got := RolloverBudget(rho, rub(5000), CarryRollover, rub(6000), rub(2000)); got != rub(9000) {
			t.Errorf("rollover = %s, want 9000.00 ₽", got)
		}
	})
	t.Run("rollover не отнимает при перерасходе", func(t *testing.T) {
		// перерасход прошлого периода не уменьшает новый бюджет
		if got := RolloverBudget(rho, rub(5000), CarryRollover, rub(6000), rub(8000)); got != rub(5000) {
			t.Errorf("rollover при перерасходе = %s, want 5000.00 ₽", got)
		}
	})
}

// TestComputeDashboard_Manifest9 — полная репликация числового примера манифеста §9.
func TestComputeDashboard_Manifest9(t *testing.T) {
	in := AdequacyInput{
		Balance:       rub(37000),
		T0:            date(2026, 6, 16),
		SprintEnd:     date(2026, 6, 25),
		RemainingDays: 10, // H
		SprintDays:    14, // L
		Eta:           10.0 / 14.0,
		QNeed:         rub(18200),
		Subscriptions: []SubscriptionDue{
			{Amount: rub(399), NextDue: date(2026, 6, 18)},
			{Amount: rub(300), NextDue: date(2026, 6, 24)},
		},
		Goals: []GoalPaceInput{
			{Target: rub(100000), Accumulated: rub(20000), Deadline: date(2026, 9, 20)},
		},
		Debts:           nil,
		FreeNormSum:     rub(18000), // Транспорт+Развлечения+Кафе+Прочее = 4000+6000+5000+3000
		AvgDailyOutflow: rub(2600),
		Categories: []CategoryInput{
			{Name: "Транспорт", RC: rub(4000), Spent: rub(1500), Carry: CarryReset},
			{Name: "Развлечения", RC: rub(6000), Spent: rub(2000), Carry: CarryRollover},
			{Name: "Кафе", RC: rub(5000), Spent: rub(2500), Carry: CarryReset},
			{Name: "Прочее", RC: rub(3000), Spent: rub(500), Carry: CarryReset},
		},
	}

	c, a := ComputeDashboard(in)

	// Панель C. Значения точны до копейки; в манифесте §9 те же числа округлены до целых рублей
	// (A_своб 15138, профицит 2281) — здесь сохраняем копеечную точность.
	if c.FreePool != rub(15137.73) {
		t.Errorf("A_своб = %s, want 15137.73 ₽", c.FreePool)
	}
	if math.Abs(c.Rho-1.1774) > 1e-3 {
		t.Errorf("ρ = %v, want ≈1.177", c.Rho)
	}
	if c.Surplus != rub(2280.59) { // 15137.73 − 12857.14
		t.Errorf("профицит = %s, want 2280.59 ₽", c.Surplus)
	}
	if math.Abs(c.AoMDays-14.23) > 0.1 { // 37000/2600
		t.Errorf("AoM = %v дней, want ≈14.2", c.AoMDays)
	}

	// Панель A — бюджеты и дневные лимиты (точно до копейки; ср. §9, где округлено до рублей).
	want := []CategoryLine{
		{Name: "Транспорт", RC: rub(4000), Budget: rub(4709.52), Spent: rub(1500), DailyAllowance: rub(320.95)},
		{Name: "Развлечения", RC: rub(6000), Budget: rub(7064.28), Spent: rub(2000), DailyAllowance: rub(506.43)},
		{Name: "Кафе", RC: rub(5000), Budget: rub(5886.90), Spent: rub(2500), DailyAllowance: rub(338.69)},
		{Name: "Прочее", RC: rub(3000), Budget: rub(3532.14), Spent: rub(500), DailyAllowance: rub(303.21)},
	}
	if len(a.Categories) != len(want) {
		t.Fatalf("ожидали %d категорий, получили %d", len(want), len(a.Categories))
	}
	for i, w := range want {
		got := a.Categories[i]
		if got != w {
			t.Errorf("категория %q: got %+v, want %+v", w.Name, got, w)
		}
	}
}
