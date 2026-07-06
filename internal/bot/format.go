package bot

import (
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// Форматирование сообщений и разбор пользовательского ввода (сумма, дата).

const dateLayout = "2006-01-02"

var errBadAmount = errors.New("сумма не разобрана")

// parseAmount разбирает «500», «500.50», «500,50», «1 500» → копейки.
func parseAmount(s string) (int64, error) {
	s = strings.ReplaceAll(strings.TrimSpace(s), " ", "")
	s = strings.ReplaceAll(s, ",", ".")
	if s == "" {
		return 0, errBadAmount
	}
	whole, frac, hasFrac := strings.Cut(s, ".")
	rubles, err := strconv.ParseInt(whole, 10, 64)
	if err != nil || rubles < 0 {
		return 0, errBadAmount
	}
	kopecks := rubles * 100
	if hasFrac {
		if len(frac) == 0 || len(frac) > 2 {
			return 0, errBadAmount
		}
		if len(frac) == 1 {
			frac += "0"
		}
		f, err := strconv.ParseInt(frac, 10, 64)
		if err != nil {
			return 0, errBadAmount
		}
		kopecks += f
	}
	if kopecks <= 0 {
		return 0, errBadAmount
	}
	return kopecks, nil
}

// parseDate разбирает «2026-07-05» и «05.07.2026» → YYYY-MM-DD.
func parseDate(s string) (string, error) {
	s = strings.TrimSpace(s)
	if t, err := time.Parse(dateLayout, s); err == nil {
		return t.Format(dateLayout), nil
	}
	if t, err := time.Parse("02.01.2006", s); err == nil {
		return t.Format(dateLayout), nil
	}
	return "", errors.New("дата не разобрана")
}

func formatKopecks(k int64) string {
	sign := ""
	if k < 0 {
		sign = "-"
		k = -k
	}
	return fmt.Sprintf("%s%d.%02d ₽", sign, k/100, k%100)
}

func lamp(status string) string {
	switch status {
	case "green":
		return "🟢"
	case "yellow":
		return "🟡"
	default:
		return "🔴"
	}
}

// formatDay — 📊 День: панель C + строки панели A («сколько можно сегодня»).
func formatDay(d Dashboard, today time.Time) string {
	var b strings.Builder
	fmt.Fprintf(&b, "📊 %s\n", today.Format("02.01.2006"))
	rhoLamp := "🟢"
	if d.PanelC.Rho < 1 {
		rhoLamp = "🔴"
	}
	fmt.Fprintf(&b, "ρ = %.2f %s\n", d.PanelC.Rho, rhoLamp)
	fmt.Fprintf(&b, "Свободно: %s (%s/день)\n", d.PanelC.FreePool, d.PanelC.PerDay)
	fmt.Fprintf(&b, "Профицит: %s\n", d.PanelC.Surplus)
	if len(d.PanelA.Categories) > 0 {
		b.WriteString("\nСегодня можно:\n")
		for _, c := range d.PanelA.Categories {
			marker := "•"
			if c.DailyAllowanceKopecks <= 0 {
				marker = "⚠️"
			}
			fmt.Fprintf(&b, "%s %s: %s (потрачено %s из %s)\n",
				marker, c.Name, c.DailyAllowance, c.Spent, c.Budget)
		}
	}
	return strings.TrimRight(b.String(), "\n")
}

// formatOverview — 🎯 Обзор: панель B (цели, долги, подписки, дебиторка, ожидаемые доходы).
func formatOverview(p PanelB) string {
	var b strings.Builder
	b.WriteString("🎯 Обзор обязательств\n")

	if len(p.Goals) > 0 {
		b.WriteString("\nЦели:\n")
		for _, g := range p.Goals {
			name := g.Name
			if g.IsCushion {
				name += " 🛡"
			}
			fmt.Fprintf(&b, "%s %s: %s из %s (план %s)\n",
				lamp(g.Status), name, g.Accumulated, g.Target, g.Plan)
		}
	}
	if len(p.Subscriptions) > 0 {
		b.WriteString("\nПодписки:\n")
		for _, s := range p.Subscriptions {
			bell := ""
			if s.Remind {
				bell = " 🔔"
			}
			fmt.Fprintf(&b, "• %s %s — %s (через %d дн)%s\n", s.Name, s.Amount, s.NextDue, s.DaysUntil, bell)
		}
	}
	if len(p.Debts) > 0 {
		b.WriteString("\nМои долги:\n")
		for _, d := range p.Debts {
			bell := ""
			if d.Remind {
				bell = " 🔔"
			}
			fmt.Fprintf(&b, "%s %s: %s%s\n", lamp(d.Status), d.Creditor, d.Owed, bell)
		}
	}
	if len(p.Receivables) > 0 {
		b.WriteString("\nМне должны:\n")
		for _, r := range p.Receivables {
			fmt.Fprintf(&b, "• %s: %s\n", r.Debtor, r.Outstanding)
		}
	}
	if len(p.Expected) > 0 {
		b.WriteString("\nОжидаемые доходы:\n")
		for _, e := range p.Expected {
			fmt.Fprintf(&b, "• %s %s — %s (через %d дн)\n", e.Name, e.ExpectedAmount, e.ExpectedOn, e.DaysUntil)
		}
	}
	if b.Len() == len("🎯 Обзор обязательств\n") {
		b.WriteString("\nПусто: ни целей, ни подписок, ни долгов.")
	}
	return strings.TrimRight(b.String(), "\n")
}

// formatJournal — 📜 Журнал: последние операции, свежие сверху.
func formatJournal(ops []Operation) string {
	if len(ops) == 0 {
		return "📜 Журнал пуст."
	}
	var b strings.Builder
	b.WriteString("📜 Последние операции:\n\n")
	for _, o := range ops {
		sign := "−"
		if o.Direction == "in" {
			sign = "+"
		}
		d, err := time.Parse(dateLayout, o.Date)
		day := o.Date
		if err == nil {
			day = d.Format("02.01")
		}
		fmt.Fprintf(&b, "%s  %s%s  %s\n", day, sign, o.Amount, o.Label)
	}
	b.WriteString("\nПравка — кнопками ниже (только траты).")
	return b.String()
}
