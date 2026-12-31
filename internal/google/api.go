package google

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"net/url"
	"slices"
	"time"

	"golang.org/x/oauth2"
)

const attempts = 5

// ErrGone means that the event is not in the calendar.
var ErrGone = errors.New("the event is not in the calendar")

type Calendar struct {
	ID              string `json:"id"`
	Summary         string `json:"summary"`
	SummaryOverride string `json:"summaryOverride"`
	BackgroundColor string `json:"backgroundColor"`
	AccessRole      string `json:"accessRole"`
}

type Event struct {
	ID               string     `json:"id"`
	Status           string     `json:"status"`
	Summary          string     `json:"summary"`
	EventType        string     `json:"eventType"`
	RecurringEventID string     `json:"recurringEventId"`
	Recurrence       []string   `json:"recurrence"`
	Start            EventTime  `json:"start"`
	End              EventTime  `json:"end"`
	Attendees        []Attendee `json:"attendees"`
	Organizer        Organizer  `json:"organizer"`
	HangoutLink      string     `json:"hangoutLink"`
	Location         string     `json:"location"`
	Description      string     `json:"description"`
	Conference       Conference `json:"conferenceData"`
}

// EventTime has a Date for an event of all day, and a DateTime for all other events.
type EventTime struct {
	Date     string `json:"date"`
	DateTime string `json:"dateTime"`
}

type Attendee struct {
	Self     bool `json:"self"`
	Resource bool `json:"resource"`
}

type Conference struct {
	EntryPoints []EntryPoint `json:"entryPoints"`
}

// EntryPoint is one way to join a conference. Its type is video, phone, sip or more.
type EntryPoint struct {
	Type string `json:"entryPointType"`
	URI  string `json:"uri"`
}

type Organizer struct {
	Self        bool   `json:"self"`
	DisplayName string `json:"displayName"`
	Email       string `json:"email"`
}

// API reads and deletes the events of one account.
type API struct {
	email  string
	client *http.Client
	base   string
	pause  time.Duration
}

func (a *API) Email() string {
	return a.email
}

func (a *API) Calendars(ctx context.Context) ([]Calendar, error) {
	fields := "nextPageToken,items(id,summary,summaryOverride,backgroundColor,accessRole)"
	return list[Calendar](ctx, a, "/users/me/calendarList", url.Values{"maxResults": {"250"}, "fields": {fields}})
}

// PrimaryCalendar gives the id of the main calendar, which is the email address of the account.
func (a *API) PrimaryCalendar(ctx context.Context) (string, error) {
	var entry Calendar
	err := a.ask(ctx, http.MethodGet, "/users/me/calendarList/primary", url.Values{"fields": {"id"}}, &entry)
	return entry.ID, err
}

// Events gives each instance of a recurring event as one event.
func (a *API) Events(ctx context.Context, calendarID string, from, to time.Time) ([]Event, error) {
	fields := "nextPageToken,items(id,status,summary,eventType,recurringEventId,start,end,attendees(self,resource)," +
		"organizer(self,displayName,email),hangoutLink,location,description,conferenceData(entryPoints(entryPointType,uri)))"
	query := a.between(from, to, fields)
	query.Set("singleEvents", "true")
	return list[Event](ctx, a, a.events(calendarID), query)
}

// Recurrences gives the rules of the recurring events, by the id of the event. Its instances do not have the rules.
func (a *API) Recurrences(ctx context.Context, calendarID string, from, to time.Time) (map[string][]string, error) {
	events, err := list[Event](ctx, a, a.events(calendarID), a.between(from, to, "nextPageToken,items(id,recurrence)"))
	if err != nil {
		return nil, err
	}
	rules := map[string][]string{}
	for _, e := range events {
		if len(e.Recurrence) > 0 {
			rules[e.ID] = e.Recurrence
		}
	}
	return rules, nil
}

// Delete gives ErrGone when the event was not there before the call.
func (a *API) Delete(ctx context.Context, calendarID, eventID string, notifyGuests bool) error {
	// without sendUpdates, Google sends an email to the guests who do not use Google Calendar
	updates := "none"
	if notifyGuests {
		updates = "all"
	}
	path := a.events(calendarID) + "/" + url.PathEscape(eventID)
	return a.ask(ctx, http.MethodDelete, path, url.Values{"sendUpdates": {updates}}, nil)
}

func (a *API) events(calendarID string) string {
	return "/calendars/" + url.PathEscape(calendarID) + "/events"
}

