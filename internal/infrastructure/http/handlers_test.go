package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"telos/internal/application"
	"telos/internal/domain"
)

// ─────────────── моки сервисов ───────────────

type mockLedger struct {
	balance    domain.Money
	balErr     error
	recon      domain.ReconResult
	reconErr   error
	snap       domain.Snapshot
	snapRecon  domain.ReconResult
	snapErr    error
	periods    []domain.Period
	periodsErr error
}

func (m *mockLedger) BalanceAsOf(context.Context, int, time.Time) (domain.Money, error) {
	return m.balance, m.balErr
}
func (m *mockLedger) ReconcilePeriod(context.Context, int, int) (domain.ReconResult, error) {
	return m.recon, m.reconErr
}
func (m *mockLedger) TakeSnapshot(context.Context, int, int, domain.Money) (domain.Snapshot, domain.ReconResult, error) {
	return m.snap, m.snapRecon, m.snapErr
}
func (m *mockLedger) Periods(context.Context) ([]domain.Period, error) {
	return m.periods, m.periodsErr
}

type mockDashboard struct {
	c   domain.PanelC
	a   domain.PanelA
	err error
}

func (m *mockDashboard) Dashboard(context.Context, int, time.Time) (domain.PanelC, domain.PanelA, error) {
	return m.c, m.a, m.err
}

type mockCommitments struct {
	b   domain.PanelB
	err error
}

func (m *mockCommitments) PanelB(context.Context, int, time.Time) (domain.PanelB, error) {
	return m.b, m.err
}

type mockOperations struct {
	expense      domain.Expense
	expErr       error
	contribution domain.GoalContribution
	contribErr   error
	goal         domain.Goal
	goalErr      error
	patch        application.ExpensePatch
	patchErr     error
	deletedID    int
	deleteErr    error
	ops          []domain.Operation
	opsLimit     int
	opsErr       error
}

func (m *mockOperations) RecordExpense(context.Context, domain.Expense) (domain.Expense, error) {
	return m.expense, m.expErr
}
func (m *mockOperations) RecordGoalContribution(context.Context, domain.GoalContribution) (domain.GoalContribution, error) {
	return m.contribution, m.contribErr
}
func (m *mockOperations) CreateGoal(context.Context, domain.Goal) (domain.Goal, error) {
	return m.goal, m.goalErr
}
func (m *mockOperations) UpdateExpense(_ context.Context, _ int, p application.ExpensePatch) (domain.Expense, error) {
	m.patch = p
	return m.expense, m.patchErr
}
func (m *mockOperations) DeleteExpense(_ context.Context, id int) error {
	m.deletedID = id
	return m.deleteErr
}
func (m *mockOperations) ListOperations(_ context.Context, _, _ time.Time, limit int) ([]domain.Operation, error) {
	m.opsLimit = limit
	return m.ops, m.opsErr
}

type mockCatalog struct {
	categories []domain.ExpenseCategory
	catErr     error
	tags       []domain.Tag
	tagsErr    error
}

func (m *mockCatalog) ExpenseCategories(context.Context) ([]domain.ExpenseCategory, error) {
	return m.categories, m.catErr
}
func (m *mockCatalog) Tags(context.Context) ([]domain.Tag, error) {
	return m.tags, m.tagsErr
}

type mockIncome struct {
	perm    domain.PermanentIncome
	permErr error
	vari    domain.VariableIncome
	variErr error
}

func (m *mockIncome) RecordPermanentIncome(context.Context, domain.PermanentIncome) (domain.PermanentIncome, error) {
	return m.perm, m.permErr
}
func (m *mockIncome) RecordVariableIncome(context.Context, domain.VariableIncome) (domain.VariableIncome, error) {
	return m.vari, m.variErr
}

type mockSubscription struct {
	sub    domain.Subscription
	subErr error
	pay    domain.SubscriptionPayment
	payErr error
}

