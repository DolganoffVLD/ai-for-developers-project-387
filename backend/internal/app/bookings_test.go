package app

import (
	"encoding/json"
	"maps"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
)

// bookingFields — тело запроса записи с полями fields.
func bookingFields(fields map[string]any) string {
	b, _ := json.Marshal(fields)
	return string(b)
}

// bookingBody — тело запроса записи на тип eventTypeID со стартом start (RFC 3339).
func bookingBody(eventTypeID, start, name, email string) string {
	return bookingFields(map[string]any{"eventTypeId": eventTypeID, "start": start, "guestName": name, "guestEmail": email})
}

// bookingBodyWithComment — тело запроса записи с комментарием guestComment для владельца.
func bookingBodyWithComment(eventTypeID, start, name, email, guestComment string) string {
	return bookingFields(map[string]any{
		"eventTypeId": eventTypeID, "start": start, "guestName": name, "guestEmail": email,
		"guestComment": guestComment,
	})
}

// book записывает гостя на тип eventTypeID со стартом start.
func book(t *testing.T, h http.Handler, eventTypeID, start string) int {
	t.Helper()
	return send(t, h, http.MethodPost, "/api/bookings", bookingBody(eventTypeID, start, "Анна", "anna@example.com")).Code
}

func TestGuestBooksFreeSlot(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	// Вторник, 8 декабря, 10:00 по Москве.
	rec := send(t, h, http.MethodPost, "/api/bookings", bookingBody("consultation", "2026-12-08T07:00:00Z", "  Анна Смирнова ", "Anna@Example.COM"))

	want := `{"end":"2026-12-08T08:00:00Z","eventType":{"description":"Разберём ваш вопрос за час","durationMinutes":60,"id":"consultation","title":"Консультация"},` +
		`"guestEmail":"anna@example.com","guestName":"Анна Смирнова","id":1,"start":"2026-12-08T07:00:00Z"}`
	if rec.Code != http.StatusCreated || rec.Body.String() != want+"\n" {
		t.Errorf("POST /api/bookings = %d %q, want 201 %s", rec.Code, rec.Body.String(), want)
	}
}

// bookingWithoutComment — ответ на создание и элемент списка без поля guestComment.
const bookingWithoutComment = `{"end":"2026-12-08T08:00:00Z","eventType":{"description":"Разберём ваш вопрос за час","durationMinutes":60,"id":"consultation","title":"Консультация"},` +
	`"guestEmail":"anna@example.com","guestName":"Анна","id":1,"start":"2026-12-08T07:00:00Z"}`

func TestBookingWithoutCommentOmitsFieldInBothResponses(t *testing.T) {
	for _, tc := range []struct {
		name    string
		comment any
	}{
		{"отсутствует", nil},
		{"пустая строка", ""},
		{"только пробелы", "  \n\t "},
	} {
		t.Run(tc.name, func(t *testing.T) {
			h := newHandler(t, fstest.MapFS{})
			body := bookingBody("consultation", "2026-12-08T07:00:00Z", "Анна", "anna@example.com")
			if tc.comment != nil {
				body = bookingBodyWithComment("consultation", "2026-12-08T07:00:00Z", "Анна", "anna@example.com", tc.comment.(string))
			}

			rec := send(t, h, http.MethodPost, "/api/bookings", body)
			if rec.Code != http.StatusCreated || rec.Body.String() != bookingWithoutComment+"\n" {
				t.Errorf("POST /api/bookings = %d %q, want 201 %s", rec.Code, rec.Body.String(), bookingWithoutComment)
			}

			code, upcomingBody := upcoming(t, h)
			if want := "[" + bookingWithoutComment + "]"; code != http.StatusOK || upcomingBody != want+"\n" {
				t.Errorf("GET /api/bookings/upcoming = %d %q, want 200 %s", code, upcomingBody, want)
			}
		})
	}
}

const conflictBody = `{"message":"Это время уже занято. Выберите другой слот"}`

// Комментарий с пробелами по краям и переводом строки внутри; после обрезки — trimmedComment.
const (
	rawComment     = "  Обсудить архитектуру бэкенда.\nПришлю схему заранее.\t "
	trimmedComment = "Обсудить архитектуру бэкенда.\nПришлю схему заранее."
)

