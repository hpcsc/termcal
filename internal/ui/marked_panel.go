package ui

import (
	"fmt"
	"strconv"

	"github.com/hpcsc/termcal/internal/calendar"
)

type markedPanel struct {
	agenda *agenda
}

func (p markedPanel) draw(c *canvas, r rect) {
	groups := p.groups()
	if len(groups) == 0 {
		c.box(r, "Marked", "", faint)
		c.put(r.x+2, r.y+1, "No marked events", style{fg: dim})
		return
	}
	c.box(r, "Marked", strconv.Itoa(len(p.agenda.marks)), pink)
	room := r.h - 2
	shown := groups
	if len(groups) > room {
		shown = groups[:max(0, room-1)]
		c.put(r.x+2, r.y+r.h-2, fmt.Sprintf("and %d more", len(groups)-len(shown)), style{fg: dim})
	}
	for i, group := range shown {
		label := group[0].FirstDay().Format("Mon _2")
		if len(group) > 1 {
			label = fmt.Sprintf("%4d ×", len(group))
		}
		c.put(r.x+2, r.y+1+i, label, style{fg: pink})
		c.put(r.x+9, r.y+1+i, cut(group[0].Title, r.w-11), style{})
	}
}

// groups puts the marked instances of one recurring event together.
func (p markedPanel) groups() [][]calendar.Event {
	var groups [][]calendar.Event
	bySeries := map[string]int{}
	for _, e := range p.agenda.marked() {
		if i, found := bySeries[e.Series]; found && e.Recurring() {
			groups[i] = append(groups[i], e)
			continue
		}
		bySeries[e.Series] = len(groups)
		groups = append(groups, []calendar.Event{e})
	}
	return groups
}
