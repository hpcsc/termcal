package store

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/google"
	"golang.org/x/sync/errgroup"
)

// Google limits the requests of one user in a short time.
const requestsTogether = 6

var _ calendar.GuestNotifier = (*googleCalendars)(nil)

type googleCalendars struct {
	accounts []*google.API
	zone     *time.Location
}

// NewGoogleCalendars reads and changes the calendars of all accounts through the Google Calendar API.
func NewGoogleCalendars(accounts []*google.API, zone *time.Location) calendar.GuestNotifier {
	return &googleCalendars{accounts: accounts, zone: zone}
}

func (g *googleCalendars) Calendars(ctx context.Context) ([]calendar.Calendar, error) {
	var calendars []calendar.Calendar
	for _, account := range g.accounts {
		entries, err := account.Calendars(ctx)
		if err != nil {
			return nil, fmt.Errorf("list the calendars: %w", err)
		}
		for _, entry := range entries {
			calendars = append(calendars, g.calendar(account, entry))
		}
	}
	slices.SortFunc(calendars, calendar.Calendar.Compare)
	return calendars, nil
}

func (g *googleCalendars) Events(ctx context.Context, first, last calendar.Day) ([]calendar.Event, error) {
	work, workCtx := errgroup.WithContext(ctx)
	work.SetLimit(requestsTogether)
	var readers []*googleReader
	for _, account := range g.accounts {
		entries, err := account.Calendars(ctx)
		if err != nil {
			return nil, fmt.Errorf("read the events: %w", err)
		}
		for _, entry := range entries {
			r := &googleReader{account: account, entry: entry, calendar: g.calendar(account, entry), zone: g.zone, first: first, last: last}
			readers = append(readers, r)
			work.Go(func() error { return r.readEvents(workCtx) })
			work.Go(func() error { return r.readRules(workCtx) })
		}
	}
	if err := work.Wait(); err != nil {
		return nil, fmt.Errorf("read the events: %w", err)
	}
	var events []calendar.Event
	for _, r := range readers {
		events = append(events, r.result()...)
	}
	slices.SortFunc(events, calendar.Event.Compare)
	return events, nil
}

func (g *googleCalendars) Delete(ctx context.Context, events []calendar.Event, report func(calendar.Deletion)) error {
	return g.delete(ctx, events, false, report)
}

func (g *googleCalendars) DeleteAndNotify(ctx context.Context, events []calendar.Event, report func(calendar.Deletion)) error {
	return g.delete(ctx, events, true, report)
}

func (g *googleCalendars) delete(ctx context.Context, events []calendar.Event, notify bool, report func(calendar.Deletion)) error {
	for _, event := range events {
		err := g.deleteOne(ctx, event, notify)
		switch {
		case ctx.Err() != nil:
			return fmt.Errorf("delete the events: %w", ctx.Err())
		case errors.Is(err, google.ErrGone):
			report(calendar.Deletion{Event: event, Problem: "The event is not in the calendar now."})
		case err != nil:
			report(calendar.Deletion{Event: event, Problem: err.Error()})
		default:
			report(calendar.Deletion{Event: event})
		}
	}
	return nil
}

func (g *googleCalendars) deleteOne(ctx context.Context, event calendar.Event, notify bool) error {
	parts := strings.Split(event.ID, "|")
	if len(parts) != 3 {
		return google.ErrGone
	}
	for _, account := range g.accounts {
		if account.Email() == parts[0] {
			return account.Delete(ctx, parts[1], parts[2], notify)
		}
	}
	return google.ErrGone
}

func (g *googleCalendars) calendar(account *google.API, entry google.Calendar) calendar.Calendar {
	name := entry.SummaryOverride
	if name == "" {
		name = entry.Summary
	}
	return calendar.Calendar{
		ID:       account.Email() + "|" + entry.ID,
		Name:     name,
		Account:  account.Email(),
		Colour:   entry.BackgroundColor,
		ReadOnly: !slices.Contains([]string{"owner", "writer", "writerWithoutPrivateAccess"}, entry.AccessRole),
	}
}
