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
	problems  map[string]string
}

func NewMemory(calendars []calendar.Calendar, events []calendar.Event) *Memory {
	return &Memory{calendars: calendars, events: slices.Clone(events), problems: map[string]string{}}
}

// Refuse makes the next delete of the event fail with problem.
func (m *Memory) Refuse(id, problem string) *Memory {
	m.problems[id] = problem
	return m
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

func (m *Memory) Delete(ctx context.Context, events []calendar.Event, report func(calendar.Deletion)) error {
	for _, event := range events {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		problem := m.problems[event.ID]
		delete(m.problems, event.ID)
		if problem == "" {
			m.events = slices.DeleteFunc(m.events, func(e calendar.Event) bool { return e.ID == event.ID })
		}
		report(calendar.Deletion{Event: event, Problem: problem})
	}
	return nil
}
