package ui

import (
	"maps"
	"slices"

	"github.com/hpcsc/termcal/internal/calendar"
)

// agenda holds the calendars and the events that termcal read, and what the user chose to see of them.
type agenda struct {
	calendars   []calendar.Calendar
	events      []calendar.Event
	first, last calendar.Day
	hidden      map[string]bool
	// marks also holds events outside of the days that termcal read last.
	marks map[string]calendar.Event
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

func (a *agenda) isMarked(e calendar.Event) bool {
	_, found := a.marks[e.ID]
	return found
}

// mark marks the events that termcal can delete, and gives their number.
func (a *agenda) mark(events ...calendar.Event) int {
	marked := 0
	for _, e := range events {
		if !a.calendarOf(e).ReadOnly {
			a.marks[e.ID] = e
			marked++
		}
	}
	return marked
}

func (a *agenda) unmark(events ...calendar.Event) {
	for _, e := range events {
		delete(a.marks, e.ID)
	}
}

func (a *agenda) marked() []calendar.Event {
	return slices.SortedFunc(maps.Values(a.marks), calendar.Event.Compare)
}

func (a *agenda) remove(e calendar.Event) {
	a.unmark(e)
	a.events = slices.DeleteFunc(a.events, func(other calendar.Event) bool { return other.ID == e.ID })
}

// read replaces the events. A mark goes away when its event is not in the calendar anymore.
func (a *agenda) read(calendars []calendar.Calendar, events []calendar.Event, first, last calendar.Day) {
	a.calendars, a.events, a.first, a.last = calendars, events, first, last
	found := make(map[string]bool, len(events))
	for _, e := range events {
		found[e.ID] = true
	}
	maps.DeleteFunc(a.marks, func(id string, e calendar.Event) bool {
		return !found[id] && a.covers(e.FirstDay(), e.LastDay())
	})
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
