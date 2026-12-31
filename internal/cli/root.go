package cli

import (
	"context"
	"fmt"
	"os"

	"github.com/fatih/color"
	"github.com/hpcsc/termcal/internal/cli/version"
	"github.com/urfave/cli/v3"
)

const releaseRepository = "hpcsc/termcal"

func Run(ctx context.Context) int {
	command := newCommand()
	if err := command.Run(ctx, os.Args); err != nil {
		color.Red(err.Error())
		return 1
	}

	return 0
}

func newCommand() *cli.Command {
	google := productionGoogle()
	return &cli.Command{
		Name:                  "termcal",
		Version:               version.Current(),
		Usage:                 "show your calendars by day and by week, and delete many events in one step",
		EnableShellCompletion: true,
		Flags: []cli.Flag{
			&cli.BoolFlag{Name: "sample", Usage: "show sample events in place of your calendars"},
		},
		Action: openScreen,
		Commands: []*cli.Command{
			newCalendarsCommand(openEventKit),
			google.loginCommand(),
			google.logoutCommand(),
			newVersionCommand(),
			newUpdateCommand(),
		},
	}
}

func newVersionCommand() *cli.Command {
	return &cli.Command{
		Name:  "version",
		Usage: "print the tag termcal was built from, or its commit when it has no tag",
		Action: func(_ context.Context, cmd *cli.Command) error {
			_, err := fmt.Fprintln(cmd.Root().Writer, version.Current())
			return err
		},
	}
}
