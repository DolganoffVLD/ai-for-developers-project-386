package app

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestHealth(t *testing.T) {
	h, err := NewHandler(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Errorf("GET /api/health = %d %q", rec.Code, rec.Body.String())
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	h, err := NewHandler(fstest.MapFS{"index.html": {Data: []byte("spa")}})
	if err != nil {
		t.Fatal(err)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /api/missing = %d, want 404 (not the SPA)", rec.Code)
	}
}
