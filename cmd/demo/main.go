// Command demo renders the dashboard on static data so the layout can be
// eyeballed without hitting the live API. It loads the real recorded schedule
// fixture for UPCOMING and fabricates a couple of LIVE/RECENT matches (no live
// World Cup games existed when the fixtures were captured) to exercise every
// section. Run with -print to dump one frame and exit, or without flags for
// the interactive TUI.
package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gmnmedeiros/worldcup-tui/internal/domain"
	"github.com/gmnmedeiros/worldcup-tui/internal/sofascore"
	"github.com/gmnmedeiros/worldcup-tui/internal/ui"
)

func main() {
	printOnce := flag.Bool("print", false, "render one frame to stdout and exit")
	flag.Parse()

	matches, incidents := buildScene()

	now := func() time.Time { return time.Unix(1781210000, 0) }
	opts := []ui.Option{ui.WithNow(now), ui.WithLastUpdated(now())}

	if *printOnce {
		m := ui.New(matches, incidents, opts...)
		// Simulate an 80-col terminal for the static dump.
		updated, _ := m.Update(tea.WindowSizeMsg{Width: 80, Height: 40})
		fmt.Print(updated.View())
		return
	}

	if _, err := tea.NewProgram(ui.New(matches, incidents, opts...), tea.WithAltScreen()).Run(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

// buildScene assembles a representative dataset: fabricated live + recent
// matches plus real upcoming matches from the schedule fixture.
func buildScene() ([]domain.Match, map[int][]domain.MatchIncident) {
	now := time.Unix(1781210000, 0)

	brazil := domain.Team{Name: "Brazil", Code: "BRA", Alpha2: "BR"}
	france := domain.Team{Name: "France", Code: "FRA", Alpha2: "FR"}
	argentina := domain.Team{Name: "Argentina", Code: "ARG", Alpha2: "AR"}
	spain := domain.Team{Name: "Spain", Code: "ESP", Alpha2: "ES"}
	england := domain.Team{Name: "England", Code: "ENG", Alpha2: "EN"}
	germany := domain.Team{Name: "Germany", Code: "GER", Alpha2: "DE"}

	live := domain.Match{
		ID: 1, Home: brazil, Away: france, HomeScore: 2, AwayScore: 1,
		Phase: domain.Live, StatusType: "inprogress", StatusDescription: "2nd half",
		Kickoff: now.Add(-78 * time.Minute).UTC(), RoundName: "Quarterfinal",
	}
	// Give the live card a live clock by pointing FromEvent-style anchors at it.
	liveEvt := sofascore.Event{
		ID: 1, StartTimestamp: live.Kickoff.Unix(),
		Status:    sofascore.Status{Type: "inprogress", Description: "2nd half"},
		Time:      sofascore.EventTime{CurrentPeriodStartTimestamp: now.Add(-33 * time.Minute).Unix()},
		HomeTeam:  sofascore.Team{Name: "Brazil", NameCode: "BRA", Country: sofascore.Country{Alpha2: "BR"}},
		AwayTeam:  sofascore.Team{Name: "France", NameCode: "FRA", Country: sofascore.Country{Alpha2: "FR"}},
		HomeScore: sofascore.Score{Current: 2}, AwayScore: sofascore.Score{Current: 1},
		RoundInfo: sofascore.RoundInfo{Name: "Quarterfinal"},
	}
	live, _ = domain.FromEvent(liveEvt)

	recent := domain.Match{
		ID: 2, Home: argentina, Away: spain, HomeScore: 3, AwayScore: 1,
		Phase: domain.Finished, StatusType: "finished", StatusDescription: "Ended",
		Kickoff: now.Add(-3 * time.Hour).UTC(), RoundName: "Quarterfinal",
	}

	incidents := map[int][]domain.MatchIncident{
		1: {
			{Kind: domain.Goal, Minute: 23, IsHome: true, Player: "Vinicius"},
			{Kind: domain.Goal, Minute: 51, IsHome: false, Player: "Mbappé"},
			{Kind: domain.Goal, Minute: 67, IsHome: true, Player: "Rodrygo"},
			{Kind: domain.YellowCard, Minute: 70, IsHome: false, Player: "Tchouaméni"},
		},
	}

	matches := []domain.Match{live, recent}

	// Append a couple of clearly-upcoming fabricated knockout fixtures.
	matches = append(matches,
		domain.Match{ID: 3, Home: germany, Away: england, Phase: domain.Upcoming,
			StatusType: "notstarted", Kickoff: now.Add(20 * time.Hour).UTC(), RoundName: "Semifinal"},
	)

	// Plus real upcoming matches from the recorded schedule fixture.
	matches = append(matches, loadFixtureUpcoming()...)

	return matches, incidents
}

func loadFixtureUpcoming() []domain.Match {
	b, err := os.ReadFile("internal/sofascore/testdata/season_events_page0.json")
	if err != nil {
		return nil
	}
	var resp struct {
		Events []sofascore.Event `json:"events"`
	}
	if err := json.Unmarshal(b, &resp); err != nil {
		return nil
	}
	all := domain.MatchesFromEvents(resp.Events)
	if len(all) > 4 {
		all = all[:4]
	}
	return all
}
