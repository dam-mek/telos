// Package pgmoney — кодек денежной суммы для sqlc/pgx: numeric(12,2) ₽ ↔ int64 копейки.
// Подключается как override типа numeric в sqlc.yaml. Реализует нативные интерфейсы pgx
// (NumericScanner/NumericValuer) — без промежуточного парсинга строк/float, точность до копейки.
//
// Отдельный тип в слое БД (а не domain.Money) держит domain свободным от зависимости на pgx;
// репозитории конвертируют Money ↔ domain.Money тривиальным приведением int64.
package pgmoney

import (
	"fmt"
	"math/big"

	"github.com/jackc/pgx/v5/pgtype"
)

// Money — сумма в копейках.
type Money int64

var ten = big.NewInt(10)

// NumericValue реализует pgtype.NumericValuer: Money (копейки) → numeric = Int×10^Exp.
// Копейки = рубли×100, поэтому value = int64(m), exp = −2.
func (m Money) NumericValue() (pgtype.Numeric, error) {
	return pgtype.Numeric{Int: big.NewInt(int64(m)), Exp: -2, Valid: true}, nil
}

// ScanNumeric реализует pgtype.NumericScanner: numeric → Money (копейки).
// kopecks = Int × 10^(Exp+2). Дробные копейки или переполнение int64 — ошибка.
func (m *Money) ScanNumeric(v pgtype.Numeric) error {
	if !v.Valid {
		return fmt.Errorf("pgmoney: нельзя прочитать NULL в Money")
	}
	if v.NaN {
		return fmt.Errorf("pgmoney: нельзя прочитать NaN в Money")
	}
	if v.InfinityModifier != pgtype.Finite {
		return fmt.Errorf("pgmoney: нельзя прочитать бесконечность в Money")
	}

	kopecks := new(big.Int).Set(v.Int)
	switch exp := v.Exp + 2; {
	case exp > 0:
		kopecks.Mul(kopecks, new(big.Int).Exp(ten, big.NewInt(int64(exp)), nil))
	case exp < 0:
		div := new(big.Int).Exp(ten, big.NewInt(int64(-exp)), nil)
		rem := new(big.Int)
		kopecks.QuoRem(kopecks, div, rem)
		if rem.Sign() != 0 {
			return fmt.Errorf("pgmoney: numeric с точностью мельче копейки")
		}
	}
	if !kopecks.IsInt64() {
		return fmt.Errorf("pgmoney: значение не помещается в int64 копеек")
	}
	*m = Money(kopecks.Int64())
	return nil
}
