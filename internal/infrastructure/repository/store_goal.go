package repository

import (
	"context"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// GoalRepo реализует domain.GoalRepository.
type GoalRepo struct{ q *sqlcgen.Queries }

func (r *GoalRepo) Get(ctx context.Context, id int) (domain.Goal, error) {
	g, err := r.q.GetGoal(ctx, int32(id))
	if err != nil {
		return domain.Goal{}, notFound(err)
	}
	return domain.Goal{
		ID:        int(g.ID),
		Name:      g.Name,
		Target:    unmoney(g.Target),
		CreatedAt: undate(g.CreatedAt),
		Deadline:  undatePtr(g.Deadline),
		ClosedAt:  undatePtr(g.ClosedAt),
	}, nil
}

// Accumulated возвращает s_g = Σ взносов (COALESCE→0).
func (r *GoalRepo) Accumulated(ctx context.Context, goalID int) (domain.Money, error) {
	acc, err := r.q.GoalAccumulated(ctx, int32(goalID))
	if err != nil {
		return 0, err
	}
	return unmoney(acc), nil
}

func (r *GoalRepo) Create(ctx context.Context, g domain.Goal) (domain.Goal, error) {
	created, err := r.q.CreateGoal(ctx, sqlcgen.CreateGoalParams{
		Name:      g.Name,
		Target:    money(g.Target),
		CreatedAt: date(g.CreatedAt),
		Deadline:  datePtr(g.Deadline),
	})
	if err != nil {
		return domain.Goal{}, err
	}
	return domain.Goal{
		ID:        int(created.ID),
		Name:      created.Name,
		Target:    unmoney(created.Target),
		CreatedAt: undate(created.CreatedAt),
		Deadline:  undatePtr(created.Deadline),
		ClosedAt:  undatePtr(created.ClosedAt),
	}, nil
}

// GoalContributionRepo реализует domain.GoalContributionRepository.
type GoalContributionRepo struct{ q *sqlcgen.Queries }

func (r *GoalContributionRepo) Create(ctx context.Context, k domain.GoalContribution) (domain.GoalContribution, error) {
	created, err := r.q.CreateGoalContribution(ctx, sqlcgen.CreateGoalContributionParams{
		GoalID: int32(k.GoalID),
		Date:   date(k.Date),
		Amount: money(k.Amount),
	})
	if err != nil {
		return domain.GoalContribution{}, err
	}
	// Таблица goal_contributions не хранит description — возвращаем его как пришёл от вызова.
	return domain.GoalContribution{
		GoalID:      int(created.GoalID),
		Date:        undate(created.Date),
		Amount:      unmoney(created.Amount),
		Description: k.Description,
	}, nil
}
