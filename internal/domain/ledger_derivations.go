package domain

// Производные величины из операций (set_notation §3). Нигде не материализуются — только формулы.

// Accumulated — накоплено по цели s_g = Σ взносов (§2.6).
func Accumulated(contributions []Money) Money {
	var s Money
	for _, c := range contributions {
		s += c
	}
	return s
}

// LoanOutstanding — сколько мне ещё должны по выданному займу (§2.8).
func LoanOutstanding(principal Money, repayments []Money) Money {
	out := principal
	for _, r := range repayments {
		out -= r
	}
	return out
}

// DebtOwed — сколько я ещё должен по взятому долгу: owed(d) = amount − Σ выплат (§2.8).
func DebtOwed(principal Money, repayments []Money) Money {
	owed := principal
	for _, w := range repayments {
		owed -= w
	}
	return owed
}
