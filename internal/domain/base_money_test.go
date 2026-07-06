package domain

import "testing"

func TestRublesToMoney(t *testing.T) {
	tests := []struct {
		name string
		in   float64
		want Money
	}{
		{"целые рубли", 399, 39900},
		{"копейки", 12.34, 1234},
		{"округление вверх", 0.005, 1},
		{"округление вниз", 0.004, 0},
		{"ноль", 0, 0},
		{"отрицательное", -10.50, -1050},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := RublesToMoney(tt.in); got != tt.want {
				t.Errorf("RublesToMoney(%v) = %d, want %d", tt.in, got, tt.want)
			}
		})
	}
}

func TestMoneyString(t *testing.T) {
	tests := []struct {
		in   Money
		want string
	}{
		{39900, "399.00 ₽"},
		{1234, "12.34 ₽"},
		{5, "0.05 ₽"},
		{-1050, "-10.50 ₽"},
		{0, "0.00 ₽"},
	}
	for _, tt := range tests {
		if got := tt.in.String(); got != tt.want {
			t.Errorf("Money(%d).String() = %q, want %q", int64(tt.in), got, tt.want)
		}
	}
}

func TestMoneyRubles(t *testing.T) {
	if got := Money(39900).Rubles(); got != 399.0 {
		t.Errorf("Rubles() = %v, want 399.0", got)
	}
}
