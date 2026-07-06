// Package http — тонкие HTTP-хендлеры (parse → service → respond) над сценариями application.
// Зависят от сервис-интерфейсов, объявленных здесь (consumer-defined), чтобы их было легко мокать.
package http

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"strconv"
	"time"

	"telos/internal/application"
	"telos/internal/domain"
)

const dateLayout = "2006-01-02"

// LedgerService — сценарии баланса, сверки и снятия снапшота.
type LedgerService interface {
	BalanceAsOf(ctx context.Context, accountID int, t time.Time) (domain.Money, error)
	ReconcilePeriod(ctx context.Context, accountID, periodID int) (domain.ReconResult, error)
	TakeSnapshot(ctx context.Context, accountID, periodID int, confirmed domain.Money) (domain.Snapshot, domain.ReconResult, error)
	Periods(ctx context.Context) ([]domain.Period, error)
}

// DashboardService — панели C и A.
type DashboardService interface {
	Dashboard(ctx context.Context, accountID int, asOf time.Time) (domain.PanelC, domain.PanelA, error)
}

// CommitmentsService — панель B.
type CommitmentsService interface {
	PanelB(ctx context.Context, accountID int, asOf time.Time) (domain.PanelB, error)
}

// OperationsService — сценарии ввода и журнала: трата (создание/правка/удаление),
// взнос в цель, создание цели, лента операций.
type OperationsService interface {
	RecordExpense(ctx context.Context, e domain.Expense) (domain.Expense, error)
	RecordGoalContribution(ctx context.Context, k domain.GoalContribution) (domain.GoalContribution, error)
	CreateGoal(ctx context.Context, g domain.Goal) (domain.Goal, error)
	UpdateExpense(ctx context.Context, id int, p application.ExpensePatch) (domain.Expense, error)
	DeleteExpense(ctx context.Context, id int) error
	ListOperations(ctx context.Context, from, to time.Time, limit int) ([]domain.Operation, error)
}

// CatalogService — справочники для форм ввода: категории трат с подкатегориями, метки.
type CatalogService interface {
	ExpenseCategories(ctx context.Context) ([]domain.ExpenseCategory, error)
	Tags(ctx context.Context) ([]domain.Tag, error)
}

// IncomeService — запись фактических доходов (постоянных и переменных).
type IncomeService interface {
	RecordPermanentIncome(ctx context.Context, i domain.PermanentIncome) (domain.PermanentIncome, error)
	RecordVariableIncome(ctx context.Context, i domain.VariableIncome) (domain.VariableIncome, error)
}

// SubscriptionService — конфиг подписки и списания по ней.
type SubscriptionService interface {
	CreateSubscription(ctx context.Context, s domain.Subscription) (domain.Subscription, error)
	RecordSubscriptionPayment(ctx context.Context, p domain.SubscriptionPayment) (domain.SubscriptionPayment, error)
}

// LoanService — займы/долги и возвраты по ним.
type LoanService interface {
	CreateLoan(ctx context.Context, l domain.Loan) (domain.Loan, error)
	CreateBorrowedMoney(ctx context.Context, b domain.BorrowedMoney) (domain.BorrowedMoney, error)
	RecordLoanRepayment(ctx context.Context, r domain.LoanRepayment) (domain.LoanRepayment, error)
	RecordDebtRepayment(ctx context.Context, r domain.DebtRepayment) (domain.DebtRepayment, error)
}

// TagService — конфиг меток и привязка к тратам.
type TagService interface {
	CreateTag(ctx context.Context, t domain.Tag) (domain.Tag, error)
	AttachTag(ctx context.Context, t domain.ExpenseTag) (domain.ExpenseTag, error)
}

// Handler держит сервисы и обслуживает эндпоинты.
type Handler struct {
	ledger       LedgerService
	dashboard    DashboardService
	commitments  CommitmentsService
	operations   OperationsService
	income       IncomeService
	subscription SubscriptionService
	loan         LoanService
	tag          TagService
	catalog      CatalogService
}

func NewHandler(
	l LedgerService,
	d DashboardService,
	c CommitmentsService,
	o OperationsService,
	inc IncomeService,
	sub SubscriptionService,
	loan LoanService,
	tag TagService,
	catalog CatalogService,
) *Handler {
	return &Handler{
		ledger:       l,
		dashboard:    d,
		commitments:  c,
		operations:   o,
		income:       inc,
		subscription: sub,
		loan:         loan,
		tag:          tag,
		catalog:      catalog,
	}
}

