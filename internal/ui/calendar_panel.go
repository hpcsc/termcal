package ui

type calendarPanel struct {
	agenda  *agenda
	index   int
	focused bool
}

type calendarRow struct {
	heading string
	index   int
}

func (p calendarPanel) height() int {
	return len(p.rows()) + 2
}

func (p calendarPanel) draw(c *canvas, r rect) {
	border, note := faint, "c"
	if p.focused {
		border, note = accent, ""
	}
	c.box(r, "Calendars", note, border)
	rows, room := p.rows(), r.h-2
	selected := 0
	for i, row := range rows {
		if p.focused && row.heading == "" && row.index == p.index {
			selected = i
		}
	}
	first := scroll(selected, len(rows), room)
	for i := first; i < min(len(rows), first+room); i++ {
		y := r.y + 1 + i - first
		if rows[i].index < 0 {
			c.put(r.x+2, y, cut(rows[i].heading, r.w-4), style{fg: dim})
			continue
		}
		p.drawCalendar(c, rect{r.x + 1, y, r.w - 2, 1}, rows[i].index)
	}
}

func (p calendarPanel) drawCalendar(c *canvas, r rect, index int) {
	cal := p.agenda.calendars[index]
	dot, name, room := style{fg: cal.Colour}, style{}, r.w-4
	if cal.ReadOnly {
		room -= 11
		c.put(r.x+r.w-10, r.y, "read-only", style{fg: dim})
	}
	if p.agenda.hidden[cal.ID] {
		dot, name = style{fg: faint}, style{fg: dim}
		c.put(r.x+1, r.y, "○", dot)
	} else {
		c.put(r.x+1, r.y, "●", dot)
	}
	c.put(r.x+3, r.y, cut(cal.Name, room), name)
	if p.focused && index == p.index {
		c.paint(r, cursorRow)
	}
}

func (p calendarPanel) rows() []calendarRow {
	var rows []calendarRow
	for i, cal := range p.agenda.calendars {
		if i == 0 || cal.Account != p.agenda.calendars[i-1].Account {
			if i > 0 {
				rows = append(rows, calendarRow{index: -1})
			}
			rows = append(rows, calendarRow{heading: cal.Account, index: -1})
		}
		rows = append(rows, calendarRow{index: i})
	}
	return rows
}