func TestGuestCommentRoundTripsThroughCreateAndUpcoming(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	// Вторник, 8 декабря, 10:00 по Москве.
	rec := send(t, h, http.MethodPost, "/api/bookings",
		bookingBodyWithComment("consultation", "2026-12-08T07:00:00Z", "Анна", "anna@example.com", rawComment))

	created := `{"end":"2026-12-08T08:00:00Z","eventType":{"description":"Разберём ваш вопрос за час","durationMinutes":60,"id":"consultation","title":"Консультация"},` +
		`"guestComment":"Обсудить архитектуру бэкенда.\nПришлю схему заранее.",` +
		`"guestEmail":"anna@example.com","guestName":"Анна","id":1,"start":"2026-12-08T07:00:00Z"}`
	if rec.Code != http.StatusCreated || rec.Body.String() != created+"\n" {
		t.Errorf("POST /api/bookings = %d %q, want 201 %s", rec.Code, rec.Body.String(), created)
	}

	// Владелец видит тот же комментарий в «Предстоящих встречах».
	code, body := upcoming(t, h)
	upcomingBody := `[` + created + `]`
	if code != http.StatusOK || body != upcomingBody+"\n" {
		t.Errorf("GET /api/bookings/upcoming = %d %q, want 200 %s", code, body, upcomingBody)
	}
}

// bookConflicting записывает второго гостя на тип eventTypeID со стартом start и
// проверяет, что время занято: ответ 409 с телом conflictBody.
func bookConflicting(t *testing.T, h http.Handler, eventTypeID, start string) {
	t.Helper()
	rec := send(t, h, http.MethodPost, "/api/bookings", bookingBody(eventTypeID, start, "Пётр", "petr@example.com"))
	if rec.Code != http.StatusConflict || rec.Body.String() != conflictBody+"\n" {
		t.Errorf("booking %s %s = %d %q, want 409 %s", eventTypeID, start, rec.Code, rec.Body.String(), conflictBody)
	}
}

func TestOverlappingStartIsConflictAndBackToBackIsAccepted(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	if code := book(t, h, "consultation", "2026-12-08T07:00:00Z"); code != http.StatusCreated { // 10:00–11:00
		t.Fatalf("booking 10:00 = %d, want 201", code)
	}

	bookConflicting(t, h, "consultation", "2026-12-08T07:30:00Z")                               // 10:30
	if code := book(t, h, "consultation", "2026-12-08T08:00:00Z"); code != http.StatusCreated { // 11:00, встык
		t.Errorf("booking 11:00 = %d, want 201", code)
	}
}

func TestPartialOverlapOfDifferentDurationsIsConflict(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	if rec := send(t, h, http.MethodPost, "/api/event-types", `{"id":"half-hour","title":"Получасовой звонок","durationMinutes":30}`); rec.Code != http.StatusCreated {
		t.Fatalf("POST /api/event-types = %d %q, want 201", rec.Code, rec.Body.String())
	}
	if code := book(t, h, "consultation", "2026-12-08T07:00:00Z"); code != http.StatusCreated { // 10:00–11:00
		t.Fatalf("consultation 10:00 = %d, want 201", code)
	}

	bookConflicting(t, h, "half-hour", "2026-12-08T07:30:00Z") // 10:30–11:00
}

func TestBookingsOfDifferentEventTypesDoNotOverlap(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	if code := book(t, h, "consultation", "2026-12-08T07:00:00Z"); code != http.StatusCreated { // 10:00–11:00
		t.Fatalf("consultation 10:00 = %d, want 201", code)
	}

	bookConflicting(t, h, "intro", "2026-12-08T07:30:00Z") // 10:30–10:45
}

