package repository

import (
	"context"
	"time"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// PeriodRepo реализует domain.PeriodRepository.
type PeriodRepo struct{ q *sqlcgen.Queries }

func (r *PeriodRepo) Get(ctx context.Context, id int) (domain.Period, error) {
	p, err := r.q.GetPeriod(ctx, int32(id))
	if err != nil {
		return domain.Period{}, notFound(err)
	}
	return toPeriod(p), nil
}

func (r *PeriodRepo) ByDate(ctx context.Context, d time.Time) (domain.Period, error) {
	p, err := r.q.GetPeriodByDate(ctx, date(d))
	if err != nil {
		return domain.Period{}, notFound(err)
	}
	return toPeriod(p), nil
}

func (r *PeriodRepo) List(ctx context.Context) ([]domain.Period, error) {
	rows, err := r.q.ListPeriods(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]domain.Period, len(rows))
	for i, p := range rows {
		out[i] = toPeriod(p)
	}
	return out, nil
}

func toPeriod(p sqlcgen.Period) domain.Period {
	return domain.Period{ID: int(p.ID), Number: int(p.Number), StartsOn: undate(p.StartsOn), EndsOn: undate(p.EndsOn)}
}
