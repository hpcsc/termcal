package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hpcsc/termcal/internal/calendar"
)

type failedDialog struct {
	deleted  int
	failures []calendar.Deletion
	retry    func()
	close    func()
}

func (d *failedDialog) draw(c *canvas) {
	shown := d.failures[:min(len(d.failures), c.height-10)]
	r := middle(c, min(84, c.width-4), len(shown)+7)
	c.box(r, fmt.Sprintf("%s deleted, %d failed", count(d.deleted, "event"), len(d.failures)), "", red)
	for i, f := range shown {
		x := c.put(r.x+3, r.y+2+i, f.Event.FirstDay().Format("Mon _2 Jan")+"  "+cut(f.Event.Title, 20)+"  ", style{})
		c.put(x, r.y+2+i, cut(f.Problem, r.x+r.w-2-x), style{fg: red})
	}
	c.put(r.x+3, r.y+3+len(shown), "The failed events are still marked.", style{fg: dim})
	keyLine{{"x", "try again"}, {"esc", "close"}}.draw(c, r.x+3, r.y+r.h-2, r.w-4)
}

func (d *failedDialog) press(key string) tea.Cmd {
	switch key {
	case "x":
		d.retry()
	case "esc", "enter":
		d.close()
	}
	return nil
}
