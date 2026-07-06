package application

import (
	"context"

	"telos/internal/domain"
)

// SubscriptionService — конфиг подписки и фактические списания по ней (§7, решение S).
type SubscriptionService struct {
	subscriptions domain.SubscriptionRepository
	payments      domain.SubscriptionPaymentRepository
}

func NewSubscriptionService(
	subscriptions domain.SubscriptionRepository,
	payments domain.SubscriptionPaymentRepository,
) *SubscriptionService {
	return &SubscriptionService{subscriptions: subscriptions, payments: payments}
}

// CreateSubscription валидирует и создаёт подписку.
func (s *SubscriptionService) CreateSubscription(ctx context.Context, sub domain.Subscription) (domain.Subscription, error) {
	if err := sub.Validate(); err != nil {
		return domain.Subscription{}, err
	}
	return s.subscriptions.Create(ctx, sub)
}

// RecordSubscriptionPayment валидирует и записывает списание по подписке.
func (s *SubscriptionService) RecordSubscriptionPayment(ctx context.Context, p domain.SubscriptionPayment) (domain.SubscriptionPayment, error) {
	if err := p.Validate(); err != nil {
		return domain.SubscriptionPayment{}, err
	}
	return s.payments.Create(ctx, p)
}
