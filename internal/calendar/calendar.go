package calendar

import "cmp"

type Calendar struct {
	ID       string
	Name     string
	Account  string
	Colour   string
	ReadOnly bool
}

// Compare puts the calendars of one account together.
func (c Calendar) Compare(other Calendar) int {
	return cmp.Or(cmp.Compare(c.Account, other.Account), cmp.Compare(c.Name, other.Name), cmp.Compare(c.ID, other.ID))
}
