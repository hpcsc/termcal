package ui

import (
	"context"
	"errors"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/x/ansi"
	"github.com/hpcsc/termcal/internal/calendar"
)

// loadedWeeks is how far termcal reads before and after the week that the user looks at.
const loadedWeeks = 26

// HiddenCalendars keeps the ids of the calendars that the user hides.
type HiddenCalendars interface {
	Load() ([]string, error)
	Save(ids []string) error
}

type loaded struct {
	number      int
	calendars   []calendar.Calendar
	events      []calendar.Event
	first, last calendar.Day
	err         error
}

// deletions sends the result of each event while the delete runs, and then the error of the store.
type deletions struct {
	each chan calendar.Deletion
	err  error
}

type deleted struct {
	calendar.Deletion
	from *deletions
}

type deleteEnded struct {
	err error
}

type linkOpened struct {
	link string
	err  error
}

type note struct {
	text   string
	colour string
}

// Source is the name of the store on the screen, and what the user must know while the first read runs.
type Source struct {
	Name     string
	FirstRun string
}

type Model struct {
	ctx    context.Context
	store  calendar.Store
	hidden HiddenCalendars
	source Source
	now    func() time.Time
	browse func(address string) error

	width, height int
	agenda        agenda
	ready         bool
	loading       bool
	loads         int
	problem       string

	day           calendar.Day
	index         int
	minute        int
	dayView       bool
	calendarFocus bool
	calendarIndex int
	dialog        dialog
	note          note
	failures      []calendar.Deletion
	deletedEvents int
}

// New uses browse to show an address in the browser of the user.
func New(ctx context.Context, store calendar.Store, hidden HiddenCalendars, source Source, now func() time.Time,
	browse func(address string) error) *Model {
	m := &Model{ctx: ctx, store: store, hidden: hidden, source: source, now: now, browse: browse, day: calendar.DayOf(now())}
	m.agenda.hidden, m.agenda.marks = map[string]bool{}, map[string]calendar.Event{}
	ids, err := hidden.Load()
	if err != nil {
		m.say("The list of hidden calendars is not readable: "+err.Error(), yellow)
	}
	for _, id := range ids {
		m.agenda.hidden[id] = true
	}
	m.minute = 9 * 60
	return m
}

func (m *Model) Init() tea.Cmd {
	return m.load()
}

func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width, m.height = msg.Width, msg.Height
	case loaded:
		return m, m.show(msg)
	case instancesRead:
		msg.dialog.show(msg)
	case deleted:
		return m, m.countDeletion(msg)
	case linkOpened:
		m.sayOpened(msg)
	case deleteEnded:
		return m, m.endDelete(msg.err)
	case tea.KeyMsg:
		if msg.Paste {
			return m, nil
		}
		return m, m.pressAll(msg)
	}
	return m, nil
}

func (m *Model) View() string {
	if m.width < 60 || m.height < 16 {
		return "termcal needs a terminal of 60 × 16 or more."
	}
	c := newCanvas(m.width, m.height)
	side, detail := 0, 0
	if m.width >= 110 {
		side = 28
	}
	if m.height >= 30 {
		detail = 7
	}
	main := rect{side, 1, m.width - side, m.height - 3 - detail}
	selected := eventPanel{agenda: &m.agenda, event: m.selected()}

	m.drawHeader(c)
	m.drawMain(c, main)
	if detail > 0 {
		selected.draw(c, rect{side, 1 + main.h, main.w, detail})
	}
	m.drawStatus(c, selected, detail > 0)
	m.drawKeys(c)
	m.drawSide(c, side)
	if m.dialog != nil {
		m.dialog.draw(c)
	}
	return c.String()
}

func (m *Model) drawHeader(c *canvas) {
	x := c.put(1, 0, "termcal", style{fg: accent, bold: true}) + 3
	week, day := style{fg: black, bg: accent, bold: true}, style{fg: dim}
	if m.dayView {
		week, day = day, week
	}
	x = c.put(x, 0, " Week ", week) + 1
	x = c.put(x, 0, " Day ", day) + 2
	if n := len(m.agenda.hidden); n > 0 && m.ready {
		c.put(x, 0, count(n, "hidden calendar"), style{fg: dim})
	}
	if n := len(m.agenda.marks); n > 0 {
		text := fmt.Sprintf(" %d marked ", n)
		c.put(m.width-len(text)-1, 0, text, style{fg: black, bg: pink, bold: true})
	}
}

