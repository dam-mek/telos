package http

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"telos/internal/domain"
)

// Тесты новых эндпоинтов: справочники, журнал, правка/удаление траты.

// decodeInto разбирает JSON-массивы (decode из handlers_test.go умеет только объекты).
func decodeInto(t *testing.T, rec *httptest.ResponseRecorder, dst any) {
	t.Helper()
	if err := json.Unmarshal(rec.Body.Bytes(), dst); err != nil {
		t.Fatalf("невалидный JSON: %v (%s)", err, rec.Body.String())
	}
}

func TestExpenseCategories_OK(t *testing.T) {
	m := newMocks()
	m.catalog.categories = []domain.ExpenseCategory{{
		ID: 1, Name: "Еда", Necessity: 3, Carry: domain.CarryReset,
		Subcategories: []domain.ExpenseSubcategory{{ID: 10, CategoryID: 1, Name: "Кафе"}},
	}}
	rec := do(m.handler(), http.MethodGet, "/api/expense-categories", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("код %d, want 200", rec.Code)
	}
	var cats []map[string]any
	decodeInto(t, rec, &cats)
	if len(cats) != 1 || cats[0]["name"] != "Еда" || cats[0]["carry"] != "reset" {
		t.Fatalf("категории: %v", cats)
	}
	subs := cats[0]["subcategories"].([]any)
	if len(subs) != 1 || subs[0].(map[string]any)["name"] != "Кафе" {
		t.Errorf("подкатегории: %v", subs)
	}
}

func TestTags_OK(t *testing.T) {
	m := newMocks()
	m.catalog.tags = []domain.Tag{{ID: 1, Name: "импульс"}}
	rec := do(m.handler(), http.MethodGet, "/api/tags", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("код %d, want 200", rec.Code)
	}
	var tags []map[string]any
	decodeInto(t, rec, &tags)
	if len(tags) != 1 || tags[0]["name"] != "импульс" {
		t.Errorf("tags = %v", tags)
	}
}

func TestOperations_OK(t *testing.T) {
	m := newMocks()
	m.operations.ops = []domain.Operation{{
		ID: 7, Date: time.Date(2026, 7, 1, 0, 0, 0, 0, time.UTC),
		Amount: domain.RublesToMoney(500), Kind: "expense",
		Direction: domain.OperationOut, Label: "Кафе",
	}}
	rec := do(m.handler(), http.MethodGet, "/api/operations?limit=10", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("код %d, want 200", rec.Code)
	}
	var ops []map[string]any
	decodeInto(t, rec, &ops)
	if len(ops) != 1 {
		t.Fatalf("ops = %v", ops)
	}
	o := ops[0]
	if o["kind"] != "expense" || o["label"] != "Кафе" || o["direction"] != "out" ||
		o["amount_kopecks"].(float64) != 50000 || o["date"] != "2026-07-01" {
		t.Errorf("операция: %v", o)
	}
	if m.operations.opsLimit != 10 {
		t.Errorf("limit до сервиса дошёл как %d, want 10", m.operations.opsLimit)
	}
}

func TestOperations_BadParams(t *testing.T) {
	h := newMocks().handler()
	if rec := do(h, http.MethodGet, "/api/operations?from=01.07.2026", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("кривая from: код %d, want 400", rec.Code)
	}
	if rec := do(h, http.MethodGet, "/api/operations?limit=-5", ""); rec.Code != http.StatusBadRequest {
		t.Errorf("отрицательный limit: код %d, want 400", rec.Code)
	}
}

func TestUpdateExpense_OK(t *testing.T) {
	m := newMocks()
	m.operations.expense = domain.Expense{ID: 5, SubcategoryID: 3, Amount: domain.RublesToMoney(300)}
	rec := do(m.handler(), http.MethodPatch, "/api/expenses/5", `{"amount_kopecks":30000}`)
	if rec.Code != http.StatusOK {
		t.Fatalf("код %d, want 200 (%s)", rec.Code, rec.Body.String())
	}
	if m.operations.patch.Amount == nil || *m.operations.patch.Amount != domain.RublesToMoney(300) {
		t.Errorf("патч суммы не дошёл до сервиса: %+v", m.operations.patch)
	}
	if m.operations.patch.Date != nil {
		t.Errorf("дата не передавалась, а в патче: %v", m.operations.patch.Date)
	}
}

func TestUpdateExpense_NotFound(t *testing.T) {
	m := newMocks()
	m.operations.patchErr = domain.ErrNotFound
	if rec := do(m.handler(), http.MethodPatch, "/api/expenses/99", `{"amount_kopecks":1}`); rec.Code != http.StatusNotFound {
		t.Errorf("ErrNotFound: код %d, want 404", rec.Code)
	}
}

func TestUpdateExpense_BadID(t *testing.T) {
	if rec := do(newMocks().handler(), http.MethodPatch, "/api/expenses/abc", `{}`); rec.Code != http.StatusBadRequest {
		t.Errorf("нечисловой id: код %d, want 400", rec.Code)
	}
}

func TestDeleteExpense_OK(t *testing.T) {
	m := newMocks()
	rec := do(m.handler(), http.MethodDelete, "/api/expenses/5", "")
	if rec.Code != http.StatusNoContent {
		t.Fatalf("код %d, want 204", rec.Code)
	}
	if m.operations.deletedID != 5 {
		t.Errorf("удалён id=%d, want 5", m.operations.deletedID)
	}
}

func TestDeleteExpense_NotFound(t *testing.T) {
	m := newMocks()
	m.operations.deleteErr = domain.ErrNotFound
	if rec := do(m.handler(), http.MethodDelete, "/api/expenses/99", ""); rec.Code != http.StatusNotFound {
		t.Errorf("ErrNotFound: код %d, want 404", rec.Code)
	}
}
