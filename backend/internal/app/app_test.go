package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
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

func TestNotImplementedOperations(t *testing.T) {
	h, err := NewHandler(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	cases := []struct{ method, path, body string }{
		{http.MethodGet, "/api/owner", ""},
		{http.MethodGet, "/api/event-types", ""},
		{http.MethodPost, "/api/event-types", `{"id":"consultation","title":"Консультация","durationMinutes":60}`},
		{http.MethodGet, "/api/event-types/consultation", ""},
		{http.MethodGet, "/api/event-types/consultation/slots", ""},
		{http.MethodPost, "/api/bookings", `{"eventTypeId":"consultation","start":"2026-12-07T07:00:00Z","guestName":"Анна","guestEmail":"anna@example.com"}`},
		{http.MethodGet, "/api/bookings/upcoming", ""},
	}
	for _, c := range cases {
		req := httptest.NewRequest(c.method, c.path, strings.NewReader(c.body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotImplemented {
			t.Errorf("%s %s = %d %q, want 501", c.method, c.path, rec.Code, rec.Body.String())
		}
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
