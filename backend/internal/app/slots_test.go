package app

import (
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"testing/fstest"
	"time"
)

const notFoundBody = `{"message":"Тип встречи не найден"}`

func TestGetEventType(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := send(t, h, http.MethodGet, "/api/event-types/consultation", "")

	want := `{"description":"Разберём ваш вопрос за час","durationMinutes":60,"id":"consultation","title":"Консультация"}`
	if rec.Code != http.StatusOK || rec.Body.String() != want+"\n" {
		t.Errorf("GET /api/event-types/consultation = %d %q, want 200 %s", rec.Code, rec.Body.String(), want)
	}
}

func TestUnknownEventTypeIsNotFound(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})
	for _, path := range []string{"/api/event-types/missing", "/api/event-types/missing/slots", "/api/event-types/Not%20an%20id"} {
		rec := send(t, h, http.MethodGet, path, "")
		if rec.Code != http.StatusNotFound || rec.Body.String() != notFoundBody+"\n" {
			t.Errorf("GET %s = %d %q, want 404 %s", path, rec.Code, rec.Body.String(), notFoundBody)
		}
	}
}

type slot struct{ Start, End time.Time }

// listSlots запрашивает свободные слоты типа встречи id.
func listSlots(t *testing.T, h http.Handler, id string) []slot {
	t.Helper()
	rec := send(t, h, http.MethodGet, "/api/event-types/"+id+"/slots", "")
	if rec.Code != http.StatusOK {
		t.Fatalf("GET slots of %s = %d %q, want 200", id, rec.Code, rec.Body.String())
	}
	var slots []slot
	if err := json.Unmarshal(rec.Body.Bytes(), &slots); err != nil {
		t.Fatal(err)
	}
	return slots
}

var moscow = func() *time.Location {
	loc, err := time.LoadLocation("Europe/Moscow")
	if err != nil {
		panic(err)
	}
	return loc
}()

// days — даты по Москве, в которые есть слоты, без повторов.
func days(slots []slot) []string {
	var out []string
	for _, s := range slots {
		d := s.Start.In(moscow).Format(time.DateOnly)
		if len(out) == 0 || out[len(out)-1] != d {
			out = append(out, d)
		}
	}
	return out
}

func TestSlotsCoverWorkDaysOfTheFourteenDayWindow(t *testing.T) {
	// «Сейчас» — понедельник 7 декабря; окно — по воскресенье 20-е, понедельник 21-е уже вне окна.
	h := newHandlerNow(t, testNow)

	got := days(listSlots(t, h, "consultation"))

	want := []string{
		"2026-12-07", "2026-12-08", "2026-12-09", "2026-12-10", "2026-12-11",
		"2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17", "2026-12-18",
	}
	if !slices.Equal(got, want) {
		t.Errorf("days with slots = %v, want %v", got, want)
	}
}

func TestWindowStartsOnTodayInMoscow(t *testing.T) {
	// 22:00 UTC четверга — уже пятница, 4 декабря, 01:00 по Москве: окно 4–17 декабря.
	h := newHandlerNow(t, time.Date(2026, time.December, 3, 22, 0, 0, 0, time.UTC))

	got := days(listSlots(t, h, "consultation"))

	want := []string{
		"2026-12-04", "2026-12-07", "2026-12-08", "2026-12-09", "2026-12-10",
		"2026-12-11", "2026-12-14", "2026-12-15", "2026-12-16", "2026-12-17",
	}
	if !slices.Equal(got, want) {
		t.Errorf("days with slots = %v, want %v", got, want)
	}
}

// startsOn — слоты дня date по Москве в виде «ЧЧ:ММ–ЧЧ:ММ».
func startsOn(slots []slot, date string) []string {
	var out []string
	for _, s := range slots {
		if s.Start.In(moscow).Format(time.DateOnly) == date {
			out = append(out, s.Start.In(moscow).Format("15:04")+"–"+s.End.In(moscow).Format("15:04"))
		}
	}
	return out
}

func TestSlotsFollowThirtyMinuteGridAndEndBySix(t *testing.T) {
	h := newHandlerNow(t, testNow)

	consultation := startsOn(listSlots(t, h, "consultation"), "2026-12-08")
	wantConsultation := []string{
		"09:00–10:00", "09:30–10:30", "10:00–11:00", "10:30–11:30", "11:00–12:00", "11:30–12:30",
		"12:00–13:00", "12:30–13:30", "13:00–14:00", "13:30–14:30", "14:00–15:00", "14:30–15:30",
		"15:00–16:00", "15:30–16:30", "16:00–17:00", "16:30–17:30", "17:00–18:00",
	}
	if !slices.Equal(consultation, wantConsultation) {
		t.Errorf("60-minute slots on 8 Dec = %v, want %v", consultation, wantConsultation)
	}

	intro := startsOn(listSlots(t, h, "intro"), "2026-12-08")
	if len(intro) != 18 || intro[0] != "09:00–09:15" || intro[17] != "17:30–17:45" {
		t.Errorf("15-minute slots on 8 Dec = %v, want 18 from 09:00–09:15 to 17:30–17:45", intro)
	}
}

func TestTodaySlotsStartStrictlyAfterNow(t *testing.T) {
	// Ровно 11:00 по Москве: старт 11:00 уже не годится, первый слот — 11:30–12:30.
	h := newHandlerNow(t, testNow)

	rec := send(t, h, http.MethodGet, "/api/event-types/consultation/slots", "")

	first := `[{"end":"2026-12-07T09:30:00Z","start":"2026-12-07T08:30:00Z"},`
	if rec.Code != http.StatusOK || !strings.HasPrefix(rec.Body.String(), first) {
		t.Errorf("GET slots = %d %.120q, want 200 starting with %s", rec.Code, rec.Body.String(), first)
	}
}
