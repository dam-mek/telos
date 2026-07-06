package bot

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// API — клиент REST API Telos. Бот — равноправный клиент: тот же Bearer-токен, что у остальных.
type API struct {
	base    string // напр. http://localhost:8080
	token   string // TELOS_API_TOKEN; пусто — без авторизации
	account int
	http    *http.Client
}

func NewAPI(base, token string, account int) *API {
	return &API{base: base, token: token, account: account, http: &http.Client{Timeout: 15 * time.Second}}
}

// ─────────────── DTO ответов API (только используемые поля) ───────────────

type PanelC struct {
	FreePool string  `json:"free_pool"`
	PerDay   string  `json:"per_day"`
	Rho      float64 `json:"rho"`
	Surplus  string  `json:"surplus"`
}

type CategoryLine struct {
	Name                  string `json:"name"`
	Budget                string `json:"budget"`
	Spent                 string `json:"spent"`
	DailyAllowance        string `json:"daily_allowance"`
	DailyAllowanceKopecks int64  `json:"daily_allowance_kopecks"`
}

type Dashboard struct {
	PanelC PanelC `json:"panel_c"`
	PanelA struct {
		Categories []CategoryLine `json:"categories"`
	} `json:"panel_a"`
}

type GoalLine struct {
	Name        string `json:"name"`
	Target      string `json:"target"`
	Accumulated string `json:"accumulated"`
	Plan        string `json:"plan"`
	Status      string `json:"status"`
	IsCushion   bool   `json:"is_cushion"`
}

type DebtLine struct {
	Creditor string `json:"creditor"`
	Owed     string `json:"owed"`
	Status   string `json:"status"`
	Remind   bool   `json:"remind"`
}

type SubscriptionAlert struct {
	Name      string `json:"name"`
	Amount    string `json:"amount"`
	NextDue   string `json:"next_due"`
	DaysUntil int    `json:"days_until"`
	Remind    bool   `json:"remind"`
}

type Receivable struct {
	Debtor      string `json:"debtor"`
	Outstanding string `json:"outstanding"`
}

type ExpectedIncome struct {
	Name           string `json:"name"`
	ExpectedOn     string `json:"expected_on"`
	DaysUntil      int    `json:"days_until"`
	ExpectedAmount string `json:"expected_amount"`
}

type PanelB struct {
	Goals         []GoalLine          `json:"goals"`
	Debts         []DebtLine          `json:"debts"`
	Subscriptions []SubscriptionAlert `json:"subscriptions"`
	Receivables   []Receivable        `json:"receivables"`
	Expected      []ExpectedIncome    `json:"expected_incomes"`
}

type Subcategory struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type ExpenseCategory struct {
	ID            int           `json:"id"`
	Name          string        `json:"name"`
	Subcategories []Subcategory `json:"subcategories"`
}

type Tag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

