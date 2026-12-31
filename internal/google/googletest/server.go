package googletest

import (
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/hpcsc/termcal/internal/google"
)

const pageSize = 2

// Calendar is one calendar of the account. Instances are the events to show, and Recurring has the rules.
type Calendar struct {
	google.Calendar
	Instances []google.Event
	Recurring []google.Event
}

type failure struct {
	code   int
	reason string
	after  bool
}

// Server answers as Google does for one account.
type Server struct {
	Email     string
	Calendars []Calendar

	mu        sync.Mutex
	http      *httptest.Server
	challenge string
	scope     string
	refusal   string
	failures  []failure
	deletes   []string
}

func NewServer(t *testing.T, email string, calendars ...Calendar) *Server {
	t.Helper()
	s := &Server{Email: email, Calendars: calendars, scope: "https://www.googleapis.com/auth/calendar.events " +
		"https://www.googleapis.com/auth/calendar.calendarlist.readonly"}
	mux := http.NewServeMux()
	mux.HandleFunc("POST /token", s.token)
	mux.HandleFunc("GET /users/me/calendarList", s.api(s.listCalendars))
	mux.HandleFunc("GET /users/me/calendarList/primary", s.api(s.primary))
	mux.HandleFunc("GET /calendars/{calendar}/events", s.api(s.listEvents))
	mux.HandleFunc("DELETE /calendars/{calendar}/events/{event}", s.api(s.deleteEvent))
	s.http = httptest.NewServer(mux)
	t.Cleanup(s.http.Close)
	return s
}

func (s *Server) Servers() google.Servers {
	return google.Servers{Auth: s.http.URL + "/auth", Token: s.http.URL + "/token", API: s.http.URL, Pause: time.Millisecond}
}

func (s *Server) Account() google.Account {
	return google.Account{Email: s.Email, Client: google.Client{ID: "client", Secret: "secret"}, RefreshToken: "refresh"}
}

// Fail makes the next request to the API fail.
func (s *Server) Fail(code int, reason string) *Server {
	s.failures = append(s.failures, failure{code: code, reason: reason})
	return s
}

// FailAfter does the next request, but answers that it failed.
func (s *Server) FailAfter(code int, reason string) *Server {
	s.failures = append(s.failures, failure{code: code, reason: reason, after: true})
	return s
}

// RefuseSignIn makes Google answer the next sign-ins with an error, such as invalid_grant.
func (s *Server) RefuseSignIn(reason string) { s.refusal = reason }

// Allow sets the permissions that the user gives in the browser.
func (s *Server) Allow(scope string) { s.scope = scope }

// Deletes gives each deleted event as calendar, event and sendUpdates.
func (s *Server) Deletes() []string {
	s.mu.Lock()
	defer s.mu.Unlock()
	return slices.Clone(s.deletes)
}

// Browser signs in at the address that termcal opens, and gives the address that Google sends the browser to.
func (s *Server) Browser(t *testing.T, address string) url.URL {
	t.Helper()
	opened, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	query := opened.Query()
	if query.Get("code_challenge_method") != "S256" || query.Get("response_type") != "code" {
		t.Errorf("the sign-in does not use a code with PKCE: %s", address)
	}
	s.mu.Lock()
	s.challenge = query.Get("code_challenge")
	s.mu.Unlock()
	back, err := url.Parse(query.Get("redirect_uri"))
	if err != nil {
		t.Fatal(err)
	}
	back.RawQuery = url.Values{"code": {"code"}, "state": {query.Get("state")}}.Encode()
	return *back
}

func (s *Server) token(w http.ResponseWriter, r *http.Request) {
	s.mu.Lock()
	defer s.mu.Unlock()
	verifier := sha256.Sum256([]byte(r.FormValue("code_verifier")))
	valid := false
	switch r.FormValue("grant_type") {
	case "refresh_token":
		valid = r.FormValue("refresh_token") == "refresh" && s.refusal == ""
	case "authorization_code":
		valid = r.FormValue("code") == "code" && base64.RawURLEncoding.EncodeToString(verifier[:]) == s.challenge
	}
	if !valid || r.FormValue("client_id") != "client" {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		reason := s.refusal
		if reason == "" {
			reason = "invalid_grant"
		}
		s.answer(w, map[string]string{"error": reason, "error_description": "fake " + reason})
		return
	}
	s.answer(w, map[string]any{"access_token": "access", "token_type": "Bearer", "expires_in": 3600,
		"refresh_token": "refresh", "scope": s.scope})
}

func (s *Server) api(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		s.mu.Lock()
		defer s.mu.Unlock()
		if r.Header.Get("Authorization") != "Bearer access" {
			s.refuse(w, http.StatusUnauthorized, "authError")
			return
		}
		if len(s.failures) > 0 {
			f := s.failures[0]
			s.failures = s.failures[1:]
			if f.after {
				next(httptest.NewRecorder(), r)
			}
			s.refuse(w, f.code, f.reason)
			return
		}
		next(w, r)
	}
}

func (s *Server) listCalendars(w http.ResponseWriter, r *http.Request) {
	var entries []google.Calendar
	for _, c := range s.Calendars {
		entries = append(entries, c.Calendar)
	}
	servePage(s, w, r, entries)
}

func (s *Server) primary(w http.ResponseWriter, _ *http.Request) {
	s.answer(w, google.Calendar{ID: s.Email})
}

func (s *Server) listEvents(w http.ResponseWriter, r *http.Request) {
	for _, c := range s.Calendars {
		if c.ID != r.PathValue("calendar") {
			continue
		}
		if r.FormValue("singleEvents") == "true" {
			servePage(s, w, r, c.Instances)
		} else {
			servePage(s, w, r, c.Recurring)
		}
		return
	}
	s.refuse(w, http.StatusNotFound, "notFound")
}

func (s *Server) deleteEvent(w http.ResponseWriter, r *http.Request) {
	for i := range s.Calendars {
		c := &s.Calendars[i]
		at := slices.IndexFunc(c.Instances, func(e google.Event) bool { return e.ID == r.PathValue("event") })
		if c.ID != r.PathValue("calendar") || at < 0 {
			continue
		}
		c.Instances = slices.Delete(c.Instances, at, at+1)
		s.deletes = append(s.deletes, strings.Join([]string{c.ID, r.PathValue("event"), r.FormValue("sendUpdates")}, " "))
		w.WriteHeader(http.StatusNoContent)
		return
	}
	s.refuse(w, http.StatusGone, "deleted")
}

func (s *Server) refuse(w http.ResponseWriter, code int, reason string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	s.answer(w, map[string]any{"error": map[string]any{"code": code, "message": "fake " + reason,
		"errors": []map[string]string{{"reason": reason}}}})
}

func (s *Server) answer(w http.ResponseWriter, value any) {
	if w.Header().Get("Content-Type") == "" {
		w.Header().Set("Content-Type", "application/json")
	}
	_ = json.NewEncoder(w).Encode(value)
}

func servePage[T any](s *Server, w http.ResponseWriter, r *http.Request, items []T) {
	from, _ := strconv.Atoi(r.FormValue("pageToken"))
	to := min(len(items), from+pageSize)
	page := map[string]any{"items": items[min(from, len(items)):to]}
	if to < len(items) {
		page["nextPageToken"] = strconv.Itoa(to)
	}
	s.answer(w, page)
}
