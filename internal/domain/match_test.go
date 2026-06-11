package domain

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/gabrielmedeiros/worldcup-tui/internal/sofascore"
)

func TestFromEventMapping(t *testing.T) {
	e := sofascore.Event{
		ID:             15186710,
		Slug:           "mexico-south-africa",
		StartTimestamp: 1781204400,
		Tournament:     sofascore.Tournament{GroupName: "Group A"},
		RoundInfo:      sofascore.RoundInfo{Round: 1},
		Status:         sofascore.Status{Type: "notstarted", Description: "Not started"},
		HomeTeam: sofascore.Team{ID: 4781, Name: "Mexico", NameCode: "MEX",
			Country: sofascore.Country{Alpha2: "MX", Name: "Mexico"}},
		AwayTeam: sofascore.Team{ID: 4736, Name: "South Africa", NameCode: "RSA",
			Country: sofascore.Country{Alpha2: "ZA", Name: "South Africa"}},
	}

	m, ok := FromEvent(e)
	if !ok {
		t.Fatal("FromEvent returned ok=false for a valid event")
	}
	if m.ID != 15186710 || m.Home.Name != "Mexico" || m.Away.Code != "RSA" {
		t.Errorf("unexpected mapping: %+v", m)
	}
	if m.Home.Alpha2 != "MX" {
		t.Errorf("home alpha2 = %q, want MX", m.Home.Alpha2)
	}
	if !m.IsUpcoming() || m.Phase != Upcoming {
		t.Errorf("phase = %v, want Upcoming", m.Phase)
	}
	if m.StageLabel() != "Group A" {
		t.Errorf("StageLabel = %q, want Group A", m.StageLabel())
	}
	if !m.Kickoff.Equal(time.Unix(1781204400, 0).UTC()) {
		t.Errorf("kickoff = %v", m.Kickoff)
	}
}

func TestFromEventSkipsInvalid(t *testing.T) {
	if _, ok := FromEvent(sofascore.Event{StartTimestamp: 123}); ok {
		t.Error("event with zero id should be skipped")
	}
	if _, ok := FromEvent(sofascore.Event{ID: 1}); ok {
		t.Error("event with zero startTimestamp should be skipped")
	}
}

func TestStageLabelPrecedence(t *testing.T) {
	cases := []struct {
		m    Match
		want string
	}{
		{Match{RoundName: "Quarterfinal", GroupName: "Group A", Round: 5}, "Quarterfinal"},
		{Match{GroupName: "Group B", Round: 1}, "Group B"},
		{Match{Round: 3}, "Round 3"},
		{Match{}, ""},
	}
	for _, tc := range cases {
		if got := tc.m.StageLabel(); got != tc.want {
			t.Errorf("StageLabel(%+v) = %q, want %q", tc.m, got, tc.want)
		}
	}
}

// Fixture-backed: the recorded season schedule maps cleanly and is all upcoming
// (captured on World Cup opening day before any kickoff).
func TestMappingFromSeasonFixture(t *testing.T) {
	var resp struct {
		Events []sofascore.Event `json:"events"`
	}
	b, err := os.ReadFile(filepath.Join("..", "sofascore", "testdata", "season_events_page0.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	matches := MatchesFromEvents(resp.Events)
	if len(matches) != len(resp.Events) {
		t.Fatalf("mapped %d of %d events", len(matches), len(resp.Events))
	}
	for _, m := range matches {
		if m.Home.Name == "" || m.Away.Name == "" {
			t.Errorf("match %d missing team names", m.ID)
		}
		if m.Home.Alpha2 == "" {
			t.Errorf("match %d missing home alpha2", m.ID)
		}
		if m.StageLabel() == "" {
			t.Errorf("match %d has no stage label", m.ID)
		}
	}
}

// Fixture-backed: at least one in-progress event from the live feed yields a
// non-empty clock label.
func TestClockFromLiveFixture(t *testing.T) {
	var resp struct {
		Events []sofascore.Event `json:"events"`
	}
	b, err := os.ReadFile(filepath.Join("..", "sofascore", "testdata", "live_events.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}

	now := time.Now()
	var sawLabel bool
	for _, e := range resp.Events {
		m, ok := FromEvent(e)
		if !ok || !m.IsLive() {
			continue
		}
		if m.Clock(now) != "" {
			sawLabel = true
			break
		}
	}
	if !sawLabel {
		t.Error("no in-progress fixture match produced a clock label")
	}
}
