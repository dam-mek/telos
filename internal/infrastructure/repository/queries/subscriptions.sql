-- name: CreateSubscription :one
INSERT INTO subscriptions (name, amount, period, description)
VALUES ($1, $2, $3, $4)
RETURNING id, name, amount, period, description;

-- name: CreateSubscriptionPayment :one
INSERT INTO subscription_payments (subscription_id, date, amount)
VALUES ($1, $2, $3)
RETURNING id, subscription_id, date, amount;
