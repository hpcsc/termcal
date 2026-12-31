package ui

import (
	"fmt"
	"strings"

	"github.com/hpcsc/termcal/internal/calendar"
)

type weekView struct {
	agenda  *agenda
	day     calendar.Day
	index   int
	today   calendar.Day
	focused bool
}

func (v weekView) title() string {
	first := v.day.Monday()
	last := first + 6
	switch {
	case first.Format("2006") != last.Format("2006"):
		return first.Format("2 January 2006") + " – " + last.Format("2 January 2006")
	case first.Format("1") != last.Format("1"):
		return first.Format("2 January") + " – " + last.Format("2 January 2006")
	}
	return first.Format("2") + "–" + last.Format("2 January 2006")
}

func (v weekView) draw(c *canvas, r rect) {
	inner := r.w - 2 - 6
	x := r.x + 1
	for i := range 7 {
		width := inner / 7
		if i < inner%7 {
			width++
		}
		v.drawDay(c, rect{x, r.y + 1, width, r.h - 2}, v.day.Monday()+calendar.Day(i))
		x += width + 1
		if i < 6 {
			for y := r.y + 1; y < r.y+r.h-1; y++ {
				c.put(x-1, y, "│", style{fg: faint})
			}
		}
	}
}

func (v weekView) drawDay(c *canvas, r rect, day calendar.Day) {
	here := day == v.day
	name, rule, ruleColour := style{fg: dim}, "─", faint
	if here {
		name, rule, ruleColour = style{bold: true}, "━", accent
	}
	if day == v.today {
		c.put(r.x+1, r.y, day.Format(" Mon 2 "), style{fg: black, bg: accent, bold: true})
	} else {
		c.put(r.x+1, r.y, day.Format("Mon 2"), name)
	}
	c.put(r.x, r.y+1, strings.Repeat(rule, r.w), style{fg: ruleColour})

	events := v.agenda.on(day)
	room := rect{r.x, r.y + 2, r.w, r.h - 2}
	first := 0
	if here {
		for first < v.index && v.fits(events, first, room.h) <= v.index {
			first++
		}
	}
	last, y := v.fits(events, first, room.h), room.y
	if first > 0 {
		c.put(r.x+1, y, cut(fmt.Sprintf("↑ %d more", first), r.w-1), style{fg: dim})
		y++
	}
	for i := first; i < last; i++ {
		v.drawEvent(c, rect{r.x, y, r.w, v.lines(events[i])}, events[i], here && i == v.index)
		y += v.lines(events[i])
	}
	if last < len(events) {
		c.put(r.x+1, y, cut(fmt.Sprintf("↓ %d more", len(events)-last), r.w-1), style{fg: dim})
	}
}

func (v weekView) drawEvent(c *canvas, r rect, e calendar.Event, selected bool) {
	if e.AllDay {
		v.drawAllDay(c, r, e, selected)
		return
	}
	bar, when, title := style{fg: v.agenda.calendarOf(e).Colour}, style{fg: dim}, style{}
	if v.agenda.isMarked(e) {
		marked := style{fg: pink, bold: true}
		bar, when, title = marked, marked, marked
	}
	for y := r.y; y < r.y+r.h; y++ {
		c.put(r.x, y, "▌", bar)
	}
	if v.agenda.isMarked(e) {
		c.put(r.x, r.y, "✓", style{fg: black, bg: pink, bold: true})
	}
	c.put(r.x+2, r.y, e.Start.Format("15:04"), when)
	x, end := r.x+8, r.x+r.w
	if e.Link != "" && x < end {
		x = c.put(x, r.y, "↗", style{fg: cyan})
	}
	if e.Recurring() && x < end {
		c.put(x, r.y, "↻", when)
	}
	c.put(r.x+2, r.y+1, cut(e.Title, r.w-2), title)
	if selected {
		c.paint(rect{r.x + 1, r.y, r.w - 1, r.h}, cursorColour(v.focused))
	}
}

func (v weekView) drawAllDay(c *canvas, r rect, e calendar.Event, selected bool) {
	row, marked := filled(v.agenda.calendarOf(e).Colour), v.agenda.isMarked(e)
	if marked {
		row = style{fg: black, bg: pink, bold: true}
	}
	c.paint(r, row.bg)
	if marked {
		c.put(r.x, r.y, "✓", row)
	}
	title, link := row, row
	if selected {
		cursor := cursorColour(v.focused)
		c.paint(rect{r.x + 1, r.y, r.w - 1, r.h}, cursor)
		title.fg, title.bg = row.bg, cursor
		link.fg, link.bg = cyan, cursor
	}
	room := r.w - 2
	if e.Link != "" {
		room -= 2
		c.put(r.x+r.w-1, r.y, "↗", link)
	}
	c.put(r.x+2, r.y, cut(e.Title, room), title)
}

func (v weekView) lines(e calendar.Event) int {
	if e.AllDay {
		return 1
	}
	return 2
}

// fits gives the index after the last event that has room, when the list starts at first.
func (v weekView) fits(events []calendar.Event, first, height int) int {
	used, last := min(first, 1), first
	for last < len(events) {
		needed := used + v.lines(events[last])
		if last < len(events)-1 {
			needed++
		}
		if needed > height {
			break
		}
		used += v.lines(events[last])
		last++
	}
	return last
}
