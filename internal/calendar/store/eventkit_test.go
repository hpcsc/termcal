//go:build unit

package store_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/calendar/store"
	"github.com/stretchr/testify/require"
)

func TestEventKit(t *testing.T) {
	melbourne, err := time.LoadLocation("Australia/Melbourne")
	require.NoError(t, err)
	helperThatRuns := func(t *testing.T, script string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "helper")
		require.NoError(t, os.WriteFile(path, []byte("#!/bin/sh\n"+script), 0o700))
		return path
	}

	t.Run("calendars", func(t *testing.T) {
		t.Run("come in the order of their account and then of their name", func(t *testing.T) {
			helper := helperThatRuns(t, `[ "$1" = calendars ] && cat <<'JSON'
[
  {"id":"3","name":"Work","account":"Office","colour":"#8be9fd","readOnly":false},
  {"id":"2","name":"Holidays","account":"Office","colour":"#8fa8f0","readOnly":true},
  {"id":"1","name":"Personal","account":"Home","colour":"#50fa7b","readOnly":false}
]
JSON`)

			calendars, err := store.NewEventKit(helper, melbourne).Calendars(context.Background())

			require.NoError(t, err)
			require.Equal(t, []calendar.Calendar{
				{ID: "1", Name: "Personal", Account: "Home", Colour: "#50fa7b"},
				{ID: "2", Name: "Holidays", Account: "Office", Colour: "#8fa8f0", ReadOnly: true},
				{ID: "3", Name: "Work", Account: "Office", Colour: "#8be9fd"},
			}, calendars)
		})

		t.Run("a helper that fails gives its own message", func(t *testing.T) {
			helper := helperThatRuns(t, `echo "termcal has no access to your calendars." >&2; exit 1`)

			_, err := store.NewEventKit(helper, melbourne).Calendars(context.Background())

			require.EqualError(t, err, "list the calendars: termcal has no access to your calendars.")
		})

		t.Run("an answer that is not JSON is an error", func(t *testing.T) {
			helper := helperThatRuns(t, `echo "not json"`)

			_, err := store.NewEventKit(helper, melbourne).Calendars(context.Background())

			require.ErrorContains(t, err, "read the answer of the EventKit helper")
		})

		t.Run("a cancelled call stops the helper", func(t *testing.T) {
			helper := helperThatRuns(t, `exec sleep 60`)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, err := store.NewEventKit(helper, melbourne).Calendars(ctx)

			require.ErrorIs(t, err, context.Canceled)
		})
	})

	t.Run("events", func(t *testing.T) {
		first, err := calendar.ParseDay("2027-01-13")
		require.NoError(t, err)

		t.Run("asks for whole days in the time zone of the user", func(t *testing.T) {
			helper := helperThatRuns(t, `[ "$*" = "events 1799758800 1799931600" ] && echo '[]'`)

			events, err := store.NewEventKit(helper, melbourne).Events(context.Background(), first, first+1)

			require.NoError(t, err)
			require.Empty(t, events)
		})

		t.Run("have the time, the guests and the recurrence that the helper reports", func(t *testing.T) {
			helper := helperThatRuns(t, `cat <<'JSON'
[{"id":"a","calendar":"work","title":"Stand-up","start":1799793000,"end":1799793900,"allDay":false,"guests":6,
  "organizer":"Priya","organizedByMe":false,"series":"work|standup",
  "recurrence":{"frequency":"weekly","interval":1,"weekdays":[1,2,3,4,5]}}]
JSON`)

			events, err := store.NewEventKit(helper, melbourne).Events(context.Background(), first, first)

			require.NoError(t, err)
			require.Equal(t, []calendar.Event{{
				ID: "a", CalendarID: "work", Title: "Stand-up", Guests: 6, Organizer: "Priya",
				Start:  time.Date(2027, 1, 13, 9, 30, 0, 0, melbourne),
				End:    time.Date(2027, 1, 13, 9, 45, 0, 0, melbourne),
				Series: "work|standup", Repeats: "Every weekday",
			}}, events)
		})

		t.Run("have the meeting link from the URL, the location or the notes", func(t *testing.T) {
			for _, fields := range []string{
				`"url":"https://meet.google.com/abc","location":"https://meet.google.com/other"`,
				`"url":"https://example.com","location":"https://meet.google.com/abc"`,
				`"notes":"Join with Google Meet: https://meet.google.com/abc"`,
			} {
				helper := helperThatRuns(t, `echo '[{"id":"a","start":1799793000,"end":1799793900,`+fields+`}]'`)

				events, err := store.NewEventKit(helper, melbourne).Events(context.Background(), first, first)

				require.NoError(t, err)
				require.Equal(t, "https://meet.google.com/abc", events[0].Link)
			}
		})

		t.Run("tell which instances stay in Google after a delete", func(t *testing.T) {
			for id, want := range map[string]bool{
				"1802109600|1802109600|0652:abc_R20270207T180000@google.com":               true,
				"1802109600|1802109600|0652:abc_R20270208@google.com":                      true,
				"1802109600|1802106000|0652:abc_R20270207T180000@google.com/RID=821485800": true,
				"1802109600|1802109600|0652:abc@google.com":                                false,
				"1802109600|1802109600|0652:abc_R20270207T180000@example.com":              false,
			} {
				helper := helperThatRuns(t, `echo '[{"id":"`+id+`","start":1799793000,"end":1799793900,"series":"s"}]'`)

				events, err := store.NewEventKit(helper, melbourne).Events(context.Background(), first, first)

				require.NoError(t, err)
				require.Equal(t, want, events[0].StaysInGoogle, id)
			}
		})

		t.Run("tell how each kind of event repeats", func(t *testing.T) {
			for want, fields := range map[string]string{
				"":                `"series":""`,
				"Every Wednesday": `"series":"s","recurrence":{"frequency":"weekly","interval":1,"weekdays":[]}`,
				"A changed instance of a recurring event": `"series":"s"`,
			} {
				helper := helperThatRuns(t, `echo '[{"id":"a","start":1799793000,"end":1799793900,`+fields+`}]'`)

				events, err := store.NewEventKit(helper, melbourne).Events(context.Background(), first, first)

				require.NoError(t, err)
				require.Equal(t, want, events[0].Repeats)
			}
		})
	})

	t.Run("delete", func(t *testing.T) {
		events := []calendar.Event{{ID: "a", Title: "Stand-up"}, {ID: "b", Title: "Retro"}}

		t.Run("sends the ids and reports each event", func(t *testing.T) {
			helper := helperThatRuns(t, `[ "$1" = delete ] && [ "$(cat)" = '["a","b"]' ] || exit 1
echo '{"id":"a","problem":""}'
echo '{"id":"b","problem":"The calendar is locked."}'`)
			var deletions []calendar.Deletion

			err := store.NewEventKit(helper, melbourne).Delete(context.Background(), events,
				func(d calendar.Deletion) { deletions = append(deletions, d) })

			require.NoError(t, err)
			require.Equal(t, []calendar.Deletion{{Event: events[0]}, {Event: events[1], Problem: "The calendar is locked."}}, deletions)
		})

		t.Run("a helper that stops early is an error after the reports that it gave", func(t *testing.T) {
			helper := helperThatRuns(t, `echo '{"id":"a","problem":""}'; echo "stopped" >&2; exit 1`)
			var deletions []calendar.Deletion

			err := store.NewEventKit(helper, melbourne).Delete(context.Background(), events,
				func(d calendar.Deletion) { deletions = append(deletions, d) })

			require.EqualError(t, err, "delete the events: stopped")
			require.Equal(t, []calendar.Deletion{{Event: events[0]}}, deletions)
		})
	})
}
