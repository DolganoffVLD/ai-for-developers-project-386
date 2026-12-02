package app

import (
	"database/sql"
	"encoding/json"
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
	h, _ := newHandlerWithDB(t, static)
	return h
}

func newHandlerWithDB(t *testing.T, static fstest.MapFS) (http.Handler, *sql.DB) {
	t.Helper()
	conn, err := db.Open(t.Context(), filepath.Join(t.TempDir(), "app.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	h, err := NewHandler(static, conn)
	if err != nil {
		t.Fatal(err)
	}
	return h, conn
}

// register отправляет запрос регистрации на localhost.
func register(t *testing.T, h http.Handler, body string) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, h, "localhost:8080", http.MethodPost, "/api/register", body, "")
}

// send отправляет запрос на host; session — токен сессии для cookie или пустая строка.
func send(t *testing.T, h http.Handler, host, method, path, body, session string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	req.Host = host
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	if session != "" {
		req.Header.Set("Cookie", "session="+session)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

// getMe запрашивает «кто я» с токеном сессии.
func getMe(t *testing.T, h http.Handler, session string) *httptest.ResponseRecorder {
	t.Helper()
	return send(t, h, "localhost:8080", http.MethodGet, "/api/me", "", session)
}

func TestHealth(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/health", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Errorf("GET /api/health = %d %q", rec.Code, rec.Body.String())
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	h := newHandler(t, fstest.MapFS{"index.html": {Data: []byte("spa")}})
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/missing", nil))
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /api/missing = %d, want 404 (not the SPA)", rec.Code)
	}
}

// Пароль в запросах — `********`: любое правдоподобное значение betterleaks считает утечкой.

func TestRegisterRejectsInvalidUsername(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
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

func registerBody(name, email, username string) string {
	b, _ := json.Marshal(map[string]string{"name": name, "email": email, "username": username, "password": "********"})
	return string(b)
}

func sessionCookie(t *testing.T, rec *httptest.ResponseRecorder) *http.Cookie {
	t.Helper()
	for _, c := range rec.Result().Cookies() {
		if c.Name == "session" {
			return c
		}
	}
	t.Fatalf("no session cookie in %q", rec.Header().Values("Set-Cookie"))
	return nil
}

func TestRegisterStartsSession(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := register(t, h, registerBody("  Иван Петров ", "Ivan@Example.com", "ivan"))

	want := `{"email":"ivan@example.com","name":"Иван Петров","username":"ivan"}` + "\n"
	if rec.Code != http.StatusCreated || rec.Body.String() != want {
		t.Fatalf("POST /api/register = %d %q, want 201 %q", rec.Code, rec.Body.String(), want)
	}
	cookie := sessionCookie(t, rec)
	if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 30*24*60*60 || cookie.Path != "/" {
		t.Errorf("session cookie = %+v, want HttpOnly, SameSite=Lax, Path=/, Max-Age 30 days", cookie)
	}
	if cookie.Secure {
		t.Error("session cookie is Secure on localhost")
	}

	me := getMe(t, h, cookie.Value)
	if me.Code != http.StatusOK || me.Body.String() != want {
		t.Errorf("GET /api/me = %d %q, want 200 %q", me.Code, me.Body.String(), want)
	}
}

func TestSessionCookieIsSecureOutsideLocalhost(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	rec := send(t, h, "calendar.example.com", http.MethodPost, "/api/register", registerBody("Иван", "ivan@example.com", "ivan"), "")

	if rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/register = %d %q, want 201", rec.Code, rec.Body.String())
	}
	if !sessionCookie(t, rec).Secure {
		t.Error("session cookie is not Secure on calendar.example.com")
	}
}

func TestRegisterRejectsTakenUsernameAndEmail(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	if rec := register(t, h, registerBody("Иван", "ivan@example.com", "ivan")); rec.Code != http.StatusCreated {
		t.Fatalf("first POST /api/register = %d %q", rec.Code, rec.Body.String())
	}

	for _, tc := range []struct{ name, body, want string }{
		{"username", registerBody("Пётр", "petr@example.com", "ivan"), `{"field":"username","message":"Этот логин уже занят"}`},
		{"email in other case", registerBody("Пётр", "IVAN@example.COM", "petr"), `{"field":"email","message":"Эта почта уже зарегистрирована"}`},
	} {
		rec := register(t, h, tc.body)
		if rec.Code != http.StatusConflict || rec.Body.String() != tc.want+"\n" {
			t.Errorf("%s: POST /api/register = %d %q, want 409 %s", tc.name, rec.Code, rec.Body.String(), tc.want)
		}
	}
}

func TestRegisterRejectsInvalidFields(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	for _, tc := range []struct{ name, body, field, message string }{
		{"reserved username", registerBody("Иван", "ivan@example.com", "event-types"), "username", "Этот логин зарезервирован, выберите другой"},
		{"blank name", registerBody("   ", "ivan@example.com", "ivan"), "name", "Имя: от 1 до 100 символов"},
		{"email without domain", registerBody("Иван", "ivan@localhost", "ivan"), "email", "Введите почту в формате name@example.com"},
		{"long name", registerBody(strings.Repeat("и", 101), "ivan@example.com", "ivan"), "name", "Имя: от 1 до 100 символов"},
		{"short username", registerBody("Иван", "ivan@example.com", "iv"), "username", "Логин: 3–30 символов, латиница в нижнем регистре, цифры и дефис не по краям"},
		{"long username", registerBody("Иван", "ivan@example.com", strings.Repeat("i", 31)), "username", "Логин: 3–30 символов, латиница в нижнем регистре, цифры и дефис не по краям"},
		{"short password", `{"name":"Иван","email":"ivan@example.com","username":"ivan","password":"*******"}`, "password", "Пароль: от 8 до 72 символов"},
		// 40 кириллических символов — 80 байт: схема их пропускает, bcrypt — нет.
		{"password over 72 bytes", `{"name":"Иван","email":"ivan@example.com","username":"ivan","password":"` + strings.Repeat("ж", 40) + `"}`, "password", "Пароль: от 8 до 72 символов"},
	} {
		rec := register(t, h, tc.body)
		want := `{"errors":[{"field":"` + tc.field + `","message":"` + tc.message + `"}]}` + "\n"
		if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want {
			t.Errorf("%s: POST /api/register = %d %q, want 422 %q", tc.name, rec.Code, rec.Body.String(), want)
		}
	}
}

func TestMeWithoutValidSession(t *testing.T) {
	h, conn := newHandlerWithDB(t, fstest.MapFS{})
	rec := register(t, h, registerBody("Иван", "ivan@example.com", "ivan"))
	expired := sessionCookie(t, rec)
	// Ждать 30 дней тест не может — сдвигаем срок сессии в прошлое.
	if _, err := conn.ExecContext(t.Context(), "UPDATE sessions SET expires_at = 0"); err != nil {
		t.Fatal(err)
	}

	for _, tc := range []struct{ name, session string }{
		{"no cookie", ""},
		{"unknown token", "unknown"},
		{"expired session", expired.Value},
	} {
		rec := getMe(t, h, tc.session)
		if rec.Code != http.StatusUnauthorized || rec.Body.String() != `{"message":"Нужно войти"}`+"\n" {
			t.Errorf("%s: GET /api/me = %d %q, want 401", tc.name, rec.Code, rec.Body.String())
		}
	}
}

// login отправляет запрос входа на localhost.
func login(t *testing.T, h http.Handler, loginValue, password string) *httptest.ResponseRecorder {
	t.Helper()
	b, _ := json.Marshal(map[string]string{"login": loginValue, "password": password})
	return send(t, h, "localhost:8080", http.MethodPost, "/api/login", string(b), "")
}

func TestLoginByUsernameOrEmailInAnyCase(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	if rec := register(t, h, registerBody("Иван", "ivan@example.com", "ivan")); rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/register = %d %q", rec.Code, rec.Body.String())
	}

	want := `{"email":"ivan@example.com","name":"Иван","username":"ivan"}` + "\n"
	for _, loginValue := range []string{"ivan", "IVAN", "ivan@example.com", "Ivan@Example.COM"} {
		rec := login(t, h, loginValue, "********")
		if rec.Code != http.StatusOK || rec.Body.String() != want {
			t.Fatalf("login %q: POST /api/login = %d %q, want 200 %q", loginValue, rec.Code, rec.Body.String(), want)
		}
		cookie := sessionCookie(t, rec)
		if !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.MaxAge != 30*24*60*60 {
			t.Errorf("login %q: session cookie = %+v", loginValue, cookie)
		}
		if me := getMe(t, h, cookie.Value); me.Code != http.StatusOK || me.Body.String() != want {
			t.Errorf("login %q: GET /api/me = %d %q, want 200 %q", loginValue, me.Code, me.Body.String(), want)
		}
	}
}

