//go:build unit

package store_test

import (
	"context"
	"os"
	"path/filepath"
	"testing"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/calendar/store"
	"github.com/stretchr/testify/require"
)

func TestEventKit(t *testing.T) {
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

			calendars, err := store.NewEventKit(helper).Calendars(context.Background())

			require.NoError(t, err)
			require.Equal(t, []calendar.Calendar{
				{ID: "1", Name: "Personal", Account: "Home", Colour: "#50fa7b"},
				{ID: "2", Name: "Holidays", Account: "Office", Colour: "#8fa8f0", ReadOnly: true},
				{ID: "3", Name: "Work", Account: "Office", Colour: "#8be9fd"},
			}, calendars)
		})

		t.Run("a helper that fails gives its own message", func(t *testing.T) {
			helper := helperThatRuns(t, `echo "termcal has no access to your calendars." >&2; exit 1`)

			_, err := store.NewEventKit(helper).Calendars(context.Background())

			require.EqualError(t, err, "list the calendars: termcal has no access to your calendars.")
		})

		t.Run("an answer that is not JSON is an error", func(t *testing.T) {
			helper := helperThatRuns(t, `echo "not json"`)

			_, err := store.NewEventKit(helper).Calendars(context.Background())

			require.ErrorContains(t, err, "read the answer of the EventKit helper")
		})

		t.Run("a cancelled call stops the helper", func(t *testing.T) {
			helper := helperThatRuns(t, `exec sleep 60`)
			ctx, cancel := context.WithCancel(context.Background())
			cancel()

			_, err := store.NewEventKit(helper).Calendars(ctx)

			require.ErrorIs(t, err, context.Canceled)
		})
	})
}
