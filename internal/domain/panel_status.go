package domain

import (
	"math"
	"time"
)

// Status — светофор панели B (манифест §7).
type Status int

const (
	StatusRed    Status = iota // 🔴 сильно отстаём / требует внимания
	StatusYellow               // 🟡 отстаём меньше чем на один взнос
	StatusGreen                // 🟢 в плане
)

func (s Status) String() string {
	switch s {
	case StatusGreen:
		return "🟢"
	case StatusYellow:
		return "🟡"
	default:
		return "🔴"
	}
}

// LinearScheduleStatus — прогресс относительно линейного плана между start и deadline (§7).
// Возвращает «идеальную» накопленную сумму к t0, отклонение Δ и светофор.
// pace — «один взнос» (темп за спринт): порог жёлтого (отстаём меньше чем на взнос).
// Используется и для целей с дедлайном, и для графика погашения долга к maturity_date.
func LinearScheduleStatus(target, accumulated Money, start, deadline, t0 time.Time, pace Money) (plan, delta Money, st Status) {
	total := DaysBetween(start, deadline)
	if total <= 0 {
		plan = target // дедлайн в прошлом/некорректен — план = полная сумма
	} else {
		elapsed := DaysBetween(start, t0)
		if elapsed < 0 {
			elapsed = 0
		}
		if elapsed > total {
			elapsed = total
		}
		plan = Money(math.Round(float64(target) * float64(elapsed) / float64(total)))
	}
	delta = accumulated - plan
	switch {
	case delta >= 0:
		st = StatusGreen
	case delta >= -pace:
		st = StatusYellow
	default:
		st = StatusRed
	}
	return
}

// CushionStatus — светофор подушки (цель без дедлайна): по достижению целевой суммы, а не по
// линейному плану (§7). Достигла → 🟢; частично наполнена → 🟡; пустая → 🔴.
func CushionStatus(accumulated, target Money) Status {
	switch {
	case accumulated >= target:
		return StatusGreen
	case accumulated > 0:
		return StatusYellow
	default:
		return StatusRed
	}
}
