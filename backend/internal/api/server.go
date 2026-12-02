package api

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/http"
	"net/mail"
	"slices"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"github.com/DolganoffVLD/ai-for-developers-project-386/backend/internal/db"
)

// sessionTTL — сколько владелец остаётся вошедшим.
const sessionTTL = 30 * 24 * time.Hour

// reservedUsernames совпадают с адресами страниц приложения и не могут быть началом публичной ссылки.
var reservedUsernames = []string{
	"api", "book", "login", "register", "logout", "me", "settings", "bookings", "event-types", "assets",
}

// dummyHash сравнивается с паролем, когда владелец не найден, чтобы такой ответ
// занимал столько же времени, сколько ответ на неверный пароль.
var dummyHash, _ = bcrypt.GenerateFromPassword([]byte("dummy password"), bcrypt.DefaultCost)

// Server реализует операции контракта.
type Server struct {
	queries *db.Queries
}

var _ StrictServerInterface = (*Server)(nil)

// NewServer возвращает сервер, хранящий данные в базе conn.
func NewServer(conn *sql.DB) *Server {
	return &Server{queries: db.New(conn)}
}

// localhostKey — запрос пришёл на localhost: cookie сессии ставится без Secure.
type localhostKey struct{}

// StrictOptions — обработчики ошибок для NewStrictHandlerWithOptions.
func StrictOptions() StrictHTTPServerOptions {
	return StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, r *http.Request, err error) {
			slog.Error("request failed", "path", r.URL.Path, "error", err)
			http.Error(w, http.StatusText(http.StatusInternalServerError), http.StatusInternalServerError)
		},
	}
}

// StrictMiddlewares передают операциям то, что они берут из самого HTTP-запроса.
func StrictMiddlewares() []StrictMiddlewareFunc {
	return []StrictMiddlewareFunc{
		func(next StrictHandlerFunc, _ string) StrictHandlerFunc {
			return func(ctx context.Context, w http.ResponseWriter, r *http.Request, request any) (any, error) {
				return next(context.WithValue(ctx, localhostKey{}, isLocalhost(r.Host)), w, r, request)
			}
		},
	}
}

func isLocalhost(hostport string) bool {
	host, _, err := net.SplitHostPort(hostport)
	if err != nil {
		host = hostport
	}
	if host == "localhost" {
		return true
	}
	ip := net.ParseIP(host)
	return ip != nil && ip.IsLoopback()
}

// GetHealth сообщает, что сервер запущен.
func (*Server) GetHealth(_ context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}

