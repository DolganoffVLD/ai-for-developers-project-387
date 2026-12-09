package app

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/mail"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/getkin/kin-openapi/openapi3filter"
	"github.com/getkin/kin-openapi/routers"
	middleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/DolganoffVLD/ai-for-developers-project-387/backend/internal/api"
)

// fieldMessage — сообщение для показа под полем формы. Ищем по пути маршрута, а не
// по operationId: во встроенной спецификации oapi-codegen меняет его регистр.
type fieldMessage struct{ path, field, text string }

var fieldMessages = []fieldMessage{
	{"/api/event-types", "id", "Id: 3–50 символов, латиница в нижнем регистре, цифры и дефис не по краям"},
	{"/api/event-types", "title", api.EventTypeTitleMessage},
	{"/api/event-types", "description", "Описание: до 1000 символов"},
	{"/api/event-types", "durationMinutes", "Длительность: от 15 до 540 минут, кратно 15"},
	{"/api/bookings", "eventTypeId", "Тип встречи: укажите id типа встречи"},
	{"/api/bookings", "start", api.BookingStartMessage},
	{"/api/bookings", "guestName", api.GuestNameMessage},
	{"/api/bookings", "guestEmail", "Почта: адрес вида name@example.com, до 254 символов"},
	{"/api/bookings", "guestComment", "Комментарий: до 1000 символов"},
}

const invalidRequestMessage = "Некорректный запрос"

// validationOptions настраивает проверку запросов: неподходящий под схему запрос
// получает 422 со списком {field, message}.
func validationOptions() *middleware.Options {
	return &middleware.Options{
		Options: openapi3filter.Options{
			MultiError: true,
			SchemaValidationOptions: []openapi3.SchemaValidationOption{
				openapi3.WithStringFormatValidator("email", emailFormat{}),
			},
		},
		ErrorHandlerWithOpts: writeValidationError,
	}
}

// emailFormat проверяет формат email: без него kin-openapi формат не проверяет.
// Разбор тот же, что у сгенерированного типа почты (net/mail), — иначе адрес прошёл бы
// схему и упал при разборе тела с ответом 400. Адрес с именем («Анна <a@b.c>») не принимаем.
type emailFormat struct{}

func (emailFormat) Validate(value string) error {
	addr, err := mail.ParseAddress(value)
	if err != nil {
		return fmt.Errorf("invalid email: %w", err)
	}
	if addr.Address != value {
		return errors.New("email must be a bare address")
	}
	return nil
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

	writeFieldErrors(w, fieldErrors)
}

// writeDecodeError отвечает на тело, которое прошло схему, но не разобралось в Go-тип
// (например, `30.0` в целом поле): тот же 422, что и у ошибок проверки по схеме, вместо 400.
// Сообщение ищем по пути запроса: он совпадает с путём маршрута, пока у операций с телом
// нет параметров в пути.
func writeDecodeError(w http.ResponseWriter, r *http.Request, err error) {
	fieldError := api.FieldError{Message: invalidRequestMessage}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) {
		if message, ok := messageFor(r.URL.Path, typeErr.Field); ok {
			fieldError = api.FieldError{Field: typeErr.Field, Message: message}
		}
	}
	writeFieldErrors(w, []api.FieldError{fieldError})
}

func writeFieldErrors(w http.ResponseWriter, fieldErrors []api.FieldError) {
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
