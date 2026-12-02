package app

import (
	"encoding/json"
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

// Пароль в запросах — `********`: любое правдоподобное значение betterleaks считает утечкой.

func TestRegisterRejectsInvalidUsername(t *testing.T) {
	h, err := NewHandler(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	want := "Логин: 3–30 символов, латиница в нижнем регистре, цифры и дефис не по краям"
	for _, username := range []string{"-ivan", "Ivan"} {
		body := `{"name":"Иван","email":"ivan@example.com","username":"` + username + `","password":"********"}`
		req := httptest.NewRequest(http.MethodPost, "/api/register", strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)

		if rec.Code != http.StatusUnprocessableEntity {
			t.Fatalf("username %q: POST /api/register = %d %q, want 422", username, rec.Code, rec.Body.String())
		}
		var got struct {
			Errors []struct{ Field, Message string }
		}
		if err := json.Unmarshal(rec.Body.Bytes(), &got); err != nil {
			t.Fatalf("decode %q: %v", rec.Body.String(), err)
		}
		if len(got.Errors) != 1 || got.Errors[0].Field != "username" || got.Errors[0].Message != want {
			t.Errorf("username %q: errors = %+v, want one username error %q", username, got.Errors, want)
		}
	}
}

func TestAuthOperationsNotImplemented(t *testing.T) {
	h, err := NewHandler(fstest.MapFS{})
	if err != nil {
		t.Fatal(err)
	}
	for _, tc := range []struct{ method, path, body string }{
		{http.MethodPost, "/api/register", `{"name":"Иван","email":"ivan@example.com","username":"ivan","password":"********"}`},
		{http.MethodPost, "/api/login", `{"login":"ivan","password":"********"}`},
		{http.MethodPost, "/api/logout", ""},
		{http.MethodGet, "/api/me", ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		if tc.body != "" {
			req.Header.Set("Content-Type", "application/json")
		}
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != http.StatusNotImplemented {
			t.Errorf("%s %s = %d %q, want 501", tc.method, tc.path, rec.Code, rec.Body.String())
		}
	}
}
