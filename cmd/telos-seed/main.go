// Command telos-seed — наполнение БД из YAML-файла (формат — internal/infrastructure/backup):
// тот же файл, что пишет telos-dump, поэтому цикл «dump → правка руками → seed -reset»
// работает как бэкап/восстановление. Демо-данные — в seed.example.yaml.
//
// Идемпотентность: если в БД уже есть счёт — сид пропускается; для пересева нужен -reset
// (стирает данные всех таблиц, схему и миграции goose не трогает).
//
// Запуск:
//
//	$env:DATABASE_URL = "host=localhost port=5432 user=postgres password=... dbname=telos sslmode=disable"
//	go run ./cmd/telos-seed -file seed.example.yaml          # посеять в пустую БД
//	go run ./cmd/telos-seed -file my-backup.yaml -reset      # восстановить из бэкапа
package main

import (
	"context"
	"flag"
	"log"
	"os"

	"github.com/jackc/pgx/v5"

	"telos/internal/infrastructure/backup"
)

func main() {
	file := flag.String("file", "seed.example.yaml", "YAML-файл с данными (формат telos-dump)")
	reset := flag.Bool("reset", false, "очистить все таблицы перед сидом (TRUNCATE ... RESTART IDENTITY CASCADE)")
	flag.Parse()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL не задан (DSN подключения к PostgreSQL)")
	}

	f, err := backup.Load(*file)
	if err != nil {
		log.Fatalf("файл сида: %v", err)
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("подключение к БД: %v", err)
	}
	defer conn.Close(ctx)

	tx, err := conn.Begin(ctx)
	if err != nil {
		log.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	if *reset {
		if _, err := tx.Exec(ctx, `TRUNCATE
			accounts, periods, account_snapshots,
			income_categories, permanent_income_subcategories, variable_income_subcategories,
			permanent_incomes, variable_incomes,
			borrowed_money, debt_repayments,
			expense_categories, expense_subcategories, expenses, tags, expense_tags,
			subscriptions, subscription_payments,
			goals, goal_contributions, loans, loan_repayments
			RESTART IDENTITY CASCADE`); err != nil {
			log.Fatalf("reset: %v", err)
		}
		log.Println("-reset: все таблицы очищены (id сброшены, схема не тронута)")
	}

	var seeded bool
	if err := tx.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM accounts)`).Scan(&seeded); err != nil {
		log.Fatalf("проверка идемпотентности: %v", err)
	}
	if seeded {
		log.Println("в БД уже есть счёт — сид пропущен (для пересева запустите с флагом -reset)")
		return
	}

	if err := backup.Import(ctx, tx, f); err != nil {
		log.Fatalf("импорт: %v", err)
	}
	if err := tx.Commit(ctx); err != nil {
		log.Fatalf("commit: %v", err)
	}
	log.Printf("сид из %s накатан: счёт %q, периодов %d, категорий %d, трат %d, целей %d, подписок %d",
		*file, f.Account.Name, len(f.Periods), len(f.ExpenseCategories), len(f.Expenses), len(f.Goals), len(f.Subscriptions))
}