func TestBookedTimeDisappearsFromFreeSlotsOfAllEventTypes(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	if code := book(t, h, "consultation", "2026-12-09T07:00:00Z"); code != http.StatusCreated { // среда 9 декабря, 10:00–11:00
		t.Fatalf("booking 10:00 = %d, want 201", code)
	}

	consultation := startsOn(listSlots(t, h, "consultation"), "2026-12-09")[:2]
	if want := []string{"09:00–10:00", "11:00–12:00"}; !slices.Equal(consultation, want) {
		t.Errorf("first 60-minute slots on 9 Dec = %v, want %v", consultation, want)
	}
	intro := startsOn(listSlots(t, h, "intro"), "2026-12-09")[:3]
	if want := []string{"09:00–09:15", "09:30–09:45", "11:00–11:15"}; !slices.Equal(intro, want) {
		t.Errorf("first 15-minute slots on 9 Dec = %v, want %v", intro, want)
	}
}

func TestStartOutsideFreeSlotGridIsUnavailable(t *testing.T) {
	// «Сейчас» — понедельник 7 декабря, 11:00 по Москве.
	h := newHandlerNow(t, testNow)
	const want = `{"errors":[{"field":"start","message":"Это время недоступно для записи"}]}`
	for _, tc := range []struct{ name, start string }{
		{"off the 30-minute grid", "2026-12-08T07:15:00Z"},  // 10:15
		{"not on a whole minute", "2026-12-08T07:00:00.5Z"}, // 10:00:00.5
		{"before the work day", "2026-12-08T05:30:00Z"},     // 08:30
		{"ends after the work day", "2026-12-08T14:30:00Z"}, // 17:30–18:30
		{"on a weekend", "2026-12-12T07:00:00Z"},            // суббота 10:00
		{"after the window", "2026-12-21T07:00:00Z"},        // 15-й день окна
		{"in the past", "2026-12-07T07:00:00Z"},             // сегодня 10:00
		{"exactly now", "2026-12-07T08:00:00Z"},             // сегодня 11:00
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := send(t, h, http.MethodPost, "/api/bookings", bookingBody("consultation", tc.start, "Анна", "anna@example.com"))
			if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want+"\n" {
				t.Errorf("start %s = %d %q, want 422 %s", tc.start, rec.Code, rec.Body.String(), want)
			}
		})
	}
}

func TestBookingUnknownEventTypeIsNotFound(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := send(t, h, http.MethodPost, "/api/bookings", bookingBody("missing", "2026-12-08T07:00:00Z", "Анна", "anna@example.com"))

	if rec.Code != http.StatusNotFound || rec.Body.String() != notFoundBody+"\n" {
		t.Errorf("POST /api/bookings = %d %q, want 404 %s", rec.Code, rec.Body.String(), notFoundBody)
	}
}

func TestBookingRejectsInvalidGuestFields(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	const (
		nameMessage  = "Имя: от 1 до 100 символов"
		emailMessage = "Почта: адрес вида name@example.com, до 254 символов"
	)
	for _, tc := range []struct{ name, body, field, message string }{
		{"empty name", bookingBody("consultation", "2026-12-08T07:00:00Z", "", "anna@example.com"), "guestName", nameMessage},
		{"blank name", bookingBody("consultation", "2026-12-08T07:00:00Z", "   ", "anna@example.com"), "guestName", nameMessage},
		{"long name", bookingBody("consultation", "2026-12-08T07:00:00Z", strings.Repeat("я", 101), "anna@example.com"), "guestName", nameMessage},
		{"email without @", bookingBody("consultation", "2026-12-08T07:00:00Z", "Анна", "anna.example.com"), "guestEmail", emailMessage},
		{"email with a name", bookingBody("consultation", "2026-12-08T07:00:00Z", "Анна", "Анна <anna@example.com>"), "guestEmail", emailMessage},
		{"email with a space", bookingBody("consultation", "2026-12-08T07:00:00Z", "Анна", "an na@example.com"), "guestEmail", emailMessage},
		{"long email", bookingBody("consultation", "2026-12-08T07:00:00Z", "Анна", strings.Repeat("a", 243)+"@example.com"), "guestEmail", emailMessage},
		{"start is not a date", bookingBody("consultation", "завтра в 10", "Анна", "anna@example.com"), "start", "Это время недоступно для записи"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := send(t, h, http.MethodPost, "/api/bookings", tc.body)
			want := `{"errors":[{"field":"` + tc.field + `","message":"` + tc.message + `"}]}`
			if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want+"\n" {
				t.Errorf("POST /api/bookings = %d %q, want 422 %s", rec.Code, rec.Body.String(), want)
			}
		})
	}
}