func (m *mockSubscription) CreateSubscription(context.Context, domain.Subscription) (domain.Subscription, error) {
	return m.sub, m.subErr
}
func (m *mockSubscription) RecordSubscriptionPayment(context.Context, domain.SubscriptionPayment) (domain.SubscriptionPayment, error) {
	return m.pay, m.payErr
}

type mockLoan struct {
	loan       domain.Loan
	loanErr    error
	borrowed   domain.BorrowedMoney
	borrowErr  error
	loanRep    domain.LoanRepayment
	loanRepErr error
	debtRep    domain.DebtRepayment
	debtRepErr error
}

func (m *mockLoan) CreateLoan(context.Context, domain.Loan) (domain.Loan, error) {
	return m.loan, m.loanErr
}
func (m *mockLoan) CreateBorrowedMoney(context.Context, domain.BorrowedMoney) (domain.BorrowedMoney, error) {
	return m.borrowed, m.borrowErr
}
func (m *mockLoan) RecordLoanRepayment(context.Context, domain.LoanRepayment) (domain.LoanRepayment, error) {
	return m.loanRep, m.loanRepErr
}
func (m *mockLoan) RecordDebtRepayment(context.Context, domain.DebtRepayment) (domain.DebtRepayment, error) {
	return m.debtRep, m.debtRepErr
}

type mockTag struct {
	tag       domain.Tag
	tagErr    error
	attached  domain.ExpenseTag
	attachErr error
}

func (m *mockTag) CreateTag(context.Context, domain.Tag) (domain.Tag, error) {
	return m.tag, m.tagErr
}
func (m *mockTag) AttachTag(context.Context, domain.ExpenseTag) (domain.ExpenseTag, error) {
	return m.attached, m.attachErr
}

// ─────────────── хелперы ───────────────

type mocks struct {
	ledger       *mockLedger
	dashboard    *mockDashboard
	commitments  *mockCommitments
	operations   *mockOperations
	income       *mockIncome
	subscription *mockSubscription
	loan         *mockLoan
	tag          *mockTag
	catalog      *mockCatalog
}

func newMocks() mocks {
	return mocks{
		&mockLedger{}, &mockDashboard{}, &mockCommitments{}, &mockOperations{},
		&mockIncome{}, &mockSubscription{}, &mockLoan{}, &mockTag{}, &mockCatalog{},
	}
}

func (m mocks) handler() *Handler {
	return NewHandler(m.ledger, m.dashboard, m.commitments, m.operations,
		m.income, m.subscription, m.loan, m.tag, m.catalog)
}

func do(h *Handler, method, target, body string) *httptest.ResponseRecorder {
	var r *http.Request
	if body == "" {
		r = httptest.NewRequest(method, target, nil)
	} else {
		r = httptest.NewRequest(method, target, strings.NewReader(body))
	}
	rec := httptest.NewRecorder()
	NewRouter(h).ServeHTTP(rec, r)
	return rec
}

func decode(t *testing.T, rec *httptest.ResponseRecorder) map[string]any {
	t.Helper()
	var m map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &m); err != nil {
		t.Fatalf("невалидный JSON: %v (%s)", err, rec.Body.String())
	}
	return m
}

// ─────────────── GET ───────────────

func TestBalance_OK(t *testing.T) {
	m := newMocks()
	m.ledger.balance = domain.RublesToMoney(67000)
	rec := do(m.handler(), http.MethodGet, "/api/balance?account=1&as_of=2026-06-25", "")

	if rec.Code != http.StatusOK {
		t.Fatalf("код %d, want 200", rec.Code)
	}
	body := decode(t, rec)
	if body["balance_kopecks"].(float64) != 6700000 {
		t.Errorf("balance_kopecks = %v, want 6700000", body["balance_kopecks"])
	}
	if body["balance"] != "67000.00 ₽" {
		t.Errorf("balance = %v, want 67000.00 ₽", body["balance"])
	}
}

