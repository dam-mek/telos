package http

import (
	"telos/internal/domain"
)

// Presentation-DTO панелей (read-path). Деньги отдаём парой «копейки int64 + строка "X.XX ₽"»,
// даты — YYYY-MM-DD, светофоры §7 — строками green/yellow/red (эмодзи рисует клиент).

func statusLabel(s domain.Status) string {
	switch s {
	case domain.StatusGreen:
		return "green"
	case domain.StatusYellow:
		return "yellow"
	default:
		return "red"
	}
}

// ─────────────── Панели C и A (§6, §8) ───────────────

type panelCResponse struct {
	FreePoolKopecks int64   `json:"free_pool_kopecks"`
	FreePool        string  `json:"free_pool"`
	PerDayKopecks   int64   `json:"per_day_kopecks"`
	PerDay          string  `json:"per_day"`
	Rho             float64 `json:"rho"`
	SurplusKopecks  int64   `json:"surplus_kopecks"`
	Surplus         string  `json:"surplus"`
	AoMDays         float64 `json:"aom_days"` // 0 → w̄ неизвестен, AoM не считался
}

type categoryLineResponse struct {
	Name                  string `json:"name"`
	RCKopecks             int64  `json:"rc_kopecks"`
	RC                    string `json:"rc"`
	BudgetKopecks         int64  `json:"budget_kopecks"`
	Budget                string `json:"budget"`
	SpentKopecks          int64  `json:"spent_kopecks"`
	Spent                 string `json:"spent"`
	DailyAllowanceKopecks int64  `json:"daily_allowance_kopecks"`
	DailyAllowance        string `json:"daily_allowance"`
}

type panelAResponse struct {
	Rho        float64                `json:"rho"`
	Categories []categoryLineResponse `json:"categories"`
}

type dashboardResponse struct {
	PanelC panelCResponse `json:"panel_c"`
	PanelA panelAResponse `json:"panel_a"`
}

func toDashboardResponse(c domain.PanelC, a domain.PanelA) dashboardResponse {
	cats := make([]categoryLineResponse, 0, len(a.Categories))
	for _, l := range a.Categories {
		cats = append(cats, categoryLineResponse{
			Name:                  l.Name,
			RCKopecks:             int64(l.RC),
			RC:                    l.RC.String(),
			BudgetKopecks:         int64(l.Budget),
			Budget:                l.Budget.String(),
			SpentKopecks:          int64(l.Spent),
			Spent:                 l.Spent.String(),
			DailyAllowanceKopecks: int64(l.DailyAllowance),
			DailyAllowance:        l.DailyAllowance.String(),
		})
	}
	return dashboardResponse{
		PanelC: panelCResponse{
			FreePoolKopecks: int64(c.FreePool),
			FreePool:        c.FreePool.String(),
			PerDayKopecks:   int64(c.PerDay),
			PerDay:          c.PerDay.String(),
			Rho:             c.Rho,
			SurplusKopecks:  int64(c.Surplus),
			Surplus:         c.Surplus.String(),
			AoMDays:         c.AoMDays,
		},
		PanelA: panelAResponse{Rho: a.Rho, Categories: cats},
	}
}

// ─────────────── Панель B (§7) ───────────────

type goalLineResponse struct {
	Name               string `json:"name"`
	TargetKopecks      int64  `json:"target_kopecks"`
	Target             string `json:"target"`
	AccumulatedKopecks int64  `json:"accumulated_kopecks"`
	Accumulated        string `json:"accumulated"`
	PlanKopecks        int64  `json:"plan_kopecks"`
	Plan               string `json:"plan"`
	DeltaKopecks       int64  `json:"delta_kopecks"`
	Delta              string `json:"delta"`
	Status             string `json:"status"`
	IsCushion          bool   `json:"is_cushion"`
}

type debtLineResponse struct {
	Creditor     string `json:"creditor"`
	OwedKopecks  int64  `json:"owed_kopecks"`
	Owed         string `json:"owed"`
	PlanKopecks  int64  `json:"plan_kopecks"`
	Plan         string `json:"plan"`
	DeltaKopecks int64  `json:"delta_kopecks"`
	Delta        string `json:"delta"`
	Status       string `json:"status"`
	HasMaturity  bool   `json:"has_maturity"`
	Remind       bool   `json:"remind"`
}

