package domain

import "time"

// FilterFlows оставляет операции в интервале (after, until]: after < date ≤ until.
func FilterFlows(flows []Flow, after, until time.Time) []Flow {
	out := make([]Flow, 0, len(flows))
	for _, f := range flows {
		if inHalfOpenRange(f.Date, after, until) {
			out = append(out, f)
		}
	}
	return out
}

// SumFlows складывает суммы операций.
func SumFlows(flows []Flow) Money {
	var total Money
	for _, f := range flows {
		total += f.Amount
	}
	return total
}

// RestoreBalance восстанавливает баланс по формуле b(t) = opening + Σпритоки − Σоттоки (§2.2).
// opening — баланс якорного снапшота; inflows/outflows должны быть уже отфильтрованы
// интервалом (t*, t] (см. FilterFlows).
func RestoreBalance(opening Money, inflows, outflows []Flow) Money {
	return opening + SumFlows(inflows) - SumFlows(outflows)
}

// LatestSnapshotAsOf выбирает якорный снапшот n*(t): максимальный снапшот с ends(period) ≤ t (§2.2).
// Если такого нет — ErrNoSnapshot (§4.5).
func LatestSnapshotAsOf(snaps []SnapshotAnchor, t time.Time) (SnapshotAnchor, error) {
	var best SnapshotAnchor
	found := false
	for _, s := range snaps {
		if Day(s.Period.EndsOn).After(Day(t)) {
			continue
		}
		if !found || Day(s.Period.EndsOn).After(Day(best.Period.EndsOn)) { // fix bug: snaps should be sorted
			best, found = s, true
		}
	}
	if !found {
		return SnapshotAnchor{}, ErrNoSnapshot
	}
	return best, nil
}

// LatestSnapshotBefore выбирает последний снапшот строго раньше t: ends(period) < t.
// Используется как якорь сверки периода (берём предыдущий снапшот, чтобы накатить журнал
// текущего периода поверх него — §11).
func LatestSnapshotBefore(snaps []SnapshotAnchor, t time.Time) (SnapshotAnchor, error) {
	var best SnapshotAnchor
	found := false
	for _, s := range snaps {
		if !Day(s.Period.EndsOn).Before(Day(t)) {
			continue
		}
		if !found || Day(s.Period.EndsOn).After(Day(best.Period.EndsOn)) {
			best, found = s, true
		}
	}
	if !found {
		return SnapshotAnchor{}, ErrNoSnapshot
	}
	return best, nil
}

// ReconResult — итог сверки баланса из журнала с подтверждённым снапшотом (§11).
type ReconResult struct {
	HasAnchor bool  // есть ли предыдущий снапшот-якорь (для первого периода — нет)
	Restored  Money // баланс, восстановленный из журнала
	Confirmed Money // баланс из снапшота (банковская правда)
	Diff      Money // Confirmed − Restored; 0 → журнал полон
}

// OK — журнал сошёлся с банком: есть якорь и расхождение нулевое.
func (r ReconResult) OK() bool { return r.HasAnchor && r.Diff == 0 }

// Reconcile сравнивает восстановленный из журнала баланс с подтверждённым снапшотом.
func Reconcile(restored, confirmed Money) ReconResult {
	return ReconResult{
		HasAnchor: true,
		Restored:  restored,
		Confirmed: confirmed,
		Diff:      confirmed - restored,
	}
}
