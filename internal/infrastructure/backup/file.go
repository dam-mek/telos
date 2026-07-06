// Package backup — человекочитаемый YAML-формат данных Telos: один файл = полное содержимое БД.
// Используется и как сид (telos-seed читает), и как бэкап (telos-dump пишет): цикл
// dump → правка руками → seed -reset замыкается на одном формате.
//
// Правила формата (для ручного редактирования):
//   - деньги — в РУБЛЯХ (можно с копейками: 1234.56); в БД конвертируются в копейки;
//   - даты — YYYY-MM-DD;
//   - ссылки между сущностями — по ИМЕНАМ (подкатегория у траты, тег), а не по id;
//   - платежи/взносы/возвраты вложены внутрь своей подписки/цели/займа/долга;
//   - снапшот ссылается на период по его number.
package backup

import (
	"bytes"
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"

	"telos/internal/domain"
)

// Date — календарный день в формате YYYY-MM-DD (кастомный YAML-маршалинг).
type Date struct{ time.Time }

const dateLayout = "2006-01-02"

func NewDate(t time.Time) Date { return Date{domain.Day(t)} }

func (d *Date) UnmarshalYAML(node *yaml.Node) error {
	t, err := time.Parse(dateLayout, node.Value)
	if err != nil {
		return fmt.Errorf("дата %q: ожидается формат YYYY-MM-DD", node.Value)
	}
	d.Time = t
	return nil
}

func (d Date) MarshalYAML() (any, error) { return d.Format(dateLayout), nil }

// rubles ↔ domain.Money: в файле деньги в рублях, в БД/домене — int64 копейки.
func toMoney(rub float64) domain.Money { return domain.RublesToMoney(rub) }
func toRubles(m domain.Money) float64  { return float64(m) / domain.KopecksPerRuble }

// File — корневая структура YAML-файла: полное содержимое БД (все 21 таблица).
type File struct {
	Account           Account           `yaml:"account"`
	Periods           []Period          `yaml:"periods"`
	Snapshots         []Snapshot        `yaml:"snapshots,omitempty"`
	ExpenseCategories []ExpenseCategory `yaml:"expense_categories,omitempty"`
	Tags              []string          `yaml:"tags,omitempty"`
	Expenses          []Expense         `yaml:"expenses,omitempty"`
	IncomeCategories  []IncomeCategory  `yaml:"income_categories,omitempty"`
	Incomes           []Income          `yaml:"incomes,omitempty"`
	Goals             []Goal            `yaml:"goals,omitempty"`
	Subscriptions     []Subscription    `yaml:"subscriptions,omitempty"`
	Loans             []Loan            `yaml:"loans,omitempty"`
	BorrowedMoney     []Borrowed        `yaml:"borrowed_money,omitempty"`
}

// Account — единственный счёт (|𝒜| = 1, манифест §2.1).
type Account struct {
	Name        string `yaml:"name"`
	Currency    string `yaml:"currency"`
	Description string `yaml:"description,omitempty"`
}

// Period — спринт; операции ссылаются на периоды только датами, поэтому периоды достаточно
// завести вперёд (например, до конца года).
type Period struct {
	Number   int  `yaml:"number"`
	StartsOn Date `yaml:"starts_on"`
	EndsOn   Date `yaml:"ends_on"`
}

// Snapshot — сверенный банковский баланс на конец периода (по number периода).
type Snapshot struct {
	Period  int     `yaml:"period"`
	Balance float64 `yaml:"balance"` // рубли
}

// ExpenseCategory — категория расходов с кодом необходимости и вложенными подкатегориями.
// Имена подкатегорий должны быть уникальны ГЛОБАЛЬНО: траты ссылаются на них по имени.
type ExpenseCategory struct {
	Name          string   `yaml:"name"`
	Necessity     int      `yaml:"necessity"`
	Carry         string   `yaml:"carry"`
	Description   string   `yaml:"description,omitempty"`
	Subcategories []string `yaml:"subcategories"`
}

// Expense — трата: ссылка на подкатегорию и теги по именам.
type Expense struct {
	Date        Date     `yaml:"date"`
	Amount      float64  `yaml:"amount"` // рубли
	Subcategory string   `yaml:"subcategory"`
	Tags        []string `yaml:"tags,omitempty"`
	Description string   `yaml:"description,omitempty"`
}

