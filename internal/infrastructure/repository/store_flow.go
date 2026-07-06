package repository

import (
	"context"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// FlowRepo реализует domain.FlowRepository поверх VIEW all_inflows/all_outflows.
// Счёт один (|𝒜|=1) — accountID игнорируется (представления не разбиты по счетам).
type FlowRepo struct{ q *sqlcgen.Queries }

func (r *FlowRepo) Inflows(ctx context.Context, _ int) ([]domain.Flow, error) {
	rows, err := r.q.ListInflows(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Flow, len(rows))
	for i, f := range rows {
		out[i] = domain.Flow{ID: int(f.ID), Date: undate(f.Date), Amount: unmoney(f.Amount), Kind: domain.FlowKind(f.Kind)}
	}
	return out, nil
}

func (r *FlowRepo) Outflows(ctx context.Context, _ int) ([]domain.Flow, error) {
	rows, err := r.q.ListOutflows(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Flow, len(rows))
	for i, f := range rows {
		out[i] = domain.Flow{ID: int(f.ID), Date: undate(f.Date), Amount: unmoney(f.Amount), Kind: domain.FlowKind(f.Kind)}
	}
	return out, nil
}
