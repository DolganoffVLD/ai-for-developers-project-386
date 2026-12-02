package app

import (
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/DolganoffVLD/ai-for-developers-project-386/backend/internal/db"
)

// newHandler собирает приложение поверх настоящего SQLite во временном файле.
func newHandler(t *testing.T, static fstest.MapFS) http.Handler {
	t.Helper()
	return newHandlerWith(t, static, filepath.Join(t.TempDir(), "app.db"))
}

// newHandlerAt собирает приложение поверх базы в файле path — как запуск сервера на ней.
func newHandlerAt(t *testing.T, path string) http.Handler {
	t.Helper()
	return newHandlerWith(t, fstest.MapFS{}, path)
}

func newHandlerWith(t *testing.T, static fstest.MapFS, path string) http.Handler {
	t.Helper()
	conn, err := db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	h, err := NewHandler(static, conn)
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// send отправляет запрос; тело, если есть, — JSON.
func send(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	rec := send(t, h, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Errorf("GET /api/health = %d %q", rec.Code, rec.Body.String())
	}
}

func TestNotImplementedOperations(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	cases := []struct{ method, path, body string }{
		{http.MethodGet, "/api/owner", ""},
		{http.MethodGet, "/api/event-types/consultation", ""},
		{http.MethodGet, "/api/event-types/consultation/slots", ""},
		{http.MethodPost, "/api/bookings", `{"eventTypeId":"consultation","start":"2026-12-07T07:00:00Z","guestName":"Анна","guestEmail":"anna@example.com"}`},
		{http.MethodGet, "/api/bookings/upcoming", ""},
	}
	for _, c := range cases {
		rec := send(t, h, c.method, c.path, c.body)
		if rec.Code != http.StatusNotImplemented {
			t.Errorf("%s %s = %d %q, want 501", c.method, c.path, rec.Code, rec.Body.String())
		}
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	h := newHandler(t, fstest.MapFS{"index.html": {Data: []byte("spa")}})
	rec := send(t, h, http.MethodGet, "/api/missing", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /api/missing = %d, want 404 (not the SPA)", rec.Code)
	}
}
