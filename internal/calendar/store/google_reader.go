package store

import (
	"context"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/google"
)

// Google starts a new event, named <id>_R<date>, when a person changes "this and following events".
var laterPart = regexp.MustCompile(`_R\d{8}(T\d{6}Z?)?$`)

// googleReader reads the events of one calendar.
type googleReader struct {
	account     *google.API
	entry       google.Calendar
	calendar    calendar.Calendar
	zone        *time.Location
	first, last calendar.Day

	events []google.Event
	rules  map[string][]string
}

func (r *googleReader) readEvents(ctx context.Context) error {
	var err error
	r.events, err = r.account.Events(ctx, r.entry.ID, r.first.StartIn(r.zone), (r.last + 1).StartIn(r.zone))
	return r.name(err)
}

func (r *googleReader) readRules(ctx context.Context) error {
	var err error
	r.rules, err = r.account.Recurrences(ctx, r.entry.ID, r.first.StartIn(r.zone), (r.last + 1).StartIn(r.zone))
	return r.name(err)
}

func (r *googleReader) name(err error) error {
	if err == nil {
		return nil
	}
	return fmt.Errorf("%s: %w", r.calendar.Name, err)
}

func (r *googleReader) result() []calendar.Event {
	var events []calendar.Event
	for _, e := range r.events {
		if e.Status == "cancelled" || e.EventType == "workingLocation" {
			continue
		}
		event, ok := r.event(e)
		if ok && event.FirstDay() <= r.last && event.LastDay() >= r.first {
			events = append(events, event)
		}
	}
	return events
}

func (r *googleReader) event(e google.Event) (calendar.Event, bool) {
	start, allDay, startErr := r.time(e.Start)
	end, _, endErr := r.time(e.End)
	if startErr != nil || endErr != nil {
		return calendar.Event{}, false
	}
	event := calendar.Event{
		ID:         r.calendar.ID + "|" + e.ID,
		CalendarID: r.calendar.ID,
		Title:      r.title(e),
		Start:      start,
		End:        end,
		AllDay:     allDay,
		Organizer:  r.organizer(e),
		Link:       r.link(e),
	}
	for _, a := range e.Attendees {
		if !a.Self && !a.Resource {
			event.Guests++
		}
	}
	if e.RecurringEventID != "" {
		event.Series = r.calendar.ID + "|" + laterPart.ReplaceAllString(e.RecurringEventID, "")
		event.Repeats = r.repeats(r.rules[e.RecurringEventID], start.Weekday())
	}
	return event, true
}

func (r *googleReader) time(t google.EventTime) (time.Time, bool, error) {
	if t.Date != "" {
		at, err := time.ParseInLocation(time.DateOnly, t.Date, r.zone)
		return at, true, err
	}
	at, err := time.Parse(time.RFC3339, t.DateTime)
	return at.In(r.zone), false, err
}

// title is "Busy" when the owner of the calendar shares only the times.
func (r *googleReader) title(e google.Event) string {
	switch {
	case e.Summary != "":
		return e.Summary
	case r.calendar.ReadOnly:
		return "Busy"
	}
	return "(No title)"
}

func (r *googleReader) link(e google.Event) string {
	places := []string{e.HangoutLink}
	for _, entry := range e.Conference.EntryPoints {
		if entry.Type == "video" {
			places = append(places, entry.URI)
		}
	}
	return calendar.MeetingLink(append(places, e.Location, e.Description)...)
}

func (r *googleReader) organizer(e google.Event) string {
	switch {
	case e.Organizer.Self:
		return "you"
	case e.Organizer.DisplayName != "":
		return e.Organizer.DisplayName
	}
	return e.Organizer.Email
}

func (r *googleReader) repeats(rules []string, weekday time.Weekday) string {
	units := map[string]string{"DAILY": "day", "WEEKLY": "week", "MONTHLY": "month", "YEARLY": "year"}
	weekdays := map[string]time.Weekday{"SU": 0, "MO": 1, "TU": 2, "WE": 3, "TH": 4, "FR": 5, "SA": 6}
	for _, rule := range rules {
		text, isRule := strings.CutPrefix(rule, "RRULE:")
		if !isRule {
			continue
		}
		recurrence := calendar.Recurrence{Interval: 1}
		for part := range strings.SplitSeq(text, ";") {
			name, value, _ := strings.Cut(part, "=")
			switch name {
			case "FREQ":
				recurrence.Unit = units[value]
			case "INTERVAL":
				recurrence.Interval, _ = strconv.Atoi(value)
			case "BYDAY":
				for day := range strings.SplitSeq(value, ",") {
					if d, known := weekdays[day[max(0, len(day)-2):]]; known {
						recurrence.Weekdays = append(recurrence.Weekdays, d)
					}
				}
			}
		}
		if recurrence.Unit == "" {
			break
		}
		if len(recurrence.Weekdays) == 0 {
			recurrence.Weekdays = []time.Weekday{weekday}
		}
		return recurrence.String()
	}
	return "Recurring event"
}
