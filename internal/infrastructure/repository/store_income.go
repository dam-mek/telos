package repository

import (
	"context"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// PermanentIncomeRepo реализует domain.PermanentIncomeRepository.
type PermanentIncomeRepo struct{ q *sqlcgen.Queries }

func (r *PermanentIncomeRepo) Create(ctx context.Context, in domain.PermanentIncome) (domain.PermanentIncome, error) {
	created, err := r.q.CreatePermanentIncome(ctx, sqlcgen.CreatePermanentIncomeParams{
		IncomeSubcategoryID: int32(in.SubcategoryID),
		Date:                date(in.Date),
		Amount:              money(in.Amount),
		Description:         text(in.Description),
	})
	if err != nil {
		return domain.PermanentIncome{}, err
	}
	return domain.PermanentIncome{
		SubcategoryID: int(created.IncomeSubcategoryID),
		Date:          undate(created.Date),
		Amount:        unmoney(created.Amount),
		Description:   untext(created.Description),
	}, nil
}

// VariableIncomeRepo реализует domain.VariableIncomeRepository.
type VariableIncomeRepo struct{ q *sqlcgen.Queries }

func (r *VariableIncomeRepo) Create(ctx context.Context, in domain.VariableIncome) (domain.VariableIncome, error) {
	created, err := r.q.CreateVariableIncome(ctx, sqlcgen.CreateVariableIncomeParams{
		IncomeSubcategoryID: int32(in.SubcategoryID),
		Date:                date(in.Date),
		Amount:              money(in.Amount),
		Description:         text(in.Description),
	})
	if err != nil {
		return domain.VariableIncome{}, err
	}
	return domain.VariableIncome{
		SubcategoryID: int(created.IncomeSubcategoryID),
		Date:          undate(created.Date),
		Amount:        unmoney(created.Amount),
		Description:   untext(created.Description),
	}, nil
}
