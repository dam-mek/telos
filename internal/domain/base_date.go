package domain

import "time"

// Даты в модели — это календарные дни (date в PostgreSQL), без времени и зоны.
// Все сравнения проводим по нормализованному дню, чтобы компонент времени не влиял на фильтрацию операций.

// Day обрезает момент до календарного дня (00:00 UTC того же года-месяца-дня).
func Day(t time.Time) time.Time {
	y, m, d := t.Date()
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// DaysBetween — число календарных дней (b − a). Может быть отрицательным.
func DaysBetween(a, b time.Time) int {
	return int(Day(b).Sub(Day(a)).Hours() / 24)
}

// inHalfOpenRange сообщает, попадает ли day в интервал (after, until]: after < day ≤ until.
// Именно такой интервал использует формула баланса b(t): операции строго после конца
// якорного снапшота и не позже t (set_notation §3).
func inHalfOpenRange(day, after, until time.Time) bool {
	d := Day(day)
	a := Day(after)
	u := Day(until)
	return d.After(a) && !d.After(u)
}
