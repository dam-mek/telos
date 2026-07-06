package domain

import "testing"

func panelBInput() PanelBInput {
	return PanelBInput{
		T0:            date(2026, 6, 25),
		SprintDays:    14,
		ReminderDays:  3,
		FreeAvailable: rub(15138),
		Goals: []GoalBInput{
			{Name: "MacBook", Target: rub(100000), Accumulated: rub(20000),
				CreatedAt: date(2026, 4, 3), Deadline: ptr(date(2026, 9, 20))},
			{Name: "Непредвиденное", Target: rub(109200), Accumulated: rub(50000),
				CreatedAt: date(2026, 4, 3), Deadline: nil}, // подушка
		},
		Debts: []DebtBInput{
			{Creditor: "Банк", Amount: rub(14000), Owed: rub(7000),
				BorrowedOn: date(2026, 6, 1), Maturity: ptr(date(2026, 8, 11))},
			{Creditor: "Друг", Amount: rub(5000), Owed: rub(5000),
				BorrowedOn: date(2026, 6, 1), Maturity: nil}, // дата не назначена
		},
		Subscriptions: []SubscriptionBInput{
			{Name: "Яндекс Плюс", Amount: rub(399), NextDue: date(2026, 6, 27)}, // через 2 дня
			{Name: "Облако", Amount: rub(300), NextDue: date(2026, 7, 10)},      // далеко
		},
		Receivables: []ReceivableBInput{
			{Debtor: "Вася", Outstanding: rub(3000)},
			{Debtor: "Петя", Outstanding: 0}, // погашено → не показываем
		},
		Expected: []ExpectedIncomeBInput{
			{Name: "Зарплата", ExpectedOn: date(2026, 6, 25), ExpectedAmount: rub(90000)},
		},
	}
}

func TestComputePanelB_Goals(t *testing.T) {
	b := ComputePanelB(panelBInput())

	if len(b.Goals) != 2 {
		t.Fatalf("ожидали 2 цели, got %d", len(b.Goals))
	}
	mac := b.Goals[0]
	// план = 100000·83/170 = 48823.53; Δ = 20000 − 48823.53 = −28823.53; отстаём > взноса → 🔴
	if mac.Plan != rub(48823.53) || mac.Delta != rub(-28823.53) || mac.Status != StatusRed {
		t.Errorf("MacBook: plan=%s Δ=%s %s, want 48823.53 / -28823.53 / 🔴", mac.Plan, mac.Delta, mac.Status)
	}
	if mac.IsCushion {
		t.Error("MacBook не подушка")
	}

	cushion := b.Goals[1]
	// подушка: 50000 < 109200 → 🟡, план = target
	if !cushion.IsCushion || cushion.Status != StatusYellow || cushion.Plan != rub(109200) {
		t.Errorf("подушка: %+v, want IsCushion 🟡 план=109200", cushion)
	}
}

func TestComputePanelB_Debts(t *testing.T) {
	b := ComputePanelB(panelBInput())
	if len(b.Debts) != 2 {
		t.Fatalf("ожидали 2 долга, got %d", len(b.Debts))
	}
	bank := b.Debts[0]
	// выплачено 7000 при плане ≈4732 → впереди графика → 🟢
	if !bank.HasMaturity || bank.Status != StatusGreen {
		t.Errorf("Банк: %+v, want HasMaturity 🟢", bank)
	}
	friend := b.Debts[1]
	if friend.HasMaturity || friend.Status != StatusRed {
		t.Errorf("Друг (без даты): %+v, want HasMaturity=false 🔴", friend)
	}
}

func TestComputePanelB_Subscriptions(t *testing.T) {
	b := ComputePanelB(panelBInput())
	ya := b.Subscriptions[0]
	if ya.DaysUntil != 2 || !ya.Remind || !ya.Covered {
		t.Errorf("Яндекс Плюс: %+v, want du=2 remind covered", ya)
	}
	cloud := b.Subscriptions[1]
	if cloud.Remind {
		t.Errorf("Облако (через 15 дней) не должно напоминать: %+v", cloud)
	}
}

func TestComputePanelB_ReceivablesAndExpected(t *testing.T) {
	b := ComputePanelB(panelBInput())
	if len(b.Receivables) != 1 || b.Receivables[0].Debtor != "Вася" {
		t.Errorf("дебиторка: показываем только непогашенное, got %+v", b.Receivables)
	}
	if len(b.Expected) != 1 || b.Expected[0].DaysUntil != 0 {
		t.Errorf("ожидаемые доходы: %+v, want Зарплата du=0", b.Expected)
	}
}
