package repository

import (
	"context"
	"time"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// OperationRepo реализует domain.OperationRepository поверх VIEW all_operations.
type OperationRepo struct{ q *sqlcgen.Queries }

func (r *OperationRepo) List(ctx context.Context, from, to time.Time, limit int) ([]domain.Operation, error) {
	rows, err := r.q.ListOperations(ctx, sqlcgen.ListOperationsParams{
		Date:   date(from),
		Date_2: date(to),
		Limit:  int32(limit),
	})
	if err != nil {
		return nil, err
	}
	out := make([]domain.Operation, 0, len(rows))
	for _, row := range rows {
		out = append(out, domain.Operation{
			ID:        int(row.ID),
			Date:      undate(row.Date),
			Amount:    unmoney(row.Amount),
			Kind:      domain.FlowKind(row.Kind),
			Direction: domain.OperationDirection(row.Direction),
			Label:     row.Label,
		})
	}
	return out, nil
}