func (a *API) between(from, to time.Time, fields string) url.Values {
	return url.Values{
		"timeMin":    {from.Format(time.RFC3339)},
		"timeMax":    {to.Format(time.RFC3339)},
		"maxResults": {"2500"},
		"fields":     {fields},
	}
}

// ask sends a request again when Google is busy.
func (a *API) ask(ctx context.Context, method, path string, query url.Values, answer any) error {
	for attempt := 1; ; attempt++ {
		problem, err := a.send(ctx, method, path, query, answer)
		switch {
		case err != nil:
			return err
		case problem == nil:
			return nil
		case problem.gone() && method == http.MethodDelete:
			if attempt > 1 {
				// an earlier attempt deleted the event, and only its answer did not arrive
				return nil
			}
			return ErrGone
		case !problem.temporary() || attempt == attempts:
			return problem
		}
		if err := a.wait(ctx, attempt); err != nil {
			return err
		}
	}
}

func (a *API) send(ctx context.Context, method, path string, query url.Values, answer any) (*problem, error) {
	request, err := http.NewRequestWithContext(ctx, method, a.base+path+"?"+query.Encode(), nil)
	if err != nil {
		return nil, err
	}
	response, err := a.client.Do(request)
	if err != nil {
		return nil, a.explain(ctx, err)
	}
	defer response.Body.Close()
	body, err := io.ReadAll(response.Body)
	if err != nil {
		return nil, fmt.Errorf("read the answer of Google: %w", err)
	}
	if response.StatusCode >= 300 {
		return newProblem(response.StatusCode, body), nil
	}
	if answer == nil {
		return nil, nil
	}
	if err := json.Unmarshal(body, answer); err != nil {
		return nil, fmt.Errorf("read the answer of Google: %w", err)
	}
	return nil, nil
}

func (a *API) explain(ctx context.Context, err error) error {
	if ctx.Err() != nil {
		return ctx.Err()
	}
	var refused *oauth2.RetrieveError
	if errors.As(err, &refused) {
		if refused.ErrorCode == "invalid_grant" {
			return fmt.Errorf("Google does not accept the sign-in of %s anymore. Run `termcal login` again", a.email)
		}
		return fmt.Errorf("Google refused the sign-in of %s: %s %s", a.email, refused.ErrorCode, refused.ErrorDescription)
	}
	var failed *url.Error
	if errors.As(err, &failed) {
		return fmt.Errorf("termcal cannot reach Google: %w", failed.Err)
	}
	return err
}

func (a *API) wait(ctx context.Context, attempt int) error {
	pause := a.pause << (attempt - 1)
	timer := time.NewTimer(pause + rand.N(pause/2+1))
	defer timer.Stop()
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-timer.C:
		return nil
	}
}

type problem struct {
	Code    int    `json:"code"`
	Message string `json:"message"`
	Errors  []struct {
		Reason string `json:"reason"`
	} `json:"errors"`
}

func newProblem(code int, body []byte) *problem {
	var answer struct {
		Error problem `json:"error"`
	}
	_ = json.Unmarshal(body, &answer)
	answer.Error.Code = code
	if answer.Error.Message == "" {
		answer.Error.Message = http.StatusText(code)
	}
	return &answer.Error
}

func (p *problem) Error() string {
	return fmt.Sprintf("Google answered: %s (%d)", p.Message, p.Code)
}

func (p *problem) gone() bool {
	return p.Code == http.StatusGone || p.Code == http.StatusNotFound
}

// temporary is true for the reasons that Google asks to try again. Any other 403 is final.
func (p *problem) temporary() bool {
	if p.Code == http.StatusTooManyRequests || p.Code >= 500 {
		return true
	}
	return p.Code == http.StatusForbidden && len(p.Errors) > 0 &&
		slices.Contains([]string{"rateLimitExceeded", "userRateLimitExceeded"}, p.Errors[0].Reason)
}

func list[T any](ctx context.Context, a *API, path string, query url.Values) ([]T, error) {
	var items []T
	for {
		var page struct {
			Items         []T    `json:"items"`
			NextPageToken string `json:"nextPageToken"`
		}
		if err := a.ask(ctx, http.MethodGet, path, query, &page); err != nil {
			return nil, err
		}
		items = append(items, page.Items...)
		if page.NextPageToken == "" {
			return items, nil
		}
		query.Set("pageToken", page.NextPageToken)
	}
}
