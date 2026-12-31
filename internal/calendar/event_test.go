//go:build unit

package calendar_test

import (
	"slices"
	"testing"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/stretchr/testify/require"
)

func TestEvent(t *testing.T) {
	at := func(day, hour, minute int) time.Time { return time.Date(2027, 1, day, hour, minute, 0, 0, time.UTC) }
	days := func(e calendar.Event) []int {
		var on []int
		for d := 10; d <= 20; d++ {
			if e.IsOn(calendar.DayOf(at(d, 0, 0))) {
				on = append(on, d)
			}
		}
		return on
	}

	t.Run("is on", func(t *testing.T) {
		t.Run("each day of an event of three days", func(t *testing.T) {
			require.Equal(t, []int{13, 14, 15}, days(calendar.Event{Start: at(13, 0, 0), End: at(15, 23, 59), AllDay: true}))
		})

		t.Run("only its first day when it ends at midnight", func(t *testing.T) {
			require.Equal(t, []int{13}, days(calendar.Event{Start: at(13, 22, 0), End: at(14, 0, 0)}))
		})

		t.Run("both days when it goes past midnight", func(t *testing.T) {
			require.Equal(t, []int{13, 14}, days(calendar.Event{Start: at(13, 22, 0), End: at(14, 1, 0)}))
		})

		t.Run("its day when it has no length", func(t *testing.T) {
			require.Equal(t, []int{13}, days(calendar.Event{Start: at(13, 9, 0), End: at(13, 9, 0)}))
		})
	})

	t.Run("compare", func(t *testing.T) {
		t.Run("puts events of all day first, then the events by time and title", func(t *testing.T) {
			events := []calendar.Event{
				{Title: "Retro", Start: at(13, 9, 0)},
				{Title: "Demo", Start: at(13, 9, 0)},
				{Title: "Handover", Start: at(13, 0, 0)},
				{Title: "Leave", Start: at(13, 0, 0), AllDay: true},
			}

			slices.SortFunc(events, calendar.Event.Compare)

			var titles []string
			for _, e := range events {
				titles = append(titles, e.Title)
			}
			require.Equal(t, []string{"Leave", "Handover", "Demo", "Retro"}, titles)
		})
	})
}