func (m *Model) drawMain(c *canvas, r rect) {
	border := accent
	if m.calendarFocus {
		border = faint
	}
	if !m.ready {
		m.drawWait(c, r, border)
		return
	}
	today, focused := calendar.DayOf(m.now()), !m.calendarFocus
	week := weekView{agenda: &m.agenda, day: m.day, index: m.index, today: today, focused: focused}
	day := dayView{agenda: &m.agenda, day: m.day, index: m.index, today: today, focused: focused}
	here := ""
	if m.day == today {
		here = "today"
	}
	if m.dayView {
		c.box(r, day.title(), here, border)
		day.draw(c, r)
		return
	}
	c.box(r, week.title(), here, border)
	week.draw(c, r)
}

func (m *Model) drawWait(c *canvas, r rect, border string) {
	c.box(r, "termcal", "", border)
	if m.problem == "" {
		c.put(r.x+3, r.y+2, "Reading your calendars…", style{})
		c.put(r.x+3, r.y+3, cut(m.source.FirstRun, r.w-6), style{fg: dim})
		return
	}
	lines := strings.Split(ansi.Wordwrap(m.problem, r.w-6, ""), "\n")
	for i, line := range lines {
		c.put(r.x+3, r.y+2+i, line, style{fg: red})
	}
	c.put(r.x+3, r.y+3+len(lines), "Press r to try again, or q to quit.", style{fg: dim})
}

func (m *Model) drawSide(c *canvas, width int) {
	panel := calendarPanel{agenda: &m.agenda, index: m.calendarIndex, focused: m.calendarFocus}
	switch {
	case width > 0:
		height := min(panel.height(), m.height-3-6)
		panel.draw(c, rect{0, 1, width, height})
		markedPanel{agenda: &m.agenda}.draw(c, rect{0, 1 + height, width, m.height - 3 - height})
	case m.calendarFocus:
		panel.draw(c, rect{0, 1, 30, min(panel.height(), m.height-3)})
	}
}

func (m *Model) drawStatus(c *canvas, selected eventPanel, detail bool) {
	y, room := m.height-2, m.width-ansi.StringWidth(m.source.Name)-4
	c.put(m.width-ansi.StringWidth(m.source.Name)-1, y, m.source.Name, style{fg: dim})
	switch {
	case m.note.text != "":
		c.put(1, y, cut(m.note.text, room), style{fg: m.note.colour})
	case m.loading && m.ready:
		c.put(1, y, "Reading more events…", style{fg: dim})
	case !detail:
		c.put(1, y, cut(selected.summary(), room), style{fg: dim})
	}
}

func (m *Model) drawKeys(c *canvas) {
	other := keyHint{"d", "day view"}
	if m.dayView {
		other = keyHint{"w", "week view"}
	}
	keys := keyLine{{"space", "mark"}, {"A", "day"}, {"R", "instances"}, {"x", "delete"}, {"o", "link"}, {"c", "calendars"}, {"?", "keys"},
		{"h l", "day"}, {"j k", "event"}, {"[ ]", "week"}, other}
	if m.calendarFocus {
		keys = keyLine{{"space", "show or hide"}, {"j k", "move"}, {"esc", "back to the events"}, {"?", "keys"}}
	}
	keys.draw(c, 1, m.height-1, m.width-2)
}

// pressAll presses each key alone: Bubble Tea puts characters that arrive together into one message.
func (m *Model) pressAll(msg tea.KeyMsg) tea.Cmd {
	if msg.Type != tea.KeyRunes || msg.Alt {
		return m.press(msg.String())
	}
	var work []tea.Cmd
	for _, r := range msg.Runes {
		work = append(work, m.press(string(r)))
	}
	return tea.Batch(work...)
}

func (m *Model) press(key string) tea.Cmd {
	if progress, open := m.dialog.(*progressDialog); open {
		return progress.press(key)
	}
	if key == "ctrl+c" {
		return tea.Quit
	}
	m.note = note{}
	switch {
	case m.dialog != nil:
		return m.dialog.press(key)
	case key == "q":
		return tea.Quit
	case key == "?":
		m.dialog = helpDialog{close: m.closeDialog}
	case key == "r":
		return m.load()
	case !m.ready:
	case m.calendarFocus:
		m.pressCalendars(key)
	default:
		return tea.Batch(m.pressEvents(key), m.loadMissing())
	}
	return m.loadMissing()
}