func TestBalance_MissingAccount(t *testing.T) {
	if rec := do(newMocks().handler(), http.MethodGet, "/api/balance", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("без account: код %d, want 400", rec.Code)
	}
}

func TestBalance_BadDate(t *testing.T) {
	if rec := do(newMocks().handler(), http.MethodGet, "/api/balance?account=1&as_of=25.06.2026", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("кривая дата: код %d, want 400", rec.Code)
	}
}

func TestBalance_NoSnapshot(t *testing.T) {
	m := newMocks()
	m.ledger.balErr = domain.ErrNoSnapshot
	if rec := do(m.handler(), http.MethodGet, "/api/balance?account=1", ""); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("ErrNoSnapshot: код %d, want 422", rec.Code)
	}
}

func TestDashboard_OK(t *testing.T) {
	m := newMocks()
	m.dashboard.c = domain.PanelC{FreePool: domain.RublesToMoney(15138), Rho: 1.18}
	rec := do(m.handler(), http.MethodGet, "/api/dashboard?account=1&as_of=2026-06-25", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("код %d, want 200", rec.Code)
	}
	pc := decode(t, rec)["panel_c"].(map[string]any)
	if pc["rho"].(float64) != 1.18 {
		t.Errorf("panel_c.rho = %v, want 1.18", pc["rho"])
	}
	if pc["free_pool_kopecks"].(float64) != 1513800 {
		t.Errorf("panel_c.free_pool_kopecks = %v, want 1513800", pc["free_pool_kopecks"])
	}
	if pc["free_pool"].(string) != "15138.00 ₽" {
		t.Errorf("panel_c.free_pool = %v, want «15138.00 ₽»", pc["free_pool"])
	}
}

func TestCommitments_OK(t *testing.T) {
	m := newMocks()
	m.commitments.b = domain.PanelB{Goals: []domain.GoalLine{{Name: "MacBook", Status: domain.StatusRed}}}
	rec := do(m.handler(), http.MethodGet, "/api/commitments?account=1", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("код %d, want 200", rec.Code)
	}
	body := decode(t, rec)
	goals := body["goals"].([]any)
	if len(goals) != 1 {
		t.Fatalf("goals: %v, want 1 элемент", goals)
	}
	g := goals[0].(map[string]any)
	if g["name"] != "MacBook" || g["status"] != "red" {
		t.Errorf("goal = %v, want name=MacBook status=red", g)
	}
	// Пустые секции должны сериализоваться как [], а не null — клиенту не нужен null-чек.
	if _, ok := body["subscriptions"].([]any); !ok {
		t.Errorf("subscriptions = %v, want []", body["subscriptions"])
	}
}

func TestReconcile_OK(t *testing.T) {
	m := newMocks()
	m.ledger.recon = domain.Reconcile(domain.RublesToMoney(67000), domain.RublesToMoney(67000))
	rec := do(m.handler(), http.MethodGet, "/api/reconcile?account=1&period=2", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("код %d, want 200", rec.Code)
	}
	if body := decode(t, rec); body["ok"] != true {
		t.Errorf("ok = %v, want true (журнал сошёлся)", body["ok"])
	}
}

func TestReconcile_MissingPeriod(t *testing.T) {
	if rec := do(newMocks().handler(), http.MethodGet, "/api/reconcile?account=1", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("без period: код %d, want 400", rec.Code)
	}
}

// ─────────────── POST ───────────────

