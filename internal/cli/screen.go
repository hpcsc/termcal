package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/calendar/store"
	"github.com/hpcsc/termcal/internal/sample"
	"github.com/hpcsc/termcal/internal/settings"
	"github.com/hpcsc/termcal/internal/ui"
	"github.com/urfave/cli/v3"
)

func openScreen(ctx context.Context, cmd *cli.Command) error {
	if cmd.Args().Present() {
		return fmt.Errorf("termcal has no command %q. Run termcal --help to see the commands", cmd.Args().First())
	}
	if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
		return cli.ShowRootCommandHelp(cmd)
	}
	model, err := newScreen(ctx, cmd.Bool("sample"))
	if err != nil {
		return err
	}
	_, err = tea.NewProgram(model, tea.WithAltScreen(), tea.WithContext(ctx)).Run()
	if errors.Is(err, tea.ErrInterrupted) || ctx.Err() != nil {
		return nil
	}
	return err
}

func newScreen(ctx context.Context, sampleEvents bool) (*ui.Model, error) {
	if sampleEvents {
		return ui.New(ctx, sample.NewStore(time.Now()), sample.HiddenCalendars{}, "Sample events", time.Now), nil
	}
	events, err := openEventKit()
	if err != nil {
		return nil, err
	}
	directory, err := configDirectory()
	if err != nil {
		return nil, err
	}
	hidden := settings.NewHiddenCalendars(filepath.Join(directory, "hidden-calendars.json"))
	return ui.New(ctx, events, hidden, "macOS Calendar", time.Now), nil
}

func openEventKit() (calendar.Store, error) {
	if runtime.GOOS != "darwin" {
		return nil, errors.New("termcal reads the calendars of macOS, so it needs macOS. termcal --sample shows sample events")
	}
	directory, err := configDirectory()
	if err != nil {
		return nil, err
	}
	helper, err := store.InstallHelper(store.HelperFiles, directory)
	if err != nil {
		return nil, err
	}
	return store.NewEventKit(helper, time.Local), nil
}

func configDirectory() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "termcal"), nil
}
