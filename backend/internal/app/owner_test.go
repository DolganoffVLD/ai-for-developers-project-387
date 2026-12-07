package app

import (
	"net/http"
	"testing"
	"testing/fstest"
)

func TestOwnerProfile(t *testing.T) {
	h := newHandler(t, fstest.MapFS{})

	rec := send(t, h, http.MethodGet, "/api/owner", "")

	want := `{"bookingWindowDays":14,"name":"Владелец календаря","slotStepMinutes":30,"timeZone":"Europe/Moscow",` +
		`"workDayEnd":"18:00","workDayStart":"09:00","workDays":["monday","tuesday","wednesday","thursday","friday"]}`
	if rec.Code != http.StatusOK || rec.Body.String() != want+"\n" {
		t.Errorf("GET /api/owner = %d %q, want 200 %s", rec.Code, rec.Body.String(), want)
	}
}
