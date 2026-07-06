package domain

import "time"

// date — короткий конструктор календарной даты для тестов.
func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

// rub переводит рубли в Money (копейки) для читаемости тестов.
func rub(r float64) Money { return RublesToMoney(r) }

// ptr возвращает указатель на дату (для необязательных deadline/maturity).
func ptr(t time.Time) *time.Time { return &t }
