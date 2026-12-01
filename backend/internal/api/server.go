package api

import "context"

// Server реализует операции контракта.
type Server struct{}

var _ StrictServerInterface = Server{}

// GetHealth сообщает, что сервер запущен.
func (Server) GetHealth(_ context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}
