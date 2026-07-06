-- name: GetGoal :one
SELECT id, name, target, created_at, deadline, closed_at
FROM goals
WHERE id = $1;

-- name: CreateGoal :one
INSERT INTO goals (name, target, created_at, deadline)
VALUES ($1, $2, $3, $4)
RETURNING id, name, target, created_at, deadline, closed_at;

-- name: GoalAccumulated :one
-- s_g = Σ взносов по цели (set_notation §3). COALESCE → 0, если взносов нет.
SELECT COALESCE(SUM(amount), 0)::numeric AS accumulated
FROM goal_contributions
WHERE goal_id = $1;

-- name: CreateGoalContribution :one
INSERT INTO goal_contributions (goal_id, date, amount)
VALUES ($1, $2, $3)
RETURNING id, goal_id, date, amount;
