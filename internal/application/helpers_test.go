package application

import (
	"time"

	"telos/internal/domain"
)

func date(y int, m time.Month, d int) time.Time {
	return time.Date(y, m, d, 0, 0, 0, 0, time.UTC)
}

func rub(r float64) domain.Money { return domain.RublesToMoney(r) }

func ptr(t time.Time) *time.Time { return &t }
