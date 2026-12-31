//go:build unit

package store_test

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/hpcsc/termcal/internal/calendar"
	"github.com/hpcsc/termcal/internal/calendar/store"
	"github.com/hpcsc/termcal/internal/google"
	"github.com/hpcsc/termcal/internal/google/googletest"
	"github.com/stretchr/testify/require"
)

func TestGoogleCalendars(t *testing.T) {
	melbourne, err := time.LoadLocation("Australia/Melbourne")
	require.NoError(t, err)
	first, err := calendar.ParseDay("2027-01-11")
	require.NoError(t, err)
	last := first + 6

	open := func(servers ...*googletest.Server) calendar.GuestNotifier {
		var accounts []*google.API
		for _, s := range servers {
			accounts = append(accounts, s.Servers().Open(context.Background(), s.Account()))
		}
		return store.NewGoogleCalendars(accounts, melbourne)
	}
	timed := func(id, title, start, end string) google.Event {
		return google.Event{ID: id, Summary: title, Start: google.EventTime{DateTime: start}, End: google.EventTime{DateTime: end},
			Organizer: google.Organizer{Self: true}}
	}
	work := func(instances ...google.Event) googletest.Calendar {
		return googletest.Calendar{Calendar: google.Calendar{ID: "work@x", Summary: "Work", AccessRole: "owner", BackgroundColor: "#8be9fd"},
			Instances: instances}
	}
	review := timed("review", "Review", "2027-01-13T09:00:00+11:00", "2027-01-13T10:00:00+11:00")

	t.Run("calendars", func(t *testing.T) {
		t.Run("of all accounts come with the name and the access that the user has", func(t *testing.T) {
			office := googletest.NewServer(t, "me@office", work(), googletest.Calendar{Calendar: google.Calendar{ID: "leave@x",
				Summary: "leave@x", SummaryOverride: "Leave", AccessRole: "reader"}}, googletest.Calendar{Calendar: google.Calendar{
				ID: "team@x", Summary: "Team", AccessRole: "writer"}})
			home := googletest.NewServer(t, "me@home", googletest.Calendar{Calendar: google.Calendar{ID: "me@home", Summary: "Me", AccessRole: "owner"}})

			calendars, err := open(office, home).Calendars(context.Background())

			require.NoError(t, err)
			require.Equal(t, []calendar.Calendar{
				{ID: "me@home|me@home", Name: "Me", Account: "me@home"},
				{ID: "me@office|leave@x", Name: "Leave", Account: "me@office", ReadOnly: true},
				{ID: "me@office|team@x", Name: "Team", Account: "me@office"},
				{ID: "me@office|work@x", Name: "Work", Account: "me@office", Colour: "#8be9fd"},
			}, calendars)
		})
	})

	t.Run("events", func(t *testing.T) {
		read := func(t *testing.T, c googletest.Calendar) []calendar.Event {
			t.Helper()
			events, err := open(googletest.NewServer(t, "me@office", c)).Events(context.Background(), first, last)
			require.NoError(t, err)
			return events
		}

		t.Run("have the time in the zone of the user, and count the other people as guests", func(t *testing.T) {
			e := timed("review", "Review", "2027-01-12T22:00:00Z", "2027-01-12T23:00:00Z")
			e.Attendees = []google.Attendee{{Self: true}, {}, {}, {Resource: true}}
			e.Organizer = google.Organizer{DisplayName: "Priya", Email: "priya@x"}

			require.Equal(t, []calendar.Event{{
				ID: "me@office|work@x|review", CalendarID: "me@office|work@x", Title: "Review", Guests: 2, Organizer: "Priya",
				Start: time.Date(2027, 1, 13, 9, 0, 0, 0, melbourne), End: time.Date(2027, 1, 13, 10, 0, 0, 0, melbourne),
			}}, read(t, work(e)))
		})

		t.Run("of all day end on their last day", func(t *testing.T) {
			events := read(t, work(google.Event{ID: "a", Summary: "Offsite",
				Start: google.EventTime{Date: "2027-01-13"}, End: google.EventTime{Date: "2027-01-15"}}))

			require.True(t, events[0].AllDay)
			require.Equal(t, "2027-01-13", events[0].FirstDay().String())
			require.Equal(t, "2027-01-14", events[0].LastDay().String())
		})

		t.Run("of all pages arrive", func(t *testing.T) {
			var instances []google.Event
			for _, id := range []string{"a", "b", "c", "d", "e"} {
				instances = append(instances, timed(id, id, "2027-01-13T09:00:00+11:00", "2027-01-13T10:00:00+11:00"))
			}

			require.Len(t, read(t, work(instances...)), 5)
		})

		t.Run("of a recurring event stay in one series after a change of this and following events", func(t *testing.T) {
			before := timed("abc_1", "Stand-up", "2027-01-11T09:30:00+11:00", "2027-01-11T09:45:00+11:00")
			before.RecurringEventID = "abc"
			after := timed("abc_R20270112T223000_2", "Stand-up", "2027-01-13T09:30:00+11:00", "2027-01-13T09:45:00+11:00")
			after.RecurringEventID = "abc_R20270112T223000"
			c := work(before, after)
			c.Recurring = []google.Event{
				{ID: "abc", Recurrence: []string{"EXDATE:20270112T223000Z", "RRULE:FREQ=WEEKLY;UNTIL=20270112T000000Z;BYDAY=MO,TU,WE,TH,FR"}},
				{ID: "abc_R20270112T223000", Recurrence: []string{"RRULE:FREQ=WEEKLY;INTERVAL=2;BYDAY=WE"}},
			}

			events := read(t, c)

			require.Equal(t, "me@office|work@x|abc", events[0].Series)
			require.Equal(t, events[0].Series, events[1].Series)
			require.Equal(t, "Every weekday", events[0].Repeats)
			require.Equal(t, "Every second week on Wednesday", events[1].Repeats)
		})

		t.Run("leave out cancelled events and working locations", func(t *testing.T) {
			cancelled, location := review, review
			cancelled.Status, location.EventType = "cancelled", "workingLocation"

			require.Empty(t, read(t, work(cancelled, location)))
		})

		t.Run("have the title Busy when a calendar shares only its times", func(t *testing.T) {
			hidden := review
			hidden.Summary = ""
			c := work(hidden)
			c.AccessRole = "freeBusyReader"

			require.Equal(t, "Busy", read(t, c)[0].Title)
		})

		t.Run("have the link of Google Meet, or of the video entry of a different service", func(t *testing.T) {
			meet, zoom := review, review
			meet.HangoutLink, meet.Description = "https://meet.google.com/abc", "https://acme.zoom.us/j/1"
			zoom.Conference.EntryPoints = []google.EntryPoint{{Type: "phone", URI: "tel:+61-3"}, {Type: "video", URI: "https://acme.zoom.us/j/2"}}

			events := read(t, work(meet, zoom))

			require.ElementsMatch(t, []string{"https://meet.google.com/abc", "https://acme.zoom.us/j/2"}, []string{events[0].Link, events[1].Link})
		})

		t.Run("arrive after a rate limit", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office", work(review)).
				Fail(http.StatusForbidden, "rateLimitExceeded").Fail(http.StatusTooManyRequests, "rateLimitExceeded").Fail(500, "backendError")

			events, err := open(server).Events(context.Background(), first, last)

			require.NoError(t, err)
			require.Len(t, events, 1)
		})

		t.Run("tell the user to sign in again when Google refuses the sign-in", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office", work())
			server.RefuseSignIn("invalid_grant")

			_, err := open(server).Events(context.Background(), first, last)

			require.ErrorContains(t, err, "Google does not accept the sign-in of me@office anymore. Run `termcal login` again")
		})
	})

	t.Run("a deleted OAuth client", func(t *testing.T) {
		t.Run("gives the reason of Google", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office", work())
			server.RefuseSignIn("deleted_client")

			_, err := open(server).Calendars(context.Background())

			require.EqualError(t, err, "list the calendars: Google refused the sign-in of me@office: deleted_client fake deleted_client")
		})
	})

	t.Run("delete", func(t *testing.T) {
		remove := func(t *testing.T, server *googletest.Server, ids ...string) []calendar.Deletion {
			t.Helper()
			var events []calendar.Event
			for _, id := range ids {
				events = append(events, calendar.Event{ID: "me@office|work@x|" + id})
			}
			var deletions []calendar.Deletion
			require.NoError(t, open(server).Delete(context.Background(), events, func(d calendar.Deletion) { deletions = append(deletions, d) }))
			return deletions
		}

		t.Run("deletes only the given instance, and sends no email", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office", work(review, timed("other", "Other", "2027-01-13T09:00:00+11:00", "2027-01-13T10:00:00+11:00")))

			deletions := remove(t, server, "review")

			require.Empty(t, deletions[0].Problem)
			require.Equal(t, []string{"work@x review none"}, server.Deletes())
		})

		t.Run("sends an email to the guests when the user asks for it", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office", work(review))

			err := open(server).DeleteAndNotify(context.Background(), []calendar.Event{{ID: "me@office|work@x|review"}}, func(calendar.Deletion) {})

			require.NoError(t, err)
			require.Equal(t, []string{"work@x review all"}, server.Deletes())
		})

		t.Run("goes to the account of the event", func(t *testing.T) {
			office, home := googletest.NewServer(t, "me@office", work(review)), googletest.NewServer(t, "me@home", work(review))

			err := open(office, home).Delete(context.Background(), []calendar.Event{{ID: "me@home|work@x|review"}}, func(calendar.Deletion) {})

			require.NoError(t, err)
			require.Empty(t, office.Deletes())
			require.Len(t, home.Deletes(), 1)
		})

		t.Run("reports an event that is not there, and continues with the next one", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office", work(review))

			deletions := remove(t, server, "gone", "review")

			require.Equal(t, "The event is not in the calendar now.", deletions[0].Problem)
			require.Empty(t, deletions[1].Problem)
		})

		t.Run("is a success when only the answer of the first attempt was an error", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office", work(review)).FailAfter(http.StatusServiceUnavailable, "backendError")

			require.Empty(t, remove(t, server, "review")[0].Problem)
		})

		t.Run("does not try again when Google forbids it", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office", work(review)).Fail(http.StatusForbidden, "forbidden")

			require.Equal(t, "Google answered: fake forbidden (403)", remove(t, server, "review")[0].Problem)
			require.Empty(t, server.Deletes())
		})

		t.Run("stops when the user stops it", func(t *testing.T) {
			server := googletest.NewServer(t, "me@office", work(review))
			ctx, stop := context.WithCancel(context.Background())
			stop()

			err := open(server).Delete(ctx, []calendar.Event{{ID: "me@office|work@x|review"}}, func(calendar.Deletion) {})

			require.ErrorIs(t, err, context.Canceled)
			require.Empty(t, server.Deletes())
		})
	})
}
