package bot

import (
	"strings"
	"testing"
	"time"
)

func TestParseAmount(t *testing.T) {
	cases := []struct {
		in   string
		want int64
		ok   bool
	}{
		{"500", 50000, true},
		{"500.50", 50050, true},
		{"500,5", 50050, true},
		{"1 500", 150000, true},
		{" 42 ", 4200, true},
		{"0", 0, false},
		{"-5", 0, false},
		{"12.345", 0, false},
		{"кафе", 0, false},
		{"", 0, false},
	}
	for _, c := range cases {
		got, err := parseAmount(c.in)
		if c.ok && (err != nil || got != c.want) {
			t.Errorf("parseAmount(%q) = %d, %v; want %d", c.in, got, err, c.want)
		}
		if !c.ok && err == nil {
			t.Errorf("parseAmount(%q) должен падать, а вернул %d", c.in, got)
		}
	}
}

func TestParseDate(t *testing.T) {
	if d, err := parseDate("2026-07-05"); err != nil || d != "2026-07-05" {
		t.Errorf("ISO: %q, %v", d, err)
	}
	if d, err := parseDate("05.07.2026"); err != nil || d != "2026-07-05" {
		t.Errorf("ДД.ММ.ГГГГ: %q, %v", d, err)
	}
	if _, err := parseDate("вчера"); err == nil {
		t.Error("«вчера» должно падать")
	}
}

func TestFormatKopecks(t *testing.T) {
	if s := formatKopecks(50050); s != "500.50 ₽" {
		t.Errorf("got %q", s)
	}
	if s := formatKopecks(-12000); s != "-120.00 ₽" {
		t.Errorf("got %q", s)
	}
}

func TestFormatDay_LimitMarker(t *testing.T) {
	d := Dashboard{}
	d.PanelC = PanelC{Rho: 1.18, FreePool: "15138.00 ₽", PerDay: "539.00 ₽", Surplus: "0.00 ₽"}
	d.PanelA.Categories = []CategoryLine{
		{Name: "Кафе", DailyAllowance: "339.00 ₽", DailyAllowanceKopecks: 33900, Spent: "1.00 ₽", Budget: "2.00 ₽"},
		{Name: "Разное", DailyAllowance: "0.00 ₽", DailyAllowanceKopecks: 0, Spent: "2.00 ₽", Budget: "2.00 ₽"},
	}
	out := formatDay(d, time.Date(2026, 7, 5, 12, 0, 0, 0, time.UTC))
	if !strings.Contains(out, "• Кафе: 339.00 ₽") {
		t.Errorf("нет строки Кафе:\n%s", out)
	}
	if !strings.Contains(out, "⚠️ Разное") {
		t.Errorf("исчерпанный лимит должен помечаться ⚠️:\n%s", out)
	}
	if !strings.Contains(out, "ρ = 1.18 🟢") {
		t.Errorf("нет ρ:\n%s", out)
	}
}

func TestFormatJournal(t *testing.T) {
	ops := []Operation{
		{Kind: "expense", ID: 7, Date: "2026-07-01", Amount: "500.00 ₽", Direction: "out", Label: "Кафе"},
		{Kind: "permanent_income", ID: 2, Date: "2026-06-30", Amount: "67000.00 ₽", Direction: "in", Label: "Зарплата"},
	}
	out := formatJournal(ops)
	if !strings.Contains(out, "01.07  −500.00 ₽  Кафе") {
		t.Errorf("строка траты не отформатирована:\n%s", out)
	}
	if !strings.Contains(out, "30.06  +67000.00 ₽  Зарплата") {
		t.Errorf("строка дохода не отформатирована:\n%s", out)
	}
	if formatJournal(nil) != "📜 Журнал пуст." {
		t.Error("пустой журнал")
	}
}
