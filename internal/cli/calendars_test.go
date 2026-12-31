//go:build unit

package cli

import (
	"bytes"
	"context"
	"errors"
	"testing"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/calendar/store"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestCalendarsCommand(t *testing.T) {
	run := func(t *testing.T, open func(context.Context, *cli.Command) (source, error)) (string, error) {
		t.Helper()
		var out bytes.Buffer
		command := newCalendarsCommand(open)
		command.Writer = &out
		err := command.Run(context.Background(), []string{"calendars"})
		return out.String(), err
	}

	t.Run("shows which calendars are read-only", func(t *testing.T) {
		out, err := run(t, func(context.Context, *cli.Command) (source, error) {
			return source{store: store.NewMemory([]calendar.Calendar{
				{Name: "Personal", Account: "Home"},
				{Name: "Holidays", Account: "Office", ReadOnly: true},
			}, nil)}, nil
		})

		require.NoError(t, err)
		require.Equal(t, "ACCOUNT  CALENDAR  ACCESS\n"+
			"Home     Personal  can delete\n"+
			"Office   Holidays  read-only\n", out)
	})

	t.Run("a store that does not open is an error", func(t *testing.T) {
		_, err := run(t, func(context.Context, *cli.Command) (source, error) { return source{}, errors.New("no helper") })

		require.EqualError(t, err, "no helper")
	})
}
