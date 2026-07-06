// Command telos-dump — бэкап: выгружает всё содержимое БД в YAML-файл того же формата,
// который читает telos-seed. Восстановление: go run ./cmd/telos-seed -file <бэкап> -reset.
//
// Запуск:
//
//	$env:DATABASE_URL = "host=localhost port=5432 user=postgres password=... dbname=telos sslmode=disable"
//	go run ./cmd/telos-dump                     # → telos-backup-ГГГГ-ММ-ДД.yaml
//	go run ./cmd/telos-dump -o my-backup.yaml   # свой путь
//	go run ./cmd/telos-dump -o -                # в stdout
package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"os"
	"time"

	"github.com/jackc/pgx/v5"

	"telos/internal/infrastructure/backup"
)

func main() {
	out := flag.String("o", "", "куда писать бэкап (по умолчанию telos-backup-ГГГГ-ММ-ДД.yaml; «-» = stdout)")
	flag.Parse()

	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL не задан (DSN подключения к PostgreSQL)")
	}

	ctx := context.Background()
	conn, err := pgx.Connect(ctx, dsn)
	if err != nil {
		log.Fatalf("подключение к БД: %v", err)
	}
	defer conn.Close(ctx)

	// Read-only транзакция — консистентный снимок всех таблиц на один момент.
	tx, err := conn.BeginTx(ctx, pgx.TxOptions{AccessMode: pgx.ReadOnly})
	if err != nil {
		log.Fatalf("begin: %v", err)
	}
	defer func() { _ = tx.Rollback(ctx) }()

	f, err := backup.Export(ctx, tx)
	if err != nil {
		log.Fatalf("экспорт: %v", err)
	}

	if *out == "-" {
		raw, err := backup.Marshal(f)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Print(string(raw))
		return
	}

	path := *out
	if path == "" {
		path = "telos-backup-" + time.Now().Format("2006-01-02") + ".yaml"
	}
	if err := backup.Save(path, f); err != nil {
		log.Fatal(err)
	}
	log.Printf("бэкап записан: %s (периодов %d, трат %d, целей %d, подписок %d)",
		path, len(f.Periods), len(f.Expenses), len(f.Goals), len(f.Subscriptions))
}
