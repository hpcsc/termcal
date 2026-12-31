package store

import (
	"context"

	"github.com/hpcsc/termcal/internal/calendar"
)

var _ calendar.Store = (*memory)(nil)

type memory struct {
	calendars []calendar.Calendar
}

func NewMemory(calendars ...calendar.Calendar) calendar.Store {
	return &memory{calendars: calendars}
}

func (m *memory) Calendars(context.Context) ([]calendar.Calendar, error) {
	return m.calendars, nil
}
