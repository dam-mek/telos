//go:build integration

// Интеграционные тесты репозиториев на реальном PostgreSQL. Каждый тест работает в транзакции,
// которая откатывается в конце — БД не засоряется. Запуск:
//
//	$env:DATABASE_URL = "host=localhost port=5432 user=postgres password=ПАРОЛЬ dbname=telos sslmode=disable"
//	go test -tags integration ./internal/infrastructure/repository/...
package repository

import (
	"context"
	"os"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"telos/internal/domain"
	"telos/internal/infrastructure/config"
)

func rub(r float64) domain.Money               { return domain.RublesToMoney(r) }
func day(y int, m time.Month, d int) time.Time { return time.Date(y, m, d, 0, 0, 0, 0, time.UTC) }

// openTx даёт репозитории поверх транзакции с гарантированным откатом.
func openTx(t *testing.T) (context.Context, pgx.Tx, *Repositories) {
	t.Helper()
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		t.Skip("DATABASE_URL не задан — пропускаю интеграционный тест")
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		t.Fatalf("пул: %v", err)
	}
	t.Cleanup(pool.Close)
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatalf("begin: %v", err)
	}
	t.Cleanup(func() { _ = tx.Rollback(ctx) })
	return ctx, tx, New(tx, config.Default())
}

func TestAccountRoundTrip(t *testing.T) {
	ctx, _, repos := openTx(t)

	created, err := repos.Accounts.Create(ctx, domain.Account{Name: "Основной", Currency: "RUB", Description: "тест"})
	if err != nil {
		t.Fatal(err)
	}
	if created.ID == 0 {
		t.Fatal("ожидали сгенерированный id")
	}

	got, err := repos.Accounts.Get(ctx, created.ID)
	if err != nil {
		t.Fatal(err)
	}
	if got.Name != "Основной" || got.Currency != "RUB" || got.Description != "тест" {
		t.Errorf("прочитан не тот счёт: %+v", got)
	}
}

// Проверяет кодек Money на записи (взносы) и на чтении numeric-агрегата (SUM).
func TestGoalAccumulated_MoneyPrecision(t *testing.T) {
	ctx, _, repos := openTx(t)

	goal, err := repos.Goals.Create(ctx, domain.Goal{Name: "MacBook", Target: rub(100000), CreatedAt: day(2026, 4, 3)})
	if err != nil {
		t.Fatal(err)
	}
	for _, amt := range []domain.Money{rub(20000), rub(15000.50)} {
		if _, err := repos.GoalContributions.Create(ctx, domain.GoalContribution{GoalID: goal.ID, Date: day(2026, 6, 20), Amount: amt}); err != nil {
			t.Fatal(err)
		}
	}

	acc, err := repos.Goals.Accumulated(ctx, goal.ID)
	if err != nil {
		t.Fatal(err)
	}
	if want := rub(35000.50); acc != want {
		t.Errorf("s_g = %s, want %s (точность копейки потеряна?)", acc, want)
	}
}

// Проверяет JOIN снапшотов с периодами (SnapshotAnchor) и round-trip баланса/даты.
func TestSnapshotAnchor_JOIN(t *testing.T) {
	ctx, tx, repos := openTx(t)

	acct, err := repos.Accounts.Create(ctx, domain.Account{Name: "Счёт", Currency: "RUB"})
	if err != nil {
		t.Fatal(err)
	}
	var periodID int
	if err := tx.QueryRow(ctx,
		`INSERT INTO periods (number, starts_on, ends_on) VALUES ($1, $2, $3) RETURNING id`,
		99999, day(2026, 6, 12), day(2026, 6, 25),
	).Scan(&periodID); err != nil {
		t.Fatal(err)
	}

	if _, err := repos.Snapshots.Create(ctx, domain.Snapshot{AccountID: acct.ID, PeriodID: periodID, Balance: rub(67000)}); err != nil {
		t.Fatal(err)
	}

	anchors, err := repos.Snapshots.ListByAccount(ctx, acct.ID)
	if err != nil {
		t.Fatal(err)
	}
	if len(anchors) != 1 {
		t.Fatalf("ожидали 1 якорь, получили %d", len(anchors))
	}
	a := anchors[0]
	if a.Snapshot.Balance != rub(67000) {
		t.Errorf("balance = %s, want 67000.00 ₽", a.Snapshot.Balance)
	}
	if !a.Period.EndsOn.Equal(day(2026, 6, 25)) {
		t.Errorf("period.EndsOn = %s, want 2026-06-25", a.Period.EndsOn)
	}
}

// Проверяет Money round-trip на типичном write-пути (трата с дробными копейками).
func TestExpense_MoneyRoundTrip(t *testing.T) {
	ctx, tx, repos := openTx(t)

	var catID, subID int
	if err := tx.QueryRow(ctx,
		`INSERT INTO expense_categories (name, necessity) VALUES ('тест', 1) RETURNING id`,
	).Scan(&catID); err != nil {
		t.Fatal(err)
	}
	if err := tx.QueryRow(ctx,
		`INSERT INTO expense_subcategories (expense_category_id, name) VALUES ($1, 'тест') RETURNING id`, catID,
	).Scan(&subID); err != nil {
		t.Fatal(err)
	}

	got, err := repos.Expenses.Create(ctx, domain.Expense{
		SubcategoryID: subID, Date: day(2026, 6, 22), Amount: rub(1234.56), Description: "кофе",
	})
	if err != nil {
		t.Fatal(err)
	}
	if got.Amount != rub(1234.56) {
		t.Errorf("amount = %s, want 1234.56 ₽", got.Amount)
	}
}
