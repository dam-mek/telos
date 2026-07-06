package domain

import "time"

// RemainingDays — горизонт H(t) = ends(P(t)) − t0, считая текущий день включительно,
// то есть число оставшихся дней спринта (манифест §4, обновлённое определение: без привязки
// к доходу, просто до конца текущего спринта). На starts_on равно длине спринта, на ends_on равно 1.
// Если t0 уже после конца периода — 0.
func RemainingDays(p Period, t0 time.Time) int {
	d := DaysBetween(t0, p.EndsOn) + 1
	if d < 0 {
		return 0
	}
	return d
}

// Eta — доля периода до конца спринта η = H/L, безразмерная (манифест §4).
// L — длина спринта в днях (params.period_days). При l ≤ 0 возвращает 0.
func Eta(h, l int) float64 {
	if l <= 0 {
		return 0
	}
	return float64(h) / float64(l)
}
