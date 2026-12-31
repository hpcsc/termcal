package sample

// HiddenCalendars forgets the hidden calendars when termcal stops.
type HiddenCalendars struct{}

func (HiddenCalendars) Load() ([]string, error) { return nil, nil }

func (HiddenCalendars) Save([]string) error { return nil }
