package domain

import (
	"math"
	"sort"
)

// PercentileDisc — дискретный квантиль (как PostgreSQL `percentile_disc`): возвращает реально
// наблюдавшееся значение — наименьшее, чья накопленная доля ≥ p, без интерполяции (манифест §3).
// R_c = Q_c(p*)
func PercentileDisc(values []Money, p float64) Money {
	n := len(values)
	if n == 0 {
		return 0
	}
	sorted := make([]Money, n)
	copy(sorted, values)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i] < sorted[j] })

	if p <= 0 {
		return sorted[0]
	}
	if p >= 1 {
		return sorted[n-1]
	}
	idx := int(math.Ceil(p * float64(n))) // 1-based: наименьший i, для которого i/n ≥ p
	if idx < 1 {
		idx = 1
	}
	if idx > n {
		idx = n
	}
	return sorted[idx-1]
}
