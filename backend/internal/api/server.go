package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/DolganoffVLD/ai-for-developers-project-386/backend/internal/db"
)

// Server реализует операции контракта.
type Server struct {
	queries *db.Queries
}

var _ StrictServerInterface = (*Server)(nil)

// NewServer возвращает сервер, хранящий данные в базе conn.
func NewServer(conn *sql.DB) *Server {
	return &Server{queries: db.New(conn)}
}

// errNotImplemented возвращают операции, которые контракт уже описывает, а сервер ещё нет.
// Ответ 501 не входит в контракт: его даёт StrictOptions, а не сгенерированные типы.
var errNotImplemented = errors.New("не реализовано")

// StrictOptions — обработчики ошибок для NewStrictHandlerWithOptions: errNotImplemented → 501.
func StrictOptions() StrictHTTPServerOptions {
	return StrictHTTPServerOptions{
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			if errors.Is(err, errNotImplemented) {
				http.Error(w, err.Error(), http.StatusNotImplemented)
				return
			}
			http.Error(w, err.Error(), http.StatusInternalServerError)
		},
	}
}

// GetHealth сообщает, что сервер запущен.
func (*Server) GetHealth(_ context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}

// GetOwner — заглушка.
func (*Server) GetOwner(_ context.Context, _ GetOwnerRequestObject) (GetOwnerResponseObject, error) {
	return nil, errNotImplemented
}

// ListEventTypes возвращает все типы встреч в порядке создания.
func (s *Server) ListEventTypes(ctx context.Context, _ ListEventTypesRequestObject) (ListEventTypesResponseObject, error) {
	rows, err := s.queries.ListEventTypes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list event types: %w", err)
	}
	list := ListEventTypes200JSONResponse{}
	for _, row := range rows {
		list = append(list, eventTypeFromDB(row))
	}
	return list, nil
}

// EventTypeTitleMessage — ошибка под полем названия типа встречи: и от проверки по схеме, и от сервера.
const EventTypeTitleMessage = "Название: от 1 до 100 символов"

// CreateEventType создаёт тип встречи; поля уже проверены по схеме контракта.
func (s *Server) CreateEventType(ctx context.Context, request CreateEventTypeRequestObject) (CreateEventTypeResponseObject, error) {
	body := request.Body
	title := strings.TrimSpace(body.Title)
	// Схема пропускает название из одних пробелов: после обрезки оно пустое.
	if title == "" {
		return CreateEventType422JSONResponse{Errors: []FieldError{{Field: "title", Message: EventTypeTitleMessage}}}, nil
	}
	description := ""
	if body.Description != nil {
		description = *body.Description
	}
	row, err := s.queries.CreateEventType(ctx, db.CreateEventTypeParams{
		ID:              body.Id,
		Title:           title,
		Description:     description,
		DurationMinutes: body.DurationMinutes,
	})
	// Запрос не вставляет занятый id и тогда не возвращает строку.
	if errors.Is(err, sql.ErrNoRows) {
		field := "id"
		return CreateEventType409JSONResponse{Field: &field, Message: "Тип встречи с таким id уже есть"}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create event type: %w", err)
	}
	return CreateEventType201JSONResponse(eventTypeFromDB(row)), nil
}

func eventTypeFromDB(row db.EventType) EventType {
	t := EventType{Id: row.ID, Title: row.Title, DurationMinutes: row.DurationMinutes}
	if row.Description != "" {
		t.Description = &row.Description
	}
	return t
}

// GetEventType — заглушка.
func (*Server) GetEventType(_ context.Context, _ GetEventTypeRequestObject) (GetEventTypeResponseObject, error) {
	return nil, errNotImplemented
}

// ListSlots — заглушка.
func (*Server) ListSlots(_ context.Context, _ ListSlotsRequestObject) (ListSlotsResponseObject, error) {
	return nil, errNotImplemented
}

// CreateBooking — заглушка.
func (*Server) CreateBooking(_ context.Context, _ CreateBookingRequestObject) (CreateBookingResponseObject, error) {
	return nil, errNotImplemented
}

// ListUpcomingBookings — заглушка.
func (*Server) ListUpcomingBookings(_ context.Context, _ ListUpcomingBookingsRequestObject) (ListUpcomingBookingsResponseObject, error) {
	return nil, errNotImplemented
}