type Operation struct {
	Kind          string `json:"kind"`
	ID            int    `json:"id"`
	Date          string `json:"date"`
	Amount        string `json:"amount"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Direction     string `json:"direction"`
	Label         string `json:"label"`
}

type Period struct {
	ID       int    `json:"id"`
	Number   int    `json:"number"`
	StartsOn string `json:"starts_on"`
	EndsOn   string `json:"ends_on"`
}

// createdExpense — POST/PATCH /api/expenses отдаёт доменную сущность как есть (CamelCase-поля).
type createdExpense struct {
	ID int `json:"ID"`
}

type Reconcile struct {
	OK        bool   `json:"ok"`
	HasAnchor bool   `json:"has_anchor"`
	Diff      string `json:"diff"`
}

type snapshotResult struct {
	Reconcile Reconcile `json:"reconcile"`
}

// ─────────────── вызовы ───────────────

func (a *API) do(method, path string, body, out any) error {
	var reader io.Reader
	if body != nil {
		raw, err := json.Marshal(body)
		if err != nil {
			return fmt.Errorf("api %s %s: marshal: %w", method, path, err)
		}
		reader = bytes.NewReader(raw)
	}
	req, err := http.NewRequest(method, a.base+path, reader)
	if err != nil {
		return fmt.Errorf("api %s %s: %w", method, path, err)
	}
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if a.token != "" {
		req.Header.Set("Authorization", "Bearer "+a.token)
	}
	resp, err := a.http.Do(req)
	if err != nil {
		return fmt.Errorf("api %s %s: %w", method, path, err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var apiErr struct {
			Error string `json:"error"`
		}
		_ = json.NewDecoder(resp.Body).Decode(&apiErr)
		if apiErr.Error == "" {
			apiErr.Error = resp.Status
		}
		return fmt.Errorf("api %s %s: %s", method, path, apiErr.Error)
	}
	if out != nil {
		if err := json.NewDecoder(resp.Body).Decode(out); err != nil {
			return fmt.Errorf("api %s %s: decode: %w", method, path, err)
		}
	}
	return nil
}

func (a *API) get(path string, out any) error { return a.do(http.MethodGet, path, nil, out) }

func (a *API) Dashboard() (Dashboard, error) {
	var d Dashboard
	err := a.get(fmt.Sprintf("/api/dashboard?account=%d", a.account), &d)
	return d, err
}

func (a *API) Commitments() (PanelB, error) {
	var b PanelB
	err := a.get(fmt.Sprintf("/api/commitments?account=%d", a.account), &b)
	return b, err
}

func (a *API) ExpenseCategories() ([]ExpenseCategory, error) {
	var cats []ExpenseCategory
	err := a.get("/api/expense-categories", &cats)
	return cats, err
}

func (a *API) Tags() ([]Tag, error) {
	var tags []Tag
	err := a.get("/api/tags", &tags)
	return tags, err
}

func (a *API) Operations(limit int) ([]Operation, error) {
	var ops []Operation
	err := a.get(fmt.Sprintf("/api/operations?limit=%d", limit), &ops)
	return ops, err
}

func (a *API) Periods() ([]Period, error) {
	var periods []Period
	err := a.get("/api/periods", &periods)
	return periods, err
}

// CreateExpense записывает трату и возвращает её id (для привязки тегов).
func (a *API) CreateExpense(subcategoryID int, date string, kopecks int64, description string) (int, error) {
	var created createdExpense
	err := a.do(http.MethodPost, "/api/expenses", map[string]any{
		"subcategory_id": subcategoryID,
		"date":           date,
		"amount_kopecks": kopecks,
		"description":    description,
	}, &created)
	return created.ID, err
}

func (a *API) AttachTag(expenseID, tagID int) error {
	return a.do(http.MethodPost, "/api/expense-tags", map[string]any{
		"expense_id": expenseID,
		"tag_id":     tagID,
	}, nil)
}

func (a *API) UpdateExpenseAmount(id int, kopecks int64) error {
	return a.do(http.MethodPatch, fmt.Sprintf("/api/expenses/%d", id),
		map[string]any{"amount_kopecks": kopecks}, nil)
}

func (a *API) UpdateExpenseDate(id int, date string) error {
	return a.do(http.MethodPatch, fmt.Sprintf("/api/expenses/%d", id),
		map[string]any{"date": date}, nil)
}

func (a *API) DeleteExpense(id int) error {
	return a.do(http.MethodDelete, fmt.Sprintf("/api/expenses/%d", id), nil, nil)
}

// CreateSnapshot снимает снапшот периода и возвращает результат сверки §11.
func (a *API) CreateSnapshot(periodID int, kopecks int64) (Reconcile, error) {
	var res snapshotResult
	err := a.do(http.MethodPost, "/api/snapshots", map[string]any{
		"account":         a.account,
		"period":          periodID,
		"balance_kopecks": kopecks,
	}, &res)
	return res.Reconcile, err
}
