package domain

import "testing"

func TestAccumulated(t *testing.T) {
	if got := Accumulated(nil); got != 0 {
		t.Errorf("пустой набор взносов = %s, want 0", got)
	}
	got := Accumulated([]Money{rub(5000), rub(8000), rub(7000)})
	if got != rub(20000) {
		t.Errorf("s_g = %s, want 20000.00 ₽", got)
	}
}

func TestLoanOutstanding(t *testing.T) {
	// дал 3000, вернули 1000 → ещё должны 2000
	if got := LoanOutstanding(rub(3000), []Money{rub(1000)}); got != rub(2000) {
		t.Errorf("out(ℓ) = %s, want 2000.00 ₽", got)
	}
	// ничего не вернули
	if got := LoanOutstanding(rub(3000), nil); got != rub(3000) {
		t.Errorf("out(ℓ) без возвратов = %s, want 3000.00 ₽", got)
	}
}

func TestDebtOwed(t *testing.T) {
	// взял 10000, выплатил 4000 → ещё должен 6000
	if got := DebtOwed(rub(10000), []Money{rub(2000), rub(2000)}); got != rub(6000) {
		t.Errorf("owed(d) = %s, want 6000.00 ₽", got)
	}
}
