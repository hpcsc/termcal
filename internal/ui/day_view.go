package ui

import (
	"fmt"
	"strings"

	"github.com/hpcsc/termcal/internal/calendar"
)

type dayView struct {
	agenda  *agenda
	day     calendar.Day
	index   int
	today   calendar.Day
	focused bool
}

func (v dayView) title() string {
	return v.day.Format("Monday 2 January 2006")
}

func (v dayView) draw(c *canvas, r rect) {
	step := (r.w - 4) / 7
	for i := range 7 {
		day := v.day.Monday() + calendar.Day(i)
		s := style{fg: dim}
		if day == v.today {
			s = style{fg: accent, bold: true}
		}
		if day == v.day {
			s = style{fg: black, bg: accent, bold: true}
		}
		c.put(r.x+2+i*step, r.y+1, day.Format(" Mon 2 "), s)
	}
	c.put(r.x+1, r.y+2, strings.Repeat("─", r.w-2), style{fg: faint})

	events, room := v.agenda.on(v.day), r.h-4
	if len(events) == 0 {
		c.put(r.x+3, r.y+3, "No events on this day", style{fg: dim})
		return
	}
	first := scroll(v.index, len(events), room)
	for i := first; i < min(len(events), first+room); i++ {
		v.drawEvent(c, rect{r.x + 1, r.y + 3 + i - first, r.w - 2, 1}, events[i], i == v.index)
	}
}

func (v dayView) drawEvent(c *canvas, r rect, e calendar.Event, selected bool) {
	cal := v.agenda.calendarOf(e)
	right := r.x + r.w - 1
	c.put(r.x+3, r.y, "▌", style{fg: cal.Colour})
	when, title := style{fg: dim}, style{}
	if v.agenda.isMarked(e) {
		when, title = style{fg: pink, bold: true}, style{fg: pink, bold: true}
	}
	c.put(r.x+5, r.y, timeOf(e), when)
	c.put(r.x+18, r.y, cut(e.Title, r.w-48), title)
	if e.Link != "" {
		c.put(right-28, r.y, "↗", style{fg: cyan})
	}
	if e.Recurring() {
		c.put(right-26, r.y, "↻", style{fg: dim})
	}
	if e.Guests > 0 {
		c.put(right-23, r.y, fmt.Sprintf("%10s", count(e.Guests, "guest")), style{fg: dim})
	}
	c.put(right-11, r.y, cut(cal.Name, 11), style{fg: cal.Colour})
	if selected {
		c.paint(r, cursorColour(v.focused))
	}
	if v.agenda.isMarked(e) {
		c.put(r.x+1, r.y, "✓", style{fg: black, bg: pink, bold: true})
	}
}

func timeOf(e calendar.Event) string {
	if e.AllDay {
		return "all day"
	}
	return e.Start.Format("15:04") + "–" + e.End.Format("15:04")
}

// scroll gives the first row to show, so that the selected row is in view.
func scroll(selected, rows, room int) int {
	return max(0, min(selected-room/2, rows-room))
}
