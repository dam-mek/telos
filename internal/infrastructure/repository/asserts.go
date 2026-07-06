package repository

import "telos/internal/domain"

// Compile-time гарантии, что каждый репозиторий реализует свой доменный порт.
var (
	_ domain.AccountRepository             = (*AccountRepo)(nil)
	_ domain.PeriodRepository              = (*PeriodRepo)(nil)
	_ domain.SnapshotRepository            = (*SnapshotRepo)(nil)
	_ domain.FlowRepository                = (*FlowRepo)(nil)
	_ domain.ExpenseRepository             = (*ExpenseRepo)(nil)
	_ domain.GoalContributionRepository    = (*GoalContributionRepo)(nil)
	_ domain.GoalRepository                = (*GoalRepo)(nil)
	_ domain.PermanentIncomeRepository     = (*PermanentIncomeRepo)(nil)
	_ domain.VariableIncomeRepository      = (*VariableIncomeRepo)(nil)
	_ domain.SubscriptionRepository        = (*SubscriptionRepo)(nil)
	_ domain.SubscriptionPaymentRepository = (*SubscriptionPaymentRepo)(nil)
	_ domain.LoanRepository                = (*LoanRepo)(nil)
	_ domain.BorrowedMoneyRepository       = (*BorrowedMoneyRepo)(nil)
	_ domain.LoanRepaymentRepository       = (*LoanRepaymentRepo)(nil)
	_ domain.DebtRepaymentRepository       = (*DebtRepaymentRepo)(nil)
	_ domain.TagRepository                 = (*TagRepo)(nil)
	_ domain.ExpenseTagRepository          = (*ExpenseTagRepo)(nil)
	_ domain.AdequacyRepository            = (*AdequacyRepo)(nil)
	_ domain.CommitmentRepository          = (*CommitmentRepo)(nil)
)
