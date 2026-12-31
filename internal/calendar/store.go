package calendar

import "context"

type Store interface {
	Calendars(ctx context.Context) ([]Calendar, error)
	// Events gives the events of all calendars that are on one of the days from first to last.
	Events(ctx context.Context, first, last Day) ([]Event, error)
}
