package api

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/DolganoffVLD/ai-for-developers-project-387/backend/internal/db"
	"github.com/DolganoffVLD/ai-for-developers-project-387/backend/internal/schedule"
)

// Server реализует операции контракта.
type Server struct {
	queries *db.Queries
	now     func() time.Time
}

var _ StrictServerInterface = (*Server)(nil)

// NewServer возвращает сервер, хранящий данные в базе conn; now сообщает текущий момент.
func NewServer(conn *sql.DB, now func() time.Time) *Server {
	return &Server{queries: db.New(conn), now: now}
}

// GetHealth сообщает, что сервер запущен.
func (*Server) GetHealth(_ context.Context, _ GetHealthRequestObject) (GetHealthResponseObject, error) {
	return GetHealth200JSONResponse{Status: Ok}, nil
}

// GetOwner отдаёт профиль владельца.
func (*Server) GetOwner(_ context.Context, _ GetOwnerRequestObject) (GetOwnerResponseObject, error) {
	p := schedule.Owner
	days := make([]DayOfWeek, 0, len(p.WorkDays))
	for _, d := range p.WorkDays {
		days = append(days, DayOfWeek(strings.ToLower(d.String())))
	}
	return GetOwner200JSONResponse{
		Name:              p.Name,
		TimeZone:          p.Location.String(),
		WorkDays:          days,
		WorkDayStart:      timeOfDay(p.DayStart),
		WorkDayEnd:        timeOfDay(p.DayEnd),
		SlotStepMinutes:   p.StepMinutes,
		BookingWindowDays: p.WindowDays,
	}, nil
}

// timeOfDay — смещение от полуночи в виде «ЧЧ:ММ».
func timeOfDay(d time.Duration) TimeOfDay {
	return fmt.Sprintf("%02d:%02d", int(d.Hours()), int(d.Minutes())%60)
}

// ListEventTypes возвращает все типы встреч в порядке создания.
func (s *Server) ListEventTypes(ctx context.Context, _ ListEventTypesRequestObject) (ListEventTypesResponseObject, error) {
	rows, err := s.queries.ListEventTypes(ctx)
	if err != nil {
		return nil, fmt.Errorf("list event types: %w", err)
	}
	list := ListEventTypes200JSONResponse{}
	for _, row := range rows {
		list = append(list, eventTypeFromDB(row))
	}
	return list, nil
}

// EventTypeTitleMessage — ошибка под полем названия типа встречи: и от проверки по схеме, и от сервера.
const EventTypeTitleMessage = "Название: от 1 до 100 символов"

// CreateEventType создаёт тип встречи; поля уже проверены по схеме контракта.
func (s *Server) CreateEventType(ctx context.Context, request CreateEventTypeRequestObject) (CreateEventTypeResponseObject, error) {
	body := request.Body
	title, ok := trimmed(body.Title)
	if !ok {
		return CreateEventType422JSONResponse{Errors: []FieldError{{Field: "title", Message: EventTypeTitleMessage}}}, nil
	}
	description := ""
	if body.Description != nil {
		description = *body.Description
	}
	row, err := s.queries.CreateEventType(ctx, db.CreateEventTypeParams{
		ID:              body.Id,
		Title:           title,
		Description:     description,
		DurationMinutes: body.DurationMinutes,
	})
	// Запрос не вставляет занятый id и тогда не возвращает строку.
	if errors.Is(err, sql.ErrNoRows) {
		field := "id"
		return CreateEventType409JSONResponse{Field: &field, Message: "Тип встречи с таким id уже есть"}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create event type: %w", err)
	}
	return CreateEventType201JSONResponse(eventTypeFromDB(row)), nil
}

func eventTypeFromDB(row db.EventType) EventType {
	t := EventType{Id: row.ID, Title: row.Title, DurationMinutes: row.DurationMinutes}
	if row.Description != "" {
		t.Description = &row.Description
	}
	return t
}

// trimmed обрезает пробелы по краям обязательного текстового поля. Схема пропускает
// значение из одних пробелов, поэтому ok = false, если после обрезки оно пустое.
func trimmed(value string) (string, bool) {
	value = strings.TrimSpace(value)
	return value, value != ""
}

var errEventTypeNotFound = NotFoundError{Message: "Тип встречи не найден"}

// eventType возвращает тип встречи по id; found = false, если такого типа нет.
func (s *Server) eventType(ctx context.Context, id string) (row db.EventType, found bool, err error) {
	row, err = s.queries.GetEventType(ctx, id)
	if errors.Is(err, sql.ErrNoRows) {
		return row, false, nil
	}
	if err != nil {
		return row, false, fmt.Errorf("get event type: %w", err)
	}
	return row, true, nil
}

// GetEventType возвращает тип встречи по id.
func (s *Server) GetEventType(ctx context.Context, request GetEventTypeRequestObject) (GetEventTypeResponseObject, error) {
	row, found, err := s.eventType(ctx, request.Id)
	if err != nil {
		return nil, err
	}
	if !found {
		return GetEventType404JSONResponse(errEventTypeNotFound), nil
	}
	return GetEventType200JSONResponse(eventTypeFromDB(row)), nil
}

