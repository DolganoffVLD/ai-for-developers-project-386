// Package app собирает HTTP-обработчик приложения: API и SPA.
package app

import (
	"fmt"
	"io/fs"
	"net/http"

	middleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/DolganoffVLD/ai-for-developers-project-386/backend/internal/api"
	"github.com/DolganoffVLD/ai-for-developers-project-386/backend/internal/web"
)

// NewHandler отдаёт /api/ по контракту (запросы проверяются по схеме), остальное — SPA из static.
func NewHandler(static fs.FS) (http.Handler, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load openapi spec: %w", err)
	}
	spec.Servers = nil

	apiMux := http.NewServeMux()
	api.HandlerFromMux(api.NewStrictHandlerWithOptions(api.Server{}, nil, api.StrictOptions()), apiMux)

	mux := http.NewServeMux()
	mux.Handle("/api/", middleware.OapiRequestValidatorWithOptions(spec, validationOptions())(apiMux))
	mux.Handle("/", web.Handler(static))
	return mux, nil
}
