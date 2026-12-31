package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/hpcsc/termcal/internal/ui"
	"github.com/urfave/cli/v3"
)

func openScreen(open func(context.Context, *cli.Command) (source, error)) cli.ActionFunc {
	return func(ctx context.Context, cmd *cli.Command) error {
		if cmd.Args().Present() {
			return fmt.Errorf("termcal has no command %q. Run termcal --help to see the commands", cmd.Args().First())
		}
		if !isTerminal(os.Stdin) || !isTerminal(os.Stdout) {
			return cli.ShowRootCommandHelp(cmd)
		}
		from, err := open(ctx, cmd)
		if err != nil {
			return err
		}
		model := ui.New(ctx, from.store, from.hidden, from.label, time.Now, openBrowser)
		_, err = tea.NewProgram(model, tea.WithAltScreen(), tea.WithContext(ctx)).Run()
		if errors.Is(err, tea.ErrInterrupted) || ctx.Err() != nil {
			return nil
		}
		return err
	}
}

func configDirectory() (string, error) {
	config, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(config, "termcal"), nil
}
