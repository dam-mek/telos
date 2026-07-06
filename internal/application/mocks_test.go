package application

import (
	"context"
	"time"

	"telos/internal/domain"
)

// Моки репозиториев — реализуют доменные порты на in-memory данных.
// Это «замоканная БД»: сервис не отличает их от настоящей реализации на pgx.

type mockSnapshotRepo struct {
	anchors []domain.SnapshotAnchor
	err     error // если задан — возвращается из ListByAccount
}

func (m *mockSnapshotRepo) ListByAccount(_ context.Context, accountID int) ([]domain.SnapshotAnchor, error) {
	if m.err != nil {
		return nil, m.err
	}
	var out []domain.SnapshotAnchor
	for _, a := range m.anchors {
		if a.Snapshot.AccountID == accountID {
			out = append(out, a)
		}
	}
	return out, nil
}

func (m *mockSnapshotRepo) GetByAccountPeriod(_ context.Context, accountID, periodID int) (domain.Snapshot, error) {
	for _, a := range m.anchors {
		if a.Snapshot.AccountID == accountID && a.Snapshot.PeriodID == periodID {
			return a.Snapshot, nil
		}
	}
	return domain.Snapshot{}, domain.ErrNoSnapshot
}

func (m *mockSnapshotRepo) Create(_ context.Context, s domain.Snapshot) (domain.Snapshot, error) {
	m.anchors = append(m.anchors, domain.SnapshotAnchor{Snapshot: s})
	return s, nil
}

type mockFlowRepo struct {
	inflows  []domain.Flow
	outflows []domain.Flow
}

func (m *mockFlowRepo) Inflows(_ context.Context, _ int) ([]domain.Flow, error) {
	return m.inflows, nil
}

func (m *mockFlowRepo) Outflows(_ context.Context, _ int) ([]domain.Flow, error) {
	return m.outflows, nil
}

type mockAdequacyRepo struct {
	input domain.AdequacyInput
	err   error
}

func (m *mockAdequacyRepo) LoadAdequacyInput(_ context.Context, _ int, _ time.Time) (domain.AdequacyInput, error) {
	if m.err != nil {
		return domain.AdequacyInput{}, m.err
	}
	return m.input, nil
}

type mockCommitmentRepo struct {
	input domain.PanelBInput
	err   error
}

func (m *mockCommitmentRepo) LoadPanelBInput(_ context.Context, _ int, _ time.Time) (domain.PanelBInput, error) {
	if m.err != nil {
		return domain.PanelBInput{}, m.err
	}
	return m.input, nil
}

type mockExpenseRepo struct {
	created domain.Expense
	stored  domain.Expense // возвращается из Get; принимает Update
	getErr  error
	deleted int
	err     error
}

func (m *mockExpenseRepo) Create(_ context.Context, e domain.Expense) (domain.Expense, error) {
	if m.err != nil {
		return domain.Expense{}, m.err
	}
	m.created = e
	return e, nil
}

func (m *mockExpenseRepo) Get(_ context.Context, _ int) (domain.Expense, error) {
	if m.getErr != nil {
		return domain.Expense{}, m.getErr
	}
	return m.stored, nil
}

func (m *mockExpenseRepo) Update(_ context.Context, e domain.Expense) (domain.Expense, error) {
	if m.err != nil {
		return domain.Expense{}, m.err
	}
	m.stored = e
	return e, nil
}

func (m *mockExpenseRepo) Delete(_ context.Context, id int) error {
	if m.err != nil {
		return m.err
	}
	m.deleted = id
	return nil
}

type mockOperationRepo struct {
	ops   []domain.Operation
	from  time.Time
	to    time.Time
	limit int
	err   error
}

func (m *mockOperationRepo) List(_ context.Context, from, to time.Time, limit int) ([]domain.Operation, error) {
	m.from, m.to, m.limit = from, to, limit
	if m.err != nil {
		return nil, m.err
	}
	return m.ops, nil
}

type mockGoalContributionRepo struct {
	created domain.GoalContribution
	err     error
}

func (m *mockGoalContributionRepo) Create(_ context.Context, k domain.GoalContribution) (domain.GoalContribution, error) {
	if m.err != nil {
		return domain.GoalContribution{}, m.err
	}
	m.created = k
	return k, nil
}

type mockGoalRepo struct {
	goal        domain.Goal
	getErr      error
	accumulated domain.Money
	accErr      error
	createErr   error
}

func (m *mockGoalRepo) Get(_ context.Context, _ int) (domain.Goal, error) {
	return m.goal, m.getErr
}
func (m *mockGoalRepo) Accumulated(_ context.Context, _ int) (domain.Money, error) {
	return m.accumulated, m.accErr
}
func (m *mockGoalRepo) Create(_ context.Context, g domain.Goal) (domain.Goal, error) {
	if m.createErr != nil {
		return domain.Goal{}, m.createErr
	}
	return g, nil
}

