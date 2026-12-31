package calendar

import "context"

type Store interface {
	Calendars(ctx context.Context) ([]Calendar, error)
	// Events gives the events of all calendars that are on one of the days from first to last.
	Events(ctx context.Context, first, last Day) ([]Event, error)
	// Delete deletes each event alone, never the other instances of a recurring event. It reports each
	// event when it is done with it. An error means that the events with no report are not deleted.
	Delete(ctx context.Context, events []Event, report func(Deletion)) error
}

// GuestNotifier is a Store that can choose whether the guests of a deleted event get an email. Its Delete sends none.
type GuestNotifier interface {
	Store
	DeleteAndNotify(ctx context.Context, events []Event, report func(Deletion)) error
}

// Deletion is the result for one event. Problem is empty when the event is deleted.
type Deletion struct {
	Event   Event
	Problem string
}
