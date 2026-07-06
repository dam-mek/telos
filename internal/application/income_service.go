package application

import (
	"context"

	"telos/internal/domain"
)

// IncomeService — запись фактических доходов: постоянных и переменных (§2.4).
// Валидация — в доменных сущностях; кросс-инвариантов у доходов нет.
type IncomeService struct {
	permanent domain.PermanentIncomeRepository
	variable  domain.VariableIncomeRepository
}

func NewIncomeService(
	permanent domain.PermanentIncomeRepository,
	variable domain.VariableIncomeRepository,
) *IncomeService {
	return &IncomeService{permanent: permanent, variable: variable}
}

// RecordPermanentIncome валидирует и записывает постоянный доход.
func (s *IncomeService) RecordPermanentIncome(ctx context.Context, i domain.PermanentIncome) (domain.PermanentIncome, error) {
	if err := i.Validate(); err != nil {
		return domain.PermanentIncome{}, err
	}
	return s.permanent.Create(ctx, i)
}

// RecordVariableIncome валидирует и записывает переменный доход.
func (s *IncomeService) RecordVariableIncome(ctx context.Context, i domain.VariableIncome) (domain.VariableIncome, error) {
	if err := i.Validate(); err != nil {
		return domain.VariableIncome{}, err
	}
	return s.variable.Create(ctx, i)
}
