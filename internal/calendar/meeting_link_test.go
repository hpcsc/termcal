//go:build unit

package calendar_test

import (
	"testing"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/stretchr/testify/require"
)

func TestMeetingLink(t *testing.T) {
	t.Run("finds the link to join", func(t *testing.T) {
		for name, c := range map[string]struct{ text, want string }{
			"in the notes that Google writes": {
				"Join with Google Meet: https://meet.google.com/abc-defg-hij\nLearn more about Meet at: https://support.google.com/a/users/answer/9282720",
				"https://meet.google.com/abc-defg-hij"},
			"of Zoom, and not the help page before it": {
				"Help: https://support.zoom.us/hc/en-us\nJoin: https://acme.zoom.us/j/123456789?pwd=a.1",
				"https://acme.zoom.us/j/123456789?pwd=a.1"},
			"of Teams in HTML": {
				`<a href="https://teams.microsoft.com/l/meetup-join/19%3a/0?context=a&amp;b=c">Join</a>`,
				"https://teams.microsoft.com/l/meetup-join/19%3a/0?context=a&b=c"},
			"of Webex":                             {"https://acme.webex.com/acme/j.php?MTID=m1", "https://acme.webex.com/acme/j.php?MTID=m1"},
			"at the end of a sentence in brackets": {"(see https://meet.google.com/abc-defg-hij).", "https://meet.google.com/abc-defg-hij"},
		} {
			t.Run(name, func(t *testing.T) {
				require.Equal(t, c.want, calendar.MeetingLink(c.text))
			})
		}
	})

	t.Run("takes the first text that has a link", func(t *testing.T) {
		require.Equal(t, "https://meet.google.com/first",
			calendar.MeetingLink("", "Room 4", "https://meet.google.com/first", "https://meet.google.com/second"))
	})

	t.Run("refuses a link that only looks like a meeting", func(t *testing.T) {
		for _, text := range []string{
			"https://example.com/meet.google.com/abc",
			"https://meet.google.com@example.com/abc",
			"https://meet.google.com.example.com/abc",
			"https://notzoom.us/j/123",
			"http://meet.google.com/abc-defg-hij",
			"file:///Applications/Calculator.app",
			"zoommtg://zoom.us/join?confno=123",
			"https://meet.google.com/",
			"https://teams.microsoft.com/meetingOptions/?a=b",
		} {
			require.Empty(t, calendar.MeetingLink(text), text)
		}
	})
}
