package sample

import (
	"fmt"
	"slices"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/calendar/store"
)

const weeks = 26

// NewStore gives calendars and events that exist only in memory, around the week of now.
func NewStore(now time.Time) calendar.Store {
	b := &builder{now: now}
	work := b.calendar("Work", "Work account", "#8be9fd", false)
	onCall := b.calendar("On-call", "Work account", "#ffb86c", false)
	leave := b.calendar("Team leave", "Work account", "#f1fa8c", true)
	personal := b.calendar("Personal", "Personal account", "#50fa7b", false)
	family := b.calendar("Family", "Personal account", "#bd93f9", false)

	weekdays := []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}
	b.repeat(onCall, "Handover", "09:00", 15, 3, "Tom", time.Monday)
	b.repeat(work, "Stand-up", "09:30", 15, 6, "Priya", weekdays...)
	b.repeat(work, "Weekly planning", "10:00", 60, 8, "you", time.Monday)
	b.repeat(work, "One-to-one", "14:00", 30, 1, "Sam", time.Wednesday)
	b.repeat(work, "Focus time", "13:00", 120, 0, "you", time.Tuesday, time.Thursday)
	b.repeat(family, "School pickup", "15:30", 30, 0, "you", weekdays...)
	b.repeat(personal, "Gym", "18:30", 60, 0, "you", time.Tuesday, time.Thursday)
	b.repeat(family, "Swimming", "11:30", 45, 0, "you", time.Saturday)
	b.repeat(family, "Lunch with parents", "12:30", 120, 0, "you", time.Sunday)
	b.once(work, "Budget review", time.Tuesday, "11:00", 60, 4, "Lena")
	b.once(work, "Design review", time.Thursday, "10:00", 60, 5, "you")
	b.once(personal, "Dentist", time.Thursday, "11:15", 30, 0, "you")
	b.once(work, "Release check", time.Thursday, "16:30", 30, 4, "you")
	b.once(personal, "Dinner", time.Friday, "19:30", 120, 0, "you")
	b.allDay(leave, "Ana on leave", time.Wednesday, 3)
	b.link("https://meet.google.com/landing", "Stand-up", "Design review", "One-to-one")
	return store.NewMemory(b.calendars, b.events)
}

type builder struct {
	now       time.Time
	calendars []calendar.Calendar
	events    []calendar.Event
}

func (b *builder) calendar(name, account, colour string, readOnly bool) string {
	b.calendars = append(b.calendars, calendar.Calendar{ID: name, Name: name, Account: account, Colour: colour, ReadOnly: readOnly})
	return name
}

func (b *builder) repeat(in, title, at string, minutes, guests int, organizer string, weekdays ...time.Weekday) {
	repeats := calendar.Recurrence{Unit: "week", Interval: 1, Weekdays: weekdays}.String()
	for week := -weeks; week <= weeks; week++ {
		for _, weekday := range weekdays {
			b.add(b.day(weekday)+calendar.Day(7*week), at, minutes, calendar.Event{
				CalendarID: in, Title: title, Guests: guests, Organizer: organizer, Series: in + "/" + title, Repeats: repeats,
			})
		}
	}
}

func (b *builder) once(in, title string, weekday time.Weekday, at string, minutes, guests int, organizer string) {
	b.add(b.day(weekday), at, minutes, calendar.Event{CalendarID: in, Title: title, Guests: guests, Organizer: organizer})
}

func (b *builder) allDay(in, title string, weekday time.Weekday, days int) {
	b.add(b.day(weekday), "00:00", 0, calendar.Event{CalendarID: in, Title: title, Organizer: "you", AllDay: true})
	last := &b.events[len(b.events)-1]
	last.End = last.Start.AddDate(0, 0, days)
}

func (b *builder) link(address string, titles ...string) {
	for i := range b.events {
		if slices.Contains(titles, b.events[i].Title) {
			b.events[i].Link = address
		}
	}
}

func (b *builder) add(day calendar.Day, at string, minutes int, e calendar.Event) {
	var hour, minute int
	_, _ = fmt.Sscanf(at, "%d:%d", &hour, &minute)
	year, month, date := day.StartIn(b.now.Location()).Date()
	e.ID = e.Title + "@" + day.String()
	e.Start = time.Date(year, month, date, hour, minute, 0, 0, b.now.Location())
	e.End = e.Start.Add(time.Duration(minutes) * time.Minute)
	b.events = append(b.events, e)
}

func (b *builder) day(weekday time.Weekday) calendar.Day {
	return calendar.DayOf(b.now).Monday() + calendar.Day((weekday+6)%7)
}
