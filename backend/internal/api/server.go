package api

import (
	"context"
	"errors"
	"net/http"
)

// Server реализует операции контракта.
type Server struct{}

var _ StrictServerInterface = Server{}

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
func (Server) GetHealth(_ context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}

// GetOwner — заглушка.
func (Server) GetOwner(_ context.Context, _ GetOwnerRequestObject) (GetOwnerResponseObject, error) {
	return nil, errNotImplemented
}

// ListEventTypes — заглушка.
func (Server) ListEventTypes(_ context.Context, _ ListEventTypesRequestObject) (ListEventTypesResponseObject, error) {
	return nil, errNotImplemented
}

// CreateEventType — заглушка.
func (Server) CreateEventType(_ context.Context, _ CreateEventTypeRequestObject) (CreateEventTypeResponseObject, error) {
	return nil, errNotImplemented
}

// GetEventType — заглушка.
func (Server) GetEventType(_ context.Context, _ GetEventTypeRequestObject) (GetEventTypeResponseObject, error) {
	return nil, errNotImplemented
}

// ListSlots — заглушка.
func (Server) ListSlots(_ context.Context, _ ListSlotsRequestObject) (ListSlotsResponseObject, error) {
	return nil, errNotImplemented
}

// CreateBooking — заглушка.
func (Server) CreateBooking(_ context.Context, _ CreateBookingRequestObject) (CreateBookingResponseObject, error) {
	return nil, errNotImplemented
}

// ListUpcomingBookings — заглушка.
func (Server) ListUpcomingBookings(_ context.Context, _ ListUpcomingBookingsRequestObject) (ListUpcomingBookingsResponseObject, error) {
	return nil, errNotImplemented
}
