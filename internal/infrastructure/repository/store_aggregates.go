package repository

import (
	"context"
	"errors"
	"fmt"
	"math"
	"time"

	"github.com/jackc/pgx/v5"

	"telos/internal/domain"
	"telos/internal/infrastructure/config"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// Агрегатные репозитории панелей C и B: собирают весь вход чистых калькуляторов домена.
// Тяжёлые вычисления (percentile_disc, суммы по периодам) — в SQL (queries/aggregates.sql),
// параметры методологии (L, p*, ν*, fill_sprints, δ) — из params.yaml (config.Params).
//
// Принятые упрощения v0.3.1 (задокументированы в PLAN.md §7):
//   - rollover-перенос отключён: PrevBudget = PrevSpent = 0, т.е. A_c = ρ·R_c и для rollover
//     (полный перенос требует ρ прошлого периода — рекурсия вглубь истории; роадмап v0.4);
//   - подписка без единого списания не имеет τ_u (манифест §2.7: τ_u = последний платёж + period),
//     поэтому не защищается и не попадает в панель B до первого платежа;
//   - w̄ (Age of Money) — средний дневной отток за последние 2 спринта: Σоттоков / (2L).

// AdequacyRepo реализует domain.AdequacyRepository (вход калькулятора достатка, §3–§6).
type AdequacyRepo struct {
	q      *sqlcgen.Queries
	params config.Params
}

func (r *AdequacyRepo) LoadAdequacyInput(ctx context.Context, accountID int, asOf time.Time) (domain.AdequacyInput, error) {
	t0 := domain.Day(asOf)
	L := r.params.PeriodDays

	period, err := r.currentPeriod(ctx, t0)
	if err != nil {
		return domain.AdequacyInput{}, err
	}

	balance, err := r.balanceAsOf(ctx, accountID, t0)
	if err != nil {
		return domain.AdequacyInput{}, err
	}

	h := domain.RemainingDays(period, t0)
	eta := domain.Eta(h, L)

	qNeed, err := r.q.NecessaryQuantile(ctx, sqlcgen.NecessaryQuantileParams{
		Quantile:  r.params.Quantile,
		Before:    date(period.StartsOn),
		Threshold: int32(r.params.NecessityThreshold),
	})
	if err != nil {
		return domain.AdequacyInput{}, fmt.Errorf("Q_нужн: %w", err)
	}

	categories, freeNormSum, err := r.freeCategories(ctx, period, t0)
	if err != nil {
		return domain.AdequacyInput{}, err
	}

	subs, err := r.subscriptionsDue(ctx, t0)
	if err != nil {
		return domain.AdequacyInput{}, err
	}

	goals, err := r.goalPaces(ctx, t0)
	if err != nil {
		return domain.AdequacyInput{}, err
	}

	debts, err := r.debtPaces(ctx, t0)
	if err != nil {
		return domain.AdequacyInput{}, err
	}

	avgOutflow, err := r.avgDailyOutflow(ctx, t0)
	if err != nil {
		return domain.AdequacyInput{}, err
	}

	return domain.AdequacyInput{
		Balance:         balance,
		T0:              t0,
		SprintEnd:       period.EndsOn,
		RemainingDays:   h,
		SprintDays:      L,
		Eta:             eta,
		QNeed:           unmoney(qNeed),
		Subscriptions:   subs,
		Goals:           goals,
		Debts:           debts,
		FreeNormSum:     freeNormSum,
		AvgDailyOutflow: avgOutflow,
		Categories:      categories,
	}, nil
}

// currentPeriod — спринт, содержащий дату (§4.8); без него дашборд не определён.
func (r *AdequacyRepo) currentPeriod(ctx context.Context, t0 time.Time) (domain.Period, error) {
	p, err := r.q.GetPeriodByDate(ctx, date(t0))
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return domain.Period{}, domain.ErrNoPeriod
		}
		return domain.Period{}, err
	}
	return toPeriod(p), nil
}

// balanceAsOf восстанавливает B = b(t0) по формуле §2.2: якорный снапшот + притоки − оттоки.
func (r *AdequacyRepo) balanceAsOf(ctx context.Context, accountID int, t0 time.Time) (domain.Money, error) {
	snaps, err := (&SnapshotRepo{q: r.q}).ListByAccount(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("снапшоты: %w", err)
	}
	anchor, err := domain.LatestSnapshotAsOf(snaps, t0)
	if err != nil {
		return 0, err
	}
	flows := &FlowRepo{q: r.q}
	inflows, err := flows.Inflows(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("притоки: %w", err)
	}
	outflows, err := flows.Outflows(ctx, accountID)
	if err != nil {
		return 0, fmt.Errorf("оттоки: %w", err)
	}
	after := anchor.Period.EndsOn
	return domain.RestoreBalance(
		anchor.Snapshot.Balance,
		domain.FilterFlows(inflows, after, t0),
		domain.FilterFlows(outflows, after, t0),
	), nil
}

