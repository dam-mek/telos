// Command telos-api — HTTP-сервер Telos. Собирает все слои (DI) и слушает порт.
//
// Запуск:
//
//	$env:DATABASE_URL = "host=localhost port=5432 user=postgres password=... dbname=telos sslmode=disable"
//	go run ./cmd/telos-api
package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"telos/internal/application"
	"telos/internal/infrastructure/config"
	"telos/internal/infrastructure/db"
	httpapi "telos/internal/infrastructure/http"
	"telos/internal/infrastructure/repository"
)

func main() {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		log.Fatal("DATABASE_URL не задан (DSN подключения к PostgreSQL)")
	}

	// Параметры методологии (L, p*, ν*, …); путь можно переопределить через TELOS_PARAMS.
	paramsPath := os.Getenv("TELOS_PARAMS")
	if paramsPath == "" {
		paramsPath = "params.yaml"
	}
	params, err := config.Load(paramsPath)
	if err != nil {
		log.Fatalf("параметры методологии: %v", err)
	}

	ctx := context.Background()
	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		log.Fatalf("подключение к БД: %v", err)
	}
	defer pool.Close()

	// Инфраструктура → приложение → домен. Репозитории реализуют доменные порты.
	repos := repository.New(pool, params)

	tag := application.NewTagService(repos.Tags, repos.ExpenseTags)
	loan := application.NewLoanService(repos.Loans, repos.BorrowedMoney, repos.LoanRepayments, repos.DebtRepayments)
	ledger := application.NewLedgerService(repos.Snapshots, repos.Flows, repos.Periods)
	income := application.NewIncomeService(repos.PermanentIncomes, repos.VariableIncomes)
	catalog := application.NewCatalogService(repos.ExpenseCategories, repos.Tags)
	dashboard := application.NewDashboardService(repos.Adequacy)
	operations := application.NewOperationsService(repos.Expenses, repos.GoalContributions, repos.Goals, repos.Operations)
	commitments := application.NewCommitmentsService(repos.Commitments)
	subscription := application.NewSubscriptionService(repos.Subscriptions, repos.SubscriptionPayments)

	handler := httpapi.NewHandler(ledger, dashboard, commitments, operations, income, subscription, loan, tag, catalog)

	addr := os.Getenv("TELOS_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	token := os.Getenv("TELOS_API_TOKEN")
	if token == "" {
		log.Print("TELOS_API_TOKEN не задан — /api/* доступен без авторизации (режим разработки)")
	}
	srv := &http.Server{
		Addr:              addr,
		Handler:           httpapi.WithMiddleware(httpapi.WithAuth(httpapi.NewRouter(handler), token), log.Default()),
		ReadHeaderTimeout: 5 * time.Second,
	}

	log.Printf("telos-api слушает %s", addr)
	if err := srv.ListenAndServe(); err != nil {
		log.Fatalf("сервер остановлен: %v", err)
	}
}
