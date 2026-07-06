package domain

import "testing"

func TestLinearScheduleStatus(t *testing.T) {
	start := date(2026, 1, 1)
	deadline := date(2026, 1, 11) // total = 10 дней
	t0 := date(2026, 1, 6)        // elapsed = 5 → план = 50% от target
	target := rub(10000)
	pace := rub(2000)

	t.Run("план считается линейно", func(t *testing.T) {
		plan, _, _ := LinearScheduleStatus(target, rub(5000), start, deadline, t0, pace)
		if plan != rub(5000) {
			t.Errorf("план = %s, want 5000.00 ₽", plan)
		}
	})
	t.Run("в плане → 🟢", func(t *testing.T) {
		_, delta, st := LinearScheduleStatus(target, rub(5000), start, deadline, t0, pace)
		if st != StatusGreen || delta != 0 {
			t.Errorf("got Δ=%s %s, want 0 🟢", delta, st)
		}
	})
	t.Run("отстаём меньше взноса → 🟡", func(t *testing.T) {
		_, _, st := LinearScheduleStatus(target, rub(4000), start, deadline, t0, pace) // Δ=-1000 ≥ -2000
		if st != StatusYellow {
			t.Errorf("got %s, want 🟡", st)
		}
	})
	t.Run("граница ровно −взнос → 🟡", func(t *testing.T) {
		_, _, st := LinearScheduleStatus(target, rub(3000), start, deadline, t0, pace) // Δ=-2000
		if st != StatusYellow {
			t.Errorf("got %s, want 🟡 (на границе)", st)
		}
	})
	t.Run("отстаём больше взноса → 🔴", func(t *testing.T) {
		_, _, st := LinearScheduleStatus(target, rub(2000), start, deadline, t0, pace) // Δ=-3000 < -2000
		if st != StatusRed {
			t.Errorf("got %s, want 🔴", st)
		}
	})
	t.Run("дедлайн в прошлом → план = вся сумма", func(t *testing.T) {
		plan, _, st := LinearScheduleStatus(target, rub(10000), date(2026, 1, 1), date(2026, 1, 1), t0, pace)
		if plan != target || st != StatusGreen {
			t.Errorf("план=%s %s, want %s 🟢", plan, st, target)
		}
	})
}

func TestCushionStatus(t *testing.T) {
	target := rub(10000)
	if CushionStatus(rub(12000), target) != StatusGreen {
		t.Error("достигнута → 🟢")
	}
	if CushionStatus(rub(5000), target) != StatusYellow {
		t.Error("частично → 🟡")
	}
	if CushionStatus(0, target) != StatusRed {
		t.Error("пустая → 🔴")
	}
}

func TestStatusString(t *testing.T) {
	if StatusGreen.String() != "🟢" || StatusYellow.String() != "🟡" || StatusRed.String() != "🔴" {
		t.Error("неверные эмодзи светофора")
	}
}
