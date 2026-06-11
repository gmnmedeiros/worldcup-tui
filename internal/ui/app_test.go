package ui

import (
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gmnmedeiros/worldcup-tui/internal/domain"
)

func fixedNow() time.Time { return time.Unix(1781210000, 0) }

func sceneModel() Model {
	now := fixedNow()
	live := domain.Match{
		ID: 1, Home: domain.Team{Name: "Brazil", Code: "BRA", Alpha2: "BR"},
		Away:      domain.Team{Name: "France", Code: "FRA", Alpha2: "FR"},
		HomeScore: 2, AwayScore: 1, Phase: domain.Live,
		StatusType: "inprogress", StatusDescription: "2nd half",
		Kickoff: now.Add(-78 * time.Minute).UTC(), RoundName: "Quarterfinal",
	}
	recent := domain.Match{
		ID: 2, Home: domain.Team{Name: "Argentina", Code: "ARG", Alpha2: "AR"},
		Away:      domain.Team{Name: "Spain", Code: "ESP", Alpha2: "ES"},
		HomeScore: 3, AwayScore: 1, Phase: domain.Finished,
		StatusType: "finished", StatusDescription: "Ended",
		Kickoff: now.Add(-3 * time.Hour).UTC(),
	}
	upcoming := domain.Match{
		ID: 3, Home: domain.Team{Name: "Germany", Code: "GER", Alpha2: "DE"},
		Away:  domain.Team{Name: "England", Code: "ENG", Alpha2: "EN"},
		Phase: domain.Upcoming, StatusType: "notstarted",
		Kickoff: now.Add(20 * time.Hour).UTC(), RoundName: "Semifinal",
	}
	incidents := map[int][]domain.MatchIncident{
		1: {
			{Kind: domain.Goal, Minute: 23, IsHome: true, Player: "Vinicius"},
			{Kind: domain.Goal, Minute: 51, IsHome: false, Player: "Mbappé"},
			{Kind: domain.YellowCard, Minute: 70, IsHome: false, Player: "Tchouaméni"},
		},
	}
	return New([]domain.Match{live, recent, upcoming}, incidents,
		WithNow(fixedNow), WithLastUpdated(now))
}

func TestViewRendersAllSections(t *testing.T) {
	view := stripANSI(sceneModel().View())

	for _, want := range []string{
		"FIFA World Cup 2026", "updated",
		"LIVE", "Brazil", "France", "2 – 1", "Quarterfinal",
		"Vinicius", "Tchouaméni",
		"UPCOMING", "Germany", "England", "Semifinal",
		"RECENT", "Argentina", "Spain", "FT",
		"q quit", "r refresh",
	} {
		if !strings.Contains(view, want) {
			t.Errorf("view missing %q\n---\n%s", want, view)
		}
	}
}

func TestViewLiveClockShown(t *testing.T) {
	view := stripANSI(sceneModel().View())
	// 2nd half, anchored so the match reads in the 70s–80s minute range.
	if !strings.Contains(view, "'") {
		t.Error("expected a live minute marker in the view")
	}
}

func TestEmptyState(t *testing.T) {
	view := stripANSI(New(nil, nil, WithNow(fixedNow)).View())
	if !strings.Contains(view, "No World Cup matches") {
		t.Errorf("empty state missing placeholder:\n%s", view)
	}
}

func TestUpdateQuit(t *testing.T) {
	m := sceneModel()
	updated, cmd := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'q'}})
	if cmd == nil {
		t.Fatal("expected a quit command")
	}
	if !updated.(Model).quitting {
		t.Error("model should be quitting after 'q'")
	}
	if updated.(Model).View() != "" {
		t.Error("quitting view should be empty")
	}
}

func TestUpdateWindowSize(t *testing.T) {
	m := sceneModel()
	updated, _ := m.Update(tea.WindowSizeMsg{Width: 100, Height: 40})
	if updated.(Model).width != 100 {
		t.Errorf("width = %d, want 100", updated.(Model).width)
	}
}
