package ui

import (
	"fmt"
	"slices"
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hpcsc/termcal/internal/calendar"
)

const (
	// EventKit reads at most four years at a time, and cuts a longer range without an error.
	longestRange   = 2 * 366
	shownInstances = 20
)

type instancesRead struct {
	dialog *rangeDialog
	dates  [2]calendar.Day
	events []calendar.Event
	err    error
}

// rangeDialog marks the instances of one recurring event between two dates.
type rangeDialog struct {
	event calendar.Event
	read  func(first, last calendar.Day) ([]calendar.Event, error)
	mark  func([]calendar.Event)
	close func()

	dates     [2]calendar.Day
	field     int
	typed     string
	problem   string
	reading   bool
	instances []calendar.Event
}

func (d *rangeDialog) draw(c *canvas) {
	shown := d.instances[:min(len(d.instances), shownInstances)]
	rows := (len(shown) + 4) / 5
	height := 12 + max(1, rows)
	if len(d.instances) > len(shown) {
		height++
	}
	r := middle(c, 68, height)
	c.box(r, "Mark instances", cut(d.event.Repeats, 40), accent)
	c.put(r.x+3, r.y+2, cut(d.event.Title, r.w-6), style{bold: true})
	d.drawDate(c, r.x+3, r.y+4, "From", 0)
	d.drawDate(c, r.x+33, r.y+4, "To", 1)
	keyLine{{"tab", "other date"}, {"↑ ↓", "one day"}, {"[ ]", "one week"}, {"0–9", "type a date"}}.draw(c, r.x+3, r.y+6, r.w-4)

	y := r.y + 8
	switch {
	case d.problem != "":
		c.put(r.x+3, y, cut(d.problem, r.w-6), style{fg: red})
	case d.reading:
		c.put(r.x+3, y, "Reading the events…", style{fg: dim})
	default:
		c.put(r.x+3, y, count(len(d.instances), "instance"), style{fg: pink, bold: true})
		for i, e := range shown {
			c.put(r.x+3+i%5*12, y+1+i/5, e.FirstDay().Format("Mon _2 Jan"), style{})
		}
		if more := len(d.instances) - len(shown); more > 0 {
			last := d.instances[len(d.instances)-1].FirstDay()
			c.put(r.x+3, y+1+rows, fmt.Sprintf("and %d more, the last on %s", more, last.Format("Mon 2 Jan 2006")), style{fg: dim})
		}
	}
	keys := keyLine{{"esc", "close"}}
	if d.canMark() {
		keys = slices.Insert(keys, 0, keyHint{"enter", "mark " + count(len(d.instances), "instance")})
	}
	keys.draw(c, r.x+3, r.y+r.h-2, r.w-4)
}

func (d *rangeDialog) drawDate(c *canvas, x, y int, label string, field int) {
	c.put(x, y, label, style{fg: dim})
	s, text := style{bg: cursorRow}, d.dates[field].String()
	if d.field == field {
		s = style{fg: black, bg: accent, bold: true}
		if d.typed != "" {
			digits := d.typed + strings.Repeat("_", 8-len(d.typed))
			c.put(x+5, y, " "+digits[:4]+"-"+digits[4:6]+"-"+digits[6:]+" ", s)
			return
		}
	}
	c.put(x+5, y, " "+text+" ", s)
	c.put(x+18, y, d.dates[field].Format("Monday"), style{fg: dim})
}

func (d *rangeDialog) press(key string) tea.Cmd {
	steps := map[string]calendar.Day{"up": 1, "k": 1, "down": -1, "j": -1, "]": 7, "[": -7}
	switch {
	case key == "esc":
		d.close()
	case key == "enter":
		if d.canMark() {
			d.close()
			d.mark(d.instances)
		}
	case slices.Contains([]string{"tab", "shift+tab", "left", "right", "h", "l"}, key):
		d.field, d.typed = 1-d.field, ""
	case key == "backspace":
		d.typed = d.typed[:max(0, len(d.typed)-1)]
	case steps[key] != 0:
		d.typed = ""
		d.dates[d.field] += steps[key]
		return d.find()
	case len(key) == 1 && key >= "0" && key <= "9":
		return d.typeDigit(key)
	}
	return nil
}

func (d *rangeDialog) typeDigit(digit string) tea.Cmd {
	d.typed += digit
	if len(d.typed) < 8 {
		return nil
	}
	text := d.typed[:4] + "-" + d.typed[4:6] + "-" + d.typed[6:]
	d.typed = ""
	day, err := calendar.ParseDay(text)
	if err != nil {
		d.problem = text + " is not a date."
		return nil
	}
	d.dates[d.field] = day
	return d.find()
}

// find reads the instances between the dates again.
func (d *rangeDialog) find() tea.Cmd {
	d.instances, d.reading, d.problem = nil, false, ""
	dates := d.dates
	switch {
	case dates[0] > dates[1]:
		d.problem = "The first date is after the last date."
		return nil
	case dates[1]-dates[0] > longestRange:
		d.problem = "The dates are more than two years apart."
		return nil
	}
	d.reading = true
	return func() tea.Msg {
		events, err := d.read(dates[0], dates[1])
		return instancesRead{dialog: d, dates: dates, events: events, err: err}
	}
}

func (d *rangeDialog) show(result instancesRead) {
	if result.dates != d.dates {
		return
	}
	d.reading = false
	if result.err != nil {
		d.problem = result.err.Error()
		return
	}
	for _, e := range result.events {
		if e.Series == d.event.Series && e.FirstDay() >= d.dates[0] {
			d.instances = append(d.instances, e)
		}
	}
}

func (d *rangeDialog) canMark() bool {
	return !d.reading && d.problem == "" && d.typed == "" && len(d.instances) > 0
}