// freeCategories — свободные категории (necessity < ν*) с нормами R_c и фактом трат x_c
// текущего спринта. Перенос rollover в v0.3.1 отключён (PrevBudget = 0, см. шапку файла).
func (r *AdequacyRepo) freeCategories(ctx context.Context, period domain.Period, t0 time.Time) ([]domain.CategoryInput, domain.Money, error) {
	norms, err := r.q.CategoryNorms(ctx, sqlcgen.CategoryNormsParams{
		Before:   date(period.StartsOn),
		Quantile: r.params.Quantile,
	})
	if err != nil {
		return nil, 0, fmt.Errorf("нормы R_c: %w", err)
	}
	spentRows, err := r.q.CategorySpentBetween(ctx, sqlcgen.CategorySpentBetweenParams{
		FromDate:  date(period.StartsOn),
		UntilDate: date(t0),
	})
	if err != nil {
		return nil, 0, fmt.Errorf("факт трат x_c: %w", err)
	}
	spent := make(map[int32]domain.Money, len(spentRows))
	for _, s := range spentRows {
		spent[s.CategoryID] = unmoney(s.Spent)
	}

	var (
		categories  []domain.CategoryInput
		freeNormSum domain.Money
	)
	for _, n := range norms {
		if int(n.Necessity) >= r.params.NecessityThreshold {
			continue // необходимое защищается через Q_нужн, в панель A не входит (§2.4)
		}
		categories = append(categories, domain.CategoryInput{
			Name:  n.Name,
			RC:    unmoney(n.Rc),
			Spent: spent[n.ID],
			Carry: domain.Carry(n.Carry),
		})
		freeNormSum += unmoney(n.Rc)
	}
	return categories, freeNormSum, nil
}

// subscriptionsDue — подписки с вычисленным τ_u = последний платёж + period (§2.7).
func (r *AdequacyRepo) subscriptionsDue(ctx context.Context, t0 time.Time) ([]domain.SubscriptionDue, error) {
	rows, err := r.q.ListSubscriptionsWithLastPayment(ctx, date(t0))
	if err != nil {
		return nil, fmt.Errorf("подписки: %w", err)
	}
	var subs []domain.SubscriptionDue
	for _, u := range rows {
		if !u.LastPaid.Valid {
			continue // ни одного списания — τ_u не определён (см. шапку файла)
		}
		next, err := domain.AddISOPeriod(u.LastPaid.Time, u.Period)
		if err != nil {
			return nil, fmt.Errorf("подписка %q: %w", u.Name, err)
		}
		subs = append(subs, domain.SubscriptionDue{Amount: unmoney(u.Amount), NextDue: next})
	}
	return subs, nil
}

// goalPaces — открытые цели для F_цели (§4). У подушки (deadline IS NULL) дедлайн выводится
// из мягкого горизонта наполнения: D_g = t0 + fill_sprints·L.
func (r *AdequacyRepo) goalPaces(ctx context.Context, t0 time.Time) ([]domain.GoalPaceInput, error) {
	rows, err := r.q.ListOpenGoalsWithAccumulated(ctx, date(t0))
	if err != nil {
		return nil, fmt.Errorf("цели: %w", err)
	}
	var goals []domain.GoalPaceInput
	for _, g := range rows {
		deadline := t0.AddDate(0, 0, r.params.FillSprints*r.params.PeriodDays)
		if d := undatePtr(g.Deadline); d != nil {
			deadline = *d
		}
		goals = append(goals, domain.GoalPaceInput{
			Target:      unmoney(g.Target),
			Accumulated: unmoney(g.Accumulated),
			Deadline:    deadline,
		})
	}
	return goals, nil
}

// debtPaces — мои непогашенные долги с датой возврата для F_долг (§4).
// Долги без maturity_date в защиту не входят — они помечаются в панели B (🔴).
func (r *AdequacyRepo) debtPaces(ctx context.Context, t0 time.Time) ([]domain.DebtPaceInput, error) {
	rows, err := r.q.ListDebtsWithOwed(ctx, date(t0))
	if err != nil {
		return nil, fmt.Errorf("долги: %w", err)
	}
	var debts []domain.DebtPaceInput
	for _, d := range rows {
		maturity := undatePtr(d.MaturityDate)
		if unmoney(d.Owed) <= 0 || maturity == nil {
			continue
		}
		debts = append(debts, domain.DebtPaceInput{Owed: unmoney(d.Owed), Maturity: *maturity})
	}
	return debts, nil
}

