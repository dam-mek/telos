package http

import (
	"bytes"
	"log"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestWithMiddleware_RecoverAndLog(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)

	panicking := http.HandlerFunc(func(http.ResponseWriter, *http.Request) { panic("boom") })
	rec := httptest.NewRecorder()
	WithMiddleware(panicking, logger).ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/balance", nil))

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("код %d, want 500 (recover должен превращать панику в ответ)", rec.Code)
	}
	if !strings.Contains(buf.String(), "PANIC") || !strings.Contains(buf.String(), "boom") {
		t.Errorf("лог без записи о панике: %q", buf.String())
	}
}

func TestWithMiddleware_LogsStatus(t *testing.T) {
	var buf bytes.Buffer
	logger := log.New(&buf, "", 0)

	notFound := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusNotFound) })
	WithMiddleware(notFound, logger).ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(http.MethodGet, "/nope", nil))

	if !strings.Contains(buf.String(), "404") {
		t.Errorf("лог должен содержать код ответа 404: %q", buf.String())
	}
}
