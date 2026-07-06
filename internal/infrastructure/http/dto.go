package http

import (
	"time"

	"telos/internal/application"
	"telos/internal/domain"
)

// DTO входящих запросов. Деньги принимаем в копейках (int64), даты — строкой YYYY-MM-DD.
// Пустую дату пропускаем как нулевую — доменная валидация вернёт ErrMissingDate.

func parseBodyDate(s string) (time.Time, error) {
	if s == "" {
		return time.Time{}, nil
	}
	return time.Parse(dateLayout, s)
}

type expenseRequest struct {
	SubcategoryID int    `json:"subcategory_id"`
	Date          string `json:"date"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Description   string `json:"description"`
}

func (r expenseRequest) toDomain() (domain.Expense, error) {
	d, err := parseBodyDate(r.Date)
	if err != nil {
		return domain.Expense{}, err
	}
	return domain.Expense{
		SubcategoryID: r.SubcategoryID,
		Date:          d,
		Amount:        domain.Money(r.AmountKopecks),
		Description:   r.Description,
	}, nil
}

// expensePatchRequest — частичное обновление траты: отсутствующее поле не меняется.
type expensePatchRequest struct {
	SubcategoryID *int    `json:"subcategory_id"`
	Date          *string `json:"date"`
	AmountKopecks *int64  `json:"amount_kopecks"`
	Description   *string `json:"description"`
}

func (r expensePatchRequest) toPatch() (application.ExpensePatch, error) {
	p := application.ExpensePatch{
		SubcategoryID: r.SubcategoryID,
		Description:   r.Description,
	}
	if r.Date != nil {
		d, err := time.Parse(dateLayout, *r.Date)
		if err != nil {
			return application.ExpensePatch{}, err
		}
		p.Date = &d
	}
	if r.AmountKopecks != nil {
		m := domain.Money(*r.AmountKopecks)
		p.Amount = &m
	}
	return p, nil
}

type goalContributionRequest struct {
	GoalID        int    `json:"goal_id"`
	Date          string `json:"date"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Description   string `json:"description"`
}

func (r goalContributionRequest) toDomain() (domain.GoalContribution, error) {
	d, err := parseBodyDate(r.Date)
	if err != nil {
		return domain.GoalContribution{}, err
	}
	return domain.GoalContribution{
		GoalID:      r.GoalID,
		Date:        d,
		Amount:      domain.Money(r.AmountKopecks),
		Description: r.Description,
	}, nil
}

type goalRequest struct {
	Name          string `json:"name"`
	TargetKopecks int64  `json:"target_kopecks"`
	CreatedAt     string `json:"created_at"`
	Deadline      string `json:"deadline"` // необязательно; пусто → подушка
}

func (r goalRequest) toDomain() (domain.Goal, error) {
	created, err := parseBodyDate(r.CreatedAt)
	if err != nil {
		return domain.Goal{}, err
	}
	g := domain.Goal{
		Name:      r.Name,
		Target:    domain.Money(r.TargetKopecks),
		CreatedAt: created,
	}
	if r.Deadline != "" {
		d, err := time.Parse(dateLayout, r.Deadline)
		if err != nil {
			return domain.Goal{}, err
		}
		g.Deadline = &d
	}
	return g, nil
}

type snapshotRequest struct {
	Account        int   `json:"account"`
	Period         int   `json:"period"`
	BalanceKopecks int64 `json:"balance_kopecks"`
}

// incomeRequest — общий DTO для постоянного и переменного дохода (одинаковая форма).
type incomeRequest struct {
	SubcategoryID int    `json:"subcategory_id"`
	Date          string `json:"date"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Description   string `json:"description"`
}

func (r incomeRequest) toPermanent() (domain.PermanentIncome, error) {
	d, err := parseBodyDate(r.Date)
	if err != nil {
		return domain.PermanentIncome{}, err
	}
	return domain.PermanentIncome{
		SubcategoryID: r.SubcategoryID,
		Date:          d,
		Amount:        domain.Money(r.AmountKopecks),
		Description:   r.Description,
	}, nil
}

func (r incomeRequest) toVariable() (domain.VariableIncome, error) {
	d, err := parseBodyDate(r.Date)
	if err != nil {
		return domain.VariableIncome{}, err
	}
	return domain.VariableIncome{
		SubcategoryID: r.SubcategoryID,
		Date:          d,
		Amount:        domain.Money(r.AmountKopecks),
		Description:   r.Description,
	}, nil
}

type subscriptionRequest struct {
	Name          string `json:"name"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Period        string `json:"period"` // ISO-8601, напр. P1M
	Description   string `json:"description"`
}

