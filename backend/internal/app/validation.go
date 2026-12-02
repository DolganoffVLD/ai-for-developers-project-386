package app

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	middleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/DolganoffVLD/ai-for-developers-project-386/backend/internal/api"
)

func init() {
	// kin-openapi по умолчанию не проверяет format: email.
	openapi3.DefineStringFormatValidator("email", openapi3.NewRegexpFormatValidator(openapi3.FormatOfStringForEmail))
}

// fieldMessage — сообщение для показа под полем формы. Ищем по пути маршрута, а не
// по operationId: во встроенной спецификации oapi-codegen меняет его регистр (Register).
type fieldMessage struct{ path, field, text string }

var fieldMessages = []fieldMessage{
	{"/api/register", "name", "Имя: от 1 до 100 символов"},
	{"/api/register", "email", "Введите почту в формате name@example.com"},
	{"/api/register", "username", "Логин: 3–30 символов, латиница в нижнем регистре, цифры и дефис не по краям"},
	{"/api/register", "password", "Пароль: от 8 до 72 символов"},
	{"/api/login", "login", "Введите логин или почту"},
	{"/api/login", "password", "Введите пароль"},
}

const invalidRequestMessage = "Некорректный запрос"

// validationOptions настраивает проверку запросов: неподходящий под схему запрос
// получает 422 со списком {field, message}.
func validationOptions() *middleware.Options {
	return &middleware.Options{
		Options:              openapi3filter.Options{MultiError: true},
		ErrorHandlerWithOpts: writeValidationError,
	}
}

func writeValidationError(_ context.Context, err error, w http.ResponseWriter, _ *http.Request, opts middleware.ErrorHandlerOpts) {
	if opts.MatchedRoute == nil {
		status := http.StatusNotFound
		if errors.Is(err, routers.ErrMethodNotAllowed) {
			status = http.StatusMethodNotAllowed
		}
		http.Error(w, http.StatusText(status), status)
		return
	}
	if opts.StatusCode != http.StatusBadRequest {
		http.Error(w, http.StatusText(opts.StatusCode), opts.StatusCode)
		return
	}

	path := opts.MatchedRoute.Route.Path
	fieldErrors := []api.FieldError{}
	seen := map[string]bool{}
	for _, field := range invalidFields(err) {
		message, ok := messageFor(path, field)
		if !ok {
			field, message = "", invalidRequestMessage
		}
		if seen[field] {
			continue
		}
		seen[field] = true
		fieldErrors = append(fieldErrors, api.FieldError{Field: field, Message: message})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnprocessableEntity)
	_ = json.NewEncoder(w).Encode(api.ValidationError{Errors: fieldErrors})
}

// invalidFields возвращает поля тела запроса, не прошедшие проверку;
// пустая строка — ошибка не относится к полю (например, тело не JSON).
func invalidFields(err error) []string {
	var multi openapi3.MultiError
	if errors.As(err, &multi) {
		var fields []string
		for _, inner := range multi {
			fields = append(fields, invalidFields(inner)...)
		}
		return fields
	}
	var reqErr *openapi3filter.RequestError
	if errors.As(err, &reqErr) && reqErr.Err != nil {
		return invalidFields(reqErr.Err)
	}
	var schemaErr *openapi3.SchemaError
	if errors.As(err, &schemaErr) {
		if path := schemaErr.JSONPointer(); len(path) > 0 {
			return []string{path[0]}
		}
	}
	return []string{""}
}

func messageFor(path, field string) (string, bool) {
	for _, m := range fieldMessages {
		if m.path == path && m.field == field {
			return m.text, true
		}
	}
	return "", false
}
