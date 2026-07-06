//go:build integration

// Интеграционные тесты слоя БД. Гоняются только с реальным PostgreSQL:
//
//	$env:DATABASE_URL = "postgres://postgres:ПАРОЛЬ@localhost:5432/telos?sslmode=disable"
//	go test -tags integration ./internal/infrastructure/db/...
//
// Без тега integration обычный `go test ./...` их не компилирует и не запускает.
package db

import (
	"context"
	"os"
	"testing"
)

// dsn берёт строку подключения из окружения; если её нет — тест пропускается.
func dsn(t *testing.T) string {
	t.Helper()
	v := os.Getenv("DATABASE_URL")
	if v == "" {
		t.Skip("DATABASE_URL не задан — пропускаю интеграционный тест")
	}
	return v
}

func TestPool_SmokeConnect(t *testing.T) {
	ctx := context.Background()
	pool, err := NewPool(ctx, dsn(t))
	if err != nil {
		t.Fatalf("подключение: %v", err)
	}
	defer pool.Close()

	// Миграция создаёт 21 таблицу — проверяем, что схема накатилась и запрос проходит.
	var tables int
	err = pool.QueryRow(ctx,
		`SELECT count(*) FROM information_schema.tables WHERE table_schema = 'public'`,
	).Scan(&tables)
	if err != nil {
		t.Fatalf("запрос к схеме: %v", err)
	}
	if tables == 0 {
		t.Fatal("в схеме public нет таблиц — миграция не применена?")
	}
	t.Logf("ok: в схеме public %d таблиц", tables)
}
