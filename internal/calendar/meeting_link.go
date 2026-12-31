package calendar

import (
	"html"
	"net/url"
	"regexp"
	"strings"
)

var (
	webAddress = regexp.MustCompile(`https://[^\s<>"'\\]+`)

	// meetingServices gives, for each host, the parts of a path that only a link to join a meeting has.
	// These services also put links to help pages and settings into an invitation.
	meetingServices = map[string][]string{
		"meet.google.com":     {"/"},
		"zoom.us":             {"/j/", "/my/", "/w/", "/s/"},
		"teams.microsoft.com": {"/l/meetup-join/", "/meet/"},
		"teams.live.com":      {"/meet/"},
		"webex.com":           {"/meet/", "/join/", "/j.php"},
	}
)

// MeetingLink gives the first link to a known meeting service in texts, or an empty text. Other people write the
// invitations, so it never gives a different link.
func MeetingLink(texts ...string) string {
	for _, text := range texts {
		for _, address := range webAddress.FindAllString(text, -1) {
			address = strings.TrimRight(html.UnescapeString(address), ".,;:!?)]")
			if isMeeting(address) {
				return address
			}
		}
	}
	return ""
}

func isMeeting(address string) bool {
	link, err := url.Parse(address)
	if err != nil || link.User != nil || len(link.Path) < 2 {
		return false
	}
	host := strings.ToLower(link.Hostname())
	for service, paths := range meetingServices {
		if host != service && !strings.HasSuffix(host, "."+service) {
			continue
		}
		for _, path := range paths {
			if strings.Contains(link.Path, path) {
				return true
			}
		}
	}
	return false
}
