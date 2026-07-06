package domain

import (
	"fmt"
	"strconv"
	"time"
)

// ISO-8601-длительности для подписок (subscriptions.period): P1M, P1Y, P14D, P2W и комбинации
// вида P1Y2M10D. Ближайшее списание τ_u = последний платёж + period (манифест §2.7).
// Временные компоненты (T…) не поддерживаются: модель оперирует календарными днями.

// AddISOPeriod прибавляет к дате ISO-8601-период. Ошибка — при пустой или неразборчивой строке.
func AddISOPeriod(t time.Time, iso string) (time.Time, error) {
	years, months, days, err := parseISOPeriod(iso)
	if err != nil {
		return time.Time{}, err
	}
	return Day(t).AddDate(years, months, days), nil
}

// parseISOPeriod разбирает подмножество ISO-8601: P[nY][nM][nW][nD], хотя бы один компонент.
func parseISOPeriod(iso string) (years, months, days int, err error) {
	if len(iso) < 3 || (iso[0] != 'P' && iso[0] != 'p') {
		return 0, 0, 0, fmt.Errorf("некорректный ISO-период %q", iso)
	}
	rest := iso[1:]
	seen := false
	for len(rest) > 0 {
		i := 0
		for i < len(rest) && rest[i] >= '0' && rest[i] <= '9' {
			i++
		}
		if i == 0 || i == len(rest) {
			return 0, 0, 0, fmt.Errorf("некорректный ISO-период %q", iso)
		}
		n, convErr := strconv.Atoi(rest[:i])
		if convErr != nil {
			return 0, 0, 0, fmt.Errorf("некорректный ISO-период %q", iso)
		}
		switch rest[i] {
		case 'Y', 'y':
			years += n
		case 'M', 'm':
			months += n
		case 'W', 'w':
			days += 7 * n
		case 'D', 'd':
			days += n
		default:
			return 0, 0, 0, fmt.Errorf("некорректный ISO-период %q: неизвестный компонент %q", iso, rest[i])
		}
		seen = true
		rest = rest[i+1:]
	}
	if !seen {
		return 0, 0, 0, fmt.Errorf("некорректный ISO-период %q", iso)
	}
	return years, months, days, nil
}
