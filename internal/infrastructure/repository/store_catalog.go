package repository

import (
	"context"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// ExpenseCategoryRepo реализует domain.ExpenseCategoryRepository: справочник
// категорий трат с вложенными подкатегориями для форм ввода.
type ExpenseCategoryRepo struct{ q *sqlcgen.Queries }

func (r *ExpenseCategoryRepo) List(ctx context.Context) ([]domain.ExpenseCategory, error) {
	cats, err := r.q.ListExpenseCategories(ctx)
	if err != nil {
		return nil, err
	}
	subs, err := r.q.ListExpenseSubcategories(ctx)
	if err != nil {
		return nil, err
	}
	byCategory := make(map[int][]domain.ExpenseSubcategory, len(cats))
	for _, s := range subs {
		catID := int(s.ExpenseCategoryID)
		byCategory[catID] = append(byCategory[catID], domain.ExpenseSubcategory{
			ID:          int(s.ID),
			CategoryID:  catID,
			Name:        s.Name,
			Description: untext(s.Description),
		})
	}
	out := make([]domain.ExpenseCategory, 0, len(cats))
	for _, c := range cats {
		out = append(out, domain.ExpenseCategory{
			ID:            int(c.ID),
			Name:          c.Name,
			Necessity:     int(c.Necessity),
			Carry:         domain.Carry(c.Carry),
			Description:   untext(c.Description),
			Subcategories: byCategory[int(c.ID)],
		})
	}
	return out, nil
}
