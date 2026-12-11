package session

import (
	"net/http"
	"strings"
	"time"
	_ "time/tzdata"
)

const calendarDateFormat = "2006-01-02"
const calendarTimeFormat = "15:04"

type calendarRule struct {
	firstDay time.Time
	hour     int
	minute   int
	interval int
	zone     *time.Location
}

func parseCalendarRule(frequency, date, clock, zone string) (calendarRule, error) {
	var interval int
	switch frequency {
	case "once":
	case "daily":
		interval = 1
	case "weekly":
		interval = 7
	default:
		return calendarRule{}, ErrInvalid
	}
	firstDay, dateErr := time.Parse(calendarDateFormat, date)
	wallTime, timeErr := time.Parse(calendarTimeFormat, clock)
	if dateErr != nil || timeErr != nil || firstDay.Year() < 1 ||
		firstDay.Format(calendarDateFormat) != date || wallTime.Format(calendarTimeFormat) != clock {
		return calendarRule{}, ErrInvalid
	}
	if zone == "" || len(zone) > 128 || zone == "Local" || zone == "localtime" ||
		zone == "posixrules" || strings.HasPrefix(zone, "posix/") || strings.HasPrefix(zone, "right/") {
		return calendarRule{}, ErrInvalid
	}
	for _, part := range strings.Split(zone, "/") {
		if part == "" || strings.ContainsFunc(part, func(c rune) bool {
			return !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.ContainsRune("_+-", c))
		}) {
			return calendarRule{}, ErrInvalid
		}
	}
	location, err := time.LoadLocation(zone)
	if err != nil {
		return calendarRule{}, ErrInvalid
	}
	return calendarRule{firstDay: firstDay, hour: wallTime.Hour(), minute: wallTime.Minute(), interval: interval, zone: location}, nil
}

func (rule calendarRule) next(now time.Time) *time.Time {
	day := rule.firstDay
	localNow := now.In(rule.zone)
	today := time.Date(localNow.Year(), localNow.Month(), localNow.Day(), 0, 0, 0, 0, time.UTC)
	if rule.interval != 0 && day.Before(today) {
		if rule.interval == 7 {
			untilWeekday := (7 + int(day.Weekday()) - int(today.Weekday())) % 7
			today = today.AddDate(0, 0, untilWeekday)
		}
		day = today
	}

	// The search starts at the first eligible civil date at or after today.
	// A gap may remove a slot, and a fold contributes only its earliest instant.
	for attempts := 0; attempts < 8 && day.Year() <= 9999; attempts++ {
		wall := day.Add(time.Duration(rule.hour)*time.Hour + time.Duration(rule.minute)*time.Minute)
		if instant := firstCalendarInstant(wall, rule.zone); instant != nil && instant.After(now) {
			return instant
		}
		if rule.interval == 0 {
			break
		}
		day = day.AddDate(0, 0, rule.interval)
	}
	return nil
}

func firstCalendarInstant(wall time.Time, zone *time.Location) *time.Time {
	// Treat wall as a civil label. Try the offsets in the surrounding zone
	// intervals and require a round trip to that label. The window exceeds all
	// IANA UTC offsets, including historical ones.
	const window = 36 * time.Hour
	var first *time.Time
	local := wall.Add(-window).In(zone)
	for segments := 0; segments < 32; segments++ {
		_, offset := local.Zone()
		instant := wall.Add(-time.Duration(offset) * time.Second)
		if instant.Year() >= 1 && instant.Year() <= 9999 {
			mapped := instant.In(zone)
			if mapped.Year() == wall.Year() && mapped.YearDay() == wall.YearDay() &&
				mapped.Hour() == wall.Hour() && mapped.Minute() == wall.Minute() && mapped.Second() == 0 &&
				(first == nil || instant.Before(*first)) {
				first = &instant
			}
		}
		_, end := local.ZoneBounds()
		if end.IsZero() || !end.After(local) || end.After(wall.Add(window)) {
			break
		}
		local = end
	}
	return first
}

type calendarPreview struct {
	NextAt *time.Time `json:"nextAt"`
	Date   string     `json:"date,omitempty"`
	Time   string     `json:"time,omitempty"`
	Zone   string     `json:"zone,omitempty"`
}

func (m *Manager) serveCalendarPreview(w http.ResponseWriter, r *http.Request, now time.Time) {
	if r.Method != http.MethodGet {
		w.Header().Set("Allow", http.MethodGet)
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
	q := r.URL.Query()
	root, err := m.resolver.OpenProject(q.Get("projectId"))
	if err != nil {
		writeReply(w, nil, ErrNotFound)
		return
	}
	root.Close()

	rule, err := parseCalendarRule(q.Get("frequency"), q.Get("date"), q.Get("time"), q.Get("zone"))
	if err != nil {
		writeReply(w, nil, err)
		return
	}
	result := calendarPreview{NextAt: rule.next(now)}
	if result.NextAt != nil {
		local := result.NextAt.In(rule.zone)
		result.Date = local.Format(calendarDateFormat)
		result.Time = local.Format(calendarTimeFormat)
		result.Zone = rule.zone.String()
	}
	writeReply(w, result, nil)
}
