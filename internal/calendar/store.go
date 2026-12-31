package calendar

import "context"

type Store interface {
	Calendars(ctx context.Context) ([]Calendar, error)
}
