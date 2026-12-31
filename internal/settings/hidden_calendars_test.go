//go:build unit

package settings_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/hpcsc/termcal/internal/settings"
	"github.com/stretchr/testify/require"
)

func TestHiddenCalendars(t *testing.T) {
	t.Run("load", func(t *testing.T) {
		t.Run("gives no calendars before the first save", func(t *testing.T) {
			ids, err := settings.NewHiddenCalendars(filepath.Join(t.TempDir(), "hidden.json")).Load()

			require.NoError(t, err)
			require.Empty(t, ids)
		})

		t.Run("gives the calendars of the last save", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "termcal", "hidden.json")
			require.NoError(t, settings.NewHiddenCalendars(path).Save([]string{"a", "b"}))

			ids, err := settings.NewHiddenCalendars(path).Load()

			require.NoError(t, err)
			require.Equal(t, []string{"a", "b"}, ids)
		})

		t.Run("a file that is not JSON is an error", func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "hidden.json")
			require.NoError(t, os.WriteFile(path, []byte("{"), 0o600))

			_, err := settings.NewHiddenCalendars(path).Load()

			require.Error(t, err)
		})
	})
}
