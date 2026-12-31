//go:build unit

package secret_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hpcsc/termcal/internal/secret"
	"github.com/stretchr/testify/require"
)

// security keeps the password in the file next to it, and fails as the program of macOS does.
const security = `#!/bin/sh
item="$(dirname "$0")/item"
case "$1" in
find-generic-password)
	[ -f "$item" ] || { echo "The specified item could not be found in the keychain." >&2; exit 44; }
	cat "$item" ;;
-i)
	[ -f "$(dirname "$0")/locked" ] && { echo "User interaction is not allowed." >&2; exit 0; }
	sed -n "s/.* -w '\(.*\)'$/\1/p" >"$item" ;;
esac
`

func TestKeychain(t *testing.T) {
	open := func(t *testing.T) (*secret.Keychain, string) {
		t.Helper()
		directory := t.TempDir()
		program := filepath.Join(directory, "security")
		require.NoError(t, os.WriteFile(program, []byte(security), 0o700))
		return secret.NewKeychain(program, "termcal", "google"), directory
	}

	t.Run("gives no text before the first save", func(t *testing.T) {
		keychain, _ := open(t)

		text, err := keychain.Load()

		require.NoError(t, err)
		require.Empty(t, text)
	})

	t.Run("gives back the saved text, also with quotes and line breaks", func(t *testing.T) {
		keychain, _ := open(t)

		require.NoError(t, keychain.Save("it's \"a\"\nsecret"))

		text, err := keychain.Load()
		require.NoError(t, err)
		require.Equal(t, "it's \"a\"\nsecret", text)
	})

	t.Run("a save that the Keychain refuses is an error", func(t *testing.T) {
		keychain, directory := open(t)
		require.NoError(t, os.WriteFile(filepath.Join(directory, "locked"), nil, 0o600))

		require.ErrorContains(t, keychain.Save("secret"), "User interaction is not allowed.")
	})

	t.Run("a text that is too long for the Keychain command is an error", func(t *testing.T) {
		keychain, _ := open(t)

		require.ErrorContains(t, keychain.Save(string(make([]byte, 4000))), "too many accounts")
	})
}

func TestFile(t *testing.T) {
	t.Run("gives no text before the first save", func(t *testing.T) {
		text, err := secret.NewFile(filepath.Join(t.TempDir(), "secret")).Load()

		require.NoError(t, err)
		require.Empty(t, text)
	})

	t.Run("gives back the saved text, and only the user can read the file", func(t *testing.T) {
		path := filepath.Join(t.TempDir(), "termcal", "secret")

		require.NoError(t, secret.NewFile(path).Save("first"))
		require.NoError(t, secret.NewFile(path).Save("second"))

		text, err := secret.NewFile(path).Load()
		require.NoError(t, err)
		require.Equal(t, "second", text)
		info, err := os.Stat(path)
		require.NoError(t, err)
		require.Equal(t, os.FileMode(0o600), info.Mode().Perm())
	})
}