type mockPeriodRepo struct {
	periods []domain.Period
}

func (m *mockPeriodRepo) Get(_ context.Context, id int) (domain.Period, error) {
	for _, p := range m.periods {
		if p.ID == id {
			return p, nil
		}
	}
	return domain.Period{}, domain.ErrNoSnapshot
}

func (m *mockPeriodRepo) ByDate(_ context.Context, d time.Time) (domain.Period, error) {
	for _, p := range m.periods {
		if p.Contains(d) {
			return p, nil
		}
	}
	return domain.Period{}, domain.ErrNoSnapshot
}

func (m *mockPeriodRepo) List(_ context.Context) ([]domain.Period, error) {
	return m.periods, nil
}

// Моки write-репозиториев новых сущностей: хранят последнее созданное и опциональную ошибку.

type mockPermanentIncomeRepo struct {
	created domain.PermanentIncome
	err     error
}

func (m *mockPermanentIncomeRepo) Create(_ context.Context, i domain.PermanentIncome) (domain.PermanentIncome, error) {
	if m.err != nil {
		return domain.PermanentIncome{}, m.err
	}
	m.created = i
	return i, nil
}

type mockVariableIncomeRepo struct {
	created domain.VariableIncome
	err     error
}

func (m *mockVariableIncomeRepo) Create(_ context.Context, i domain.VariableIncome) (domain.VariableIncome, error) {
	if m.err != nil {
		return domain.VariableIncome{}, m.err
	}
	m.created = i
	return i, nil
}

type mockSubscriptionRepo struct {
	created domain.Subscription
	err     error
}

func (m *mockSubscriptionRepo) Create(_ context.Context, s domain.Subscription) (domain.Subscription, error) {
	if m.err != nil {
		return domain.Subscription{}, m.err
	}
	m.created = s
	return s, nil
}

type mockSubscriptionPaymentRepo struct {
	created domain.SubscriptionPayment
	err     error
}

func (m *mockSubscriptionPaymentRepo) Create(_ context.Context, p domain.SubscriptionPayment) (domain.SubscriptionPayment, error) {
	if m.err != nil {
		return domain.SubscriptionPayment{}, m.err
	}
	m.created = p
	return p, nil
}

type mockLoanRepo struct {
	created domain.Loan
	err     error
}

func (m *mockLoanRepo) Create(_ context.Context, l domain.Loan) (domain.Loan, error) {
	if m.err != nil {
		return domain.Loan{}, m.err
	}
	m.created = l
	return l, nil
}

type mockBorrowedMoneyRepo struct {
	created domain.BorrowedMoney
	err     error
}

func (m *mockBorrowedMoneyRepo) Create(_ context.Context, b domain.BorrowedMoney) (domain.BorrowedMoney, error) {
	if m.err != nil {
		return domain.BorrowedMoney{}, m.err
	}
	m.created = b
	return b, nil
}

type mockLoanRepaymentRepo struct {
	created domain.LoanRepayment
	err     error
}

func (m *mockLoanRepaymentRepo) Create(_ context.Context, r domain.LoanRepayment) (domain.LoanRepayment, error) {
	if m.err != nil {
		return domain.LoanRepayment{}, m.err
	}
	m.created = r
	return r, nil
}

type mockDebtRepaymentRepo struct {
	created domain.DebtRepayment
	err     error
}

func (m *mockDebtRepaymentRepo) Create(_ context.Context, r domain.DebtRepayment) (domain.DebtRepayment, error) {
	if m.err != nil {
		return domain.DebtRepayment{}, m.err
	}
	m.created = r
	return r, nil
}

type mockTagRepo struct {
	created domain.Tag
	tags    []domain.Tag
	err     error
}

func (m *mockTagRepo) Create(_ context.Context, t domain.Tag) (domain.Tag, error) {
	if m.err != nil {
		return domain.Tag{}, m.err
	}
	m.created = t
	return t, nil
}

func (m *mockTagRepo) List(_ context.Context) ([]domain.Tag, error) {
	if m.err != nil {
		return nil, m.err
	}
	return m.tags, nil
}

type mockExpenseTagRepo struct {
	attached domain.ExpenseTag
	err      error
}

func (m *mockExpenseTagRepo) Attach(_ context.Context, t domain.ExpenseTag) (domain.ExpenseTag, error) {
	if m.err != nil {
		return domain.ExpenseTag{}, m.err
	}
	m.attached = t
	return t, nil
}
