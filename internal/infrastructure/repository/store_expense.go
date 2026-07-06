package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// ExpenseRepo реализует domain.ExpenseRepository.
type ExpenseRepo struct{ q *sqlcgen.Queries }

func (r *ExpenseRepo) Create(ctx context.Context, e domain.Expense) (domain.Expense, error) {
	created, err := r.q.CreateExpense(ctx, sqlcgen.CreateExpenseParams{
		ExpenseSubcategoryID: int32(e.SubcategoryID),
		Date:                 date(e.Date),
		Amount:               money(e.Amount),
		Description:          text(e.Description),
	})
	if err != nil {
		return domain.Expense{}, err
	}
	return toExpense(created), nil
}

func (r *ExpenseRepo) Get(ctx context.Context, id int) (domain.Expense, error) {
	row, err := r.q.GetExpense(ctx, int32(id))
	if err != nil {
		return domain.Expense{}, expenseNotFound(err)
	}
	return toExpense(row), nil
}

func (r *ExpenseRepo) Update(ctx context.Context, e domain.Expense) (domain.Expense, error) {
	row, err := r.q.UpdateExpense(ctx, sqlcgen.UpdateExpenseParams{
		ID:                   int32(e.ID),
		ExpenseSubcategoryID: int32(e.SubcategoryID),
		Date:                 date(e.Date),
		Amount:               money(e.Amount),
		Description:          text(e.Description),
	})
	if err != nil {
		return domain.Expense{}, expenseNotFound(err)
	}
	return toExpense(row), nil
}

func (r *ExpenseRepo) Delete(ctx context.Context, id int) error {
	affected, err := r.q.DeleteExpense(ctx, int32(id))
	if err != nil {
		return err
	}
	if affected == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func toExpense(row sqlcgen.Expense) domain.Expense {
	return domain.Expense{
		ID:            int(row.ID),
		SubcategoryID: int(row.ExpenseSubcategoryID),
		Date:          undate(row.Date),
		Amount:        unmoney(row.Amount),
		Description:   untext(row.Description),
	}
}

// expenseNotFound маппит pgx.ErrNoRows на доменное ErrNotFound (правка несуществующей траты).
func expenseNotFound(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	return err
}
