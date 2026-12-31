//go:build unit

package calendar_test

import (
	"testing"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/stretchr/testify/require"
)

func TestDay(t *testing.T) {
	day := func(t *testing.T, text string) calendar.Day {
		t.Helper()
		d, err := calendar.ParseDay(text)
		require.NoError(t, err)
		return d
	}

	t.Run("parse", func(t *testing.T) {
		t.Run("the text of a day gives the same day", func(t *testing.T) {
			require.Equal(t, "2027-01-13", day(t, "2027-01-13").String())
		})

		t.Run("a date that does not exist is an error", func(t *testing.T) {
			_, err := calendar.ParseDay("2027-02-30")

			require.Error(t, err)
		})
	})

	t.Run("day of a time", func(t *testing.T) {
		t.Run("is the date in the time zone of the time, not in UTC", func(t *testing.T) {
			melbourne := time.FixedZone("Melbourne", 11*60*60)

			require.Equal(t, "2027-01-14", calendar.DayOf(time.Date(2027, 1, 14, 0, 30, 0, 0, melbourne)).String())
		})
	})

	t.Run("monday", func(t *testing.T) {
		t.Run("is the first day of the week for each day of the week", func(t *testing.T) {
			for _, text := range []string{"2027-01-11", "2027-01-13", "2027-01-17"} {
				require.Equal(t, "2027-01-11", day(t, text).Monday().String(), text)
			}
		})
	})

	t.Run("start", func(t *testing.T) {
		t.Run("is midnight also on the day when the clocks change", func(t *testing.T) {
			melbourne, err := time.LoadLocation("Australia/Melbourne")
			require.NoError(t, err)

			start := day(t, "2026-10-04").StartIn(melbourne)
			next := day(t, "2026-10-05").StartIn(melbourne)

			require.Equal(t, "00:00", start.Format("15:04"))
			require.Equal(t, 23*time.Hour, next.Sub(start))
		})
	})
}
