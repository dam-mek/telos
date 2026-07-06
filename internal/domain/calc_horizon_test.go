package domain

import (
	"math"
	"testing"
)

func TestRemainingDays(t *testing.T) {
	p := Period{StartsOn: date(2026, 6, 12), EndsOn: date(2026, 6, 25)} // L = 14 дней

	cases := []struct {
		name string
		want int
		d    int // день июня
	}{
		{"в начале спринта — весь горизонт", 14, 12},
		{"в середине", 6, 20},
		{"в последний день — 1", 1, 25},
		{"после конца — 0", 0, 26},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := RemainingDays(p, date(2026, 6, c.d)); got != c.want {
				t.Errorf("RemainingDays(june %d) = %d, want %d", c.d, got, c.want)
			}
		})
	}
}

func TestEta(t *testing.T) {
	if got := Eta(14, 14); got != 1.0 {
		t.Errorf("Eta(14,14) = %v, want 1.0", got)
	}
	if got := Eta(10, 14); math.Abs(got-0.7142857) > 1e-6 {
		t.Errorf("Eta(10,14) = %v, want ≈0.714", got)
	}
	if got := Eta(7, 0); got != 0 {
		t.Errorf("Eta при L=0 = %v, want 0", got)
	}
}
