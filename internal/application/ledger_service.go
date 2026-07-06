package application

import (
	"context"
	"fmt"
	"time"

	"telos/internal/domain"
)

// LedgerService — сценарии ядра леджера: восстановление баланса и сверка периода.
// Зависит только от доменных интерфейсов (портов), ничего не знает о БД/HTTP.
type LedgerService struct {
	snapshots domain.SnapshotRepository
	flows     domain.FlowRepository
	periods   domain.PeriodRepository
}

// NewLedgerService собирает сервис из репозиториев (внедрение зависимостей).
func NewLedgerService(
	snapshots domain.SnapshotRepository,
	flows domain.FlowRepository,
	periods domain.PeriodRepository,
) *LedgerService {
	return &LedgerService{snapshots: snapshots, flows: flows, periods: periods}
}

// Periods возвращает все спринты (клиентам — чтобы найти период по дате, напр. для снапшота).
func (s *LedgerService) Periods(ctx context.Context) ([]domain.Period, error) {
	return s.periods.List(ctx)
}

// BalanceAsOf восстанавливает баланс счёта на дату t (§2.2).
func (s *LedgerService) BalanceAsOf(ctx context.Context, accountID int, t time.Time) (domain.Money, error) {
	snaps, err := s.snapshots.ListByAccount(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("list snapshots: %w", err)
	}
	anchor, err := domain.LatestSnapshotAsOf(snaps, t)
	if err != nil {
		return 0, err // ErrNoSnapshot — баланс не определён (§4.5)
	}
	return s.restoreFrom(ctx, accountID, anchor.Snapshot.Balance, anchor.Period.EndsOn, t)
}

// ReconcilePeriod сверяет баланс, восстановленный из журнала, с подтверждённым снапшотом периода (§11).
// Якорь — ПРЕДЫДУЩИЙ снапшот; поверх него накатывается журнал текущего периода до ends_on.
func (s *LedgerService) ReconcilePeriod(ctx context.Context, accountID, periodID int) (domain.ReconResult, error) {
	period, err := s.periods.Get(ctx, periodID)
	if err != nil {
		return domain.ReconResult{}, fmt.Errorf("get period: %w", err)
	}
	confirmed, err := s.snapshots.GetByAccountPeriod(ctx, accountID, periodID)
	if err != nil {
		return domain.ReconResult{}, fmt.Errorf("get period snapshot: %w", err)
	}

	snaps, err := s.snapshots.ListByAccount(ctx, accountID)
	if err != nil {
		return domain.ReconResult{}, fmt.Errorf("list snapshots: %w", err)
	}
	anchor, err := domain.LatestSnapshotBefore(snaps, period.StartsOn)
	if err != nil {
		// Нет предыдущего снапшота — это базовый период, сверять не с чем.
		return domain.ReconResult{HasAnchor: false, Confirmed: confirmed.Balance}, nil
	}

	restored, err := s.restoreFrom(ctx, accountID, anchor.Snapshot.Balance, anchor.Period.EndsOn, period.EndsOn)
	if err != nil {
		return domain.ReconResult{}, err
	}
	return domain.Reconcile(restored, confirmed.Balance), nil
}

// TakeSnapshot фиксирует подтверждённый банковский баланс на конец периода и сразу сверяет его
// с восстановленным из журнала (§11). Возвращает созданный снапшот и результат сверки.
func (s *LedgerService) TakeSnapshot(ctx context.Context, accountID, periodID int, confirmed domain.Money) (domain.Snapshot, domain.ReconResult, error) {
	period, err := s.periods.Get(ctx, periodID)
	if err != nil {
		return domain.Snapshot{}, domain.ReconResult{}, fmt.Errorf("get period: %w", err)
	}

	snaps, err := s.snapshots.ListByAccount(ctx, accountID)
	if err != nil {
		return domain.Snapshot{}, domain.ReconResult{}, fmt.Errorf("list snapshots: %w", err)
	}

	recon := domain.ReconResult{Confirmed: confirmed} // HasAnchor=false по умолчанию (базовый период)
	if anchor, err := domain.LatestSnapshotBefore(snaps, period.StartsOn); err == nil {
		restored, err := s.restoreFrom(ctx, accountID, anchor.Snapshot.Balance, anchor.Period.EndsOn, period.EndsOn)
		if err != nil {
			return domain.Snapshot{}, domain.ReconResult{}, err
		}
		recon = domain.Reconcile(restored, confirmed)
	}

	created, err := s.snapshots.Create(ctx, domain.Snapshot{
		AccountID: accountID,
		PeriodID:  periodID,
		Balance:   confirmed,
	})
	if err != nil {
		return domain.Snapshot{}, domain.ReconResult{}, fmt.Errorf("create snapshot: %w", err)
	}
	return created, recon, nil
}

// restoreFrom — общий шаг: opening + журнал в интервале (after, until].
func (s *LedgerService) restoreFrom(
	ctx context.Context, accountID int, opening domain.Money, after, until time.Time,
) (domain.Money, error) {
	inflows, err := s.flows.Inflows(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("inflows: %w", err)
	}
	outflows, err := s.flows.Outflows(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("outflows: %w", err)
	}
	in := domain.FilterFlows(inflows, after, until)
	out := domain.FilterFlows(outflows, after, until)
	return domain.RestoreBalance(opening, in, out), nil
}
