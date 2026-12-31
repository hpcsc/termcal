package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"time"

	"github.com/hpcsc/termcal/internal/google"
	"github.com/hpcsc/termcal/internal/secret"
	"github.com/urfave/cli/v3"
)

const (
	signInTime = 5 * time.Minute
	googleHelp = "https://github.com/hpcsc/termcal/blob/main/docs/google.md"
)

// googleSetup is what the commands for Google need. The tests replace Google, the browser and the Keychain.
type googleSetup struct {
	servers     google.Servers
	openBrowser func(address string) error
	accounts    func() (*google.Accounts, error)
}

func productionGoogle() googleSetup {
	return googleSetup{servers: google.Production(), openBrowser: openBrowser, accounts: googleAccounts}
}

func (g googleSetup) loginCommand() *cli.Command {
	return &cli.Command{
		Name:  "login",
		Usage: "sign in to a Google account, for termcal --source google",
		Flags: []cli.Flag{
			&cli.StringFlag{Name: "client-file", Usage: "the JSON file of your OAuth client. termcal needs it only for the first account", TakesFile: true},
		},
		Action: g.login,
	}
}

func (g googleSetup) logoutCommand() *cli.Command {
	return &cli.Command{
		Name:      "logout",
		Usage:     "remove the sign-in of a Google account from this machine",
		ArgsUsage: "<email>",
		Action:    asOneArgumentAction(g.logout, "termcal logout needs the email address of the account"),
	}
}

func (g googleSetup) login(ctx context.Context, cmd *cli.Command) error {
	accounts, err := g.accounts()
	if err != nil {
		return err
	}
	client, err := g.client(accounts, cmd.String("client-file"))
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(ctx, signInTime)
	defer cancel()
	account, err := google.NewSignIn(g.servers, func(address string) error {
		fmt.Fprintf(cmd.Root().ErrWriter, "Sign in with your browser. If it does not open, go to this address:\n\n%s\n\n", address)
		if err := g.openBrowser(address); err != nil {
			fmt.Fprintf(cmd.Root().ErrWriter, "The browser did not open: %s\n", err)
		}
		return nil
	}).Run(ctx, client)
	if err != nil {
		return err
	}
	if err := accounts.Put(account); err != nil {
		return err
	}
	_, err = fmt.Fprintf(cmd.Root().Writer, "Signed in as %s. Run termcal --source google to see its calendars.\n", account.Email)
	return err
}

// client takes the OAuth client of an earlier sign-in when the user gives no file.
func (g googleSetup) client(accounts *google.Accounts, file string) (google.Client, error) {
	if file != "" {
		return google.ReadClientFile(file)
	}
	list, err := accounts.List()
	if err != nil {
		return google.Client{}, err
	}
	if len(list) == 0 {
		return google.Client{}, errors.New("the first sign-in needs an OAuth client: termcal login --client-file <file>\n" +
			googleHelp + " tells how to make one")
	}
	return list[len(list)-1].Client, nil
}

func (g googleSetup) logout(_ context.Context, cmd *cli.Command, email string) error {
	accounts, err := g.accounts()
	if err != nil {
		return err
	}
	found, err := accounts.Remove(email)
	if err != nil {
		return err
	}
	if !found {
		return fmt.Errorf("termcal has no sign-in for %s", email)
	}
	_, err = fmt.Fprintf(cmd.Root().Writer, "Removed the sign-in of %s from this machine.\n"+
		"To take the access away at Google too, go to https://myaccount.google.com/connections\n", email)
	return err
}

func (g googleSetup) open(ctx context.Context) ([]*google.API, error) {
	accounts, err := g.accounts()
	if err != nil {
		return nil, err
	}
	list, err := accounts.List()
	if err != nil {
		return nil, err
	}
	if len(list) == 0 {
		return nil, errors.New("termcal has no Google account yet. Run termcal login first.\n" + googleHelp + " tells how")
	}
	apis := make([]*google.API, len(list))
	for i, account := range list {
		apis[i] = g.servers.Open(ctx, account)
	}
	return apis, nil
}

func googleAccounts() (*google.Accounts, error) {
	if runtime.GOOS == "darwin" {
		return google.NewAccounts(secret.NewKeychain("/usr/bin/security", "termcal", "google")), nil
	}
	directory, err := configDirectory()
	if err != nil {
		return nil, err
	}
	return google.NewAccounts(secret.NewFile(filepath.Join(directory, "google-accounts.json"))), nil
}

func openBrowser(address string) error {
	program := "xdg-open"
	if runtime.GOOS == "darwin" {
		program = "open"
	}
	command := exec.Command(program, address)
	command.Stdout, command.Stderr = os.Stderr, os.Stderr
	return command.Run()
}
