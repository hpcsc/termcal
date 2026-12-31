package cli

import (
	"context"
	"errors"
	"fmt"
	"path/filepath"
	"runtime"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/calendar/store"
	"github.com/hpcsc/termcal/internal/sample"
	"github.com/hpcsc/termcal/internal/settings"
	"github.com/hpcsc/termcal/internal/ui"
)

const (
	macosSource  = "macos"
	googleSource = "google"
	sampleSource = "sample"
)

// source is where the calendars come from.
type source struct {
	store  calendar.Store
	hidden ui.HiddenCalendars
	label  ui.Source
}

func openSource(ctx context.Context, name string, google googleSetup) (source, error) {
	switch name {
	case sampleSource:
		return source{sample.NewStore(time.Now()), sample.HiddenCalendars{}, ui.Source{Name: "Sample events"}}, nil
	case macosSource:
		directory, err := configDirectory()
		if err != nil {
			return source{}, err
		}
		events, err := openEventKit(directory)
		label := ui.Source{Name: "macOS Calendar", FirstRun: "On the first run, macOS asks you to give termcal access."}
		return source{events, settings.NewHiddenCalendars(filepath.Join(directory, "hidden-calendars.json")), label}, err
	case googleSource:
		directory, err := configDirectory()
		if err != nil {
			return source{}, err
		}
		accounts, err := google.open(ctx)
		if err != nil {
			return source{}, err
		}
		hidden := settings.NewHiddenCalendars(filepath.Join(directory, "hidden-google-calendars.json"))
		return source{store.NewGoogleCalendars(accounts, time.Local), hidden, ui.Source{Name: "Google Calendar"}}, nil
	}
	return source{}, fmt.Errorf("termcal has no source %q. Use %s or %s", name, macosSource, googleSource)
}

func openEventKit(directory string) (calendar.Store, error) {
	if runtime.GOOS != "darwin" {
		return nil, errors.New("the source macos needs macOS. Use termcal --source google")
	}
	helper, err := store.InstallHelper(store.HelperFiles, directory)
	if err != nil {
		return nil, err
	}
	return store.NewEventKit(helper, time.Local), nil
}

func defaultSource() string {
	if runtime.GOOS == "darwin" {
		return macosSource
	}
	return googleSource
}