func (r subscriptionRequest) toDomain() domain.Subscription {
	return domain.Subscription{
		Name:        r.Name,
		Amount:      domain.Money(r.AmountKopecks),
		Period:      r.Period,
		Description: r.Description,
	}
}

type subscriptionPaymentRequest struct {
	SubscriptionID int    `json:"subscription_id"`
	Date           string `json:"date"`
	AmountKopecks  int64  `json:"amount_kopecks"`
}

func (r subscriptionPaymentRequest) toDomain() (domain.SubscriptionPayment, error) {
	d, err := parseBodyDate(r.Date)
	if err != nil {
		return domain.SubscriptionPayment{}, err
	}
	return domain.SubscriptionPayment{
		SubscriptionID: r.SubscriptionID,
		Date:           d,
		Amount:         domain.Money(r.AmountKopecks),
	}, nil
}

type loanRequest struct {
	Date          string `json:"date"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Debtor        string `json:"debtor"`
	Description   string `json:"description"`
}

func (r loanRequest) toDomain() (domain.Loan, error) {
	d, err := parseBodyDate(r.Date)
	if err != nil {
		return domain.Loan{}, err
	}
	l := domain.Loan{Date: d, Amount: domain.Money(r.AmountKopecks), Debtor: r.Debtor}
	if r.Description != "" {
		l.Description = &r.Description
	}
	return l, nil
}

type borrowedMoneyRequest struct {
	Date          string `json:"date"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Creditor      string `json:"creditor"`
	MaturityDate  string `json:"maturity_date"` // необязательно
	Description   string `json:"description"`
}

func (r borrowedMoneyRequest) toDomain() (domain.BorrowedMoney, error) {
	d, err := parseBodyDate(r.Date)
	if err != nil {
		return domain.BorrowedMoney{}, err
	}
	b := domain.BorrowedMoney{Date: d, Amount: domain.Money(r.AmountKopecks), Creditor: r.Creditor}
	if r.MaturityDate != "" {
		m, err := time.Parse(dateLayout, r.MaturityDate)
		if err != nil {
			return domain.BorrowedMoney{}, err
		}
		b.MaturityDate = &m
	}
	if r.Description != "" {
		b.Description = &r.Description
	}
	return b, nil
}

type loanRepaymentRequest struct {
	LoanID        int    `json:"loan_id"`
	Date          string `json:"date"`
	AmountKopecks int64  `json:"amount_kopecks"`
}

func (r loanRepaymentRequest) toDomain() (domain.LoanRepayment, error) {
	d, err := parseBodyDate(r.Date)
	if err != nil {
		return domain.LoanRepayment{}, err
	}
	return domain.LoanRepayment{LoanID: r.LoanID, Date: d, Amount: domain.Money(r.AmountKopecks)}, nil
}

type debtRepaymentRequest struct {
	BorrowedMoneyID int    `json:"borrowed_money_id"`
	Date            string `json:"date"`
	AmountKopecks   int64  `json:"amount_kopecks"`
}

func (r debtRepaymentRequest) toDomain() (domain.DebtRepayment, error) {
	d, err := parseBodyDate(r.Date)
	if err != nil {
		return domain.DebtRepayment{}, err
	}
	return domain.DebtRepayment{BorrowedMoneyID: r.BorrowedMoneyID, Date: d, Amount: domain.Money(r.AmountKopecks)}, nil
}

type tagRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
}

func (r tagRequest) toDomain() domain.Tag {
	return domain.Tag{Name: r.Name, Description: r.Description}
}

type expenseTagRequest struct {
	ExpenseID int `json:"expense_id"`
	TagID     int `json:"tag_id"`
}

func (r expenseTagRequest) toDomain() domain.ExpenseTag {
	return domain.ExpenseTag{ExpenseID: r.ExpenseID, TagID: r.TagID}
}
