package app

import (
	"net/http"
	"path/filepath"
	"testing"
	"testing/fstest"
	"time"
)

// upcoming запрашивает «Предстоящие встречи».
func upcoming(t *testing.T, h http.Handler) (int, string) {
	t.Helper()
	rec := send(t, h, http.MethodGet, "/api/bookings/upcoming", "")
	return rec.Code, rec.Body.String()
}

func TestUpcomingBookingsShowOngoingAndHideEnded(t *testing.T) {
	conn := openDB(t, filepath.Join(t.TempDir(), "app.db"))
	// Записываемся в понедельник 7 декабря на вторник 8 декабря.
	booker := newHandlerOn(t, fstest.MapFS{}, conn, testNow)
	if code := book(t, booker, "intro", "2026-12-08T06:00:00Z"); code != http.StatusCreated { // 09:00–09:15
		t.Fatalf("intro 09:00 = %d, want 201", code)
	}
	if code := book(t, booker, "consultation", "2026-12-08T07:00:00Z"); code != http.StatusCreated { // 10:00–11:00
		t.Fatalf("consultation 10:00 = %d, want 201", code)
	}

	// Вторник, 10:30 по Москве: знакомство закончилось, консультация идёт.
	code, body := upcoming(t, newHandlerOn(t, fstest.MapFS{}, conn, time.Date(2026, time.December, 8, 7, 30, 0, 0, time.UTC)))
	want := `[{"end":"2026-12-08T08:00:00Z","eventType":{"description":"Разберём ваш вопрос за час","durationMinutes":60,"id":"consultation","title":"Консультация"},` +
		`"guestEmail":"anna@example.com","guestName":"Анна","id":2,"start":"2026-12-08T07:00:00Z"}]`
	if code != http.StatusOK || body != want+"\n" {
		t.Errorf("upcoming at 10:30 = %d %q, want 200 %s", code, body, want)
	}

	// Вторник, 11:00 по Москве: консультация только что закончилась.
	code, body = upcoming(t, newHandlerOn(t, fstest.MapFS{}, conn, time.Date(2026, time.December, 8, 8, 0, 0, 0, time.UTC)))
	if code != http.StatusOK || body != "[]\n" {
		t.Errorf("upcoming at 11:00 = %d %q, want 200 []", code, body)
	}
}

func TestUpcomingBookingsOfAllEventTypesGoByStart(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	// Записи создаются не в порядке начала.
	for _, b := range []struct{ eventTypeID, start string }{
		{"consultation", "2026-12-09T07:00:00Z"}, // среда 10:00–11:00
		{"intro", "2026-12-08T06:00:00Z"},        // вторник 09:00–09:15
		{"consultation", "2026-12-08T08:00:00Z"}, // вторник 11:00–12:00
	} {
		if code := book(t, h, b.eventTypeID, b.start); code != http.StatusCreated {
			t.Fatalf("%s %s = %d, want 201", b.eventTypeID, b.start, code)
		}
	}

	code, body := upcoming(t, h)

	const (
		intro        = `{"description":"Короткий звонок, чтобы познакомиться","durationMinutes":15,"id":"intro","title":"Знакомство"}`
		consultation = `{"description":"Разберём ваш вопрос за час","durationMinutes":60,"id":"consultation","title":"Консультация"}`
		guest        = `"guestEmail":"anna@example.com","guestName":"Анна"`
	)
	want := `[{"end":"2026-12-08T06:15:00Z","eventType":` + intro + `,` + guest + `,"id":2,"start":"2026-12-08T06:00:00Z"},` +
		`{"end":"2026-12-08T09:00:00Z","eventType":` + consultation + `,` + guest + `,"id":3,"start":"2026-12-08T08:00:00Z"},` +
		`{"end":"2026-12-09T08:00:00Z","eventType":` + consultation + `,` + guest + `,"id":1,"start":"2026-12-09T07:00:00Z"}]`
	if code != http.StatusOK || body != want+"\n" {
		t.Errorf("GET /api/bookings/upcoming = %d %q, want 200 %s", code, body, want)
	}
}
