//go:build unit

package google_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hpcsc/termcal/internal/google"
	"github.com/hpcsc/termcal/internal/secret"
	"github.com/stretchr/testify/require"
)

func TestAccounts(t *testing.T) {
	open := func(t *testing.T) *google.Accounts {
		t.Helper()
		return google.NewAccounts(secret.NewFile(filepath.Join(t.TempDir(), "accounts.json")))
	}
	office := google.Account{Email: "me@office", Client: google.Client{ID: "id", Secret: "secret"}, RefreshToken: "one"}
	home := google.Account{Email: "me@home", RefreshToken: "two"}

	t.Run("put", func(t *testing.T) {
		t.Run("keeps each account, and replaces the sign-in of the same account", func(t *testing.T) {
			accounts := open(t)
			require.NoError(t, accounts.Put(office))
			require.NoError(t, accounts.Put(home))
			again := office
			again.RefreshToken = "three"

			require.NoError(t, accounts.Put(again))

			list, err := accounts.List()
			require.NoError(t, err)
			require.Equal(t, []google.Account{home, again}, list)
		})
	})

	t.Run("remove", func(t *testing.T) {
		t.Run("removes only the given account", func(t *testing.T) {
			accounts := open(t)
			require.NoError(t, accounts.Put(office))
			require.NoError(t, accounts.Put(home))

			found, err := accounts.Remove("me@office")

			require.NoError(t, err)
			require.True(t, found)
			list, err := accounts.List()
			require.NoError(t, err)
			require.Equal(t, []google.Account{home}, list)
		})

		t.Run("tells when there is no such account", func(t *testing.T) {
			found, err := open(t).Remove("me@office")

			require.NoError(t, err)
			require.False(t, found)
		})
	})
}

func TestReadClientFile(t *testing.T) {
	write := func(t *testing.T, text string) string {
		t.Helper()
		path := filepath.Join(t.TempDir(), "client.json")
		require.NoError(t, os.WriteFile(path, []byte(text), 0o600))
		return path
	}

	t.Run("reads the client of a desktop app", func(t *testing.T) {
		client, err := google.ReadClientFile(write(t, `{"installed":{"client_id":"id","client_secret":"secret","project_id":"p"}}`))

		require.NoError(t, err)
		require.Equal(t, google.Client{ID: "id", Secret: "secret"}, client)
	})

	t.Run("refuses the client of a web app", func(t *testing.T) {
		_, err := google.ReadClientFile(write(t, `{"web":{"client_id":"id","client_secret":"secret"}}`))

		require.ErrorContains(t, err, `is not the file of an OAuth client of the type "Desktop app"`)
	})
}