// avgDailyOutflow — w̄ для Age of Money (§8): Σ оттоков за последние 2 спринта / (2L).
func (r *AdequacyRepo) avgDailyOutflow(ctx context.Context, t0 time.Time) (domain.Money, error) {
	window := 2 * r.params.PeriodDays
	total, err := r.q.SumOutflowsBetween(ctx, sqlcgen.SumOutflowsBetweenParams{
		After: date(t0.AddDate(0, 0, -window)),
		Until: date(t0),
	})
	if err != nil {
		return 0, fmt.Errorf("w̄: %w", err)
	}
	return domain.Money(math.Round(float64(unmoney(total)) / float64(window))), nil
}

// CommitmentRepo реализует domain.CommitmentRepository (вход панели B, §7).
type CommitmentRepo struct {
	q      *sqlcgen.Queries
	params config.Params
}

func (r *CommitmentRepo) LoadPanelBInput(ctx context.Context, accountID int, asOf time.Time) (domain.PanelBInput, error) {
	t0 := domain.Day(asOf)

	// A_своб нужен панели B для проверки покрытия подписок (§7): пересобираем вход
	// калькулятора достатка и снимаем защищённые оттоки — той же логикой, что и панель C.
	adequacy := &AdequacyRepo{q: r.q, params: r.params}
	ain, err := adequacy.LoadAdequacyInput(ctx, accountID, t0)
	if err != nil {
		return domain.PanelBInput{}, err
	}
	fNeed, fSubs, fGoals, fDebt := domain.ComputeProtected(ain)
	free := domain.FreePool(ain.Balance, fNeed, fSubs, fGoals, fDebt)

	in := domain.PanelBInput{
		T0:            t0,
		SprintDays:    r.params.PeriodDays,
		ReminderDays:  r.params.DeltaSubDays,
		FreeAvailable: free,
	}

	goalRows, err := r.q.ListOpenGoalsWithAccumulated(ctx, date(t0))
	if err != nil {
		return domain.PanelBInput{}, fmt.Errorf("цели: %w", err)
	}
	for _, g := range goalRows {
		in.Goals = append(in.Goals, domain.GoalBInput{
			Name:        g.Name,
			Target:      unmoney(g.Target),
			Accumulated: unmoney(g.Accumulated),
			CreatedAt:   undate(g.CreatedAt),
			Deadline:    undatePtr(g.Deadline),
		})
	}

	debtRows, err := r.q.ListDebtsWithOwed(ctx, date(t0))
	if err != nil {
		return domain.PanelBInput{}, fmt.Errorf("долги: %w", err)
	}
	for _, d := range debtRows {
		if unmoney(d.Owed) <= 0 {
			continue // погашен
		}
		in.Debts = append(in.Debts, domain.DebtBInput{
			Creditor:   d.Creditor,
			Amount:     unmoney(d.Amount),
			Owed:       unmoney(d.Owed),
			BorrowedOn: undate(d.Date),
			Maturity:   undatePtr(d.MaturityDate),
		})
	}

	subRows, err := r.q.ListSubscriptionsWithLastPayment(ctx, date(t0))
	if err != nil {
		return domain.PanelBInput{}, fmt.Errorf("подписки: %w", err)
	}
	for _, u := range subRows {
		if !u.LastPaid.Valid {
			continue // ни одного списания — τ_u не определён (см. шапку файла)
		}
		next, err := domain.AddISOPeriod(u.LastPaid.Time, u.Period)
		if err != nil {
			return domain.PanelBInput{}, fmt.Errorf("подписка %q: %w", u.Name, err)
		}
		in.Subscriptions = append(in.Subscriptions, domain.SubscriptionBInput{
			Name:    u.Name,
			Amount:  unmoney(u.Amount),
			NextDue: next,
		})
	}

	loanRows, err := r.q.ListLoansWithOutstanding(ctx, date(t0))
	if err != nil {
		return domain.PanelBInput{}, fmt.Errorf("дебиторка: %w", err)
	}
	for _, l := range loanRows {
		if unmoney(l.Outstanding) <= 0 {
			continue
		}
		in.Receivables = append(in.Receivables, domain.ReceivableBInput{
			Debtor:      l.Debtor,
			Outstanding: unmoney(l.Outstanding),
		})
	}

	expRows, err := r.q.ListExpectedIncomes(ctx, date(t0))
	if err != nil {
		return domain.PanelBInput{}, fmt.Errorf("ожидаемые доходы: %w", err)
	}
	for _, e := range expRows {
		in.Expected = append(in.Expected, domain.ExpectedIncomeBInput{
			Name:           e.Name,
			ExpectedOn:     undate(e.ExpectedOn),
			ExpectedAmount: unmoney(e.ExpectedAmount),
		})
	}

	return in, nil
}