// IncomeCategory — категория доходов; вид подкатегории (постоянная/переменная) — структурный,
// как в схеме (§2.5): постоянные с прогнозом, переменные без.
type IncomeCategory struct {
	Name      string         `yaml:"name"`
	Permanent []PermanentSub `yaml:"permanent,omitempty"`
	Variable  []VariableSub  `yaml:"variable,omitempty"`
}

type PermanentSub struct {
	Name           string  `yaml:"name"`
	ExpectedOn     Date    `yaml:"expected_on"`
	ExpectedAmount float64 `yaml:"expected_amount"` // рубли
	Description    string  `yaml:"description,omitempty"`
}

type VariableSub struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description,omitempty"`
}

// Income — фактическое поступление; постоянное или переменное определяется тем, в какой
// ветке (permanent/variable) объявлена подкатегория с таким именем.
type Income struct {
	Date        Date    `yaml:"date"`
	Amount      float64 `yaml:"amount"` // рубли
	Subcategory string  `yaml:"subcategory"`
	Description string  `yaml:"description,omitempty"`
}

// Goal — цель со вложенными взносами; подушка = цель без deadline (§2.6).
type Goal struct {
	Name          string    `yaml:"name"`
	Target        float64   `yaml:"target"` // рубли
	CreatedAt     Date      `yaml:"created_at"`
	Deadline      *Date     `yaml:"deadline,omitempty"`
	ClosedAt      *Date     `yaml:"closed_at,omitempty"`
	Description   string    `yaml:"description,omitempty"`
	Contributions []Payment `yaml:"contributions,omitempty"`
}

// Payment — датированная сумма (взнос/списание/возврат), вложенная в родителя.
type Payment struct {
	Date   Date    `yaml:"date"`
	Amount float64 `yaml:"amount"` // рубли
}

// Subscription — подписка со вложенными фактическими списаниями.
type Subscription struct {
	Name        string    `yaml:"name"`
	Amount      float64   `yaml:"amount"` // рубли
	Period      string    `yaml:"period"` // ISO-8601: P1M, P1Y, …
	Description string    `yaml:"description,omitempty"`
	Payments    []Payment `yaml:"payments,omitempty"`
}

// Loan — выданный заём (я дал в долг) со вложенными возвратами мне.
type Loan struct {
	Date        Date      `yaml:"date"`
	Amount      float64   `yaml:"amount"` // рубли
	Debtor      string    `yaml:"debtor"`
	Description string    `yaml:"description,omitempty"`
	Repayments  []Payment `yaml:"repayments,omitempty"`
}

// Borrowed — взятый долг (я взял в долг) со вложенными моими выплатами.
type Borrowed struct {
	Date         Date      `yaml:"date"`
	Amount       float64   `yaml:"amount"` // рубли
	Creditor     string    `yaml:"creditor"`
	MaturityDate *Date     `yaml:"maturity_date,omitempty"`
	Description  string    `yaml:"description,omitempty"`
	Repayments   []Payment `yaml:"repayments,omitempty"`
}

// Load читает и разбирает YAML-файл сида/бэкапа.
func Load(path string) (File, error) {
	raw, err := os.ReadFile(path)
	if err != nil {
		return File{}, fmt.Errorf("открыть %s: %w", path, err)
	}
	var f File
	dec := yaml.NewDecoder(bytes.NewReader(raw))
	dec.KnownFields(true) // опечатка в ключе — ошибка, а не молчаливое игнорирование
	if err := dec.Decode(&f); err != nil {
		return File{}, fmt.Errorf("разобрать %s: %w", path, err)
	}
	return f, nil
}

// Save сериализует файл сида/бэкапа в YAML (отступ 2, как в манифесте §12).
func Save(path string, f File) error {
	raw, err := Marshal(f)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, raw, 0o644); err != nil {
		return fmt.Errorf("записать %s: %w", path, err)
	}
	return nil
}

// Marshal — YAML-байты файла (отдельно от Save, чтобы писать и в stdout).
func Marshal(f File) ([]byte, error) {
	raw, err := yaml.Marshal(f)
	if err != nil {
		return nil, fmt.Errorf("сериализовать YAML: %w", err)
	}
	return raw, nil
}
