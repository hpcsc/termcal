package secret

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

// File keeps one text in a file that only the user can read.
type File struct {
	path string
}

func NewFile(path string) *File {
	return &File{path: path}
}

// Load gives an empty text when there is no file.
func (f *File) Load() (string, error) {
	data, err := os.ReadFile(f.path)
	if errors.Is(err, fs.ErrNotExist) {
		return "", nil
	}
	return string(data), err
}

func (f *File) Save(text string) error {
	directory := filepath.Dir(f.path)
	if err := os.MkdirAll(directory, 0o700); err != nil {
		return err
	}
	temporary, err := os.CreateTemp(directory, filepath.Base(f.path)+"-*")
	if err != nil {
		return err
	}
	defer os.Remove(temporary.Name())
	_, err = temporary.WriteString(text)
	if err := errors.Join(err, temporary.Close()); err != nil {
		return err
	}
	return os.Rename(temporary.Name(), f.path)
}
