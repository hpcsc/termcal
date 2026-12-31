//go:build unit

package cli

import (
	"bytes"
	"context"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/hpcsc/termcal/internal/google"
	"github.com/hpcsc/termcal/internal/google/googletest"
	"github.com/hpcsc/termcal/internal/secret"
	"github.com/stretchr/testify/require"
	"github.com/urfave/cli/v3"
)

func TestGoogleCommands(t *testing.T) {
	setup := func(t *testing.T, server *googletest.Server) googleSetup {
		t.Helper()
		accounts := google.NewAccounts(secret.NewFile(filepath.Join(t.TempDir(), "accounts.json")))
		return googleSetup{
			servers:  server.Servers(),
			accounts: func() (*google.Accounts, error) { return accounts, nil },
			openBrowser: func(address string) error {
				back := server.Browser(t, address)
				response, err := http.Get(back.String())
				if err != nil {
					return err
				}
				return response.Body.Close()
			},
		}
	}
	run := func(g googleSetup, arguments ...string) (string, error) {
		var out bytes.Buffer
		command := &cli.Command{Name: "termcal", Writer: &out, ErrWriter: &out,
			Commands: []*cli.Command{g.loginCommand(), g.logoutCommand()}}
		err := command.Run(context.Background(), append([]string{"termcal"}, arguments...))
		return out.String(), err
	}
	clientFile := func(t *testing.T) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "client.json")
		require.NoError(t, os.WriteFile(path, []byte(`{"installed":{"client_id":"client","client_secret":"secret"}}`), 0o600))
		return path
	}
	emails := func(t *testing.T, g googleSetup) []string {
		t.Helper()
		accounts, err := g.accounts()
		require.NoError(t, err)
		list, err := accounts.List()
		require.NoError(t, err)
		var emails []string
		for _, account := range list {
			emails = append(emails, account.Email)
		}
		return emails
	}

	t.Run("login", func(t *testing.T) {
		t.Run("the first sign-in needs the file of an OAuth client", func(t *testing.T) {
			_, err := run(setup(t, googletest.NewServer(t, "me@office")), "login")

			require.ErrorContains(t, err, "termcal login --client-file <file>")
		})

		t.Run("adds the account, and the next account uses the same OAuth client", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office")
			g := setup(t, server)

			out, err := run(g, "login", "--client-file", clientFile(t))
			require.NoError(t, err)
			require.Contains(t, out, "Signed in as me@office.")

			server.Email = "me@home"
			_, err = run(g, "login")
			require.NoError(t, err)
			require.Equal(t, []string{"me@office", "me@home"}, emails(t, g))
		})
	})

	t.Run("logout", func(t *testing.T) {
		t.Run("removes the account", func(t *testing.T) {
			g := setup(t, googletest.NewServer(t, "me@office"))
			_, err := run(g, "login", "--client-file", clientFile(t))
			require.NoError(t, err)

			out, err := run(g, "logout", "me@office")

			require.NoError(t, err)
			require.Contains(t, out, "https://myaccount.google.com/connections")
			require.Empty(t, emails(t, g))
		})

		t.Run("an account with no sign-in is an error", func(t *testing.T) {
			_, err := run(setup(t, googletest.NewServer(t, "me@office")), "logout", "me@home")

			require.EqualError(t, err, "termcal has no sign-in for me@home")
		})
	})

	t.Run("source", func(t *testing.T) {
		t.Run("google with no account tells how to sign in", func(t *testing.T) {
			_, err := openSource(context.Background(), "google", setup(t, googletest.NewServer(t, "me@office")))

			require.ErrorContains(t, err, "Run termcal login first.")
		})

		t.Run("google shows the calendars of the account", func(t *testing.T) {
			g := setup(t, googletest.NewServer(t, "me@office", googletest.Calendar{Calendar: google.Calendar{ID: "work@x", Summary: "Work"}}))
			_, err := run(g, "login", "--client-file", clientFile(t))
			require.NoError(t, err)

			from, err := openSource(context.Background(), "google", g)
			require.NoError(t, err)
			calendars, err := from.store.Calendars(context.Background())

			require.NoError(t, err)
			require.Equal(t, "Work", calendars[0].Name)
		})

		t.Run("an unknown name is an error", func(t *testing.T) {
			_, err := openSource(context.Background(), "outlook", googleSetup{})

			require.EqualError(t, err, `termcal has no source "outlook". Use macos or google`)
		})
	})
}
