package ui

import (
	"fmt"

	tea "github.com/charmbracelet/bubbletea"
)

type progressDialog struct {
	done, total int
	stop        func()
}

func (d *progressDialog) draw(c *canvas) {
	r := middle(c, 54, 7)
	c.box(r, "Delete", fmt.Sprintf("%d of %d", d.done, d.total), red)
	c.paint(rect{r.x + 3, r.y + 2, r.w - 6, 1}, cursorRow)
	c.paint(rect{r.x + 3, r.y + 2, (r.w - 6) * d.done / d.total, 1}, pink)
	keyLine{{"esc", "stop, and keep the events that are left"}}.draw(c, r.x+3, r.y+4, r.w-4)
}

func (d *progressDialog) press(key string) tea.Cmd {
	if key == "esc" || key == "ctrl+c" {
		d.stop()
	}
	return nil
}
