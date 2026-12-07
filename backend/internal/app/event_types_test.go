package app

import (
	"encoding/json"
	"net/http"
	"path/filepath"
	"strings"
	"testing"
	"testing/fstest"
)

const demoEventTypes = `[{"description":"Короткий звонок, чтобы познакомиться","durationMinutes":15,"id":"intro","title":"Знакомство"},` +
	`{"description":"Разберём ваш вопрос за час","durationMinutes":60,"id":"consultation","title":"Консультация"}]`

func TestEmptyDatabaseHasDemoEventTypes(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := send(t, h, http.MethodGet, "/api/event-types", "")

	if rec.Code != http.StatusOK || rec.Body.String() != demoEventTypes+"\n" {
		t.Errorf("GET /api/event-types = %d %q, want 200 %s", rec.Code, rec.Body.String(), demoEventTypes)
	}
}

func TestDemoEventTypesAreNotRecreatedOnRestart(t *testing.T) {
	path := filepath.Join(t.TempDir(), "app.db")
	first := newHandlerAt(t, path)
	if rec := send(t, first, http.MethodPost, "/api/event-types", `{"id":"code-review","title":"Ревью кода","durationMinutes":45}`); rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/event-types = %d %q", rec.Code, rec.Body.String())
	}

	// Повторный запуск на той же базе: она уже не пустая.
	restarted := newHandlerAt(t, path)
	rec := send(t, restarted, http.MethodGet, "/api/event-types", "")

	want := strings.TrimSuffix(demoEventTypes, "]") + `,{"durationMinutes":45,"id":"code-review","title":"Ревью кода"}]`
	if rec.Code != http.StatusOK || rec.Body.String() != want+"\n" {
		t.Errorf("GET /api/event-types = %d %q, want 200 %s", rec.Code, rec.Body.String(), want)
	}
}

func TestCreatedEventTypeAppearsInList(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := send(t, h, http.MethodPost, "/api/event-types",
		`{"id":"code-review","title":"  Ревью кода ","description":"Посмотрим ваш PR","durationMinutes":45}`)

	want := `{"description":"Посмотрим ваш PR","durationMinutes":45,"id":"code-review","title":"Ревью кода"}`
	if rec.Code != http.StatusCreated || rec.Body.String() != want+"\n" {
		t.Fatalf("POST /api/event-types = %d %q, want 201 %s", rec.Code, rec.Body.String(), want)
	}
	list := send(t, h, http.MethodGet, "/api/event-types", "")
	if list.Code != http.StatusOK || !strings.HasSuffix(list.Body.String(), want+"]\n") {
		t.Errorf("GET /api/event-types = %d %q, want 200 ending with %s", list.Code, list.Body.String(), want)
	}
}

const (
	idMessage          = "Id: 3–50 символов, латиница в нижнем регистре, цифры и дефис не по краям"
	titleMessage       = "Название: от 1 до 100 символов"
	descriptionMessage = "Описание: до 1000 символов"
	durationMessage    = "Длительность: от 15 до 540 минут, кратно 15"
)

func eventTypeBody(id, title, description string, duration any) string {
	b, _ := json.Marshal(map[string]any{"id": id, "title": title, "description": description, "durationMinutes": duration})
	return string(b)
}

func TestCreateEventTypeRejectsInvalidFields(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	for _, tc := range []struct{ name, body, field, message string }{
		{"short id", eventTypeBody("ab", "Звонок", "", 30), "id", idMessage},
		{"long id", eventTypeBody(strings.Repeat("a", 51), "Звонок", "", 30), "id", idMessage},
		{"uppercase id", eventTypeBody("Call", "Звонок", "", 30), "id", idMessage},
		{"id with edge hyphen", eventTypeBody("call-", "Звонок", "", 30), "id", idMessage},
		{"missing id", `{"title":"Звонок","durationMinutes":30}`, "id", idMessage},
		{"empty title", eventTypeBody("call", "", "", 30), "title", titleMessage},
		{"blank title", eventTypeBody("call", "   ", "", 30), "title", titleMessage},
		{"long title", eventTypeBody("call", strings.Repeat("з", 101), "", 30), "title", titleMessage},
		{"long description", eventTypeBody("call", "Звонок", strings.Repeat("о", 1001), 30), "description", descriptionMessage},
		{"short duration", eventTypeBody("call", "Звонок", "", 0), "durationMinutes", durationMessage},
		{"long duration", eventTypeBody("call", "Звонок", "", 555), "durationMinutes", durationMessage},
		{"duration off the 15-minute step", eventTypeBody("call", "Звонок", "", 20), "durationMinutes", durationMessage},
		{"fractional duration", eventTypeBody("call", "Звонок", "", 22.5), "durationMinutes", durationMessage},
		// Схема считает 30.0 целым, а разбор тела в int32 — нет: ответ тот же, что у остальных ошибок.
		{"duration written as a float", `{"id":"call","title":"Звонок","durationMinutes":30.0}`, "durationMinutes", durationMessage},
		{"body is not JSON", "not json", "", "Некорректный запрос"},
	} {
		rec := send(t, h, http.MethodPost, "/api/event-types", tc.body)
		want := `{"errors":[{"field":"` + tc.field + `","message":"` + tc.message + `"}]}`
		if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want+"\n" {
			t.Errorf("%s: POST /api/event-types = %d %q, want 422 %s", tc.name, rec.Code, rec.Body.String(), want)
		}
	}
	if list := send(t, h, http.MethodGet, "/api/event-types", ""); list.Body.String() != demoEventTypes+"\n" {
		t.Errorf("GET /api/event-types = %q, want demo types only", list.Body.String())
	}
}

func TestCreateEventTypeReportsEveryInvalidField(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := send(t, h, http.MethodPost, "/api/event-types", eventTypeBody("Call", "", "", 20))

	want := `{"errors":[` +
		`{"field":"durationMinutes","message":"` + durationMessage + `"},` +
		`{"field":"id","message":"` + idMessage + `"},` +
		`{"field":"title","message":"` + titleMessage + `"}]}`
	if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want+"\n" {
		t.Errorf("POST /api/event-types = %d %q, want 422 %s", rec.Code, rec.Body.String(), want)
	}
}

func TestCreateEventTypeRejectsTakenID(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := send(t, h, http.MethodPost, "/api/event-types", `{"id":"consultation","title":"Ещё консультация","durationMinutes":30}`)

	want := `{"field":"id","message":"Тип встречи с таким id уже есть"}`
	if rec.Code != http.StatusConflict || rec.Body.String() != want+"\n" {
		t.Errorf("POST /api/event-types = %d %q, want 409 %s", rec.Code, rec.Body.String(), want)
	}
	if list := send(t, h, http.MethodGet, "/api/event-types", ""); list.Body.String() != demoEventTypes+"\n" {
		t.Errorf("GET /api/event-types = %q, want demo types unchanged", list.Body.String())
	}
}
