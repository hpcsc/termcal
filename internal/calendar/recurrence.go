package calendar

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

type Recurrence struct {
	// Unit is day, week, month or year.
	Unit     string
	Interval int
	Weekdays []time.Weekday
}

func (r Recurrence) String() string {
	days := r.sortedWeekdays()
	if r.Unit == "week" && r.Interval <= 1 && len(days) > 0 {
		if slices.Equal(days, []time.Weekday{time.Monday, time.Tuesday, time.Wednesday, time.Thursday, time.Friday}) {
			return "Every weekday"
		}
		return "Every " + r.list(days)
	}
	text := "Every " + r.Unit
	switch {
	case r.Interval == 2:
		text = "Every second " + r.Unit
	case r.Interval > 2:
		text = fmt.Sprintf("Every %d %ss", r.Interval, r.Unit)
	}
	if r.Unit == "week" && len(days) > 0 {
		text += " on " + r.list(days)
	}
	return text
}

func (r Recurrence) sortedWeekdays() []time.Weekday {
	days := slices.Clone(r.Weekdays)
	slices.SortFunc(days, func(a, b time.Weekday) int { return int((a+6)%7) - int((b+6)%7) })
	return slices.Compact(days)
}

func (r Recurrence) list(days []time.Weekday) string {
	names := make([]string, len(days))
	for i, d := range days {
		names[i] = d.String()
	}
	if len(names) == 1 {
		return names[0]
	}
	last := len(names) - 1
	return strings.Join(names[:last], ", ") + " and " + names[last]
}
