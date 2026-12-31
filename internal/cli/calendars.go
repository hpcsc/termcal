package cli

import (
	"context"
	"fmt"
	"text/tabwriter"

	"github.com/urfave/cli/v3"
)

func newCalendarsCommand(open func(context.Context, *cli.Command) (source, error)) *cli.Command {
	return &cli.Command{
		Name:  "calendars",
		Usage: "list the calendars, and show which ones are read-only",
		Action: func(ctx context.Context, cmd *cli.Command) error {
			from, err := open(ctx, cmd)
			if err != nil {
				return err
			}
			list, err := from.store.Calendars(ctx)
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
