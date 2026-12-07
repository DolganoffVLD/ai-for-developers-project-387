// Package schedule — профиль владельца и расчёт слотов: чистые функции без базы и часов.
package schedule

import (
	"slices"
	"time"
	_ "time/tzdata" // база поясов в бинарнике: в минимальном контейнере её нет
)

// Profile — владелец календаря и правила записи к нему.
type Profile struct {
	Name     string
	Location *time.Location
	WorkDays []time.Weekday
	// DayStart и DayEnd — начало и конец рабочего дня от полуночи в поясе Location.
	DayStart, DayEnd time.Duration
	StepMinutes      int32
	WindowDays       int32
}

// Owner — единственный владелец; меняется только в коде (docs/adr/0005).
var Owner = Profile{
	Name:        "Владелец календаря",
	Location:    mustLoadLocation("Europe/Moscow"),
	WorkDays:    []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday},
	DayStart:    9 * time.Hour,
	DayEnd:      18 * time.Hour,
	StepMinutes: 30,
	WindowDays:  14,
}

// Interval — полуинтервал времени [Start, End).
type Interval struct{ Start, End time.Time }

func (a Interval) overlaps(b Interval) bool {
	return a.Start.Before(b.End) && b.Start.Before(a.End)
}

// FreeSlots — свободные слоты длиной duration в окне записи на момент now, по возрастанию начала:
// старты по сетке рабочего дня в поясе владельца и строго позже now, слот кончается
// не позже конца дня и не пересекается ни с одним интервалом из busy.
func FreeSlots(p Profile, duration time.Duration, now time.Time, busy []Interval) []Interval {
	today := now.In(p.Location)
	var slots []Interval
	for i := range p.WindowDays {
		day := time.Date(today.Year(), today.Month(), today.Day()+int(i), 0, 0, 0, 0, p.Location)
		if !slices.Contains(p.WorkDays, day.Weekday()) {
			continue
		}
		dayEnd := at(day, p.DayEnd)
		for start := at(day, p.DayStart); !start.Add(duration).After(dayEnd); start = start.Add(time.Duration(p.StepMinutes) * time.Minute) {
			slot := Interval{Start: start, End: start.Add(duration)}
			if start.After(now) && !slices.ContainsFunc(busy, slot.overlaps) {
				slots = append(slots, slot)
			}
		}
	}
	return slots
}

// Bookable сообщает, допустим ли старт start слота длиной duration на момент now без учёта
// бронирований: это начало одного из слотов FreeSlots, поэтому правила записи и списка слотов
// не расходятся. Пересечения с бронированиями проверяет команда записи в базе (docs/adr/0006).
func Bookable(p Profile, duration time.Duration, now, start time.Time) bool {
	return slices.ContainsFunc(FreeSlots(p, duration, now, nil), func(s Interval) bool {
		return s.Start.Equal(start)
	})
}

// at — момент дня day, отстоящий от полуночи на offset по часам пояса владельца.
func at(day time.Time, offset time.Duration) time.Time {
	return time.Date(day.Year(), day.Month(), day.Day(), 0, int(offset/time.Minute), 0, 0, day.Location())
}

func mustLoadLocation(name string) *time.Location {
	loc, err := time.LoadLocation(name)
	if err != nil {
		panic(err)
	}
	return loc
}
