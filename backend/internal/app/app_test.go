package app

import (
	"database/sql"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/DolganoffVLD/ai-for-developers-project-387/backend/internal/db"
)

// testNow — «сейчас» по умолчанию в тестах: понедельник, 7 декабря 2026, 11:00 по Москве.
var testNow = time.Date(2026, time.December, 7, 8, 0, 0, 0, time.UTC)

// newHandler собирает приложение поверх настоящего SQLite во временном файле.
func newHandler(t *testing.T, static fstest.MapFS) http.Handler {
	t.Helper()
	return newHandlerWith(t, static, filepath.Join(t.TempDir(), "app.db"), testNow)
}

// newHandlerAt собирает приложение поверх базы в файле path — как запуск сервера на ней.
func newHandlerAt(t *testing.T, path string) http.Handler {
	t.Helper()
	return newHandlerWith(t, fstest.MapFS{}, path, testNow)
}

// newHandlerNow собирает приложение, для которого «сейчас» — всегда момент now.
func newHandlerNow(t *testing.T, now time.Time) http.Handler {
	t.Helper()
	return newHandlerWith(t, fstest.MapFS{}, filepath.Join(t.TempDir(), "app.db"), now)
}

func newHandlerWith(t *testing.T, static fstest.MapFS, path string, now time.Time) http.Handler {
	t.Helper()
	return newHandlerOn(t, static, openDB(t, path), now)
}

// openDB открывает базу приложения в файле path и закрывает её в конце теста.
func openDB(t *testing.T, path string) *sql.DB {
	t.Helper()
	conn, err := db.Open(t.Context(), path)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = conn.Close() })
	return conn
}

// newHandlerOn собирает приложение поверх уже открытой базы conn.
func newHandlerOn(t *testing.T, static fstest.MapFS, conn *sql.DB, now time.Time) http.Handler {
	t.Helper()
	h, err := NewHandler(static, conn, func() time.Time { return now })
	if err != nil {
		t.Fatal(err)
	}
	return h
}

// send отправляет запрос; тело, если есть, — JSON.
func send(t *testing.T, h http.Handler, method, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set("Content-Type", "application/json")
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestHealth(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	rec := send(t, h, http.MethodGet, "/api/health", "")
	if rec.Code != http.StatusOK || rec.Body.String() != "{\"status\":\"ok\"}\n" {
		t.Errorf("GET /api/health = %d %q", rec.Code, rec.Body.String())
	}
}

func TestUnknownAPIRoute(t *testing.T) {
	h := newHandler(t, fstest.MapFS{"index.html": {Data: []byte("spa")}})
	rec := send(t, h, http.MethodGet, "/api/missing", "")
	if rec.Code != http.StatusNotFound {
		t.Errorf("GET /api/missing = %d, want 404 (not the SPA)", rec.Code)
	}
}
