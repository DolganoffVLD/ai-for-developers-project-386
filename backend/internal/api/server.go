package api

import (
	"context"
	"errors"
	"net/http"
)

// Server реализует операции контракта.
type Server struct{}

var _ StrictServerInterface = Server{}

// errNotImplemented — операция уже описана в контракте, но ещё не реализована.
var errNotImplemented = errors.New("not implemented")

// StrictOptions — обработчики ошибок для NewStrictHandlerWithOptions:
// нереализованная операция отвечает 501.
func StrictOptions() StrictHTTPServerOptions {
	return StrictHTTPServerOptions{
		RequestErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			http.Error(w, err.Error(), http.StatusBadRequest)
		},
		ResponseErrorHandlerFunc: func(w http.ResponseWriter, _ *http.Request, err error) {
			if errors.Is(err, errNotImplemented) {
				http.Error(w, http.StatusText(http.StatusNotImplemented), http.StatusNotImplemented)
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

// Register пока не реализована.
func (Server) Register(_ context.Context, _ RegisterRequestObject) (RegisterResponseObject, error) {
	return nil, errNotImplemented
}

// Login пока не реализован.
func (Server) Login(_ context.Context, _ LoginRequestObject) (LoginResponseObject, error) {
	return nil, errNotImplemented
}

// Logout пока не реализован.
func (Server) Logout(_ context.Context, _ LogoutRequestObject) (LogoutResponseObject, error) {
	return nil, errNotImplemented
}

// GetMe пока не реализована.
func (Server) GetMe(_ context.Context, _ GetMeRequestObject) (GetMeResponseObject, error) {
	return nil, errNotImplemented
}
