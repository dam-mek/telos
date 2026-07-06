package pgmoney

import (
	"math/big"
	"testing"

	"github.com/jackc/pgx/v5/pgtype"
)

func TestMoney_RoundTrip(t *testing.T) {
	for _, kop := range []Money{0, 1, 99, 100, -100, 6700000, 150000, -500} {
		num, err := kop.NumericValue()
		if err != nil {
			t.Fatalf("NumericValue(%d): %v", kop, err)
		}
		var got Money
		if err := got.ScanNumeric(num); err != nil {
			t.Fatalf("ScanNumeric(%d): %v", kop, err)
		}
		if got != kop {
			t.Errorf("round-trip %d → %d", kop, got)
		}
	}
}

// numeric из БД может прийти с разным Exp (напр. 67000.00 как 6700000×10^-2 или 67000×10^0).
func TestMoney_ScanVariousExp(t *testing.T) {
	tests := []struct {
		name string
		int  int64
		exp  int32
		want Money
	}{
		{"67000 при exp=0 → 6700000 коп", 67000, 0, 6700000},
		{"6700000 при exp=-2 → 6700000 коп", 6700000, -2, 6700000},
		{"500 при exp=-2 → 500 коп", 500, -2, 500},
		{"5 при exp=2 → 50000 коп", 5, 2, 50000},
		{"-500 при exp=-2 → -500 коп", -500, -2, -500},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got Money
			err := got.ScanNumeric(pgtype.Numeric{Int: big.NewInt(tt.int), Exp: tt.exp, Valid: true})
			if err != nil {
				t.Fatal(err)
			}
			if got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMoney_ScanErrors(t *testing.T) {
	var m Money
	if err := m.ScanNumeric(pgtype.Numeric{Valid: false}); err == nil {
		t.Error("NULL должен давать ошибку")
	}
	if err := m.ScanNumeric(pgtype.Numeric{NaN: true, Valid: true}); err == nil {
		t.Error("NaN должен давать ошибку")
	}
	// 1.234 = 1234×10^-3 → дробная копейка (0.4 коп) → ошибка.
	if err := m.ScanNumeric(pgtype.Numeric{Int: big.NewInt(1234), Exp: -3, Valid: true}); err == nil {
		t.Error("точность мельче копейки должна давать ошибку")
	}
}
