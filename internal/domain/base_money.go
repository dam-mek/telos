package domain

import (
	"fmt"
	"math"
)

// Money — сумма в копейках (минорных единицах рубля)
type Money int64

const KopecksPerRuble = 100

// Rubles возвращает сумму в рублях для отображения. Для арифметики не использовать.
func (m Money) Rubles() float64 { return float64(m) / KopecksPerRuble }

// String форматирует сумму как «1234.56 ₽».
func (m Money) String() string {
	sign := ""
	v := int64(m)
	if v < 0 {
		sign = "-"
		v = -v
	}
	return fmt.Sprintf("%s%d.%02d ₽", sign, v/KopecksPerRuble, v%KopecksPerRuble)
}

// RublesToMoney переводит рубли (float, напр. из YAML/конфига) в копейки с округлением до копейки.
func RublesToMoney(r float64) Money {
	return Money(math.Round(r * KopecksPerRuble))
}

// Scaled умножает сумму на безразмерный коэффициент (η, ρ, …) с округлением до копейки.
func (m Money) Scaled(f float64) Money {
	return Money(math.Round(float64(m) * f))
}