// GET /api/balance?account=1&as_of=2026-06-25
func (h *Handler) Balance(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.queryAccount(w, r)
	if !ok {
		return
	}
	asOf, ok := queryDate(w, r)
	if !ok {
		return
	}
	bal, err := h.ledger.BalanceAsOf(r.Context(), acc, asOf)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"account":         acc,
		"as_of":           asOf.Format(dateLayout),
		"balance_kopecks": int64(bal),
		"balance":         bal.String(),
	})
}

// GET /api/dashboard?account=1&as_of=2026-06-25 — панели C и A.
func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.queryAccount(w, r)
	if !ok {
		return
	}
	asOf, ok := queryDate(w, r)
	if !ok {
		return
	}
	c, a, err := h.dashboard.Dashboard(r.Context(), acc, asOf)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toDashboardResponse(c, a))
}

// GET /api/commitments?account=1&as_of=2026-06-25 — панель B.
func (h *Handler) Commitments(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.queryAccount(w, r)
	if !ok {
		return
	}
	asOf, ok := queryDate(w, r)
	if !ok {
		return
	}
	b, err := h.commitments.PanelB(r.Context(), acc, asOf)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toPanelBResponse(b))
}

// GET /api/reconcile?account=1&period=2 — сверка периода (§11).
func (h *Handler) Reconcile(w http.ResponseWriter, r *http.Request) {
	acc, ok := h.queryAccount(w, r)
	if !ok {
		return
	}
	period, err := queryInt(r, "period")
	if err != nil {
		writeError(w, http.StatusBadRequest, "period must be an integer")
		return
	}
	res, err := h.ledger.ReconcilePeriod(r.Context(), acc, period)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                res.OK(),
		"has_anchor":        res.HasAnchor,
		"restored_kopecks":  int64(res.Restored),
		"confirmed_kopecks": int64(res.Confirmed),
		"diff_kopecks":      int64(res.Diff),
		"diff":              res.Diff.String(),
	})
}

// POST /api/expenses — записать трату.
func (h *Handler) CreateExpense(w http.ResponseWriter, r *http.Request) {
	var req expenseRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	e, err := req.toDomain()
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	created, err := h.operations.RecordExpense(r.Context(), e)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// PATCH /api/expenses/{id} — правка траты (опечатка в сумме/дате, сценарий сверки §11).
func (h *Handler) UpdateExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	var req expensePatchRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	patch, err := req.toPatch()
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	updated, err := h.operations.UpdateExpense(r.Context(), id, patch)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, updated)
}

// DELETE /api/expenses/{id} — удалить трату вместе со связями с метками.
func (h *Handler) DeleteExpense(w http.ResponseWriter, r *http.Request) {
	id, ok := pathID(w, r)
	if !ok {
		return
	}
	if err := h.operations.DeleteExpense(r.Context(), id); err != nil {
		writeServiceError(w, err)
		return
	}
	w.WriteHeader(http.StatusNoContent)
}

// GET /api/operations?from=&to=&limit= — лента журнала, свежие сверху.
func (h *Handler) Operations(w http.ResponseWriter, r *http.Request) {
	from, ok := queryDateOpt(w, r, "from")
	if !ok {
		return
	}
	to, ok := queryDateOpt(w, r, "to")
	if !ok {
		return
	}
	limit := 0
	if v := r.URL.Query().Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil || n <= 0 {
			writeError(w, http.StatusBadRequest, "limit must be a positive integer")
			return
		}
		limit = min(n, 500)
	}
	ops, err := h.operations.ListOperations(r.Context(), from, to, limit)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toOperationsResponse(ops))
}

