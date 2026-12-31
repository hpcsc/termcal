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

// slowStore deletes one event, and then waits until the user stops it.
type slowStore struct {
	*store.Memory
}

func (s *slowStore) Delete(ctx context.Context, events []calendar.Event, report func(calendar.Deletion)) error {
	if err := s.Memory.Delete(ctx, events[:1], report); err != nil {
		return err
	}
	<-ctx.Done()
	return ctx.Err()
}

// notifyingStore remembers how the user deleted.
type notifyingStore struct {
	*store.Memory
	emails int
}

func (n *notifyingStore) DeleteAndNotify(ctx context.Context, events []calendar.Event, report func(calendar.Deletion)) error {
	n.emails += len(events)
	return n.Delete(ctx, events, report)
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

		t.Run("fills the row of an all-day event with the colour of its calendar", func(t *testing.T) {
			for _, c := range []struct{ name, colour, codes string }{
				{"black text on a light colour", "#f1fa8c", "30;48;2;241;250;140"},
				{"white text on a dark colour", "#3f51b5", "97;48;2;63;81;181"},
				{"black text on grey when the calendar has no colour", "", "30;48;5;246"},
			} {
				t.Run(c.name, func(t *testing.T) {
					cal := work()
					cal.Colour = c.colour

					term := openTerminal(t, store.NewMemory([]calendar.Calendar{cal}, []calendar.Event{allDay(cal, "Offsite", "2027-01-14")}))

					require.Equal(t, c.codes, term.colourCodes("Offsite"))
				})
			}
		})

		t.Run("shows the cursor on an all-day event", func(t *testing.T) {
			term := openTerminal(t, store.NewMemory(calendars, []calendar.Event{allDay(work(), "Offsite", "2027-01-13")}))

			require.Equal(t, "38;2;139;233;253;48;5;237", term.colourCodes("Offsite"))
		})

		t.Run("fills the row of a marked all-day event with the colour of the marks", func(t *testing.T) {
			term := openTerminal(t, store.NewMemory(calendars, []calendar.Event{allDay(work(), "Offsite", "2027-01-13")}))

			term.press("space", "l")

			require.Equal(t, "1;30;48;5;212", term.colourCodes("Offsite"))
			require.Contains(t, term.line("Offsite"), "✓ Offsite")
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

		t.Run("keeps the signs of an event out of the next day when the terminal is narrow", func(t *testing.T) {
			standUp := event(work(), "Sync", "2027-01-14 09:30")
			standUp.Link, standUp.Series = "https://acme.zoom.us/j/123", "s"

			term := openTerminalWith(t, store.NewMemory(calendars, []calendar.Event{standUp}), &hiddenCalendars{}, 60, 24)

			require.Regexp(t, `09:30│ +│`, term.line("09:30"))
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

	t.Run("meeting link", func(t *testing.T) {
		withLink := func() *store.Memory {
			review := event(work(), "Review", "2027-01-13 09:00")
			review.Link = "https://acme.zoom.us/j/123?pwd=secret"
			return store.NewMemory(calendars, []calendar.Event{review, event(work(), "Focus", "2027-01-13 11:00")})
		}

		t.Run("o opens the full link of the event under the cursor", func(t *testing.T) {
			term := openTerminal(t, withLink())
			term.shows("↗ acme.zoom.us/j/123. o opens it.")

			term.press("o").shows("Opened acme.zoom.us/j/123 in your browser.")

			require.Equal(t, []string{"https://acme.zoom.us/j/123?pwd=secret"}, term.opened)
		})

		t.Run("the week view marks the events that have one", func(t *testing.T) {
			term := openTerminal(t, withLink())

			require.Contains(t, term.line("09:00"), "09:00 ↗")
			require.NotContains(t, term.line("11:00"), "↗")
		})

		t.Run("the week view marks a recurring event that has one at 80 columns", func(t *testing.T) {
			standUp := event(work(), "Stand-up", "2027-01-13 09:30")
			standUp.Link, standUp.Series = "https://acme.zoom.us/j/123", "s"

			term := openTerminalWith(t, store.NewMemory(calendars, []calendar.Event{standUp}), &hiddenCalendars{}, 80, 24)

			require.Contains(t, term.line("09:30"), "09:30 ↗↻")
		})

		t.Run("the week view marks an all-day event that has one, also when its title is long", func(t *testing.T) {
			offsite := allDay(work(), "Offsite of the whole company", "2027-01-13")
			offsite.Link = "https://acme.zoom.us/j/123"

			term := openTerminal(t, store.NewMemory(calendars, []calendar.Event{offsite}))

			require.Regexp(t, `Offsite.*… ↗`, term.line("Offsite"))
		})

		t.Run("the day view marks the events that have one", func(t *testing.T) {
			term := openTerminal(t, withLink()).press("d")

			require.Contains(t, term.line("09:00–09:30"), "↗")
			require.NotContains(t, term.line("11:00–11:30"), "↗")
		})

		t.Run("o opens nothing when the event has none", func(t *testing.T) {
			term := openTerminal(t, withLink()).press("j")
			term.shows("No meeting link")

			term.press("o").shows("Focus has no meeting link that termcal knows.")

			require.Empty(t, term.opened)
		})

		t.Run("tells when the browser does not open", func(t *testing.T) {
			term := openTerminal(t, withLink())
			term.browserProblem = errors.New("no browser")

			term.press("o").shows("The browser did not open: no browser")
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

	t.Run("mark", func(t *testing.T) {
		busyDay := func() *store.Memory {
			ana := event(leave(), "Ana", "2027-01-13 00:00")
			ana.AllDay = true
			return store.NewMemory(calendars, []calendar.Event{ana, event(work(), "Review", "2027-01-13 09:00"),
				event(personal(), "Dentist", "2027-01-13 11:00"), event(work(), "Retro", "2027-01-14 09:00")})
		}

		t.Run("space marks one event, and takes the mark away", func(t *testing.T) {
			term := openTerminal(t, busyDay()).press("space")

			term.shows("1 marked", "✓")
			term.press("space").hides("1 marked", "✓")
		})

		t.Run("A marks the day without the read-only events, and then takes the marks away", func(t *testing.T) {
			term := openTerminal(t, busyDay()).press("A")

			term.shows("2 marked", "2 events marked on Wed 13 Jan. 1 read-only, not marked.")
			term.press("A").hides("2 marked")
		})

		t.Run("A does not mark the events of a hidden calendar", func(t *testing.T) {
			openTerminal(t, busyDay()).press("c", "space", "esc", "A").shows("1 marked")
		})

		t.Run("a read-only event gets no mark", func(t *testing.T) {
			term := openTerminal(t, busyDay()).press("k", "space")

			term.shows("Leave is read-only")
			term.hides("1 marked")
		})

		t.Run("marks stay in a different week, and u takes them all away", func(t *testing.T) {
			term := openTerminal(t, busyDay()).press("A", "]")

			term.shows("2 marked", "Dentist")
			term.press("u").shows("2 marks taken away", "No marked events")
		})
	})

	t.Run("mark the instances between two dates", func(t *testing.T) {
		series := func() *store.Memory {
			return store.NewMemory(calendars, append(weekdays(work(), "Stand-up", "2026-12-01", "2027-06-30"),
				event(work(), "Review", "2027-01-19 11:00"), event(work(), "Lunch", "2027-01-14 12:00")))
		}

		t.Run("typed dates mark only the instances of that event from the first to the last date", func(t *testing.T) {
			term := openTerminal(t, series()).press("R")
			term.shows("Mark instances", "Every weekday", "2027-01-13", "2027-02-09", "20 instances")

			term.press(strings.Split("20270118", "")...).press("tab").press(strings.Split("20270129", "")...)
			term.shows("2027-01-18", "2027-01-29", "10 instances", "Mon 18 Jan", "Fri 29 Jan")
			term.press("enter").shows("10 marked", "10 instances of Stand-up marked, Mon 18 Jan to Fri 29 Jan.", "10 × Stand-up")
		})

		t.Run("the arrows and the brackets move a date by a day and by a week", func(t *testing.T) {
			openTerminal(t, series()).press("R", "up", "]", "tab", "down", "[").shows("2027-01-21", "2027-02-01")
		})

		t.Run("a long list tells how many more there are", func(t *testing.T) {
			openTerminal(t, series()).press("R", "tab", "]").shows("25 instances", "and 5 more, the last on Tue 16 Feb 2027")
		})

		for name, c := range map[string]struct {
			typed, problem string
		}{
			"a date that does not exist":   {"20270230", "2027-02-30 is not a date."},
			"a first date after the last":  {"20280101", "The first date is after the last date."},
			"dates that are too far apart": {"20200101", "The dates are more than two years apart."},
		} {
			t.Run(name+" marks nothing", func(t *testing.T) {
				term := openTerminal(t, series()).press("R").press(strings.Split(c.typed, "")...)

				term.shows(c.problem)
				term.press("enter").shows("Mark instances")
				term.press("esc").shows("No marked events")
			})
		}

		t.Run("a one-time event has no instances", func(t *testing.T) {
			openTerminal(t, series()).press("l", "j", "R").shows("Lunch is not a recurring event.")
		})
	})

	t.Run("delete", func(t *testing.T) {
		series := func() *store.Memory {
			return store.NewMemory(calendars, append(weekdays(work(), "Stand-up", "2027-01-11", "2027-01-22"),
				event(personal(), "Dentist", "2027-01-13 11:00")))
		}
		left := func(t *testing.T, memory *store.Memory) []string {
			t.Helper()
			first, _ := calendar.ParseDay("2027-01-01")
			events, err := memory.Events(context.Background(), first, first+60)
			require.NoError(t, err)
			var ids []string
			for _, e := range events {
				ids = append(ids, e.Title+" "+e.FirstDay().Format("2"))
			}
			return ids
		}

		t.Run("y deletes the marked events and no others", func(t *testing.T) {
			memory := series()
			term := openTerminal(t, memory).press("l", "space", "l", "space", "x")
			term.shows("Delete 2 events?", "Thu 14 Jan 2027", "Fri 15 Jan 2027", "2 of these repeat. All other instances stay.")

			term.press("y").shows("2 events deleted.")

			term.shows("No marked events")
			require.Equal(t, []string{"Stand-up 11", "Stand-up 12", "Stand-up 13", "Dentist 13", "Stand-up 18",
				"Stand-up 19", "Stand-up 20", "Stand-up 21", "Stand-up 22"}, left(t, memory))
		})

		t.Run("no other key deletes", func(t *testing.T) {
			memory := series()
			before := left(t, memory)
			term := openTerminal(t, memory).press("A", "x", "enter", "d", "x", "Y")

			term.shows("Delete 2 events?")
			term.press("esc").shows("Nothing deleted. The marks stay.", "2 marked")
			require.Equal(t, before, left(t, memory))
		})

		t.Run("space in the list keeps that event", func(t *testing.T) {
			memory := series()

			openTerminal(t, memory).press("A", "x", "j", "space", "y")

			require.Contains(t, left(t, memory), "Dentist 13")
			require.NotContains(t, left(t, memory), "Stand-up 13")
		})

		t.Run("the list warns about guests", func(t *testing.T) {
			review := event(work(), "Review", "2027-01-13 09:00")
			review.Guests = 4

			openTerminalWith(t, store.NewMemory(calendars, []calendar.Event{review}), &hiddenCalendars{}, 80, 24).press("space", "x").
				shows("Delete 1 event?", "1 of these have guests. The calendar service can notify them.", "There is no undo")
		})

		t.Run("the list warns about events that stay in Google, and marks them", func(t *testing.T) {
			dropOff, dentist := event(work(), "Drop-off", "2027-01-13 07:40"), event(work(), "Dentist", "2027-01-13 11:00")
			dropOff.Series, dropOff.StaysInGoogle = "s", true

			term := openTerminalWith(t, store.NewMemory(calendars, []calendar.Event{dropOff, dentist}), &hiddenCalendars{}, 80, 24).press("A", "x")

			term.shows("! 1 of these stay in Google. Delete them in Google Calendar.")
			require.Contains(t, term.line("Wed 13 Jan 2027  07:40"), "↻!")
			require.NotContains(t, term.line("Wed 13 Jan 2027  11:00"), "!")
		})

		t.Run("the list has no warning about Google when each delete gets there", func(t *testing.T) {
			openTerminal(t, series()).press("space", "x").hides("Google")
		})

		t.Run("the guests get an email only after the user selects it", func(t *testing.T) {
			review, retro := event(work(), "Review", "2027-01-13 09:00"), event(work(), "Retro", "2027-01-13 10:00")
			review.Guests, retro.Guests = 4, 2
			notifying := &notifyingStore{Memory: store.NewMemory(calendars, []calendar.Event{review, retro})}
			term := openTerminalWith(t, notifying, &hiddenCalendars{}, 80, 24).press("space", "x")

			term.shows("1 of these have guests. They get no email.", "e email", "esc go back")
			term.press("y").shows("1 event deleted.")
			require.Zero(t, notifying.emails)

			term.press("space", "x", "e").shows("Google sends them an email.")
			term.press("y").shows("1 event deleted.")
			require.Equal(t, 1, notifying.emails)
		})

		t.Run("e does nothing when the store cannot choose", func(t *testing.T) {
			review := event(work(), "Review", "2027-01-13 09:00")
			review.Guests = 4

			term := openTerminal(t, store.NewMemory(calendars, []calendar.Event{review})).press("space", "x", "e")

			term.shows("The calendar service can notify them.")
			term.hides("e email")
		})

		t.Run("an event that fails keeps its mark, and x tries again", func(t *testing.T) {
			memory := series().Refuse("Dentist@2027-01-13 11:00", "The calendar is locked.")
			term := openTerminal(t, memory).press("A", "x", "y")

			term.shows("1 event deleted, 1 failed", "Dentist", "The calendar is locked.", "1 marked")
			term.press("x", "y").shows("1 event deleted.")
			require.NotContains(t, left(t, memory), "Dentist 13")
		})

		t.Run("esc stops the delete, and keeps the events that are left", func(t *testing.T) {
			memory := &slowStore{Memory: series()}
			term := openTerminal(t, memory).press("A", "x")

			first := term.start("y")
			next := term.receive(first)
			term.shows("1 of 2")
			term.start("esc")
			term.run(next)

			term.shows("1 event deleted, then you stopped the delete.", "1 marked")
			require.Contains(t, left(t, memory.Memory), "Dentist 13")
		})

		t.Run("a read from before the delete does not bring the events back", func(t *testing.T) {
			term := openTerminal(t, series())
			before := term.start("r")()

			term.press("j", "space", "x", "y")
			term.send(before)

			term.hides("Dentist")
		})

		t.Run("a mark goes away when its event is not in the calendar anymore", func(t *testing.T) {
			memory := series()
			term := openTerminal(t, memory).press("j", "space")
			term.shows("1 marked")
			dentist := event(personal(), "Dentist", "2027-01-13 11:00")
			require.NoError(t, memory.Delete(context.Background(), []calendar.Event{dentist}, func(calendar.Deletion) {}))

			term.press("r").shows("No marked events")
		})

		t.Run("x without marks tells how to mark", func(t *testing.T) {
			openTerminal(t, series()).press("x").shows("Mark an event first.")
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

		t.Run("the last line has room for all keys at 120 columns", func(t *testing.T) {
			term := openTerminal(t, store.NewMemory(calendars, nil))

			term.shows("space mark", "o link", "[ ] week", "d day view")
			term.press("d").shows("w week view")
		})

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
