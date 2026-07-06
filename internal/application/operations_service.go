package application

import (
	"context"
	"fmt"
	"time"

	"telos/internal/domain"
)

// OperationsService — сценарии ввода и журнала: трата (создание/правка/удаление),
// взнос в цель, создание цели, лента операций.
// Валидация — в доменных сущностях; инвариант целостности §11 проверяется здесь, у границы записи.
type OperationsService struct {
	expenses      domain.ExpenseRepository
	contributions domain.GoalContributionRepository
	goals         domain.GoalRepository
	operations    domain.OperationRepository
}

func NewOperationsService(
	expenses domain.ExpenseRepository,
	contributions domain.GoalContributionRepository,
	goals domain.GoalRepository,
	operations domain.OperationRepository,
) *OperationsService {
	return &OperationsService{expenses: expenses, contributions: contributions, goals: goals, operations: operations}
}

// RecordExpense валидирует и записывает трату.
func (s *OperationsService) RecordExpense(ctx context.Context, e domain.Expense) (domain.Expense, error) {
	if err := e.Validate(); err != nil {
		return domain.Expense{}, err
	}
	return s.expenses.Create(ctx, e)
}

// RecordGoalContribution валидирует взнос и проверяет инвариант 0 ≤ s_g ≤ S_g (§11):
// взнос не должен перекопить цель.
func (s *OperationsService) RecordGoalContribution(ctx context.Context, k domain.GoalContribution) (domain.GoalContribution, error) {
	if err := k.Validate(); err != nil {
		return domain.GoalContribution{}, err
	}
	goal, err := s.goals.Get(ctx, k.GoalID)
	if err != nil {
		return domain.GoalContribution{}, fmt.Errorf("get goal: %w", err)
	}
	accumulated, err := s.goals.Accumulated(ctx, k.GoalID)
	if err != nil {
		return domain.GoalContribution{}, fmt.Errorf("accumulated: %w", err)
	}
	if err := domain.CheckGoalAccumulation(accumulated+k.Amount, goal.Target); err != nil {
		return domain.GoalContribution{}, err // ErrOverfundGoal — сверх цели не копим (§4)
	}
	return s.contributions.Create(ctx, k)
}

// CreateGoal валидирует и создаёт цель.
func (s *OperationsService) CreateGoal(ctx context.Context, g domain.Goal) (domain.Goal, error) {
	if err := g.Validate(); err != nil {
		return domain.Goal{}, err
	}
	return s.goals.Create(ctx, g)
}

// ExpensePatch — частичное обновление траты (правка опечатки из журнала, §11).
// nil-поле означает «не менять».
type ExpensePatch struct {
	SubcategoryID *int
	Date          *time.Time
	Amount        *domain.Money
	Description   *string
}

// UpdateExpense накладывает патч на существующую трату и перепроверяет доменную валидацию.
func (s *OperationsService) UpdateExpense(ctx context.Context, id int, p ExpensePatch) (domain.Expense, error) {
	e, err := s.expenses.Get(ctx, id)
	if err != nil {
		return domain.Expense{}, err
	}
	if p.SubcategoryID != nil {
		e.SubcategoryID = *p.SubcategoryID
	}
	if p.Date != nil {
		e.Date = *p.Date
	}
	if p.Amount != nil {
		e.Amount = *p.Amount
	}
	if p.Description != nil {
		e.Description = *p.Description
	}
	if err := e.Validate(); err != nil {
		return domain.Expense{}, err
	}
	return s.expenses.Update(ctx, e)
}

// DeleteExpense удаляет трату вместе со связями с метками.
func (s *OperationsService) DeleteExpense(ctx context.Context, id int) error {
	return s.expenses.Delete(ctx, id)
}

// ListOperations возвращает ленту журнала за [from; to], свежие сверху, не более limit строк.
// Нулевые границы расширяются до «всей истории», limit ≤ 0 → 50.
func (s *OperationsService) ListOperations(ctx context.Context, from, to time.Time, limit int) ([]domain.Operation, error) {
	if from.IsZero() {
		from = time.Date(1970, 1, 1, 0, 0, 0, 0, time.UTC)
	}
	if to.IsZero() {
		to = time.Date(2999, 12, 31, 0, 0, 0, 0, time.UTC)
	}
	if limit <= 0 {
		limit = 50
	}
	return s.operations.List(ctx, from, to, limit)
}
