package session

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"os"
	"testing"
	"time"
)

func TestNextCalendarOccurrence(t *testing.T) {
	for _, tc := range []struct {
		name, frequency, date, clock, zone, now, want string
	}{
		{"first civil date", "weekly", "2027-01-08", "09:30", "America/Argentina/Mendoza", "2026-12-11T12:20:00Z", "2027-01-08T12:30:00Z"},
		{"once strictly future", "once", "2026-12-11", "09:30", "America/Argentina/Mendoza", "2026-12-11T12:30:00Z", ""},
		{"one-time gap", "once", "2026-03-08", "02:30", "America/New_York", "2026-03-08T05:00:00Z", ""},
		{"daily skips hour gap", "daily", "2026-03-08", "02:30", "America/New_York", "2026-03-08T05:00:00Z", "2026-03-09T06:30:00Z"},
		{"whole civil date skipped", "daily", "2011-12-30", "12:00", "Pacific/Apia", "2011-12-30T00:00:00Z", "2011-12-30T22:00:00Z"},
		{"weekly skips gap on same weekday", "weekly", "2000-01-02", "02:30", "America/New_York", "2026-03-08T05:00:00Z", "2026-03-15T06:30:00Z"},
		{"weekly aligns without walking past dates", "weekly", "2020-01-06", "09:30", "America/Argentina/Mendoza", "2026-12-11T12:00:00Z", "2026-12-14T12:30:00Z"},
		{"fold picks first", "once", "2026-11-01", "01:30", "America/New_York", "2026-11-01T05:00:00Z", "2026-11-01T05:30:00Z"},
		{"fold once after first", "once", "2026-11-01", "01:30", "America/New_York", "2026-11-01T06:00:00Z", ""},
		{"fold daily after first", "daily", "2026-01-01", "01:30", "America/New_York", "2026-11-01T06:00:00Z", "2026-11-02T06:30:00Z"},
		{"half-hour fold", "once", "2026-04-05", "01:45", "Australia/Lord_Howe", "2026-04-04T14:15:00Z", "2026-04-04T14:45:00Z"},
		{"half-hour fold after first", "once", "2026-04-05", "01:45", "Australia/Lord_Howe", "2026-04-04T15:00:00Z", ""},
		{"historical sub-minute offset", "once", "1900-01-01", "12:00", "Europe/Paris", "1899-12-31T00:00:00Z", "1900-01-01T11:50:39Z"},
		{"end of supported calendar", "daily", "9999-12-31", "00:00", "UTC", "9999-12-31T12:00:00Z", ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			rule, err := parseCalendarRule(tc.frequency, tc.date, tc.clock, tc.zone)
			if err != nil {
				t.Fatal(err)
			}
			now, err := time.Parse(time.RFC3339, tc.now)
			if err != nil {
				t.Fatal(err)
			}
			var result string
			if next := rule.next(now); next != nil {
				result = next.Format(time.RFC3339)
			}
			if result != tc.want {
				t.Errorf("next = %q, want %q", result, tc.want)
			}
		})
	}
}

func TestCalendarPreviewUsesProjectAndDoesNotWrite(t *testing.T) {
	root := t.TempDir()
	m := NewManager(chatStartProjects{"registered": root}, nil)
	t.Cleanup(m.Close)
	now := time.Date(2026, 12, 11, 12, 20, 0, 0, time.UTC)
	for _, tc := range []struct {
		project, frequency, date, clock, zone string
		status                                int
	}{
		{"registered", "once", "2026-12-11", "09:30", "America/Argentina/Mendoza", http.StatusOK},
		{"registered", "once", "2026-12-11", "00:30", "Etc/GMT+3", http.StatusOK},
		{"registered", "hourly", "2026-12-11", "09:30", "UTC", http.StatusBadRequest},
		{"registered", "once", "2026-02-29", "09:30", "UTC", http.StatusBadRequest},
		{"registered", "once", "0000-01-01", "09:30", "UTC", http.StatusBadRequest},
		{"registered", "once", "2026-12-11", "9:30", "UTC", http.StatusBadRequest},
		{"registered", "once", "2026-12-11", "09:30", "Local", http.StatusBadRequest},
		{"registered", "once", "2026-12-11", "09:30", "America/Missing", http.StatusBadRequest},
		{"registered", "once", "2026-12-11", "09:30", "../UTC", http.StatusBadRequest},
		{"missing", "once", "2026-12-11", "09:30", "UTC", http.StatusNotFound},
	} {
		q := url.Values{"projectId": {tc.project}, "frequency": {tc.frequency}, "date": {tc.date}, "time": {tc.clock}, "zone": {tc.zone}}
		recorder := httptest.NewRecorder()
		m.serveCalendarPreview(recorder, httptest.NewRequest(http.MethodGet, "/api/v1/chat/calendar-preview?"+q.Encode(), nil), now)
		if recorder.Code != tc.status {
			t.Errorf("%s: status %d, want %d", q, recorder.Code, tc.status)
			continue
		}
		if tc.status != http.StatusOK {
			continue
		}
		var result calendarPreview
		if err := json.Unmarshal(recorder.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		if tc.zone == "America/Argentina/Mendoza" && (result.NextAt == nil || result.NextAt.Format(time.RFC3339) != "2026-12-11T12:30:00Z" || result.Date != tc.date || result.Time != tc.clock || result.Zone != tc.zone) {
			t.Errorf("incorrect preview: %s", recorder.Body)
		}
		if tc.zone == "Etc/GMT+3" && result.NextAt != nil {
			t.Errorf("expected a null occurrence: %s", recorder.Body)
		}
	}
	recorder := httptest.NewRecorder()
	m.serveCalendarPreview(recorder, httptest.NewRequest(http.MethodPost, "/api/v1/chat/calendar-preview", nil), now)
	if recorder.Code != http.StatusMethodNotAllowed || recorder.Header().Get("Allow") != http.MethodGet {
		t.Errorf("unexpected method accepted: %d", recorder.Code)
	}
	entries, err := os.ReadDir(root)
	if err != nil || len(entries) != 0 {
		t.Errorf("preview wrote to project: %v, %v", entries, err)
	}
}
