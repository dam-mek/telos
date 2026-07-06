package repository

import (
	"context"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// SnapshotRepo реализует domain.SnapshotRepository.
type SnapshotRepo struct{ q *sqlcgen.Queries }

// ListByAccount собирает SnapshotAnchor JOIN-ом снапшотов с их периодами (решение SA).
func (r *SnapshotRepo) ListByAccount(ctx context.Context, accountID int) ([]domain.SnapshotAnchor, error) {
	rows, err := r.q.ListSnapshotsByAccount(ctx, int32(accountID))
	if err != nil {
		return nil, err
	}
	out := make([]domain.SnapshotAnchor, len(rows))
	for i, s := range rows {
		out[i] = domain.SnapshotAnchor{
			Snapshot: domain.Snapshot{
				ID:        int(s.ID),
				AccountID: int(s.AccountID),
				PeriodID:  int(s.PeriodID),
				Balance:   unmoney(s.Balance),
			},
			Period: domain.Period{
				ID:       int(s.PeriodIDPk),
				Number:   int(s.PeriodNumber),
				StartsOn: undate(s.PeriodStartsOn),
				EndsOn:   undate(s.PeriodEndsOn),
			},
		}
	}
	return out, nil
}

func (r *SnapshotRepo) GetByAccountPeriod(ctx context.Context, accountID, periodID int) (domain.Snapshot, error) {
	s, err := r.q.GetSnapshotByAccountPeriod(ctx, sqlcgen.GetSnapshotByAccountPeriodParams{
		AccountID: int32(accountID),
		PeriodID:  int32(periodID),
	})
	if err != nil {
		return domain.Snapshot{}, notFound(err)
	}
	return toSnapshot(s), nil
}

func (r *SnapshotRepo) Create(ctx context.Context, s domain.Snapshot) (domain.Snapshot, error) {
	created, err := r.q.CreateSnapshot(ctx, sqlcgen.CreateSnapshotParams{
		AccountID: int32(s.AccountID),
		PeriodID:  int32(s.PeriodID),
		Balance:   money(s.Balance),
	})
	if err != nil {
		return domain.Snapshot{}, err
	}
	return toSnapshot(created), nil
}

func toSnapshot(s sqlcgen.AccountSnapshot) domain.Snapshot {
	return domain.Snapshot{ID: int(s.ID), AccountID: int(s.AccountID), PeriodID: int(s.PeriodID), Balance: unmoney(s.Balance)}
}
