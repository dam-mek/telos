package application

import (
	"context"

	"telos/internal/domain"
)

// LoanService — конфиги и операции по долгам (§2.8):
// выданные мной займы (loan, дебиторка out) и взятые мной долги (borrowed, обязательство owed),
// а также возвраты по обоим направлениям.
type LoanService struct {
	loans          domain.LoanRepository
	borrowed       domain.BorrowedMoneyRepository
	loanRepayments domain.LoanRepaymentRepository
	debtRepayments domain.DebtRepaymentRepository
}

func NewLoanService(
	loans domain.LoanRepository,
	borrowed domain.BorrowedMoneyRepository,
	loanRepayments domain.LoanRepaymentRepository,
	debtRepayments domain.DebtRepaymentRepository,
) *LoanService {
	return &LoanService{
		loans:          loans,
		borrowed:       borrowed,
		loanRepayments: loanRepayments,
		debtRepayments: debtRepayments,
	}
}

// CreateLoan валидирует и создаёт выданный заём (я дал в долг).
func (s *LoanService) CreateLoan(ctx context.Context, l domain.Loan) (domain.Loan, error) {
	if err := l.Validate(); err != nil {
		return domain.Loan{}, err
	}
	return s.loans.Create(ctx, l)
}

// CreateBorrowedMoney валидирует и создаёт взятый долг (я взял в долг).
func (s *LoanService) CreateBorrowedMoney(ctx context.Context, b domain.BorrowedMoney) (domain.BorrowedMoney, error) {
	if err := b.Validate(); err != nil {
		return domain.BorrowedMoney{}, err
	}
	return s.borrowed.Create(ctx, b)
}

// RecordLoanRepayment валидирует и записывает возврат выданного мной займа (приток).
func (s *LoanService) RecordLoanRepayment(ctx context.Context, r domain.LoanRepayment) (domain.LoanRepayment, error) {
	if err := r.Validate(); err != nil {
		return domain.LoanRepayment{}, err
	}
	return s.loanRepayments.Create(ctx, r)
}

// RecordDebtRepayment валидирует и записывает мой возврат взятого долга (отток).
func (s *LoanService) RecordDebtRepayment(ctx context.Context, r domain.DebtRepayment) (domain.DebtRepayment, error) {
	if err := r.Validate(); err != nil {
		return domain.DebtRepayment{}, err
	}
	return s.debtRepayments.Create(ctx, r)
}