type subscriptionAlertResponse struct {
	Name          string `json:"name"`
	AmountKopecks int64  `json:"amount_kopecks"`
	Amount        string `json:"amount"`
	NextDue       string `json:"next_due"`
	DaysUntil     int    `json:"days_until"`
	Remind        bool   `json:"remind"`
	Covered       bool   `json:"covered"`
}

type receivableResponse struct {
	Debtor             string `json:"debtor"`
	OutstandingKopecks int64  `json:"outstanding_kopecks"`
	Outstanding        string `json:"outstanding"`
}

type expectedIncomeResponse struct {
	Name                  string `json:"name"`
	ExpectedOn            string `json:"expected_on"`
	DaysUntil             int    `json:"days_until"`
	ExpectedAmountKopecks int64  `json:"expected_amount_kopecks"`
	ExpectedAmount        string `json:"expected_amount"`
}

type panelBResponse struct {
	Goals         []goalLineResponse          `json:"goals"`
	Debts         []debtLineResponse          `json:"debts"`
	Subscriptions []subscriptionAlertResponse `json:"subscriptions"`
	Receivables   []receivableResponse        `json:"receivables"`
	Expected      []expectedIncomeResponse    `json:"expected_incomes"`
}

func toPanelBResponse(b domain.PanelB) panelBResponse {
	out := panelBResponse{
		Goals:         make([]goalLineResponse, 0, len(b.Goals)),
		Debts:         make([]debtLineResponse, 0, len(b.Debts)),
		Subscriptions: make([]subscriptionAlertResponse, 0, len(b.Subscriptions)),
		Receivables:   make([]receivableResponse, 0, len(b.Receivables)),
		Expected:      make([]expectedIncomeResponse, 0, len(b.Expected)),
	}
	for _, g := range b.Goals {
		out.Goals = append(out.Goals, goalLineResponse{
			Name:               g.Name,
			TargetKopecks:      int64(g.Target),
			Target:             g.Target.String(),
			AccumulatedKopecks: int64(g.Accumulated),
			Accumulated:        g.Accumulated.String(),
			PlanKopecks:        int64(g.Plan),
			Plan:               g.Plan.String(),
			DeltaKopecks:       int64(g.Delta),
			Delta:              g.Delta.String(),
			Status:             statusLabel(g.Status),
			IsCushion:          g.IsCushion,
		})
	}
	for _, d := range b.Debts {
		out.Debts = append(out.Debts, debtLineResponse{
			Creditor:     d.Creditor,
			OwedKopecks:  int64(d.Owed),
			Owed:         d.Owed.String(),
			PlanKopecks:  int64(d.Plan),
			Plan:         d.Plan.String(),
			DeltaKopecks: int64(d.Delta),
			Delta:        d.Delta.String(),
			Status:       statusLabel(d.Status),
			HasMaturity:  d.HasMaturity,
			Remind:       d.Remind,
		})
	}
	for _, s := range b.Subscriptions {
		out.Subscriptions = append(out.Subscriptions, subscriptionAlertResponse{
			Name:          s.Name,
			AmountKopecks: int64(s.Amount),
			Amount:        s.Amount.String(),
			NextDue:       s.NextDue.Format(dateLayout),
			DaysUntil:     s.DaysUntil,
			Remind:        s.Remind,
			Covered:       s.Covered,
		})
	}
	for _, r := range b.Receivables {
		out.Receivables = append(out.Receivables, receivableResponse{
			Debtor:             r.Debtor,
			OutstandingKopecks: int64(r.Outstanding),
			Outstanding:        r.Outstanding.String(),
		})
	}
	for _, e := range b.Expected {
		out.Expected = append(out.Expected, expectedIncomeResponse{
			Name:                  e.Name,
			ExpectedOn:            e.ExpectedOn.Format(dateLayout),
			DaysUntil:             e.DaysUntil,
			ExpectedAmountKopecks: int64(e.ExpectedAmount),
			ExpectedAmount:        e.ExpectedAmount.String(),
		})
	}
	return out
}
