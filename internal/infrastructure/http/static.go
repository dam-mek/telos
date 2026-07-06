package http

import (
	"embed"
	"net/http"
)

// Мини-дашборд (Фаза 5, read-only): одна страница, встроенная в бинарник, — панели C → A → B
// поверх REST API. Любой другой UI — такой же адаптер поверх /api/*, ядро не меняется.

//go:embed static/index.html
var staticFS embed.FS

func serveIndex(w http.ResponseWriter, _ *http.Request) {
	data, err := staticFS.ReadFile("static/index.html")
	if err != nil {
		writeError(w, http.StatusInternalServerError, "dashboard page is missing from the binary")
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	_, _ = w.Write(data)
}
