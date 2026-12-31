package google

import (
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"net"
	"net/http"
	"slices"
	"strings"
	"time"

	"golang.org/x/oauth2"
)

// SignIn asks the user for access in the browser.
type SignIn struct {
	servers Servers
	open    func(address string) error
}

// NewSignIn uses open to show an address in the browser.
func NewSignIn(servers Servers, open func(address string) error) *SignIn {
	return &SignIn{servers: servers, open: open}
}

type consent struct {
	code string
	err  error
}

// Run waits until the user answers in the browser, or until ctx ends.
func (s *SignIn) Run(ctx context.Context, client Client) (Account, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return Account{}, fmt.Errorf("wait for the browser: %w", err)
	}
	config := s.servers.config(client, "http://"+listener.Addr().String())
	state, verifier := rand.Text(), oauth2.GenerateVerifier()
	consents := make(chan consent, 1)
	server := &http.Server{Handler: s.answer(state, consents), ReadHeaderTimeout: 10 * time.Second}
	go func() { _ = server.Serve(listener) }()
	defer s.stop(server)

	address := config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier),
		oauth2.SetAuthURLParam("prompt", "select_account consent"))
	if err := s.open(address); err != nil {
		return Account{}, err
	}
	select {
	case <-ctx.Done():
		return Account{}, errors.New("the sign-in did not end in time")
	case c := <-consents:
		if c.err != nil {
			return Account{}, c.err
		}
		return s.finish(ctx, config, client, c.code, verifier)
	}
}

// answer ignores a request with a wrong state: any program on the machine can send one.
func (s *SignIn) answer(state string, consents chan<- consent) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if r.URL.Path != "/" || query.Get("state") != state {
			http.Error(w, "This is not the answer that termcal waits for.", http.StatusBadRequest)
			return
		}
		result, text := consent{code: query.Get("code")}, "Go back to termcal to see the result. You can close this tab."
		if result.code == "" {
			result.err = fmt.Errorf("Google did not give termcal access: %s", query.Get("error"))
			text = "termcal got no access. You can close this tab."
		}
		w.Header().Set("Content-Type", "text/plain; charset=utf-8")
		fmt.Fprintln(w, text)
		select {
		case consents <- result:
		default:
		}
	})
}

func (s *SignIn) finish(ctx context.Context, config *oauth2.Config, client Client, code, verifier string) (Account, error) {
	token, err := config.Exchange(s.servers.withTimeout(ctx), code, oauth2.VerifierOption(verifier))
	if err != nil {
		return Account{}, fmt.Errorf("Google did not finish the sign-in: %w", err)
	}
	granted, _ := token.Extra("scope").(string)
	for _, scope := range scopes {
		if !slices.Contains(strings.Fields(granted), scope) {
			return Account{}, errors.New("termcal needs both permissions, for the list of calendars and for the events. " +
				"Run `termcal login` again, and select both")
		}
	}
	if token.RefreshToken == "" {
		return Account{}, errors.New("Google gave access for one hour only. Run `termcal login` again")
	}
	email, err := s.servers.open(ctx, "this account", oauth2.StaticTokenSource(token)).PrimaryCalendar(ctx)
	if err != nil {
		return Account{}, err
	}
	return Account{Email: email, Client: client, RefreshToken: token.RefreshToken}, nil
}

// stop lets the browser get its answer first.
func (s *SignIn) stop(server *http.Server) {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()
	_ = server.Shutdown(ctx)
}