func TestBookingRejectsMissingOrNonStringEventTypeID(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	const want = `{"errors":[{"field":"eventTypeId","message":"Тип встречи: укажите id типа встречи"}]}`
	for _, tc := range []struct{ name, body string }{
		{"missing", `{"start":"2026-12-08T07:00:00Z","guestName":"Анна","guestEmail":"anna@example.com"}`},
		{"a number", `{"eventTypeId":42,"start":"2026-12-08T07:00:00Z","guestName":"Анна","guestEmail":"anna@example.com"}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rec := send(t, h, http.MethodPost, "/api/bookings", tc.body)
			if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want+"\n" {
				t.Errorf("POST /api/bookings = %d %q, want 422 %s", rec.Code, rec.Body.String(), want)
			}
		})
	}
}

func TestBookingReportsEveryInvalidField(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := send(t, h, http.MethodPost, "/api/bookings", `{"start":"завтра в 10","guestName":"","guestEmail":"anna.example.com"}`)

	// Порядок — как у проверки по схеме: сначала неверные значения, потом отсутствующие поля.
	want := `{"errors":[` +
		`{"field":"guestEmail","message":"Почта: адрес вида name@example.com, до 254 символов"},` +
		`{"field":"guestName","message":"Имя: от 1 до 100 символов"},` +
		`{"field":"start","message":"Это время недоступно для записи"},` +
		`{"field":"eventTypeId","message":"Тип встречи: укажите id типа встречи"}]}`
	if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want+"\n" {
		t.Errorf("POST /api/bookings = %d %q, want 422 %s", rec.Code, rec.Body.String(), want)
	}
}

func TestBookingWithBodyNotJSONIsInvalid(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := send(t, h, http.MethodPost, "/api/bookings", "not json")

	const want = `{"errors":[{"field":"","message":"Некорректный запрос"}]}`
	if rec.Code != http.StatusUnprocessableEntity || rec.Body.String() != want+"\n" {
		t.Errorf("POST /api/bookings = %d %q, want 422 %s", rec.Code, rec.Body.String(), want)
	}
}

func TestConcurrentOverlappingBookingsAcceptExactlyOne(t *testing.T) {
	conn := openDB(t, filepath.Join(t.TempDir(), "app.db"))
	// Непересечение не должно зависеть от пула: снимаем ограничение db.Open в одно соединение.
	conn.SetMaxOpenConns(0)
	h := newHandlerOn(t, fstest.MapFS{}, conn, testNow)

	// Все три слота 8 декабря содержат 10:30–10:45, поэтому попарно пересекаются.
	requests := []struct{ eventTypeID, start string }{
		{"consultation", "2026-12-08T07:00:00Z"}, // 10:00–11:00
		{"consultation", "2026-12-08T07:30:00Z"}, // 10:30–11:30
		{"intro", "2026-12-08T07:30:00Z"},        // 10:30–10:45
	}
	const workers = 20
	responses := make([]*httptest.ResponseRecorder, workers)
	ready := make(chan struct{})
	var wg sync.WaitGroup
	for i := range workers {
		r := requests[i%len(requests)]
		wg.Go(func() {
			<-ready
			responses[i] = send(t, h, http.MethodPost, "/api/bookings", bookingBody(r.eventTypeID, r.start, "Анна", "anna@example.com"))
		})
	}
	close(ready)
	wg.Wait()

	counts := map[int]int{}
	for _, rec := range responses {
		counts[rec.Code]++
		if rec.Code == http.StatusConflict && rec.Body.String() != conflictBody+"\n" {
			t.Errorf("409 body = %q, want %s", rec.Body.String(), conflictBody)
		}
	}
	want := map[int]int{http.StatusCreated: 1, http.StatusConflict: workers - 1}
	if !maps.Equal(counts, want) {
		t.Errorf("responses by status = %v, want %v", counts, want)
	}
}