// GET /api/periods — все спринты (клиент ищет период по дате, напр. для снапшота).
func (h *Handler) Periods(w http.ResponseWriter, r *http.Request) {
	periods, err := h.ledger.Periods(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	out := make([]map[string]any, 0, len(periods))
	for _, p := range periods {
		out = append(out, map[string]any{
			"id":        p.ID,
			"number":    p.Number,
			"starts_on": p.StartsOn.Format(dateLayout),
			"ends_on":   p.EndsOn.Format(dateLayout),
		})
	}
	writeJSON(w, http.StatusOK, out)
}

// GET /api/expense-categories — категории трат с подкатегориями (формы ввода).
func (h *Handler) ExpenseCategories(w http.ResponseWriter, r *http.Request) {
	cats, err := h.catalog.ExpenseCategories(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toExpenseCategoriesResponse(cats))
}

// GET /api/tags — все метки.
func (h *Handler) Tags(w http.ResponseWriter, r *http.Request) {
	tags, err := h.catalog.Tags(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusOK, toTagsResponse(tags))
}

// POST /api/goal-contributions — записать взнос в цель (проверяется инвариант s_g ≤ S_g).
func (h *Handler) CreateGoalContribution(w http.ResponseWriter, r *http.Request) {
	var req goalContributionRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	k, err := req.toDomain()
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	created, err := h.operations.RecordGoalContribution(r.Context(), k)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/goals — создать цель.
func (h *Handler) CreateGoal(w http.ResponseWriter, r *http.Request) {
	var req goalRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	g, err := req.toDomain()
	if err != nil {
		writeError(w, http.StatusBadRequest, "dates must be YYYY-MM-DD")
		return
	}
	created, err := h.operations.CreateGoal(r.Context(), g)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/snapshots — снять снапшот на конец периода + сверка (§11).
func (h *Handler) CreateSnapshot(w http.ResponseWriter, r *http.Request) {
	var req snapshotRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	snap, recon, err := h.ledger.TakeSnapshot(r.Context(), req.Account, req.Period, domain.Money(req.BalanceKopecks))
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, map[string]any{
		"snapshot": snap,
		"reconcile": map[string]any{
			"ok":           recon.OK(),
			"has_anchor":   recon.HasAnchor,
			"diff_kopecks": int64(recon.Diff),
			"diff":         recon.Diff.String(),
		},
	})
}

// POST /api/permanent-incomes — записать постоянный доход.
func (h *Handler) CreatePermanentIncome(w http.ResponseWriter, r *http.Request) {
	var req incomeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	i, err := req.toPermanent()
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	created, err := h.income.RecordPermanentIncome(r.Context(), i)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/variable-incomes — записать переменный доход.
func (h *Handler) CreateVariableIncome(w http.ResponseWriter, r *http.Request) {
	var req incomeRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	i, err := req.toVariable()
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	created, err := h.income.RecordVariableIncome(r.Context(), i)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/subscriptions — создать подписку.
func (h *Handler) CreateSubscription(w http.ResponseWriter, r *http.Request) {
	var req subscriptionRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	created, err := h.subscription.CreateSubscription(r.Context(), req.toDomain())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/subscription-payments — записать списание по подписке.
func (h *Handler) CreateSubscriptionPayment(w http.ResponseWriter, r *http.Request) {
	var req subscriptionPaymentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	p, err := req.toDomain()
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	created, err := h.subscription.RecordSubscriptionPayment(r.Context(), p)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/loans — создать выданный заём (я дал в долг).
func (h *Handler) CreateLoan(w http.ResponseWriter, r *http.Request) {
	var req loanRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	l, err := req.toDomain()
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	created, err := h.loan.CreateLoan(r.Context(), l)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/borrowed-money — создать взятый долг (я взял в долг).
func (h *Handler) CreateBorrowedMoney(w http.ResponseWriter, r *http.Request) {
	var req borrowedMoneyRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	b, err := req.toDomain()
	if err != nil {
		writeError(w, http.StatusBadRequest, "dates must be YYYY-MM-DD")
		return
	}
	created, err := h.loan.CreateBorrowedMoney(r.Context(), b)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/loan-repayments — записать возврат выданного мной займа.
func (h *Handler) CreateLoanRepayment(w http.ResponseWriter, r *http.Request) {
	var req loanRepaymentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	rep, err := req.toDomain()
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	created, err := h.loan.RecordLoanRepayment(r.Context(), rep)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/debt-repayments — записать мой возврат взятого долга.
func (h *Handler) CreateDebtRepayment(w http.ResponseWriter, r *http.Request) {
	var req debtRepaymentRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	rep, err := req.toDomain()
	if err != nil {
		writeError(w, http.StatusBadRequest, "date must be YYYY-MM-DD")
		return
	}
	created, err := h.loan.RecordDebtRepayment(r.Context(), rep)
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/tags — создать метку.
func (h *Handler) CreateTag(w http.ResponseWriter, r *http.Request) {
	var req tagRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	created, err := h.tag.CreateTag(r.Context(), req.toDomain())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// POST /api/expense-tags — навесить метку на трату.
func (h *Handler) AttachExpenseTag(w http.ResponseWriter, r *http.Request) {
	var req expenseTagRequest
	if !decodeJSON(w, r, &req) {
		return
	}
	created, err := h.tag.AttachTag(r.Context(), req.toDomain())
	if err != nil {
		writeServiceError(w, err)
		return
	}
	writeJSON(w, http.StatusCreated, created)
}

// ─────────────── helpers ───────────────

func decodeJSON(w http.ResponseWriter, r *http.Request, dst any) bool {
	if err := json.NewDecoder(r.Body).Decode(dst); err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body")
		return false
	}
	return true
}

func (h *Handler) queryAccount(w http.ResponseWriter, r *http.Request) (int, bool) {
	acc, err := queryInt(r, "account")
	if err != nil {
		writeError(w, http.StatusBadRequest, "account must be an integer")
		return 0, false
	}
	return acc, true
}

func queryInt(r *http.Request, key string) (int, error) {
	return strconv.Atoi(r.URL.Query().Get(key))
}

// pathID читает {id} из пути; при ошибке пишет 400 и возвращает false.
func pathID(w http.ResponseWriter, r *http.Request) (int, bool) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "id must be a positive integer")
		return 0, false
	}
	return id, true
}

// queryDateOpt читает необязательную дату (YYYY-MM-DD); пусто → нулевая time.Time.
func queryDateOpt(w http.ResponseWriter, r *http.Request, key string) (time.Time, bool) {
	v := r.URL.Query().Get(key)
	if v == "" {
		return time.Time{}, true
	}
	t, err := time.Parse(dateLayout, v)
	if err != nil {
		writeError(w, http.StatusBadRequest, key+" must be YYYY-MM-DD")
		return time.Time{}, false
	}
	return t, true
}

// queryDate читает as_of (YYYY-MM-DD); при отсутствии — сегодня. Возвращает false и пишет 400 при ошибке.
func queryDate(w http.ResponseWriter, r *http.Request) (time.Time, bool) {
	v := r.URL.Query().Get("as_of")
	if v == "" {
		return domain.Day(time.Now()), true
	}
	t, err := time.Parse(dateLayout, v)
	if err != nil {
		writeError(w, http.StatusBadRequest, "as_of must be YYYY-MM-DD")
		return time.Time{}, false
	}
	return t, true
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// writeServiceError мапит доменные ошибки на HTTP-коды:
//
//	валидация ввода → 400; нарушение инварианта / отсутствие снапшота → 422; прочее → 500.
func writeServiceError(w http.ResponseWriter, err error) {
	switch {
	case errors.Is(err, domain.ErrNotFound):
		writeError(w, http.StatusNotFound, "record not found")
	case errors.Is(err, domain.ErrNoSnapshot):
		writeError(w, http.StatusUnprocessableEntity, "no snapshot: balance is undefined without an anchor snapshot")
	case errors.Is(err, domain.ErrNoPeriod):
		writeError(w, http.StatusUnprocessableEntity, "no period contains the requested date")
	case errors.Is(err, domain.ErrOverfundGoal), errors.Is(err, domain.ErrNegativeAccumulation):
		writeError(w, http.StatusUnprocessableEntity, err.Error())
	case errors.Is(err, domain.ErrNonPositiveAmount),
		errors.Is(err, domain.ErrInvalidReference),
		errors.Is(err, domain.ErrMissingDate),
		errors.Is(err, domain.ErrEmptyName),
		errors.Is(err, domain.ErrNonPositiveTarget),
		errors.Is(err, domain.ErrEmptyCounterparty),
		errors.Is(err, domain.ErrEmptyPeriod),
		errors.Is(err, domain.ErrInvalidPeriod):
		writeError(w, http.StatusBadRequest, err.Error())
	default:
		writeError(w, http.StatusInternalServerError, err.Error())
	}
}
