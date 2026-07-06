package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestWithAuth(t *testing.T) {
	ok := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusOK) })
	protected := WithAuth(ok, "secret")

	t.Run("без токена — 401", func(t *testing.T) {
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/balance", nil))
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("код %d, want 401", rec.Code)
		}
	})

	t.Run("неверный токен — 401", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/api/balance", nil)
		r.Header.Set("Authorization", "Bearer wrong")
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, r)
		if rec.Code != http.StatusUnauthorized {
			t.Errorf("код %d, want 401", rec.Code)
		}
	})

	t.Run("верный токен — пропускает", func(t *testing.T) {
		r := httptest.NewRequest(http.MethodGet, "/api/balance", nil)
		r.Header.Set("Authorization", "Bearer secret")
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, r)
		if rec.Code != http.StatusOK {
			t.Errorf("код %d, want 200", rec.Code)
		}
	})

	t.Run("страница дашборда без токена доступна", func(t *testing.T) {
		rec := httptest.NewRecorder()
		protected.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("код %d, want 200 (GET / не защищается)", rec.Code)
		}
	})

	t.Run("пустой токен отключает auth", func(t *testing.T) {
		rec := httptest.NewRecorder()
		WithAuth(ok, "").ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/balance", nil))
		if rec.Code != http.StatusOK {
			t.Errorf("код %d, want 200", rec.Code)
		}
	})
}
