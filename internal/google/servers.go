package google

import (
	"context"
	"net/http"
	"time"

	"golang.org/x/oauth2"
)

const requestTimeout = 30 * time.Second

// Servers are the addresses of Google. Pause is the wait before the first retry of a request.
type Servers struct {
	Auth  string
	Token string
	API   string
	Pause time.Duration
}

func Production() Servers {
	return Servers{
		Auth:  "https://accounts.google.com/o/oauth2/v2/auth",
		Token: "https://oauth2.googleapis.com/token",
		API:   "https://www.googleapis.com/calendar/v3",
		Pause: time.Second,
	}
}

// Open gives the calendars of an account. ctx must live as long as the API is in use.
func (s Servers) Open(ctx context.Context, account Account) *API {
	return s.open(ctx, account.Email, s.config(account.Client, "").TokenSource(
		s.withTimeout(ctx), &oauth2.Token{RefreshToken: account.RefreshToken}))
}

func (s Servers) open(ctx context.Context, email string, tokens oauth2.TokenSource) *API {
	client := oauth2.NewClient(s.withTimeout(ctx), tokens)
	client.Timeout = requestTimeout
	return &API{email: email, client: client, base: s.API, pause: s.Pause}
}

func (s Servers) config(client Client, redirect string) *oauth2.Config {
	return &oauth2.Config{
		ClientID:     client.ID,
		ClientSecret: client.Secret,
		RedirectURL:  redirect,
		Scopes:       scopes,
		Endpoint:     oauth2.Endpoint{AuthURL: s.Auth, TokenURL: s.Token, AuthStyle: oauth2.AuthStyleInParams},
	}
}

func (s Servers) withTimeout(ctx context.Context) context.Context {
	return context.WithValue(ctx, oauth2.HTTPClient, &http.Client{Timeout: requestTimeout})
}