// Register создаёт владельца и сразу начинает его сессию.
func (s *Server) Register(ctx context.Context, request RegisterRequestObject) (RegisterResponseObject, error) {
	body := request.Body
	name := strings.TrimSpace(body.Name)
	email := strings.ToLower(string(body.Email))
	username := body.Username

	var fieldErrors []FieldError
	if name == "" {
		fieldErrors = append(fieldErrors, FieldError{Field: "name", Message: "Имя: от 1 до 100 символов"})
	}
	if !validEmail(email) {
		fieldErrors = append(fieldErrors, FieldError{Field: "email", Message: "Введите почту в формате name@example.com"})
	}
	if slices.Contains(reservedUsernames, username) {
		fieldErrors = append(fieldErrors, FieldError{Field: "username", Message: "Этот логин зарезервирован, выберите другой"})
	}
	// Схема считает символы, а bcrypt принимает не больше 72 байт.
	if len(body.Password) > 72 {
		fieldErrors = append(fieldErrors, FieldError{Field: "password", Message: "Пароль: от 8 до 72 символов"})
	}
	if fieldErrors != nil {
		return Register422JSONResponse{Errors: fieldErrors}, nil
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(body.Password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}
	owner, err := s.queries.CreateOwner(ctx, db.CreateOwnerParams{
		Name:         name,
		Email:        email,
		Username:     username,
		PasswordHash: string(hash),
		CreatedAt:    time.Now().Unix(),
	})
	if err != nil {
		// Драйвер не экспортирует коды ограничений в удобном виде — узнаём поле по тексту ошибки.
		switch {
		case strings.Contains(err.Error(), "owners.username"):
			return Register409JSONResponse{Field: Username, Message: "Этот логин уже занят"}, nil
		case strings.Contains(err.Error(), "owners.email"):
			return Register409JSONResponse{Field: Email, Message: "Эта почта уже зарегистрирована"}, nil
		}
		return nil, fmt.Errorf("create owner: %w", err)
	}

	cookie, err := s.startSession(ctx, owner.ID)
	if err != nil {
		return nil, err
	}
	return Register201JSONResponse{
		Body:    ownerFromDB(owner),
		Headers: Register201ResponseHeaders{SetCookie: cookie},
	}, nil
}

// validEmail дополняет format: email из схемы: адрес без отображаемого имени и с доменом вида example.com.
func validEmail(email string) bool {
	addr, err := mail.ParseAddress(email)
	if err != nil || addr.Address != email {
		return false
	}
	domain := email[strings.LastIndex(email, "@")+1:]
	return strings.Contains(domain, ".") && !strings.HasPrefix(domain, ".") && !strings.HasSuffix(domain, ".")
}

// startSession сохраняет новую сессию владельца и возвращает заголовок Set-Cookie для неё.
func (s *Server) startSession(ctx context.Context, ownerID int64) (string, error) {
	token := rand.Text()
	expires := time.Now().Add(sessionTTL)
	if err := s.queries.CreateSession(ctx, db.CreateSessionParams{
		Token:     token,
		OwnerID:   ownerID,
		ExpiresAt: expires.Unix(),
	}); err != nil {
		return "", fmt.Errorf("create session: %w", err)
	}
	return sessionCookie(ctx, token, int(sessionTTL/time.Second)), nil
}

// clearSessionCookie возвращает заголовок Set-Cookie, стирающий cookie сессии.
func clearSessionCookie(ctx context.Context) string {
	return sessionCookie(ctx, "", -1)
}

// sessionCookie возвращает заголовок Set-Cookie сессии; maxAge < 0 стирает cookie.
func sessionCookie(ctx context.Context, token string, maxAge int) string {
	local, _ := ctx.Value(localhostKey{}).(bool)
	// Без Secure только на localhost: локально приложение работает по http,
	// а Safari не принимает там Secure-cookie. Исключение согласовано с владельцем.
	cookie := http.Cookie{ //nolint:gosec // G124: Secure выключен только на localhost, см. выше
		Name:     "session",
		Value:    token,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: true,
		Secure:   !local,
		SameSite: http.SameSiteLaxMode,
	}
	return cookie.String()
}

func ownerFromDB(o db.Owner) Owner {
	return Owner{Name: o.Name, Email: o.Email, Username: o.Username}
}

// Login начинает сессию владельца, найденного по логину или почте.
// Неизвестный владелец и неверный пароль дают один и тот же ответ.
func (s *Server) Login(ctx context.Context, request LoginRequestObject) (LoginResponseObject, error) {
	wrong := Login401JSONResponse{Message: "Неверный логин или пароль"}
	owner, err := s.queries.GetOwnerByUsernameOrEmail(ctx, strings.ToLower(request.Body.Login))
	if errors.Is(err, sql.ErrNoRows) {
		_ = bcrypt.CompareHashAndPassword(dummyHash, []byte(request.Body.Password))
		return wrong, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get owner by username or email: %w", err)
	}
	if bcrypt.CompareHashAndPassword([]byte(owner.PasswordHash), []byte(request.Body.Password)) != nil {
		return wrong, nil
	}

	cookie, err := s.startSession(ctx, owner.ID)
	if err != nil {
		return nil, err
	}
	return Login200JSONResponse{
		Body:    ownerFromDB(owner),
		Headers: Login200ResponseHeaders{SetCookie: cookie},
	}, nil
}

// Logout удаляет сессию и стирает cookie; без сессии просто стирает cookie.
func (s *Server) Logout(ctx context.Context, request LogoutRequestObject) (LogoutResponseObject, error) {
	if request.Params.Session != nil {
		if err := s.queries.DeleteSession(ctx, *request.Params.Session); err != nil {
			return nil, fmt.Errorf("delete session: %w", err)
		}
	}
	return Logout204Response{
		Headers: Logout204ResponseHeaders{SetCookie: clearSessionCookie(ctx)},
	}, nil
}

// GetMe возвращает владельца действующей сессии.
func (s *Server) GetMe(ctx context.Context, request GetMeRequestObject) (GetMeResponseObject, error) {
	if request.Params.Session == nil {
		return GetMe401JSONResponse{Message: "Нужно войти"}, nil
	}
	owner, err := s.queries.GetSessionOwner(ctx, db.GetSessionOwnerParams{
		Token:     *request.Params.Session,
		ExpiresAt: time.Now().Unix(),
	})
	if errors.Is(err, sql.ErrNoRows) {
		return GetMe401JSONResponse{Message: "Нужно войти"}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("get session owner: %w", err)
	}
	return GetMe200JSONResponse(ownerFromDB(owner)), nil
}