func TestLoginRejectsWrongCredentialsTheSameWay(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	if rec := register(t, h, registerBody("Иван", "ivan@example.com", "ivan")); rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/register = %d %q", rec.Code, rec.Body.String())
	}

	want := `{"message":"Неверный логин или пароль"}` + "\n"
	for _, tc := range []struct{ name, login, password string }{
		{"unknown owner", "petr", "********"},
		{"wrong password", "ivan", "********x"},
	} {
		rec := login(t, h, tc.login, tc.password)
		if rec.Code != http.StatusUnauthorized || rec.Body.String() != want {
			t.Errorf("%s: POST /api/login = %d %q, want 401 %q", tc.name, rec.Code, rec.Body.String(), want)
		}
		if cookies := rec.Header().Values("Set-Cookie"); len(cookies) != 0 {
			t.Errorf("%s: Set-Cookie = %q, want none", tc.name, cookies)
		}
	}
}

func TestLogoutEndsSession(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	session := sessionCookie(t, register(t, h, registerBody("Иван", "ivan@example.com", "ivan"))).Value

	rec := send(t, h, "localhost:8080", http.MethodPost, "/api/logout", "", session)

	if rec.Code != http.StatusNoContent {
		t.Fatalf("POST /api/logout = %d %q, want 204", rec.Code, rec.Body.String())
	}
	cleared := sessionCookie(t, rec)
	if cleared.Value != "" || cleared.MaxAge >= 0 || cleared.Path != "/" {
		t.Errorf("session cookie = %+v, want cleared", cleared)
	}
	if me := getMe(t, h, session); me.Code != http.StatusUnauthorized {
		t.Errorf("GET /api/me after logout = %d %q, want 401", me.Code, me.Body.String())
	}
}

func TestLogoutWithoutSession(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	rec := send(t, h, "localhost:8080", http.MethodPost, "/api/logout", "", "")
	if rec.Code != http.StatusNoContent {
		t.Errorf("POST /api/logout = %d %q, want 204", rec.Code, rec.Body.String())
	}
}
