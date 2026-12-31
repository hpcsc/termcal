package store

import (
	"bytes"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

const helperName = "termcal-eventkit"

// HelperFiles holds the EventKit helper of this build, or no helper when the build had none.
//
//go:embed all:helper
var HelperFiles embed.FS

// InstallHelper writes the EventKit helper in files into directory, and returns its path.
func InstallHelper(files fs.FS, directory string) (string, error) {
	program, err := fs.ReadFile(files, "helper/"+helperName)
	if errors.Is(err, fs.ErrNotExist) {
		return "", errors.New("this build of termcal has no EventKit helper. Build termcal on macOS with `task build`")
	}
	if err != nil {
		return "", err
	}
	path := filepath.Join(directory, helperName)
	if installed, err := os.ReadFile(path); err == nil && bytes.Equal(installed, program) {
		return path, nil
	}
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return "", fmt.Errorf("install the EventKit helper: %w", err)
	}
	temporary, err := os.CreateTemp(directory, helperName+"-*")
	if err != nil {
		return "", fmt.Errorf("install the EventKit helper: %w", err)
	}
	defer os.Remove(temporary.Name())
	_, err = temporary.Write(program)
	if err := errors.Join(err, temporary.Chmod(0o700), temporary.Close()); err != nil {
		return "", fmt.Errorf("install the EventKit helper: %w", err)
	}
	if err := os.Rename(temporary.Name(), path); err != nil {
		return "", fmt.Errorf("install the EventKit helper: %w", err)
	}
	return path, nil
}