// ListSlots возвращает свободные слоты типа встречи в окне записи на текущий момент.
func (s *Server) ListSlots(ctx context.Context, request ListSlotsRequestObject) (ListSlotsResponseObject, error) {
	row, found, err := s.eventType(ctx, request.Id)
	if err != nil {
		return nil, err
	}
	if !found {
		return ListSlots404JSONResponse(errEventTypeNotFound), nil
	}
	now := s.now()
	// Занятое время — бронирования любого типа, которые ещё не закончились.
	rows, err := s.queries.ListBusyIntervals(ctx, now.Unix())
	if err != nil {
		return nil, fmt.Errorf("list busy intervals: %w", err)
	}
	busy := make([]schedule.Interval, 0, len(rows))
	for _, b := range rows {
		busy = append(busy, schedule.Interval{Start: time.Unix(b.StartAt, 0), End: time.Unix(b.EndAt, 0)})
	}
	free := schedule.FreeSlots(schedule.Owner, time.Duration(row.DurationMinutes)*time.Minute, now, busy)
	slots := ListSlots200JSONResponse{}
	for _, f := range free {
		slots = append(slots, Slot{Start: f.Start.UTC(), End: f.End.UTC()})
	}
	return slots, nil
}

// Ошибки под полями формы записи: и от проверки по схеме, и от сервера.
const (
	BookingStartMessage = "Это время недоступно для записи"
	GuestNameMessage    = "Имя: от 1 до 100 символов"
)

// CreateBooking записывает гостя на слот; поля уже проверены по схеме контракта.
func (s *Server) CreateBooking(ctx context.Context, request CreateBookingRequestObject) (CreateBookingResponseObject, error) {
	body := request.Body
	eventType, found, err := s.eventType(ctx, body.EventTypeId)
	if err != nil {
		return nil, err
	}
	if !found {
		return CreateBooking404JSONResponse(errEventTypeNotFound), nil
	}
	name, ok := trimmed(body.GuestName)
	if !ok {
		return CreateBooking422JSONResponse{Errors: []FieldError{{Field: "guestName", Message: GuestNameMessage}}}, nil
	}
	start := body.Start.UTC()
	duration := time.Duration(eventType.DurationMinutes) * time.Minute
	// Один момент «сейчас» на запрос: по нему проверяется старт и ставится время создания.
	now := s.now()
	if !schedule.Bookable(schedule.Owner, duration, now, start) {
		return CreateBooking422JSONResponse{Errors: []FieldError{{Field: "start", Message: BookingStartMessage}}}, nil
	}
	end := start.Add(duration)
	// Комментарий для владельца: необязателен; пробелы по краям обрезаются,
	// пустая строка означает «без комментария».
	comment := ""
	if body.GuestComment != nil {
		comment = strings.TrimSpace(*body.GuestComment)
	}
	row, err := s.queries.CreateBookingIfFree(ctx, db.CreateBookingIfFreeParams{
		EventTypeID:  eventType.ID,
		StartAt:      start.Unix(),
		EndAt:        end.Unix(),
		GuestName:    name,
		GuestEmail:   strings.ToLower(string(body.GuestEmail)),
		GuestComment: comment,
		CreatedAt:    now.Unix(),
	})
	// Запрос не вставляет бронирование, пересекающее другое, и тогда не возвращает строку.
	// Проверка и вставка — одна команда SQLite, поэтому это верно и для одновременных
	// запросов при любом пуле соединений (docs/adr/0006).
	if errors.Is(err, sql.ErrNoRows) {
		return CreateBooking409JSONResponse{Message: "Это время уже занято. Выберите другой слот"}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("create booking: %w", err)
	}
	return CreateBooking201JSONResponse(bookingFromDB(row, eventType)), nil
}

// ListUpcomingBookings возвращает бронирования всех типов, которые ещё не закончились, по возрастанию начала.
func (s *Server) ListUpcomingBookings(ctx context.Context, _ ListUpcomingBookingsRequestObject) (ListUpcomingBookingsResponseObject, error) {
	rows, err := s.queries.ListUpcomingBookings(ctx, s.now().Unix())
	if err != nil {
		return nil, fmt.Errorf("list upcoming bookings: %w", err)
	}
	list := ListUpcomingBookings200JSONResponse{}
	for _, row := range rows {
		list = append(list, bookingFromDB(row.Booking, row.EventType))
	}
	return list, nil
}

func bookingFromDB(row db.Booking, eventType db.EventType) Booking {
	booking := Booking{
		Id:         row.ID,
		EventType:  eventTypeFromDB(eventType),
		Start:      time.Unix(row.StartAt, 0).UTC(),
		End:        time.Unix(row.EndAt, 0).UTC(),
		GuestName:  row.GuestName,
		GuestEmail: row.GuestEmail,
	}
	if row.GuestComment != "" {
		booking.GuestComment = &row.GuestComment
	}
	return booking
}
