package ui

import (
	"fmt"
	"strings"

	"github.com/hpcsc/termcal/internal/calendar"
)

type eventPanel struct {
	agenda *agenda
	event  *calendar.Event
}

func (p eventPanel) draw(c *canvas, r rect) {
	c.box(r, "Event", "", faint)
	if p.event == nil {
		c.put(r.x+2, r.y+1, "No event under the cursor", style{fg: dim})
		return
	}
	e, cal := *p.event, p.agenda.calendarOf(*p.event)
	x := c.put(r.x+2, r.y+1, cut(e.Title, r.w-14), style{bold: true})
	if p.agenda.isMarked(e) {
		c.put(x+2, r.y+1, " marked ", style{fg: black, bg: pink, bold: true})
	}
	c.put(r.x+2, r.y+2, cut(p.when(e), r.w-4), style{fg: dim})
	x = c.put(r.x+2, r.y+3, "● ", style{fg: cal.Colour})
	x = c.put(x, r.y+3, cut(cal.Name, r.w/2), style{})
	c.put(x, r.y+3, cut(p.about(e, cal), r.x+r.w-2-x), style{fg: dim})
	repeats := "Not a recurring event"
	if e.Recurring() {
		repeats = "↻ " + e.Repeats + ". R marks the instances between two dates."
	}
	c.put(r.x+2, r.y+4, cut(repeats, r.w-4), style{fg: dim})
	if e.Link == "" {
		c.put(r.x+2, r.y+5, "No meeting link", style{fg: dim})
		return
	}
	x = c.put(r.x+2, r.y+5, "↗ "+cut(shortLink(e.Link), r.w-24), style{fg: cyan})
	c.put(x, r.y+5, ". o opens it.", style{fg: dim})
}

func (p eventPanel) summary() string {
	if p.event == nil {
		return ""
	}
	text := p.event.Title + ", " + timeOf(*p.event)
	if p.event.Recurring() {
		text += ", ↻"
	}
	if p.event.Guests > 0 {
		text += ", " + count(p.event.Guests, "guest")
	}
	if p.event.Link != "" {
		text += ", ↗"
	}
	return text
}

func (p eventPanel) when(e calendar.Event) string {
	first, last := e.FirstDay(), e.LastDay()
	text := first.Format("Monday 2 January 2006")
	if last > first {
		return fmt.Sprintf("%s to %s, %s", text, last.Format("Monday 2 January 2006"), timeOf(e))
	}
	return text + ", " + timeOf(e)
}

func (p eventPanel) about(e calendar.Event, cal calendar.Calendar) string {
	text := " in " + cal.Account
	if cal.ReadOnly {
		text += ", read-only"
	}
	if e.Guests > 0 {
		text += ", " + count(e.Guests, "guest")
		if e.Organizer != "" {
			text += ", organizer: " + e.Organizer
		}
	}
	return text
}

// shortLink leaves out the parts that do not tell the user where the link goes.
func shortLink(link string) string {
	address, _, _ := strings.Cut(strings.TrimPrefix(link, "https://"), "?")
	return address
}
