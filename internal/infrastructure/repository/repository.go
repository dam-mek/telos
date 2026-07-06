// Package repository — реализация доменных портов на pgx через сгенерированный sqlc-код.
// Край Clean Architecture: знает о pgx/SQL, конвертирует sqlcgen-строки ↔ domain-сущности.
package repository

import (
	"telos/internal/infrastructure/config"
	"telos/internal/infrastructure/repository/sqlcgen"
)

// Repositories — собранные репозитории поверх одного пула. Удобно раздавать в main.go DI:
// каждый репозиторий реализует свой доменный порт.
type Repositories struct {
	Accounts             *AccountRepo
	Periods              *PeriodRepo
	Snapshots            *SnapshotRepo
	Flows                *FlowRepo
	Expenses             *ExpenseRepo
	GoalContributions    *GoalContributionRepo
	Goals                *GoalRepo
	PermanentIncomes     *PermanentIncomeRepo
	VariableIncomes      *VariableIncomeRepo
	Subscriptions        *SubscriptionRepo
	SubscriptionPayments *SubscriptionPaymentRepo
	Loans                *LoanRepo
	BorrowedMoney        *BorrowedMoneyRepo
	LoanRepayments       *LoanRepaymentRepo
	DebtRepayments       *DebtRepaymentRepo
	Tags                 *TagRepo
	ExpenseTags          *ExpenseTagRepo
	ExpenseCategories    *ExpenseCategoryRepo
	Operations           *OperationRepo
	Adequacy             *AdequacyRepo
	Commitments          *CommitmentRepo
}

// New строит все репозитории на одном sqlcgen.Queries (db — *pgxpool.Pool или pgx.Tx).
// params — параметры методологии (L, p*, ν*, …) для агрегатов панелей C/B.
func New(db sqlcgen.DBTX, params config.Params) *Repositories {
	q := sqlcgen.New(db)
	return &Repositories{
		Accounts:             &AccountRepo{q: q},
		Periods:              &PeriodRepo{q: q},
		Snapshots:            &SnapshotRepo{q: q},
		Flows:                &FlowRepo{q: q},
		Expenses:             &ExpenseRepo{q: q},
		GoalContributions:    &GoalContributionRepo{q: q},
		Goals:                &GoalRepo{q: q},
		PermanentIncomes:     &PermanentIncomeRepo{q: q},
		VariableIncomes:      &VariableIncomeRepo{q: q},
		Subscriptions:        &SubscriptionRepo{q: q},
		SubscriptionPayments: &SubscriptionPaymentRepo{q: q},
		Loans:                &LoanRepo{q: q},
		BorrowedMoney:        &BorrowedMoneyRepo{q: q},
		LoanRepayments:       &LoanRepaymentRepo{q: q},
		DebtRepayments:       &DebtRepaymentRepo{q: q},
		Tags:                 &TagRepo{q: q},
		ExpenseTags:          &ExpenseTagRepo{q: q},
		ExpenseCategories:    &ExpenseCategoryRepo{q: q},
		Operations:           &OperationRepo{q: q},
		Adequacy:             &AdequacyRepo{q: q, params: params},
		Commitments:          &CommitmentRepo{q: q, params: params},
	}
}
