package ui

import (
	"slices"

	"github.com/hpcsc/termcal/internal/calendar"
)

// agenda holds the calendars and the events that termcal read, and what the user chose to see of them.
type agenda struct {
	calendars   []calendar.Calendar
	events      []calendar.Event
	first, last calendar.Day
	hidden      map[string]bool
}

func (a *agenda) covers(first, last calendar.Day) bool {
	return a.first <= first && last <= a.last
}

// on gives the visible events of a day, with the events of all day first.
func (a *agenda) on(day calendar.Day) []calendar.Event {
	var events []calendar.Event
	for _, e := range a.events {
		if e.IsOn(day) && !a.hidden[e.CalendarID] {
			events = append(events, e)
		}
	}
	slices.SortStableFunc(events, func(x, y calendar.Event) int {
		switch {
		case x.AllDay == y.AllDay:
			return 0
		case x.AllDay:
			return -1
		}
		return 1
	})
	return events
}

func (a *agenda) calendarOf(e calendar.Event) calendar.Calendar {
	for _, c := range a.calendars {
		if c.ID == e.CalendarID {
			return c
		}
	}
	return calendar.Calendar{ID: e.CalendarID, Name: "Unknown", ReadOnly: true}
}

// toggle hides a calendar or shows it again, and tells whether it is hidden now.
func (a *agenda) toggle(id string) bool {
	if a.hidden[id] {
		delete(a.hidden, id)
	} else {
		a.hidden[id] = true
	}
	return a.hidden[id]
}
