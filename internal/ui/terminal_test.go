//go:build unit

package ui_test

import (
	"context"
	"regexp"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/ui"
	"github.com/muesli/termenv"
	"github.com/stretchr/testify/require"
)

// terminal runs a Model as Bubble Tea does, but one message at a time.
type terminal struct {
	t      *testing.T
	model  tea.Model
	closed bool
	opened []string
	// browserProblem makes the browser fail.
	browserProblem error
}

type hiddenCalendars struct {
	ids []string
}

func (h *hiddenCalendars) Load() ([]string, error) { return h.ids, nil }

func (h *hiddenCalendars) Save(ids []string) error {
	h.ids = ids
	return nil
}

var wednesday = time.Date(2027, 1, 13, 8, 0, 0, 0, time.UTC)

func openTerminal(t *testing.T, store calendar.Store) *terminal {
	t.Helper()
	return openTerminalWith(t, store, &hiddenCalendars{}, 120, 36)
}

func openTerminalWith(t *testing.T, store calendar.Store, hidden ui.HiddenCalendars, width, height int) *terminal {
	t.Helper()
	term := &terminal{t: t}
	browse := func(address string) error {
		term.opened = append(term.opened, address)
		return term.browserProblem
	}
	term.model = ui.New(context.Background(), store, hidden, ui.Source{Name: "Test calendar", FirstRun: "The first run needs your permission."}, func() time.Time { return wednesday }, browse)
	term.send(tea.WindowSizeMsg{Width: width, Height: height})
	term.run(term.model.Init())
	return term
}

func (term *terminal) press(keys ...string) *terminal {
	term.t.Helper()
	special := map[string]tea.KeyType{"enter": tea.KeyEnter, "esc": tea.KeyEscape, "tab": tea.KeyTab, "up": tea.KeyUp,
		"down": tea.KeyDown, "left": tea.KeyLeft, "right": tea.KeyRight, "backspace": tea.KeyBackspace, "ctrl+c": tea.KeyCtrlC}
	for _, key := range keys {
		switch kind, found := special[key]; {
		case found:
			term.send(tea.KeyMsg{Type: kind})
		case key == "space":
			term.send(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune(" ")})
		default:
			term.send(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)})
		}
	}
	return term
}

// start presses a key and gives its work back, so that a test can do other things before the work ends.
func (term *terminal) start(key string) tea.Cmd {
	kind, text := tea.KeyRunes, []rune(key)
	if key == "esc" {
		kind, text = tea.KeyEscape, nil
	}
	model, cmd := term.model.Update(tea.KeyMsg{Type: kind, Runes: text})
	term.model = model
	return cmd
}

// receive does the work of cmd, and gives back the work that follows it.
func (term *terminal) receive(cmd tea.Cmd) tea.Cmd {
	model, next := term.model.Update(cmd())
	term.model = model
	return next
}

func (term *terminal) send(msg tea.Msg) {
	if _, quit := msg.(tea.QuitMsg); quit {
		term.closed = true
		return
	}
	model, cmd := term.model.Update(msg)
	term.model = model
	term.run(cmd)
}

func (term *terminal) run(cmd tea.Cmd) {
	if cmd == nil {
		return
	}
	switch msg := cmd().(type) {
	case nil:
	case tea.BatchMsg:
		for _, c := range msg {
			term.run(c)
		}
	default:
		term.send(msg)
	}
}

func (term *terminal) screen() string { return term.model.View() }

// line gives the first line of the screen that has text, or fails the test.
func (term *terminal) line(text string) string {
	term.t.Helper()
	for _, line := range strings.Split(term.screen(), "\n") {
		if strings.Contains(line, text) {
			return line
		}
	}
	require.Failf(term.t, "text is not on the screen", "%q\n%s", text, term.screen())
	return ""
}

func (term *terminal) colourCodes(text string) string {
	term.t.Helper()
	profile := lipgloss.ColorProfile()
	lipgloss.SetColorProfile(termenv.TrueColor)
	defer lipgloss.SetColorProfile(profile)
	found := regexp.MustCompile(`\x1b\[([0-9;]+)m[^\x1b]*` + regexp.QuoteMeta(text)).FindStringSubmatch(term.screen())
	require.NotNil(term.t, found, "text has no colour on the screen: %q", text)
	return found[1]
}

func (term *terminal) shows(texts ...string) {
	term.t.Helper()
	for _, text := range texts {
		require.Contains(term.t, term.screen(), text)
	}
}

func (term *terminal) hides(texts ...string) {
	term.t.Helper()
	for _, text := range texts {
		require.NotContains(term.t, term.screen(), text)
	}
}

func work() calendar.Calendar {
	return calendar.Calendar{ID: "work", Name: "Work", Account: "Office", Colour: "#8be9fd"}
}

func personal() calendar.Calendar {
	return calendar.Calendar{ID: "personal", Name: "Personal", Account: "Home", Colour: "#50fa7b"}
}

func leave() calendar.Calendar {
	return calendar.Calendar{ID: "leave", Name: "Leave", Account: "Office", Colour: "#f1fa8c", ReadOnly: true}
}

// event starts at a time such as "2027-01-13 09:30", and is 30 minutes long.
func event(in calendar.Calendar, title, start string) calendar.Event {
	at, err := time.Parse("2006-01-02 15:04", start)
	if err != nil {
		panic(err)
	}
	return calendar.Event{ID: title + "@" + start, CalendarID: in.ID, Title: title, Start: at, End: at.Add(30 * time.Minute), Organizer: "you"}
}

func allDay(in calendar.Calendar, title, day string) calendar.Event {
	e := event(in, title, day+" 00:00")
	e.AllDay, e.End = true, e.Start.AddDate(0, 0, 1)
	return e
}

// weekdays gives an instance at 09:30 on each weekday from first to last.
func weekdays(in calendar.Calendar, title, first, last string) []calendar.Event {
	from, _ := calendar.ParseDay(first)
	to, _ := calendar.ParseDay(last)
	var events []calendar.Event
	for day := from; day <= to; day++ {
		if day-day.Monday() < 5 {
			e := event(in, title, day.String()+" 09:30")
			e.Series, e.Repeats = in.ID+"/"+title, "Every weekday"
			events = append(events, e)
		}
	}
	return events
}
