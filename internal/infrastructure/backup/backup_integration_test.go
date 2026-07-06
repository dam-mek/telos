//go:build integration

// Интеграционный round-trip бэкапа: Import(seed.example.yaml) → Export → тот же YAML.
// Работает в транзакции с TRUNCATE и откатом (см. repository/aggregates_integration_test.go).
//
//	$env:DATABASE_URL = "host=localhost port=5432 user=postgres password=... dbname=telos sslmode=disable"
//	go test -tags integration ./internal/infrastructure/backup/...
package backup

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestImportExport_RoundTrip(t *testing.T) {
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

	if _, err := tx.Exec(ctx, `TRUNCATE
		accounts, periods, account_snapshots,
		income_categories, permanent_income_subcategories, variable_income_subcategories,
		permanent_incomes, variable_incomes,
		borrowed_money, debt_repayments,
		expense_categories, expense_subcategories, expenses, tags, expense_tags,
		subscriptions, subscription_payments,
		goals, goal_contributions, loans, loan_repayments
		CASCADE`); err != nil {
		t.Fatalf("truncate: %v", err)
	}

	orig, err := Load(filepath.Join("..", "..", "..", "seed.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	if err := Import(ctx, tx, orig); err != nil {
		t.Fatalf("import: %v", err)
	}
	exported, err := Export(ctx, tx)
	if err != nil {
		t.Fatalf("export: %v", err)
	}

	// Сравниваем сериализованную форму: она нормализует nil/пустые срезы.
	origYAML, err := Marshal(orig)
	if err != nil {
		t.Fatal(err)
	}
	exportedYAML, err := Marshal(exported)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(origYAML, exportedYAML) {
		t.Errorf("Import → Export исказил данные:\n── исходный файл:\n%s\n── экспорт из БД:\n%s", origYAML, exportedYAML)
	}
}
