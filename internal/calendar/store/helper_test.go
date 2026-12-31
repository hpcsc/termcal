//go:build unit

package store_test

import (
	"os"
	"os/exec"
	"path/filepath"
	"testing"
	"testing/fstest"

	"github.com/hpcsc/termcal/internal/calendar/store"
	"github.com/stretchr/testify/require"
)

func TestInstallHelper(t *testing.T) {
	filesWith := func(script string) fstest.MapFS {
		return fstest.MapFS{"helper/termcal-eventkit": {Data: []byte("#!/bin/sh\n" + script)}}
	}
	output := func(t *testing.T, path string) string {
		t.Helper()
		out, err := exec.Command(path).Output()
		require.NoError(t, err)
		return string(out)
	}

	t.Run("makes a program that runs, in a directory that does not exist yet", func(t *testing.T) {
		path, err := store.InstallHelper(filesWith("printf first"), filepath.Join(t.TempDir(), "termcal"))

		require.NoError(t, err)
		require.Equal(t, "first", output(t, path))
	})

	t.Run("a new build replaces the helper at the same path", func(t *testing.T) {
		directory := t.TempDir()
		before, err := store.InstallHelper(filesWith("printf first"), directory)
		require.NoError(t, err)

		after, err := store.InstallHelper(filesWith("printf second"), directory)

		require.NoError(t, err)
		require.Equal(t, before, after)
		require.Equal(t, "second", output(t, after))
		files, err := os.ReadDir(directory)
		require.NoError(t, err)
		require.Len(t, files, 1)
	})

	t.Run("a build with no helper tells how to make one", func(t *testing.T) {
		_, err := store.InstallHelper(fstest.MapFS{}, t.TempDir())

		require.ErrorContains(t, err, "task build")
	})
}
