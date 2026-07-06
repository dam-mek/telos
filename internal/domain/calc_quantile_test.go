package domain

import "testing"

func TestPercentileDisc(t *testing.T) {
	tests := []struct {
		name   string
		values []Money
		p      float64
		want   Money
	}{
		{"пусто", nil, 0.75, 0},
		{"один элемент", []Money{rub(500)}, 0.75, rub(500)},
		{"медиана из 4 (как PG)", []Money{rub(1), rub(2), rub(3), rub(4)}, 0.5, rub(2)},
		{"0.75 из 4", []Money{rub(1), rub(2), rub(3), rub(4)}, 0.75, rub(3)},
		{"0.75 из 3", []Money{rub(1), rub(2), rub(3)}, 0.75, rub(3)},
		{"несортированный вход", []Money{rub(3), rub(1), rub(4), rub(2)}, 0.75, rub(3)},
		{"p=0 → минимум", []Money{rub(5), rub(2), rub(9)}, 0, rub(2)},
		{"p=1 → максимум", []Money{rub(5), rub(2), rub(9)}, 1, rub(9)},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PercentileDisc(tt.values, tt.p); got != tt.want {
				t.Errorf("PercentileDisc(%v, %v) = %s, want %s", tt.values, tt.p, got, tt.want)
			}
		})
	}
}

func TestPercentileDisc_DoesNotMutateInput(t *testing.T) {
	in := []Money{rub(3), rub(1), rub(2)}
	_ = PercentileDisc(in, 0.5)
	if in[0] != rub(3) || in[1] != rub(1) || in[2] != rub(2) {
		t.Errorf("вход не должен изменяться, стал %v", in)
	}
}
