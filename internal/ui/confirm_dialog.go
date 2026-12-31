package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hpcsc/termcal/internal/calendar"
)

// confirmDialog shows the marked events before termcal deletes them.
type confirmDialog struct {
	agenda *agenda
	index  int
	delete func([]calendar.Event) tea.Cmd
	cancel func(message string)
}

func (d *confirmDialog) draw(c *canvas) {
	events, notes := d.agenda.marked(), d.notes()
	room := min(len(events), c.height-len(notes)-8)
	r := middle(c, min(84, c.width-4), room+len(notes)+6)
	position := ""
	if len(events) > room {
		position = fmt.Sprintf("%d of %d", d.index+1, len(events))
	}
	c.box(r, "Delete "+count(len(events), "event")+"?", position, red)
	first := scroll(d.index, len(events), room)
	for i := first; i < first+room; i++ {
		d.drawEvent(c, rect{r.x + 1, r.y + 2 + i - first, r.w - 2, 1}, events[i], i == d.index)
	}
	for i, n := range notes {
		c.put(r.x+2, r.y+3+room+i, cut(n.text, r.w-4), style{fg: n.colour})
	}
	keyLine{{"y", "delete"}, {"space", "keep this event"}, {"j k", "move"}, {"esc", "go back"}}.draw(c, r.x+2, r.y+r.h-2, r.w-4)
}

func (d *confirmDialog) drawEvent(c *canvas, r rect, e calendar.Event, selected bool) {
	cal, right := d.agenda.calendarOf(e), r.x+r.w-2
	when := "all day"
	if !e.AllDay {
		when = e.Start.Format("15:04")
	}
	c.put(r.x+1, r.y, "▌", style{fg: cal.Colour})
	c.put(r.x+3, r.y, e.FirstDay().Format("Mon _2 Jan 2006"), style{fg: dim})
	c.put(r.x+20, r.y, when, style{fg: dim})
	c.put(r.x+29, r.y, cut(e.Title, r.w-56), style{})
	if e.Recurring() {
		c.put(right-24, r.y, "↻", style{fg: dim})
	}
	if e.Guests > 0 {
		c.put(right-22, r.y, fmt.Sprintf("%10s", count(e.Guests, "guest")), style{fg: dim})
	}
	c.put(right-10, r.y, cut(cal.Name, 11), style{fg: cal.Colour})
	if selected {
		c.paint(r, cursorRow)
	}
}

func (d *confirmDialog) notes() []note {
	recurring, guests := 0, 0
	for _, e := range d.agenda.marked() {
		if e.Recurring() {
			recurring++
		}
		if e.Guests > 0 {
			guests++
		}
	}
	var notes []note
	if recurring > 0 {
		notes = append(notes, note{fmt.Sprintf("↻ %d of these repeat. All other instances stay.", recurring), ""})
	}
	if guests > 0 {
		notes = append(notes, note{fmt.Sprintf("! %d of these have guests. The calendar service can notify them.", guests), yellow})
	}
	return append(notes, note{"There is no undo in termcal.", dim})
}

func (d *confirmDialog) press(key string) tea.Cmd {
	events := d.agenda.marked()
	switch key {
	case "esc", "n":
		d.cancel("Nothing deleted. The marks stay.")
	case "j", "down":
		d.index = min(d.index+1, len(events)-1)
	case "k", "up":
		d.index = max(d.index-1, 0)
	case " ":
		d.agenda.unmark(events[d.index])
		d.index = max(0, min(d.index, len(events)-2))
		if len(events) == 1 {
			d.cancel("No marked events are left.")
		}
	case "y":
		return d.delete(events)
	}
	return nil
}
