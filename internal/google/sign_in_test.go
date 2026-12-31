//go:build unit

package google_test

import (
	"context"
	"io"
	"net/http"
	"net/url"
	"strings"
	"testing"
	"time"

	"github.com/hpcsc/termcal/internal/google"
	"github.com/hpcsc/termcal/internal/google/googletest"
	"github.com/stretchr/testify/require"
)

func TestSignIn(t *testing.T) {
	client := google.Client{ID: "client", Secret: "secret"}
	visit := func(t *testing.T, address url.URL) (int, string) {
		t.Helper()
		response, err := http.Get(address.String())
		require.NoError(t, err)
		defer response.Body.Close()
		body, err := io.ReadAll(response.Body)
		require.NoError(t, err)
		return response.StatusCode, string(body)
	}

	t.Run("gives the account that the user selects in the browser", func(t *testing.T) {
		server := googletest.NewServer(t, "me@office")
		page := ""

		account, err := google.NewSignIn(server.Servers(), func(address string) error {
			_, page = visit(t, server.Browser(t, address))
			return nil
		}).Run(context.Background(), client)

		require.NoError(t, err)
		require.Equal(t, server.Account(), account)
		require.Contains(t, page, "Go back to termcal")
	})

	t.Run("asks only for the events and for the list of calendars", func(t *testing.T) {
		server := googletest.NewServer(t, "me@office")
		var asked url.Values

		_, err := google.NewSignIn(server.Servers(), func(address string) error {
			opened, _ := url.Parse(address)
			asked = opened.Query()
			visit(t, server.Browser(t, address))
			return nil
		}).Run(context.Background(), client)

		require.NoError(t, err)
		require.Equal(t, "https://www.googleapis.com/auth/calendar.events https://www.googleapis.com/auth/calendar.calendarlist.readonly", asked.Get("scope"))
		require.True(t, strings.HasPrefix(asked.Get("redirect_uri"), "http://127.0.0.1:"))
	})

	t.Run("ignores an answer with a wrong state, and waits for the correct one", func(t *testing.T) {
		server := googletest.NewServer(t, "me@office")

		account, err := google.NewSignIn(server.Servers(), func(address string) error {
			correct := server.Browser(t, address)
			wrong := correct
			wrong.RawQuery = "code=stolen&state=wrong"
			status, _ := visit(t, wrong)
			require.Equal(t, http.StatusBadRequest, status)
			visit(t, correct)
			return nil
		}).Run(context.Background(), client)

		require.NoError(t, err)
		require.Equal(t, "me@office", account.Email)
	})

	t.Run("is an error when the user says no", func(t *testing.T) {
		server := googletest.NewServer(t, "me@office")

		_, err := google.NewSignIn(server.Servers(), func(address string) error {
			back := server.Browser(t, address)
			query := back.Query()
			query.Del("code")
			query.Set("error", "access_denied")
			back.RawQuery = query.Encode()
			visit(t, back)
			return nil
		}).Run(context.Background(), client)

		require.EqualError(t, err, "Google did not give termcal access: access_denied")
	})

	t.Run("is an error when the user gives only one of the two permissions", func(t *testing.T) {
		server := googletest.NewServer(t, "me@office")
		server.Allow("https://www.googleapis.com/auth/calendar.events")

		_, err := google.NewSignIn(server.Servers(), func(address string) error {
			visit(t, server.Browser(t, address))
			return nil
		}).Run(context.Background(), client)

		require.ErrorContains(t, err, "termcal needs both permissions")
	})

	t.Run("ends when the user does not answer in time", func(t *testing.T) {
		server := googletest.NewServer(t, "me@office")
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Millisecond)
		defer cancel()

		_, err := google.NewSignIn(server.Servers(), func(string) error { return nil }).Run(ctx, client)

		require.EqualError(t, err, "the sign-in did not end in time")
	})
}
