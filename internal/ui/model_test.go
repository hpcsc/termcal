//go:build unit

package ui_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/calendar/store"
	"github.com/stretchr/testify/require"
)

type brokenStore struct {
	calendar.Store
	err error
}

func (b *brokenStore) Calendars(ctx context.Context) ([]calendar.Calendar, error) {
	if b.err != nil {
		return nil, b.err
	}
	return b.Store.Calendars(ctx)
}

func TestModel(t *testing.T) {
	calendars := []calendar.Calendar{personal(), leave(), work()}

	t.Run("week view", func(t *testing.T) {
		t.Run("shows the seven days of this week with their events", func(t *testing.T) {
			term := openTerminal(t, store.NewMemory(calendars, []calendar.Event{
				event(work(), "Retro", "2027-01-11 14:00"),
				event(personal(), "Lunch", "2027-01-17 12:30"),
				event(work(), "Next week", "2027-01-18 09:00"),
			}))

			term.shows("11–17 January 2027", "Mon 11", "Wed 13", "Sun 17", "14:00", "Retro", "12:30", "Lunch")
			term.hides("Next week")
		})

		t.Run("shows an event of three days on each of its days", func(t *testing.T) {
			ana := event(leave(), "Ana", "2027-01-13 00:00")
			ana.AllDay, ana.End = true, ana.Start.AddDate(0, 0, 3)

			term := openTerminal(t, store.NewMemory(calendars, []calendar.Event{ana}))

			require.Equal(t, 3, strings.Count(term.line("Ana"), "Ana"))
		})

		t.Run("names both months when the week is in two months", func(t *testing.T) {
			term := openTerminal(t, store.NewMemory(calendars, nil)).press("]", "]", "]")

			term.shows("1–7 February 2027")
			term.press("[").shows("25–31 January 2027")
			term.press("[", "[", "[", "[").shows("28 December 2026 – 3 January 2027")
		})

		t.Run("tells how many events do not fit, and follows the cursor to them", func(t *testing.T) {
			var events []calendar.Event
			for _, hour := range []string{"08", "09", "10", "11", "12", "13", "14", "15", "16", "17"} {
				events = append(events, event(work(), "At "+hour, "2027-01-13 "+hour+":00"))
			}
			term := openTerminalWith(t, store.NewMemory(calendars, events), &hiddenCalendars{}, 80, 24)

			term.shows("At 08", "more")
			term.hides("At 17")
			term.press("j", "j", "j", "j", "j", "j", "j", "j", "j", "j")
			term.shows("At 17", "↑")
			term.hides("At 08")
		})
	})

	t.Run("day view", func(t *testing.T) {
		t.Run("shows the times, the guests and the calendar of each event", func(t *testing.T) {
			standUp := event(work(), "Stand-up", "2027-01-14 09:30")
			standUp.Guests, standUp.Series = 6, "s"

			term := openTerminal(t, store.NewMemory(calendars, []calendar.Event{standUp})).press("l", "d")

			term.shows("Thursday 14 January 2027")
			require.Regexp(t, `09:30–10:00\s+Stand-up\s+↻\s+6 guests\s+Work`, term.line("09:30–10:00"))
		})

		t.Run("a day with no events says so", func(t *testing.T) {
			openTerminal(t, store.NewMemory(calendars, nil)).press("d").shows("No events on this day")
		})
	})

	t.Run("move", func(t *testing.T) {
		t.Run("to a different day keeps the time of day", func(t *testing.T) {
			term := openTerminal(t, store.NewMemory(calendars, []calendar.Event{
				event(work(), "Morning", "2027-01-13 09:00"), event(work(), "Review", "2027-01-13 15:00"),
				event(work(), "Early", "2027-01-14 08:00"), event(work(), "Workshop", "2027-01-14 14:30"),
			}))

			term.press("j", "l")

			require.Contains(t, eventPanel(term), "Workshop")
		})

		t.Run("keys that arrive together count one by one", func(t *testing.T) {
			openTerminal(t, store.NewMemory(calendars, nil)).press("lld").shows("Friday 15 January 2027")
		})

		t.Run("t goes back to today", func(t *testing.T) {
			openTerminal(t, store.NewMemory(calendars, nil)).press("]", "]", "h", "t", "d").shows("Wednesday 13 January 2027")
		})

		t.Run("past the events that termcal read reads more", func(t *testing.T) {
			term := openTerminal(t, store.NewMemory(calendars, []calendar.Event{event(work(), "Far away", "2027-12-15 09:00")}))
			for range 48 {
				term.press("]")
			}

			term.shows("13–19 December 2027", "Far away")
		})
	})

	t.Run("calendars", func(t *testing.T) {
		t.Run("a hidden calendar hides its events, and stays hidden on the next start", func(t *testing.T) {
			hidden := &hiddenCalendars{}
			memory := store.NewMemory(calendars, []calendar.Event{
				event(work(), "Review", "2027-01-13 09:00"), event(personal(), "Dentist", "2027-01-13 11:00"),
			})

			openTerminalWith(t, memory, hidden, 120, 36).press("c", "space", "esc").hides("Dentist")

			next := openTerminalWith(t, memory, hidden, 120, 36)
			next.shows("Review", "1 hidden calendar")
			next.hides("Dentist")
			next.press("c", "space").shows("Dentist")
		})

		t.Run("a small terminal shows the calendars only while the user chooses", func(t *testing.T) {
			term := openTerminalWith(t, store.NewMemory(calendars, nil), &hiddenCalendars{}, 80, 24)

			term.hides("Calendars")
			term.press("c").shows("Calendars", "Office", "Leave", "read-only")
			term.press("esc").hides("Calendars")
		})
	})

	t.Run("start", func(t *testing.T) {
		t.Run("an error of the store is on the screen, and r tries again", func(t *testing.T) {
			broken := &brokenStore{Store: store.NewMemory(calendars, nil), err: errors.New("termcal has no access to your calendars.")}
			term := openTerminal(t, broken)

			term.shows("termcal has no access to your calendars.", "Press r to try again")
			broken.err = nil
			term.press("r").shows("11–17 January 2027")
		})
	})

	t.Run("screen", func(t *testing.T) {
		titles := map[string]string{
			"emoji":                      "🎉 Party 🎂 with a long name for the column",
			"wide characters":            "日本語のタイトルがとても長い",
			"codes that move the cursor": "\x1b[2J\x1b[31mred\x1b]0;title\x07\r\nnext\tline",
		}
		for name, title := range titles {
			t.Run("each line has the width of the terminal when a title has "+name, func(t *testing.T) {
				memory := store.NewMemory(calendars, []calendar.Event{event(work(), title, "2027-01-13 09:00"), event(work(), title, "2027-01-14 09:00")})
				for _, keys := range [][]string{{"w"}, {"d"}, {"?"}} {
					lines := strings.Split(openTerminal(t, memory).press(keys...).screen(), "\n")

					require.Len(t, lines, 36)
					for _, line := range lines {
						require.Equal(t, 120, ansi.StringWidth(line), line)
						require.NotContains(t, line, "\x1b")
					}
				}
			})
		}

		t.Run("a terminal that is too small says so", func(t *testing.T) {
			openTerminalWith(t, store.NewMemory(calendars, nil), &hiddenCalendars{}, 40, 10).shows("60 × 16")
		})
	})

	t.Run("quit", func(t *testing.T) {
		for _, key := range []string{"q", "ctrl+c"} {
			t.Run(key+" closes termcal", func(t *testing.T) {
				require.True(t, openTerminal(t, store.NewMemory(calendars, nil)).press(key).closed)
			})
		}
	})
}

// eventPanel gives the part of the screen with the details of the event under the cursor.
func eventPanel(term *terminal) string {
	_, panel, _ := strings.Cut(term.screen(), " Event ")
	return panel
}