func (m *Model) pressEvents(key string) tea.Cmd {
	switch key {
	case "h", "left":
		m.goTo(m.day - 1)
	case "l", "right":
		m.goTo(m.day + 1)
	case "[":
		m.goTo(m.day - 7)
	case "]":
		m.goTo(m.day + 7)
	case "t":
		m.goTo(calendar.DayOf(m.now()))
	case "j", "down":
		m.moveEvent(1)
	case "k", "up":
		m.moveEvent(-1)
	case "d", "enter":
		m.dayView = true
	case "w", "esc":
		m.dayView = false
	case "c":
		m.calendarFocus = len(m.agenda.calendars) > 0
	case " ":
		m.markEvent()
	case "A":
		m.markDay()
	case "R":
		return m.openRange()
	case "o":
		return m.openLink()
	case "u":
		n := len(m.agenda.marks)
		clear(m.agenda.marks)
		m.say(count(n, "mark")+" taken away.", dim)
	case "x":
		m.confirm()
	}
	return nil
}

func (m *Model) openLink() tea.Cmd {
	e := m.selected()
	if e == nil {
		return nil
	}
	if e.Link == "" {
		m.say(e.Title+" has no meeting link that termcal knows.", yellow)
		return nil
	}
	link := e.Link
	return func() tea.Msg { return linkOpened{link: link, err: m.browse(link)} }
}

func (m *Model) sayOpened(result linkOpened) {
	if result.err != nil {
		m.say("The browser did not open: "+result.err.Error(), red)
		return
	}
	m.say("Opened "+shortLink(result.link)+" in your browser.", green)
}

func (m *Model) markEvent() {
	e := m.selected()
	switch {
	case e == nil:
	case m.agenda.isMarked(*e):
		m.agenda.unmark(*e)
	case m.agenda.mark(*e) == 0:
		m.say(m.agenda.calendarOf(*e).Name+" is read-only. termcal cannot delete its events.", yellow)
	}
}

func (m *Model) markDay() {
	events, day := m.agenda.on(m.day), m.day.Format("Mon 2 Jan")
	before := len(m.agenda.marks)
	n := m.agenda.mark(events...)
	switch {
	case n == 0:
		m.say("This day has no events that termcal can delete.", yellow)
	case len(m.agenda.marks) == before:
		m.agenda.unmark(events...)
		m.say("Marks taken away from "+day+".", dim)
	case n < len(events):
		m.say(fmt.Sprintf("%s marked on %s. %d read-only, not marked.", count(n, "event"), day, len(events)-n), pink)
	default:
		m.say(count(n, "event")+" marked on "+day+".", pink)
	}
}

func (m *Model) openRange() tea.Cmd {
	e := m.selected()
	switch {
	case e == nil:
		return nil
	case !e.Recurring():
		m.say(e.Title+" is not a recurring event. Use space to mark it.", yellow)
		return nil
	case m.agenda.calendarOf(*e).ReadOnly:
		m.say(m.agenda.calendarOf(*e).Name+" is read-only. termcal cannot delete its events.", yellow)
		return nil
	}
	d := &rangeDialog{
		event: *e,
		read: func(first, last calendar.Day) ([]calendar.Event, error) {
			return m.store.Events(m.ctx, first, last)
		},
		mark: func(events []calendar.Event) {
			m.agenda.mark(events...)
			m.say(fmt.Sprintf("%s of %s marked, %s to %s.", count(len(events), "instance"), e.Title,
				events[0].FirstDay().Format("Mon 2 Jan"), events[len(events)-1].FirstDay().Format("Mon 2 Jan")), pink)
		},
		close: m.closeDialog,
		dates: [2]calendar.Day{e.FirstDay(), e.FirstDay() + 27},
	}
	m.dialog = d
	return d.find()
}

func (m *Model) confirm() {
	if len(m.agenda.marks) == 0 {
		m.say("Mark an event first. Space marks the event under the cursor.", yellow)
		return
	}
	_, canNotify := m.store.(calendar.GuestNotifier)
	m.dialog = &confirmDialog{agenda: &m.agenda, canNotify: canNotify, delete: m.delete, cancel: func(message string) {
		m.closeDialog()
		m.say(message, dim)
	}}
}

func (m *Model) delete(events []calendar.Event, notify bool) tea.Cmd {
	remove := m.store.Delete
	if notifier, can := m.store.(calendar.GuestNotifier); can && notify {
		remove = notifier.DeleteAndNotify
	}
	ctx, stop := context.WithCancel(m.ctx)
	m.dialog, m.failures, m.deletedEvents = &progressDialog{total: len(events), stop: stop}, nil, 0
	run := &deletions{each: make(chan calendar.Deletion)}
	go func() {
		defer close(run.each)
		defer stop()
		run.err = remove(ctx, events, func(d calendar.Deletion) { run.each <- d })
	}()
	return m.nextDeletion(run)
}

