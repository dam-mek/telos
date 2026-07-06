package repository

import (
	"context"

	"telos/internal/domain"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// LoanRepo реализует domain.LoanRepository (я дал в долг).
type LoanRepo struct{ q *sqlcgen.Queries }

func (r *LoanRepo) Create(ctx context.Context, l domain.Loan) (domain.Loan, error) {
	created, err := r.q.CreateLoan(ctx, sqlcgen.CreateLoanParams{
		Date:        date(l.Date),
		Amount:      money(l.Amount),
		Debtor:      l.Debtor,
		Description: textPtr(l.Description),
	})
	if err != nil {
		return domain.Loan{}, err
	}
	return domain.Loan{
		ID:          int(created.ID),
		Date:        undate(created.Date),
		Amount:      unmoney(created.Amount),
		Debtor:      created.Debtor,
		Description: untextPtr(created.Description),
	}, nil
}

// BorrowedMoneyRepo реализует domain.BorrowedMoneyRepository (я взял в долг).
type BorrowedMoneyRepo struct{ q *sqlcgen.Queries }

func (r *BorrowedMoneyRepo) Create(ctx context.Context, b domain.BorrowedMoney) (domain.BorrowedMoney, error) {
	created, err := r.q.CreateBorrowedMoney(ctx, sqlcgen.CreateBorrowedMoneyParams{
		Date:         date(b.Date),
		Amount:       money(b.Amount),
		Creditor:     b.Creditor,
		MaturityDate: datePtr(b.MaturityDate),
		Description:  textPtr(b.Description),
	})
	if err != nil {
		return domain.BorrowedMoney{}, err
	}
	return domain.BorrowedMoney{
		ID:           int(created.ID),
		Date:         undate(created.Date),
		Amount:       unmoney(created.Amount),
		Creditor:     created.Creditor,
		MaturityDate: undatePtr(created.MaturityDate),
		Description:  untextPtr(created.Description),
	}, nil
}

// LoanRepaymentRepo реализует domain.LoanRepaymentRepository (мне вернули).
type LoanRepaymentRepo struct{ q *sqlcgen.Queries }

func (r *LoanRepaymentRepo) Create(ctx context.Context, rep domain.LoanRepayment) (domain.LoanRepayment, error) {
	created, err := r.q.CreateLoanRepayment(ctx, sqlcgen.CreateLoanRepaymentParams{
		LoanID: int32(rep.LoanID),
		Date:   date(rep.Date),
		Amount: money(rep.Amount),
	})
	if err != nil {
		return domain.LoanRepayment{}, err
	}
	return domain.LoanRepayment{
		LoanID: int(created.LoanID),
		Date:   undate(created.Date),
		Amount: unmoney(created.Amount),
	}, nil
}

// DebtRepaymentRepo реализует domain.DebtRepaymentRepository (я вернул).
type DebtRepaymentRepo struct{ q *sqlcgen.Queries }

func (r *DebtRepaymentRepo) Create(ctx context.Context, rep domain.DebtRepayment) (domain.DebtRepayment, error) {
	created, err := r.q.CreateDebtRepayment(ctx, sqlcgen.CreateDebtRepaymentParams{
		BorrowedMoneyID: int32(rep.BorrowedMoneyID),
		Date:            date(rep.Date),
		Amount:          money(rep.Amount),
	})
	if err != nil {
		return domain.DebtRepayment{}, err
	}
	return domain.DebtRepayment{
		BorrowedMoneyID: int(created.BorrowedMoneyID),
		Date:            undate(created.Date),
		Amount:          unmoney(created.Amount),
	}, nil
}
