package calendar

import "time"

// Day is a date with no time zone, as the number of days since 1970-01-01.
type Day int

func DayOf(t time.Time) Day {
	year, month, day := t.Date()
	return Day(time.Date(year, month, day, 0, 0, 0, 0, time.UTC).Unix() / 86400)
}

func ParseDay(text string) (Day, error) {
	t, err := time.Parse(time.DateOnly, text)
	if err != nil {
		return 0, err
	}
	return DayOf(t), nil
}

// StartIn is the first moment of the day in a time zone.
func (d Day) StartIn(zone *time.Location) time.Time {
	year, month, day := d.utc().Date()
	return time.Date(year, month, day, 0, 0, 0, 0, zone)
}

func (d Day) Monday() Day {
	return d - Day((d.utc().Weekday()+6)%7)
}

func (d Day) Format(layout string) string {
	return d.utc().Format(layout)
}

func (d Day) String() string {
	return d.Format(time.DateOnly)
}

func (d Day) utc() time.Time {
	return time.Unix(int64(d)*86400, 0).UTC()
}
