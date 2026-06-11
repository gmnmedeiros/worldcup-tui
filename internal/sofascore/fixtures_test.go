package sofascore

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

// These tests decode the raw fixtures captured from the live API during the
// step-1 spike, guarding against drift between our structs and the real shapes.

func readFixture(t *testing.T, name string) []byte {
	t.Helper()
	b, err := os.ReadFile(filepath.Join("testdata", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	return b
}

func TestFixtureSeasons(t *testing.T) {
	var resp seasonsResponse
	if err := json.Unmarshal(readFixture(t, "seasons.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Seasons) == 0 {
		t.Fatal("no seasons decoded")
	}
	// Newest first; the 2026 World Cup is the documented fallback id.
	if resp.Seasons[0].ID != FallbackSeasonID {
		t.Errorf("latest season id = %d, want %d", resp.Seasons[0].ID, FallbackSeasonID)
	}
	if resp.Seasons[0].Year != "2026" {
		t.Errorf("latest season year = %q, want 2026", resp.Seasons[0].Year)
	}
}

func TestFixtureSeasonEvents(t *testing.T) {
	var resp eventsResponse
	if err := json.Unmarshal(readFixture(t, "season_events_page0.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Events) == 0 {
		t.Fatal("no events decoded")
	}
	if !resp.HasNextPage {
		t.Error("expected hasNextPage=true on page 0")
	}
	e := resp.Events[0]
	if e.ID == 0 {
		t.Error("first event has zero id")
	}
	if e.HomeTeam.Name == "" || e.AwayTeam.Name == "" {
		t.Errorf("missing team names: %q vs %q", e.HomeTeam.Name, e.AwayTeam.Name)
	}
	if e.HomeTeam.Country.Alpha2 == "" {
		t.Error("home team missing country alpha2 (needed for flags)")
	}
	if e.Tournament.UniqueTournament.ID != WorldCupTournamentID {
		t.Errorf("uniqueTournament id = %d, want %d", e.Tournament.UniqueTournament.ID, WorldCupTournamentID)
	}
	if e.StartTimestamp == 0 {
		t.Error("missing startTimestamp")
	}
}

func TestFixtureLiveEvents(t *testing.T) {
	var resp eventsResponse
	if err := json.Unmarshal(readFixture(t, "live_events.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	if len(resp.Events) == 0 {
		t.Fatal("no live events decoded")
	}
	// At least one in-progress event should carry a live clock anchor.
	var sawClock bool
	for _, e := range resp.Events {
		if e.Status.Type == "inprogress" && e.Time.CurrentPeriodStartTimestamp != 0 {
			sawClock = true
			break
		}
	}
	if !sawClock {
		t.Error("no in-progress event exposed currentPeriodStartTimestamp")
	}
}

func TestFixtureIncidents(t *testing.T) {
	var resp incidentsResponse
	if err := json.Unmarshal(readFixture(t, "incidents.json"), &resp); err != nil {
		t.Fatalf("unmarshal: %v", err)
	}
	var goals, cards int
	for _, inc := range resp.Incidents {
		switch inc.IncidentType {
		case "goal":
			goals++
			if inc.Player.Name == "" {
				t.Error("goal incident missing player name")
			}
		case "card":
			cards++
			if inc.IncidentClass == "" {
				t.Error("card incident missing class (yellow/red)")
			}
		}
	}
	if goals == 0 || cards == 0 {
		t.Errorf("fixture should contain both goals and cards; got goals=%d cards=%d", goals, cards)
	}
}
