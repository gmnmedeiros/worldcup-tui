package sofascore

import (
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

// newTestClient points a real tls-client at an httptest server and disables
// real sleeps so retries/pagination run instantly.
func newTestClient(t *testing.T, baseURL string) *Client {
	t.Helper()
	c, err := New(
		WithBaseURL(baseURL),
		WithSleep(func(time.Duration) {}),
		WithDelays(0, 0),
	)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return c
}

func TestSeasons(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/unique-tournament/16/seasons" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		if got := r.Header.Get("x-requested-with"); got != "XMLHttpRequest" {
			t.Errorf("missing/incorrect x-requested-with header: %q", got)
		}
		fmt.Fprint(w, `{"seasons":[{"id":58210,"name":"World Cup 2026","year":"2026"},{"id":41087,"name":"World Cup 2022","year":"2022"}]}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	seasons, err := c.Seasons(WorldCupTournamentID)
	if err != nil {
		t.Fatalf("Seasons: %v", err)
	}
	if len(seasons) != 2 {
		t.Fatalf("want 2 seasons, got %d", len(seasons))
	}
	if seasons[0].ID != 58210 || seasons[0].Year != "2026" {
		t.Errorf("unexpected first season: %+v", seasons[0])
	}
}

func TestCurrentSeasonIDFallback(t *testing.T) {
	// Server always 403s → CurrentSeasonID should return the fallback id.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"error":{"code":403,"reason":"challenge"}}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	id, err := c.CurrentSeasonID(WorldCupTournamentID)
	if err == nil {
		t.Fatal("expected an error alongside the fallback")
	}
	if id != FallbackSeasonID {
		t.Errorf("want fallback %d, got %d", FallbackSeasonID, id)
	}
}

func TestSeasonEventsPaginationAndDedupe(t *testing.T) {
	// last/0 -> hasNextPage, last/1 -> last page; next/0 -> single page.
	// Event id 100 appears in both last/1 and next/0 and must be deduped.
	var hits int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		hits++
		switch r.URL.Path {
		case "/unique-tournament/16/season/58210/events/last/0":
			fmt.Fprint(w, `{"events":[{"id":1},{"id":2}],"hasNextPage":true}`)
		case "/unique-tournament/16/season/58210/events/last/1":
			fmt.Fprint(w, `{"events":[{"id":3},{"id":100}],"hasNextPage":false}`)
		case "/unique-tournament/16/season/58210/events/next/0":
			fmt.Fprint(w, `{"events":[{"id":100},{"id":4}],"hasNextPage":false}`)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	events, err := c.SeasonEvents(WorldCupTournamentID, FallbackSeasonID)
	if err != nil {
		t.Fatalf("SeasonEvents: %v", err)
	}
	if hits != 3 {
		t.Errorf("want 3 requests (last/0, last/1, next/0), got %d", hits)
	}
	wantIDs := []int{1, 2, 3, 100, 4}
	if len(events) != len(wantIDs) {
		t.Fatalf("want %d deduped events, got %d (%+v)", len(wantIDs), len(events), events)
	}
	for i, id := range wantIDs {
		if events[i].ID != id {
			t.Errorf("event[%d] id = %d, want %d", i, events[i].ID, id)
		}
	}
}

func TestSeasonEventsTolerates404Direction(t *testing.T) {
	// "last" 404s (no past matches yet); "next" returns the upcoming events.
	// SeasonEvents must skip the empty direction, not fail the whole call.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/events/last/0"):
			w.WriteHeader(http.StatusNotFound)
		case strings.Contains(r.URL.Path, "/events/next/0"):
			fmt.Fprint(w, `{"events":[{"id":1},{"id":2}],"hasNextPage":false}`)
		default:
			t.Errorf("unexpected path %q", r.URL.Path)
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	events, err := c.SeasonEvents(WorldCupTournamentID, FallbackSeasonID)
	if err != nil {
		t.Fatalf("SeasonEvents should tolerate a 404 direction, got: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("want 2 events from the next direction, got %d", len(events))
	}
}

func TestSeasonEventsBothDirectionsEmpty(t *testing.T) {
	// Both directions 404 → empty result, no error.
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	events, err := c.SeasonEvents(WorldCupTournamentID, FallbackSeasonID)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(events) != 0 {
		t.Fatalf("want 0 events, got %d", len(events))
	}
}

func TestLiveEventsFilterByTournament(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/sport/football/events/live" {
			t.Errorf("unexpected path %q", r.URL.Path)
		}
		fmt.Fprint(w, `{"events":[
			{"id":10,"tournament":{"uniqueTournament":{"id":16}}},
			{"id":11,"tournament":{"uniqueTournament":{"id":999}}},
			{"id":12,"tournament":{"uniqueTournament":{"id":16}}}
		]}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	events, err := c.LiveEvents(WorldCupTournamentID)
	if err != nil {
		t.Fatalf("LiveEvents: %v", err)
	}
	if len(events) != 2 {
		t.Fatalf("want 2 World Cup live events, got %d", len(events))
	}
	if events[0].ID != 10 || events[1].ID != 12 {
		t.Errorf("unexpected filtered ids: %d, %d", events[0].ID, events[1].ID)
	}
}

func TestErrorMapping(t *testing.T) {
	cases := []struct {
		status int
		want   ErrorKind
	}{
		{http.StatusForbidden, ErrAccessDenied},
		{http.StatusNotFound, ErrNotFound},
		{http.StatusTooManyRequests, ErrRateLimited},
		{http.StatusServiceUnavailable, ErrRateLimited},
		{http.StatusInternalServerError, ErrServerError},
		{http.StatusBadGateway, ErrServerError},
		{http.StatusTeapot, ErrUnknown},
	}
	for _, tc := range cases {
		t.Run(http.StatusText(tc.status), func(t *testing.T) {
			srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.WriteHeader(tc.status)
			}))
			defer srv.Close()

			c := newTestClient(t, srv.URL)
			_, err := c.Incidents(123)
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("want *APIError, got %v", err)
			}
			if apiErr.Kind != tc.want {
				t.Errorf("status %d: kind = %v, want %v", tc.status, apiErr.Kind, tc.want)
			}
			if apiErr.Status != tc.status {
				t.Errorf("APIError.Status = %d, want %d", apiErr.Status, tc.status)
			}
		})
	}
}

func TestRetryThenSuccess(t *testing.T) {
	// First two attempts 503, third 200 → get() should retry and succeed.
	var attempts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		if attempts < 3 {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		fmt.Fprint(w, `{"incidents":[{"incidentType":"goal"}]}`)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	incidents, err := c.Incidents(1)
	if err != nil {
		t.Fatalf("Incidents: %v", err)
	}
	if attempts != 3 {
		t.Errorf("want 3 attempts, got %d", attempts)
	}
	if len(incidents) != 1 || incidents[0].IncidentType != "goal" {
		t.Errorf("unexpected incidents: %+v", incidents)
	}
}

func TestNoRetryOnNotFound(t *testing.T) {
	// 404 is non-retryable → exactly one attempt.
	var attempts int
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		attempts++
		w.WriteHeader(http.StatusNotFound)
	}))
	defer srv.Close()

	c := newTestClient(t, srv.URL)
	if _, err := c.Incidents(1); err == nil {
		t.Fatal("expected error")
	}
	if attempts != 1 {
		t.Errorf("want 1 attempt (no retry on 404), got %d", attempts)
	}
}
