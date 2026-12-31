package store

import (
	"bytes"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"slices"
	"strings"

	"github.com/hpcsc/termcal/internal/calendar"
)

var _ calendar.Store = (*eventKit)(nil)

type eventKit struct {
	helper string
}

// NewEventKit reads the calendars of the macOS Calendar app through the program at helper.
func NewEventKit(helper string) calendar.Store {
	return &eventKit{helper: helper}
}

func (e *eventKit) Calendars(ctx context.Context) ([]calendar.Calendar, error) {
	var records []struct {
		ID       string `json:"id"`
		Name     string `json:"name"`
		Account  string `json:"account"`
		Colour   string `json:"colour"`
		ReadOnly bool   `json:"readOnly"`
	}
	if err := e.ask(ctx, &records, "calendars"); err != nil {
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

func (e *eventKit) ask(ctx context.Context, answer any, arguments ...string) error {
	var stdout, stderr bytes.Buffer
	command := exec.CommandContext(ctx, e.helper, arguments...)
	command.Stdout, command.Stderr = &stdout, &stderr
	if err := command.Run(); err != nil {
		if ctx.Err() != nil {
			return ctx.Err()
		}
		if message := strings.TrimSpace(stderr.String()); message != "" {
			return errors.New(message)
		}
		return err
	}
	if err := json.Unmarshal(stdout.Bytes(), answer); err != nil {
		return fmt.Errorf("read the answer of the EventKit helper: %w", err)
	}
	return nil
}
