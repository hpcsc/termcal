package store

import (
	"regexp"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
)

// macOS reports no error, but Google keeps each instance of a series that it started for "this and following events".
var staysInGoogle = regexp.MustCompile(`_R\d{8}(T\d{6}Z?)?@google\.com`)

type eventRecord struct {
	ID            string `json:"id"`
	Calendar      string `json:"calendar"`
	Title         string `json:"title"`
	Start         int64  `json:"start"`
	End           int64  `json:"end"`
	AllDay        bool   `json:"allDay"`
	Guests        int    `json:"guests"`
	Organizer     string `json:"organizer"`
	OrganizedByMe bool   `json:"organizedByMe"`
	URL           string `json:"url"`
	Location      string `json:"location"`
	Notes         string `json:"notes"`
	Series        string `json:"series"`
	Recurrence    *struct {
		Frequency string         `json:"frequency"`
		Interval  int            `json:"interval"`
		Weekdays  []time.Weekday `json:"weekdays"`
	} `json:"recurrence"`
}

func (r eventRecord) event(zone *time.Location) calendar.Event {
	event := calendar.Event{
		ID:            r.ID,
		CalendarID:    r.Calendar,
		Title:         r.Title,
		Start:         time.Unix(r.Start, 0).In(zone),
		End:           time.Unix(r.End, 0).In(zone),
		AllDay:        r.AllDay,
		Guests:        r.Guests,
		Organizer:     r.Organizer,
		Link:          calendar.MeetingLink(r.URL, r.Location, r.Notes),
		Series:        r.Series,
		StaysInGoogle: staysInGoogle.MatchString(r.ID),
	}
	if r.OrganizedByMe {
		event.Organizer = "you"
	}
	if r.Series != "" {
		event.Repeats = r.repeats(event.Start.Weekday())
	}
	return event
}

func (r eventRecord) repeats(weekday time.Weekday) string {
	if r.Recurrence == nil {
		return "A changed instance of a recurring event"
	}
	units := map[string]string{"daily": "day", "weekly": "week", "monthly": "month", "yearly": "year"}
	unit, known := units[r.Recurrence.Frequency]
	if !known {
		return "Recurring event"
	}
	days := r.Recurrence.Weekdays
	if len(days) == 0 {
		days = []time.Weekday{weekday}
	}
	return calendar.Recurrence{Unit: unit, Interval: r.Recurrence.Interval, Weekdays: days}.String()
}
