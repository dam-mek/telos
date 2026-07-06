package backup

import (
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"
)

func exampleFile(t *testing.T) File {
	t.Helper()
	f, err := Load(filepath.Join("..", "..", "..", "seed.example.yaml"))
	if err != nil {
		t.Fatal(err)
	}
	return f
}

// seed.example.yaml — живой образец формата: должен разбираться и проходить валидацию.
func TestLoad_Example(t *testing.T) {
	f := exampleFile(t)

	if err := validate(f); err != nil {
		t.Fatalf("демо-файл не проходит валидацию: %v", err)
	}
	if f.Account.Name != "Основной" || f.Account.Currency != "RUB" {
		t.Errorf("счёт: %+v", f.Account)
	}
	if len(f.Periods) != 14 || len(f.ExpenseCategories) != 8 || len(f.Expenses) != 13 {
		t.Errorf("размеры секций: periods=%d categories=%d expenses=%d, want 14/8/13",
			len(f.Periods), len(f.ExpenseCategories), len(f.Expenses))
	}
	if got := f.Periods[1].StartsOn.Time; !got.Equal(time.Date(2026, 6, 29, 0, 0, 0, 0, time.UTC)) {
		t.Errorf("period 2 starts_on = %s, want 2026-06-29", got)
	}
	if f.Goals[1].Deadline != nil {
		t.Error("Непредвиденное — подушка, deadline должен отсутствовать")
	}
	if f.Expenses[10].Tags[0] != "С Васей" {
		t.Errorf("теги траты Кино: %v", f.Expenses[10].Tags)
	}
	// Деньги в рублях → копейки без потери точности.
	if toMoney(f.Snapshots[0].Balance) != 3700000 {
		t.Errorf("снапшот: %v ₽ → %d коп, want 3700000", f.Snapshots[0].Balance, toMoney(f.Snapshots[0].Balance))
	}
}

// Save → Load не теряет данных. Сравниваем СЕРИАЛИЗОВАННУЮ форму: nil и пустой срез
// (`borrowed_money: []`) — одно и то же содержимое, DeepEqual по структурам их бы различил.
func TestSaveLoad_RoundTrip(t *testing.T) {
	orig := exampleFile(t)
	path := filepath.Join(t.TempDir(), "roundtrip.yaml")
	if err := Save(path, orig); err != nil {
		t.Fatal(err)
	}
	loaded, err := Load(path)
	if err != nil {
		t.Fatal(err)
	}
	origYAML, err := Marshal(orig)
	if err != nil {
		t.Fatal(err)
	}
	loadedYAML, err := Marshal(loaded)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(origYAML, loadedYAML) {
		t.Errorf("round-trip исказил данные:\n was:\n%s\n now:\n%s", origYAML, loadedYAML)
	}
}

func TestLoad_UnknownKey(t *testing.T) {
	path := filepath.Join(t.TempDir(), "typo.yaml")
	if err := writeFile(path, "account:\n  name: X\n  currency: RUB\nperiodz: []\n"); err != nil {
		t.Fatal(err)
	}
	if _, err := Load(path); err == nil {
		t.Error("опечатка в ключе (periodz) должна быть ошибкой, а не молча игнорироваться")
	}
}

func TestValidate_Errors(t *testing.T) {
	base := func() File {
		return File{
			Account: Account{Name: "X", Currency: "RUB"},
			Periods: []Period{{Number: 1, StartsOn: NewDate(time.Now()), EndsOn: NewDate(time.Now().AddDate(0, 0, 13))}},
		}
	}

	t.Run("дубль подкатегории между категориями", func(t *testing.T) {
		f := base()
		f.ExpenseCategories = []ExpenseCategory{
			{Name: "Еда", Necessity: 90, Carry: "reset", Subcategories: []string{"Прочее"}},
			{Name: "Прочее", Necessity: 10, Carry: "reset", Subcategories: []string{"Прочее"}},
		}
		if err := validate(f); err == nil {
			t.Error("ожидали ошибку про неуникальную подкатегорию")
		}
	})

	t.Run("некорректный carry", func(t *testing.T) {
		f := base()
		f.ExpenseCategories = []ExpenseCategory{{Name: "Еда", Necessity: 90, Carry: "keep", Subcategories: []string{"Продукты"}}}
		if err := validate(f); err == nil {
			t.Error("ожидали ошибку про carry")
		}
	})

	t.Run("без периодов", func(t *testing.T) {
		f := base()
		f.Periods = nil
		if err := validate(f); err == nil {
			t.Error("ожидали ошибку про отсутствие периодов")
		}
	})

	t.Run("дубль номера периода", func(t *testing.T) {
		f := base()
		f.Periods = append(f.Periods, f.Periods[0])
		if err := validate(f); err == nil {
			t.Error("ожидали ошибку про дубль number")
		}
	})
}

func writeFile(path, content string) error {
	return os.WriteFile(path, []byte(content), 0o644)
}
