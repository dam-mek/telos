package repository

import (
	"context"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// AccountRepo реализует domain.AccountRepository.
type AccountRepo struct{ q *sqlcgen.Queries }

func (r *AccountRepo) Get(ctx context.Context, id int) (domain.Account, error) {
	a, err := r.q.GetAccount(ctx, int32(id))
	if err != nil {
		return domain.Account{}, notFound(err)
	}
	return toAccount(a), nil
}

func (r *AccountRepo) List(ctx context.Context) ([]domain.Account, error) {
	rows, err := r.q.ListAccounts(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Account, len(rows))
	for i, a := range rows {
		out[i] = toAccount(a)
	}
	return out, nil
}

func (r *AccountRepo) Create(ctx context.Context, a domain.Account) (domain.Account, error) {
	created, err := r.q.CreateAccount(ctx, sqlcgen.CreateAccountParams{
		Name:        a.Name,
		Currency:    a.Currency,
		Description: text(a.Description),
	})
	if err != nil {
		return domain.Account{}, err
	}
	return toAccount(created), nil
}

func toAccount(a sqlcgen.Account) domain.Account {
	return domain.Account{ID: int(a.ID), Name: a.Name, Currency: a.Currency, Description: untext(a.Description)}
}