func TestCreateExpense_OK(t *testing.T) {
	m := newMocks()
	m.operations.expense = domain.Expense{SubcategoryID: 3, Amount: domain.RublesToMoney(1500)}
	body := `{"subcategory_id":3,"date":"2026-06-22","amount_kopecks":150000}`
	if rec := do(m.handler(), http.MethodPost, "/api/expenses", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateExpense_BadJSON(t *testing.T) {
	if rec := do(newMocks().handler(), http.MethodPost, "/api/expenses", "{not json"); rec.Code != http.StatusBadRequest {
		t.Errorf("битый JSON: код %d, want 400", rec.Code)
	}
}

func TestCreateExpense_BadDate(t *testing.T) {
	body := `{"subcategory_id":3,"date":"22.06.2026","amount_kopecks":150000}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/expenses", body); rec.Code != http.StatusBadRequest {
		t.Errorf("кривая дата в теле: код %d, want 400", rec.Code)
	}
}

func TestCreateExpense_ValidationError(t *testing.T) {
	m := newMocks()
	m.operations.expErr = domain.ErrNonPositiveAmount // сервис отверг
	body := `{"subcategory_id":3,"date":"2026-06-22","amount_kopecks":0}`
	if rec := do(m.handler(), http.MethodPost, "/api/expenses", body); rec.Code != http.StatusBadRequest {
		t.Errorf("невалидная сумма: код %d, want 400", rec.Code)
	}
}

func TestCreateGoalContribution_Overfund(t *testing.T) {
	m := newMocks()
	m.operations.contribErr = domain.ErrOverfundGoal // инвариант s_g ≤ S_g нарушен
	body := `{"goal_id":1,"date":"2026-06-22","amount_kopecks":999999999}`
	if rec := do(m.handler(), http.MethodPost, "/api/goal-contributions", body); rec.Code != http.StatusUnprocessableEntity {
		t.Errorf("перекоп цели: код %d, want 422", rec.Code)
	}
}

func TestCreateGoalContribution_OK(t *testing.T) {
	m := newMocks()
	m.operations.contribution = domain.GoalContribution{GoalID: 1, Amount: domain.RublesToMoney(5000)}
	body := `{"goal_id":1,"date":"2026-06-22","amount_kopecks":500000}`
	if rec := do(m.handler(), http.MethodPost, "/api/goal-contributions", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateGoal_OK(t *testing.T) {
	m := newMocks()
	m.operations.goal = domain.Goal{Name: "MacBook", Target: domain.RublesToMoney(100000)}
	body := `{"name":"MacBook","target_kopecks":10000000,"created_at":"2026-04-03","deadline":"2026-09-20"}`
	if rec := do(m.handler(), http.MethodPost, "/api/goals", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateGoal_Invalid(t *testing.T) {
	m := newMocks()
	m.operations.goalErr = domain.ErrNonPositiveTarget
	body := `{"name":"X","target_kopecks":0,"created_at":"2026-04-03"}`
	if rec := do(m.handler(), http.MethodPost, "/api/goals", body); rec.Code != http.StatusBadRequest {
		t.Errorf("нулевая цель: код %d, want 400", rec.Code)
	}
}

func TestCreateSnapshot_OK(t *testing.T) {
	m := newMocks()
	m.ledger.snap = domain.Snapshot{ID: 5, Balance: domain.RublesToMoney(67000)}
	m.ledger.snapRecon = domain.Reconcile(domain.RublesToMoney(67000), domain.RublesToMoney(67000))
	body := `{"account":1,"period":2,"balance_kopecks":6700000}`
	rec := do(m.handler(), http.MethodPost, "/api/snapshots", body)
	if rec.Code != http.StatusCreated {
		t.Fatalf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
	recon := decode(t, rec)["reconcile"].(map[string]any)
	if recon["ok"] != true {
		t.Errorf("reconcile.ok = %v, want true", recon["ok"])
	}
}

// ─────────────── POST: доходы / подписки / займы / теги (§8.2) ───────────────

func TestCreatePermanentIncome_OK(t *testing.T) {
	body := `{"subcategory_id":2,"date":"2026-06-15","amount_kopecks":5000000}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/permanent-incomes", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreatePermanentIncome_BadDate(t *testing.T) {
	body := `{"subcategory_id":2,"date":"15.06.2026","amount_kopecks":5000000}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/permanent-incomes", body); rec.Code != http.StatusBadRequest {
		t.Errorf("кривая дата: код %d, want 400", rec.Code)
	}
}

func TestCreateVariableIncome_OK(t *testing.T) {
	body := `{"subcategory_id":3,"date":"2026-06-16","amount_kopecks":120000}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/variable-incomes", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateSubscription_OK(t *testing.T) {
	body := `{"name":"Netflix","amount_kopecks":99900,"period":"P1M"}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/subscriptions", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateSubscription_NoPeriod(t *testing.T) {
	m := newMocks()
	m.subscription.subErr = domain.ErrEmptyPeriod
	body := `{"name":"Netflix","amount_kopecks":99900}`
	if rec := do(m.handler(), http.MethodPost, "/api/subscriptions", body); rec.Code != http.StatusBadRequest {
		t.Errorf("без периода: код %d, want 400", rec.Code)
	}
}

func TestCreateSubscriptionPayment_OK(t *testing.T) {
	body := `{"subscription_id":1,"date":"2026-06-16","amount_kopecks":99900}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/subscription-payments", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateLoan_OK(t *testing.T) {
	body := `{"date":"2026-06-01","amount_kopecks":1000000,"debtor":"Петя"}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/loans", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateLoan_NoDebtor(t *testing.T) {
	m := newMocks()
	m.loan.loanErr = domain.ErrEmptyCounterparty
	body := `{"date":"2026-06-01","amount_kopecks":1000000}`
	if rec := do(m.handler(), http.MethodPost, "/api/loans", body); rec.Code != http.StatusBadRequest {
		t.Errorf("без должника: код %d, want 400", rec.Code)
	}
}

func TestCreateBorrowedMoney_OK(t *testing.T) {
	body := `{"date":"2026-06-01","amount_kopecks":2000000,"creditor":"банк","maturity_date":"2026-12-01"}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/borrowed-money", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateBorrowedMoney_BadMaturity(t *testing.T) {
	body := `{"date":"2026-06-01","amount_kopecks":2000000,"creditor":"банк","maturity_date":"01.12.2026"}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/borrowed-money", body); rec.Code != http.StatusBadRequest {
		t.Errorf("кривая дата возврата: код %d, want 400", rec.Code)
	}
}

func TestCreateLoanRepayment_OK(t *testing.T) {
	body := `{"loan_id":1,"date":"2026-06-20","amount_kopecks":300000}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/loan-repayments", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateDebtRepayment_OK(t *testing.T) {
	body := `{"borrowed_money_id":1,"date":"2026-06-21","amount_kopecks":700000}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/debt-repayments", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateTag_OK(t *testing.T) {
	body := `{"name":"еда"}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/tags", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestCreateTag_NoName(t *testing.T) {
	m := newMocks()
	m.tag.tagErr = domain.ErrEmptyName
	if rec := do(m.handler(), http.MethodPost, "/api/tags", `{}`); rec.Code != http.StatusBadRequest {
		t.Errorf("без имени: код %d, want 400", rec.Code)
	}
}

func TestAttachExpenseTag_OK(t *testing.T) {
	body := `{"expense_id":1,"tag_id":2}`
	if rec := do(newMocks().handler(), http.MethodPost, "/api/expense-tags", body); rec.Code != http.StatusCreated {
		t.Errorf("код %d, want 201 (%s)", rec.Code, rec.Body.String())
	}
}

func TestAttachExpenseTag_BadRef(t *testing.T) {
	m := newMocks()
	m.tag.attachErr = domain.ErrInvalidReference
	body := `{"expense_id":1,"tag_id":0}`
	if rec := do(m.handler(), http.MethodPost, "/api/expense-tags", body); rec.Code != http.StatusBadRequest {
		t.Errorf("без тега: код %d, want 400", rec.Code)
	}
}
