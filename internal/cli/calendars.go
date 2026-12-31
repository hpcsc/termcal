package cli

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"text/tabwriter"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/calendar/store"
	"github.com/urfave/cli/v3"
)

func newCalendarsCommand(open func() (calendar.Store, error)) *cli.Command {
	return &cli.Command{
		Name:  "calendars",
		Usage: "list the calendars of the macOS Calendar app",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			calendars, err := open()
			if err != nil {
				return err
			}
			list, err := calendars.Calendars(ctx)
			if err != nil {
				return err
			}
			out := tabwriter.NewWriter(cmd.Root().Writer, 0, 0, 2, ' ', 0)
			fmt.Fprintln(out, "ACCOUNT\tCALENDAR\tACCESS")
			for _, c := range list {
				access := "can delete"
				if c.ReadOnly {
					access = "read-only"
				}
				fmt.Fprintf(out, "%s\t%s\t%s\n", c.Account, c.Name, access)
			}
			return out.Flush()
		},
	}
}

func openEventKit() (calendar.Store, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return nil, err
	}
	helper, err := store.InstallHelper(store.HelperFiles, filepath.Join(config, "termcal"))
	if err != nil {
		return nil, err
	}
	return store.NewEventKit(helper, time.Local), nil
}
