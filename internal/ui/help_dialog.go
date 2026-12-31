package ui

import tea "github.com/charmbracelet/bubbletea"

type helpDialog struct {
	close func()
}

func (d helpDialog) draw(c *canvas) {
	lines := []keyHint{
		{"Move", ""},
		{"h l", "the day before, and the next day"},
		{"j k", "the next event, and the one before"},
		{"[ ]", "the week before, and the next week"},
		{"t", "today"},
		{"See", ""},
		{"w d", "week view and day view"},
		{"c", "calendars: space shows or hides one"},
		{"o", "open the meeting link (↗) in the browser"},
		{"r", "read the calendars again"},
		{"Mark", ""},
		{"space", "mark the event, or take the mark away"},
		{"A", "mark all visible events of the day"},
		{"R", "mark the instances between two dates"},
		{"u", "take all marks away"},
		{"Delete", ""},
		{"x", "check the marked events, then delete them"},
		{"", ""},
		{"q", "quit"},
	}
	r := middle(c, 62, len(lines)+2)
	c.box(r, "Keys", "any key closes", cyan)
	for i, l := range lines {
		if l.text == "" {
			c.put(r.x+2, r.y+1+i, l.keys, style{fg: accent, bold: true})
			continue
		}
		c.put(r.x+3, r.y+1+i, l.keys, style{bold: true})
		c.put(r.x+11, r.y+1+i, cut(l.text, r.w-13), style{fg: dim})
	}
}

func (d helpDialog) press(string) tea.Cmd {
	d.close()
	return nil
}
