package settings

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type HiddenCalendars struct {
	path string
}

// NewHiddenCalendars keeps the ids of the hidden calendars in the file at path.
func NewHiddenCalendars(path string) *HiddenCalendars {
	return &HiddenCalendars{path: path}
}

func (h *HiddenCalendars) Load() ([]string, error) {
	data, err := os.ReadFile(h.path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	if err := json.Unmarshal(data, &ids); err != nil {
		return nil, err
	}
	return ids, nil
}

func (h *HiddenCalendars) Save(ids []string) error {
	data, err := json.Marshal(ids)
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(h.path), 0o700); err != nil {
		return err
	}
	return os.WriteFile(h.path, data, 0o600)
}
