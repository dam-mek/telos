package domain

import "time"

// Свободный пул, коэффициент достатка и категорийные бюджеты (манифест §5–§6).

// FreePool — сколько реально свободно: A_своб = B − F_нужн − F_подп − F_цели − F_долг (§5).
// Дебиторка сюда не входит — её нет на руках (§2.8).
func FreePool(balance, fNeed, fSubs, fGoals, fDebt Money) Money {
	return balance - fNeed - fSubs - fGoals - fDebt
}

// NormBudget — привычная норма за горизонт: R_норма = η · Σ_{свободные} R_c (§5).
func NormBudget(freeNormSum Money, eta float64) Money {
	return freeNormSum.Scaled(eta)
}

// Adequacy — коэффициент достатка ρ = A_своб / R_норма (§5). При R_норма ≤ 0 возвращает 0.
func Adequacy(freePool, normBudget Money) float64 {
	if normBudget <= 0 {
		return 0
	}
	return float64(freePool) / float64(normBudget)
}

// CategoryBudget — бюджет категории на период: A_c = ρ · R_c (§6).
func CategoryBudget(rho float64, rc Money) Money {
	return rc.Scaled(rho)
}

// RolloverBudget — бюджет категории с учётом политики переноса (§6):
//
//	reset    → ρ·R_c
//	rollover → ρ·R_c + max(0, A_c[n−1] − x_c[n−1])
func RolloverBudget(rho float64, rc Money, carry Carry, prevBudget, prevSpent Money) Money {
	base := rc.Scaled(rho)
	if carry == CarryRollover {
		if leftover := prevBudget - prevSpent; leftover > 0 {
			base += leftover
		}
	}
	return base
}

// DailyAllowance — сколько ещё можно в категории сегодня: α = max(0, A_c − x_c)/H (§6).
// На последний день (remainingDays ≤ 0) отдаём весь остаток.
func DailyAllowance(budget, spent Money, remainingDays int) Money {
	rem := budget - spent
	if rem < 0 {
		rem = 0
	}
	if remainingDays <= 0 {
		return rem
	}
	return Money(float64(rem)/float64(remainingDays) + 0.5) // округление до копейки
}

// ─────────────── Сборка панелей A и C ───────────────

// CategoryInput — данные категории для панели A.
type CategoryInput struct {
	Name       string
	RC         Money // норма R_c
	Spent      Money // x_c за текущий период
	Carry      Carry
	PrevBudget Money // A_c[n−1] (для rollover)
	PrevSpent  Money // x_c[n−1] (для rollover)
}

// AdequacyInput — всё, что нужно калькулятору, уже извлечённое из БД (заполняется в repository).
type AdequacyInput struct {
	Balance         Money // B = b(t0)
	T0              time.Time
	SprintEnd       time.Time
	RemainingDays   int // H
	SprintDays      int // L
	Eta             float64
	QNeed           Money // Q_нужн(p*)
	Subscriptions   []SubscriptionDue
	Goals           []GoalPaceInput
	Debts           []DebtPaceInput
	FreeNormSum     Money // Σ R_c по свободным категориям
	AvgDailyOutflow Money // w̄ для AoM (0 → не считаем)
	Categories      []CategoryInput
}

// PanelC — итог и запас прочности (§8).
type PanelC struct {
	FreePool Money   // A_своб
	PerDay   Money   // A_своб / H
	Rho      float64 // ρ
	Surplus  Money   // A_своб − R_норма
	AoMDays  float64 // Age of Money = B / w̄ (0, если w̄ не задан)
}

// CategoryLine — строка панели A.
type CategoryLine struct {
	Name           string
	RC             Money
	Budget         Money // A_c
	Spent          Money // x_c
	DailyAllowance Money // α_c^ост
}

// PanelA — бюджеты по категориям (§6).
type PanelA struct {
	Rho        float64
	Categories []CategoryLine
}

// ComputeProtected возвращает четыре защищённых оттока (§4).
func ComputeProtected(in AdequacyInput) (fNeed, fSubs, fGoals, fDebt Money) {
	fNeed = ProtectedNecessary(in.QNeed, in.Eta)
	fSubs = ProtectedSubscriptions(in.Subscriptions, in.T0, in.SprintEnd)
	fGoals = ProtectedGoals(in.Goals, in.T0, in.SprintDays, in.Eta)
	fDebt = ProtectedDebts(in.Debts, in.T0, in.SprintDays, in.Eta)
	return
}

// ComputeDashboard собирает панели C и A за один проход (ρ считается один раз).
func ComputeDashboard(in AdequacyInput) (PanelC, PanelA) {
	fNeed, fSubs, fGoals, fDebt := ComputeProtected(in)
	free := FreePool(in.Balance, fNeed, fSubs, fGoals, fDebt)
	norm := NormBudget(in.FreeNormSum, in.Eta)
	rho := Adequacy(free, norm)

	perDay := free
	if in.RemainingDays > 0 {
		perDay = Money(float64(free)/float64(in.RemainingDays) + 0.5)
	}
	var aom float64
	if in.AvgDailyOutflow > 0 {
		aom = float64(in.Balance) / float64(in.AvgDailyOutflow)
	}
	c := PanelC{FreePool: free, PerDay: perDay, Rho: rho, Surplus: free - norm, AoMDays: aom}

	lines := make([]CategoryLine, 0, len(in.Categories))
	for _, cat := range in.Categories {
		budget := RolloverBudget(rho, cat.RC, cat.Carry, cat.PrevBudget, cat.PrevSpent)
		lines = append(lines, CategoryLine{
			Name:           cat.Name,
			RC:             cat.RC,
			Budget:         budget,
			Spent:          cat.Spent,
			DailyAllowance: DailyAllowance(budget, cat.Spent, in.RemainingDays),
		})
	}
	return c, PanelA{Rho: rho, Categories: lines}
}
