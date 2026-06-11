package ui

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/gmnmedeiros/worldcup-tui/internal/sofascore"
)

func testClient(t *testing.T, baseURL string) *sofascore.Client {
	t.Helper()
	c, err := sofascore.New(
		sofascore.WithBaseURL(baseURL),
		sofascore.WithSleep(func(time.Duration) {}),
		sofascore.WithDelays(0, 0),
	)
	if err != nil {
		t.Fatalf("New client: %v", err)
	}
	return c
}

func TestFetchScheduleCmd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.Contains(r.URL.Path, "/events/last/0"):
			fmt.Fprint(w, `{"events":[
				{"id":1,"startTimestamp":1781204400,"status":{"type":"finished","description":"Ended"},
				 "homeTeam":{"name":"Brazil","nameCode":"BRA","country":{"alpha2":"BR"}},
				 "awayTeam":{"name":"Serbia","nameCode":"SRB","country":{"alpha2":"RS"}},
				 "homeScore":{"current":2},"awayScore":{"current":0}}
			],"hasNextPage":false}`)
		case strings.Contains(r.URL.Path, "/events/next/0"):
			fmt.Fprint(w, `{"events":[
				{"id":2,"startTimestamp":1781290800,"status":{"type":"notstarted","description":"Not started"},
				 "homeTeam":{"name":"France","nameCode":"FRA","country":{"alpha2":"FR"}},
				 "awayTeam":{"name":"Mexico","nameCode":"MEX","country":{"alpha2":"MX"}}}
			],"hasNextPage":false}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := testClient(t, srv.URL)
	msg := fetchScheduleCmd(c, 16, 58210)()
	sm, ok := msg.(scheduleMsg)
	if !ok {
		t.Fatalf("want scheduleMsg, got %T", msg)
	}
	if sm.err != nil {
		t.Fatalf("unexpected err: %v", sm.err)
	}
	if len(sm.matches) != 2 {
		t.Fatalf("want 2 matches, got %d", len(sm.matches))
	}
}

func TestFetchScheduleCmdError(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusForbidden)
	}))
	defer srv.Close()

	msg := fetchScheduleCmd(testClient(t, srv.URL), 16, 58210)()
	sm := msg.(scheduleMsg)
	if sm.err == nil {
		t.Error("expected an error message")
	}
}

func TestFetchLiveCmd(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path == "/sport/football/events/live":
			fmt.Fprint(w, `{"events":[
				{"id":100,"startTimestamp":1781204400,
				 "tournament":{"uniqueTournament":{"id":16}},
				 "status":{"type":"inprogress","description":"2nd half"},
				 "time":{"currentPeriodStartTimestamp":1781200000},
				 "homeTeam":{"name":"Brazil","nameCode":"BRA","country":{"alpha2":"BR"}},
				 "awayTeam":{"name":"France","nameCode":"FRA","country":{"alpha2":"FR"}},
				 "homeScore":{"current":2},"awayScore":{"current":1}},
				{"id":200,"tournament":{"uniqueTournament":{"id":999}}}
			]}`)
		case r.URL.Path == "/event/100/incidents":
			fmt.Fprint(w, `{"incidents":[
				{"incidentType":"goal","time":23,"isHome":true,"player":{"shortName":"Vinicius"}},
				{"incidentType":"card","incidentClass":"yellow","time":70,"isHome":false,"player":{"shortName":"Tchouaméni"}}
			]}`)
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer srv.Close()

	c := testClient(t, srv.URL)
	msg := fetchLiveCmd(c, 16)()
	lm, ok := msg.(liveMsg)
	if !ok {
		t.Fatalf("want liveMsg, got %T", msg)
	}
	if lm.err != nil {
		t.Fatalf("unexpected err: %v", lm.err)
	}
	if len(lm.live) != 1 || lm.live[0].ID != 100 {
		t.Fatalf("want 1 World Cup live match (id 100), got %+v", lm.live)
	}
	if len(lm.incidents[100]) != 2 {
		t.Errorf("want 2 incidents for match 100, got %d", len(lm.incidents[100]))
	}
}
