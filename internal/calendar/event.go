package calendar

import (
	"cmp"
	"time"
)

// Event is one event, or one instance of a recurring event.
type Event struct {
	ID         string
	CalendarID string
	Title      string
	Start      time.Time
	End        time.Time
	AllDay     bool
	Guests     int
	Organizer  string
	// Link is the https address to join the meeting, and empty when termcal knows none.
	Link string
	// Series is the same for all instances of a recurring event, and empty for a one-time event.
	Series  string
	Repeats string
	// StaysInGoogle is true when a delete takes the event away from this Mac only.
	StaysInGoogle bool
}

func (e Event) Recurring() bool {
	return e.Series != ""
}

func (e Event) FirstDay() Day {
	return DayOf(e.Start)
}

func (e Event) LastDay() Day {
	if !e.End.After(e.Start) {
		return e.FirstDay()
	}
	return DayOf(e.End.Add(-time.Nanosecond))
}

func (e Event) IsOn(day Day) bool {
	return e.FirstDay() <= day && day <= e.LastDay()
}

// Compare puts the events of a day in the order in which a person reads them.
func (e Event) Compare(other Event) int {
	if e.AllDay != other.AllDay && e.FirstDay() == other.FirstDay() {
		if e.AllDay {
			return -1
		}
		return 1
	}
	return cmp.Or(e.Start.Compare(other.Start), cmp.Compare(e.Title, other.Title), cmp.Compare(e.ID, other.ID))
}
