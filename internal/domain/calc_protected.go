package domain

import (
	"math"
	"time"
)

// Защищённые оттоки — деньги, снимаемые с баланса ДО расчёта свободных бюджетов (манифест §4).
// Везде множитель η берёт долю, приходящуюся на оставшийся горизонт спринта.

// ProtectedNecessary — необходимое: F_нужн = Q_нужн(p*) · η.
func ProtectedNecessary(qNeed Money, eta float64) Money {
	return qNeed.Scaled(eta)
}

// SubscriptionDue — подписка с датой ближайшего списания τ_u.
type SubscriptionDue struct {
	Amount  Money
	NextDue time.Time
}

// ProtectedSubscriptions — подписки (в v0.3.1 все absorb): защищаем всю сумму, если списание
// попадает в горизонт (t0, ends(P)] (манифест §4).
func ProtectedSubscriptions(subs []SubscriptionDue, t0, sprintEnd time.Time) Money {
	var sum Money
	for _, s := range subs {
		if inHalfOpenRange(s.NextDue, t0, sprintEnd) {
			sum += s.Amount
		}
	}
	return sum
}

// SprintsUntil — число спринтов до даты: k = ⌈(date − t0)/L⌉, не меньше 1 (манифест §4).
func SprintsUntil(deadline, t0 time.Time, sprintDays int) int {
	if sprintDays <= 0 {
		return 1
	}
	days := DaysBetween(t0, deadline)
	if days <= 0 {
		return 1
	}
	k := int(math.Ceil(float64(days) / float64(sprintDays)))
	if k < 1 {
		k = 1
	}
	return k
}

// GoalPaceInput — цель для расчёта темпа. Deadline для подушки заранее выведен из fill_sprints.
type GoalPaceInput struct {
	Target      Money
	Accumulated Money
	Deadline    time.Time
}

// goalPaceFloat — темп взноса за спринт: max(0, S_g − s_g)/k_g (без округления, для агрегации).
func goalPaceFloat(g GoalPaceInput, t0 time.Time, sprintDays int) float64 {
	remaining := g.Target - g.Accumulated
	if remaining <= 0 {
		return 0
	}
	return float64(remaining) / float64(SprintsUntil(g.Deadline, t0, sprintDays))
}

// GoalPace — округлённый темп взноса в цель за спринт (для панели B / напоминаний).
func GoalPace(g GoalPaceInput, t0 time.Time, sprintDays int) Money {
	return Money(math.Round(goalPaceFloat(g, t0, sprintDays)))
}

// ProtectedGoals — взносы в цели: F_цели = (Σ темп_g) · η. Округление одно, в самом конце,
// чтобы совпасть с ручным расчётом методологии (манифест §4).
func ProtectedGoals(goals []GoalPaceInput, t0 time.Time, sprintDays int, eta float64) Money {
	var sum float64
	for _, g := range goals {
		sum += goalPaceFloat(g, t0, sprintDays)
	}
	return Money(math.Round(sum * eta))
}

// DebtPaceInput — мой долг с датой возврата maturity_date.
type DebtPaceInput struct {
	Owed     Money
	Maturity time.Time
}

func debtPaceFloat(d DebtPaceInput, t0 time.Time, sprintDays int) float64 {
	if d.Owed <= 0 {
		return 0
	}
	return float64(d.Owed) / float64(SprintsUntil(d.Maturity, t0, sprintDays))
}

// DebtPace — округлённый темп выплаты по долгу за спринт: owed(d)/k_d (для панели B / порога 🟡).
func DebtPace(d DebtPaceInput, t0 time.Time, sprintDays int) Money {
	return Money(math.Round(debtPaceFloat(d, t0, sprintDays)))
}

// ProtectedDebts — выплаты по моим долгам: F_долг = (Σ темп_d) · η (манифест §4).
// Долги без maturity_date сюда не входят (защищаются/помечаются в панели B отдельно).
func ProtectedDebts(debts []DebtPaceInput, t0 time.Time, sprintDays int, eta float64) Money {
	var sum float64
	for _, d := range debts {
		sum += debtPaceFloat(d, t0, sprintDays)
	}
	return Money(math.Round(sum * eta))
}
