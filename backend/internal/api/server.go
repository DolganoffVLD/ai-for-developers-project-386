package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/http"
	"strings"
	"time"

	"github.com/DolganoffVLD/ai-for-developers-project-386/backend/internal/db"
	"github.com/DolganoffVLD/ai-for-developers-project-386/backend/internal/schedule"
)

// Server реализует операции контракта.
type Server struct {
	queries *db.Queries
	now     func() time.Time
}

var _ StrictServerInterface = (*Server)(nil)

// NewServer возвращает сервер, хранящий данные в базе conn; now сообщает текущий момент.
func NewServer(conn *sql.DB, now func() time.Time) *Server {
	return &Server{queries: db.New(conn), now: now}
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

// GetOwner отдаёт профиль владельца.
func (*Server) GetOwner(_ context.Context, _ GetOwnerRequestObject) (GetOwnerResponseObject, error) {
	p := schedule.Owner
	days := make([]DayOfWeek, 0, len(p.WorkDays))
	for _, d := range p.WorkDays {
		days = append(days, DayOfWeek(strings.ToLower(d.String())))
	}
	return GetOwner200JSONResponse{
		Name:              p.Name,
		TimeZone:          p.Location.String(),
		WorkDays:          days,
		WorkDayStart:      timeOfDay(p.DayStart),
		WorkDayEnd:        timeOfDay(p.DayEnd),
		SlotStepMinutes:   p.StepMinutes,
		BookingWindowDays: p.WindowDays,
	}, nil
}

// timeOfDay — смещение от полуночи в виде «ЧЧ:ММ».
func timeOfDay(d time.Duration) TimeOfDay {
	return fmt.Sprintf("%02d:%02d", int(d.Hours()), int(d.Minutes())%60)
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

var errEventTypeNotFound = NotFoundError{Message: "Тип встречи не найден"}

// GetEventType возвращает тип встречи по id.
func (s *Server) GetEventType(ctx context.Context, request GetEventTypeRequestObject) (GetEventTypeResponseObject, error) {
	row, err := s.queries.GetEventType(ctx, request.Id)
	if errors.Is(err, sql.ErrNoRows) {
		return GetEventType404JSONResponse(errEventTypeNotFound), nil
	}
	if err != nil {
		return nil, fmt.Errorf("get event type: %w", err)
	}
	return GetEventType200JSONResponse(eventTypeFromDB(row)), nil
}

// ListSlots возвращает свободные слоты типа встречи в окне записи на текущий момент.
func (s *Server) ListSlots(ctx context.Context, request ListSlotsRequestObject) (ListSlotsResponseObject, error) {
	row, err := s.queries.GetEventType(ctx, request.Id)
	if errors.Is(err, sql.ErrNoRows) {
		return ListSlots404JSONResponse(errEventTypeNotFound), nil
	}
	if err != nil {
		return nil, fmt.Errorf("get event type: %w", err)
	}
	// Бронирований пока нет — занятых интервалов тоже.
	free := schedule.FreeSlots(schedule.Owner, time.Duration(row.DurationMinutes)*time.Minute, s.now(), nil)
	slots := ListSlots200JSONResponse{}
	for _, f := range free {
		slots = append(slots, Slot{Start: f.Start.UTC(), End: f.End.UTC()})
	}
	return slots, nil
}

// CreateBooking — заглушка.
func (*Server) CreateBooking(_ context.Context, _ CreateBookingRequestObject) (CreateBookingResponseObject, error) {
	return nil, errNotImplemented
}

// ListUpcomingBookings — заглушка.
func (*Server) ListUpcomingBookings(_ context.Context, _ ListUpcomingBookingsRequestObject) (ListUpcomingBookingsResponseObject, error) {
	return nil, errNotImplemented
}
