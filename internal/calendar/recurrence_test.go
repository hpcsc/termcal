//go:build unit

package calendar_test

import (
	"testing"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/stretchr/testify/require"
)

func TestRecurrence(t *testing.T) {
	t.Run("text", func(t *testing.T) {
		for want, recurrence := range map[string]calendar.Recurrence{
			"Every weekday":                     {Unit: "week", Interval: 1, Weekdays: []time.Weekday{5, 1, 4, 2, 3}},
			"Every Monday":                      {Unit: "week", Interval: 1, Weekdays: []time.Weekday{1}},
			"Every Tuesday and Thursday":        {Unit: "week", Interval: 1, Weekdays: []time.Weekday{4, 2}},
			"Every Monday, Saturday and Sunday": {Unit: "week", Interval: 1, Weekdays: []time.Weekday{0, 1, 6}},
			"Every second week on Friday":       {Unit: "week", Interval: 2, Weekdays: []time.Weekday{5}},
			"Every 4 weeks on Thursday":         {Unit: "week", Interval: 4, Weekdays: []time.Weekday{4}},
			"Every day":                         {Unit: "day", Interval: 1},
			"Every 3 days":                      {Unit: "day", Interval: 3},
			"Every month":                       {Unit: "month", Interval: 1, Weekdays: []time.Weekday{1}},
			"Every year":                        {Unit: "year", Interval: 1},
		} {
			t.Run(want, func(t *testing.T) {
				require.Equal(t, want, recurrence.String())
			})
		}
	})
}