func (m *Model) nextDeletion(run *deletions) tea.Cmd {
	return func() tea.Msg {
		if d, more := <-run.each; more {
			return deleted{Deletion: d, from: run}
		}
		return deleteEnded{err: run.err}
	}
}

func (m *Model) countDeletion(d deleted) tea.Cmd {
	if d.Problem == "" {
		m.agenda.remove(d.Event)
		m.deletedEvents++
	} else {
		m.failures = append(m.failures, d.Deletion)
	}
	if progress, open := m.dialog.(*progressDialog); open {
		progress.done++
	}
	return m.nextDeletion(d.from)
}

// endDelete reads the events again, because the store decides what is left.
func (m *Model) endDelete(err error) tea.Cmd {
	m.closeDialog()
	m.goTo(m.day)
	m.say(count(m.deletedEvents, "event")+" deleted.", green)
	switch {
	case errors.Is(err, context.Canceled):
		m.say(count(m.deletedEvents, "event")+" deleted, then you stopped the delete.", yellow)
	case err != nil:
		m.say(count(m.deletedEvents, "event")+" deleted, then: "+err.Error(), red)
	}
	if len(m.failures) > 0 {
		m.dialog = &failedDialog{deleted: m.deletedEvents, failures: m.failures, retry: m.confirm, close: m.closeDialog}
	}
	m.loading = false
	return m.load()
}

func (m *Model) pressCalendars(key string) {
	switch key {
	case "j", "down":
		m.calendarIndex = min(m.calendarIndex+1, len(m.agenda.calendars)-1)
	case "k", "up":
		m.calendarIndex = max(m.calendarIndex-1, 0)
	case " ":
		m.toggleCalendar()
	case "c", "l", "right", "esc", "enter":
		m.calendarFocus = false
	}
}

func (m *Model) toggleCalendar() {
	cal := m.agenda.calendars[m.calendarIndex]
	state := "visible"
	if m.agenda.toggle(cal.ID) {
		state = "hidden"
	}
	m.goTo(m.day)
	m.say(cal.Name+" is "+state+".", dim)
	if err := m.hidden.Save(slices.Sorted(maps.Keys(m.agenda.hidden))); err != nil {
		m.say("termcal cannot save the hidden calendars: "+err.Error(), red)
	}
}

func (m *Model) closeDialog() {
	m.dialog = nil
}

func (m *Model) say(text, colour string) {
	m.note = note{text: text, colour: colour}
}

// goTo keeps the time of day: it selects the event that starts nearest to the last selected one.
func (m *Model) goTo(day calendar.Day) {
	m.day, m.index = day, 0
	nearest := 24 * 60
	for i, e := range m.agenda.on(day) {
		if distance := max(m.minuteOf(e)-m.minute, m.minute-m.minuteOf(e)); distance < nearest {
			m.index, nearest = i, distance
		}
	}
}

func (m *Model) moveEvent(by int) {
	events := m.agenda.on(m.day)
	if len(events) == 0 {
		return
	}
	m.index = max(0, min(m.index+by, len(events)-1))
	m.minute = m.minuteOf(events[m.index])
}

func (m *Model) minuteOf(e calendar.Event) int {
	if e.AllDay {
		return 0
	}
	return e.Start.Hour()*60 + e.Start.Minute()
}

func (m *Model) selected() *calendar.Event {
	events := m.agenda.on(m.day)
	if m.index >= len(events) {
		return nil
	}
	return &events[m.index]
}

func (m *Model) load() tea.Cmd {
	if m.loading {
		return nil
	}
	m.loading, m.problem = true, ""
	m.loads++
	number := m.loads
	first := m.day.Monday() - 7*loadedWeeks
	last := m.day.Monday() + 7*loadedWeeks + 6
	return func() tea.Msg {
		calendars, err := m.store.Calendars(m.ctx)
		if err != nil {
			return loaded{number: number, err: err}
		}
		events, err := m.store.Events(m.ctx, first, last)
		return loaded{number: number, calendars: calendars, events: events, first: first, last: last, err: err}
	}
}

func (m *Model) loadMissing() tea.Cmd {
	if !m.ready || m.agenda.covers(m.day.Monday()-7, m.day.Monday()+13) {
		return nil
	}
	return m.load()
}

func (m *Model) show(result loaded) tea.Cmd {
	if result.number != m.loads {
		return nil
	}
	m.loading = false
	if result.err != nil {
		m.problem = result.err.Error()
		m.say(m.problem, red)
		return nil
	}
	m.agenda.read(result.calendars, result.events, result.first, result.last)
	m.calendarIndex = max(0, min(m.calendarIndex, len(result.calendars)-1))
	m.ready = true
	m.goTo(m.day)
	return m.loadMissing()
}
