// Package app собирает HTTP-обработчик приложения: API и SPA.
package app

import (
	"database/sql"
	"fmt"
	"io/fs"
	"net/http"
	"time"

	middleware "github.com/oapi-codegen/nethttp-middleware"

	"github.com/DolganoffVLD/ai-for-developers-project-387/backend/internal/api"
	"github.com/DolganoffVLD/ai-for-developers-project-387/backend/internal/web"
)

// NewHandler отдаёт /api/ по контракту (запросы проверяются по схеме, данные — в conn),
// остальное — SPA из static. now сообщает текущий момент: в продакшене — системные часы.
func NewHandler(static fs.FS, conn *sql.DB, now func() time.Time) (http.Handler, error) {
	spec, err := api.GetSpec()
	if err != nil {
		return nil, fmt.Errorf("load openapi spec: %w", err)
	}
	spec.Servers = nil

	apiMux := http.NewServeMux()
	strict := api.NewStrictHandlerWithOptions(api.NewServer(conn, now), nil, api.StrictHTTPServerOptions{
		RequestErrorHandlerFunc: writeDecodeError,
	})
	api.HandlerFromMux(strict, apiMux)

	mux := http.NewServeMux()
	mux.Handle("/api/", middleware.OapiRequestValidatorWithOptions(spec, validationOptions())(apiMux))
	mux.Handle("/", web.Handler(static))
	return mux, nil
}
