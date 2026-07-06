package http

import "net/http"

// NewRouter монтирует read-эндпоинты дашборда на stdlib-мультиплексор (роутинг Go 1.22+).
func NewRouter(h *Handler) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", serveIndex) // мини-дашборд (read-only UI поверх /api/*)
	mux.HandleFunc("GET /api/balance", h.Balance)
	mux.HandleFunc("GET /api/dashboard", h.Dashboard)
	mux.HandleFunc("GET /api/commitments", h.Commitments)
	mux.HandleFunc("GET /api/reconcile", h.Reconcile)
	mux.HandleFunc("GET /api/operations", h.Operations)
	mux.HandleFunc("GET /api/periods", h.Periods)
	mux.HandleFunc("GET /api/expense-categories", h.ExpenseCategories)
	mux.HandleFunc("GET /api/tags", h.Tags)

	mux.HandleFunc("POST /api/expenses", h.CreateExpense)
	mux.HandleFunc("PATCH /api/expenses/{id}", h.UpdateExpense)
	mux.HandleFunc("DELETE /api/expenses/{id}", h.DeleteExpense)
	mux.HandleFunc("POST /api/goal-contributions", h.CreateGoalContribution)
	mux.HandleFunc("POST /api/goals", h.CreateGoal)
	mux.HandleFunc("POST /api/snapshots", h.CreateSnapshot)

	mux.HandleFunc("POST /api/permanent-incomes", h.CreatePermanentIncome)
	mux.HandleFunc("POST /api/variable-incomes", h.CreateVariableIncome)
	mux.HandleFunc("POST /api/subscriptions", h.CreateSubscription)
	mux.HandleFunc("POST /api/subscription-payments", h.CreateSubscriptionPayment)
	mux.HandleFunc("POST /api/loans", h.CreateLoan)
	mux.HandleFunc("POST /api/borrowed-money", h.CreateBorrowedMoney)
	mux.HandleFunc("POST /api/loan-repayments", h.CreateLoanRepayment)
	mux.HandleFunc("POST /api/debt-repayments", h.CreateDebtRepayment)
	mux.HandleFunc("POST /api/tags", h.CreateTag)
	mux.HandleFunc("POST /api/expense-tags", h.AttachExpenseTag)
	return mux
}
