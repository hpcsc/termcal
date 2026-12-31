package store

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
)

var _ calendar.Store = (*eventKit)(nil)

type eventKit struct {
	helper string
	zone   *time.Location
}

// NewEventKit reads and changes the calendars of the macOS Calendar app through the program at helper.
func NewEventKit(helper string, zone *time.Location) calendar.Store {
	return &eventKit{helper: helper, zone: zone}
}

func (e *eventKit) Calendars(ctx context.Context) ([]calendar.Calendar, error) {
	var records []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Account  string `json:"account"`
		Colour   string `json:"colour"`
		ReadOnly bool   `json:"readOnly"`
	}
	if err := e.ask(ctx, nil, e.decode(&records), "calendars"); err != nil {
		return nil, fmt.Errorf("list the calendars: %w", err)
	}
	calendars := make([]calendar.Calendar, 0, len(records))
	for _, r := range records {
		calendars = append(calendars, calendar.Calendar(r))
	}
	slices.SortFunc(calendars, func(a, b calendar.Calendar) int {
		return cmp.Or(cmp.Compare(a.Account, b.Account), cmp.Compare(a.Name, b.Name), cmp.Compare(a.ID, b.ID))
	})
	return calendars, nil
}

func (e *eventKit) Events(ctx context.Context, first, last calendar.Day) ([]calendar.Event, error) {
	var records []eventRecord
	from, to := first.StartIn(e.zone).Unix(), (last + 1).StartIn(e.zone).Unix()
	err := e.ask(ctx, nil, e.decode(&records), "events", strconv.FormatInt(from, 10), strconv.FormatInt(to, 10))
	if err != nil {
		return nil, fmt.Errorf("read the events: %w", err)
	}
	events := make([]calendar.Event, 0, len(records))
	for _, r := range records {
		events = append(events, r.event(e.zone))
	}
	slices.SortFunc(events, calendar.Event.Compare)
	return events, nil
}

func (e *eventKit) Delete(ctx context.Context, events []calendar.Event, report func(calendar.Deletion)) error {
	ids := make([]string, len(events))
	byID := make(map[string]calendar.Event, len(events))
	for i, event := range events {
		ids[i], byID[event.ID] = event.ID, event
	}
	input, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	reports := func(answer *json.Decoder) error {
		for {
			var record struct {
				ID      string `json:"id"`
				Problem string `json:"problem"`
			}
			if err := answer.Decode(&record); errors.Is(err, io.EOF) {
				return nil
			} else if err != nil {
				return err
			}
			report(calendar.Deletion{Event: byID[record.ID], Problem: record.Problem})
		}
	}
	if err := e.ask(ctx, input, reports, "delete"); err != nil {
		return fmt.Errorf("delete the events: %w", err)
	}
	return nil
}

func (e *eventKit) decode(answer any) func(*json.Decoder) error {
	return func(d *json.Decoder) error { return d.Decode(answer) }
}

func (e *eventKit) ask(ctx context.Context, input []byte, read func(*json.Decoder) error, arguments ...string) error {
	var stderr bytes.Buffer
	command := exec.CommandContext(ctx, e.helper, arguments...)
	command.Stdin, command.Stderr = bytes.NewReader(input), &stderr
	stdout, err := command.StdoutPipe()
	if err != nil {
		return err
	}
	if err := command.Start(); err != nil {
		return err
	}
	readErr := read(json.NewDecoder(stdout))
	_, _ = io.Copy(io.Discard, stdout)
	if err := command.Wait(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return errors.New(message)
		}
		return err
	}
	if readErr != nil {
		return fmt.Errorf("read the answer of the EventKit helper: %w", readErr)
	}
	return nil
}
