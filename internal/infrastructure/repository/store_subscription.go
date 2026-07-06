package repository

import (
	"context"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// SubscriptionRepo реализует domain.SubscriptionRepository.
type SubscriptionRepo struct{ q *sqlcgen.Queries }

func (r *SubscriptionRepo) Create(ctx context.Context, s domain.Subscription) (domain.Subscription, error) {
	created, err := r.q.CreateSubscription(ctx, sqlcgen.CreateSubscriptionParams{
		Name:        s.Name,
		Amount:      money(s.Amount),
		Period:      s.Period,
		Description: text(s.Description),
	})
	if err != nil {
		return domain.Subscription{}, err
	}
	return domain.Subscription{
		ID:          int(created.ID),
		Name:        created.Name,
		Amount:      unmoney(created.Amount),
		Period:      created.Period,
		Description: untext(created.Description),
	}, nil
}

// SubscriptionPaymentRepo реализует domain.SubscriptionPaymentRepository.
type SubscriptionPaymentRepo struct{ q *sqlcgen.Queries }

func (r *SubscriptionPaymentRepo) Create(ctx context.Context, p domain.SubscriptionPayment) (domain.SubscriptionPayment, error) {
	created, err := r.q.CreateSubscriptionPayment(ctx, sqlcgen.CreateSubscriptionPaymentParams{
		SubscriptionID: int32(p.SubscriptionID),
		Date:           date(p.Date),
		Amount:         money(p.Amount),
	})
	if err != nil {
		return domain.SubscriptionPayment{}, err
	}
	return domain.SubscriptionPayment{
		SubscriptionID: int(created.SubscriptionID),
		Date:           undate(created.Date),
		Amount:         unmoney(created.Amount),
	}, nil
}
