package store

import (
	"context"
	"slices"

	"github.com/hpcsc/termcal/internal/calendar"
)

var _ calendar.Store = (*Memory)(nil)

// Memory keeps its events only while the program runs.
type Memory struct {
	calendars []calendar.Calendar
	events    []calendar.Event
}

func NewMemory(calendars []calendar.Calendar, events []calendar.Event) *Memory {
	return &Memory{calendars: calendars, events: slices.Clone(events)}
}

func (m *Memory) Calendars(context.Context) ([]calendar.Calendar, error) {
	return m.calendars, nil
}

func (m *Memory) Events(_ context.Context, first, last calendar.Day) ([]calendar.Event, error) {
	var events []calendar.Event
	for _, e := range m.events {
		if e.FirstDay() <= last && e.LastDay() >= first {
			events = append(events, e)
		}
	}
	slices.SortFunc(events, calendar.Event.Compare)
	return events, nil
}
