package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gmnmedeiros/worldcup-tui/internal/domain"
	"github.com/gmnmedeiros/worldcup-tui/internal/sofascore"
)

// Inter-incident delay when fetching per-match incidents on a live tick, to
// stay polite to the API (a live tick fetches one /incidents call per live
// match).
const incidentDelay = 150 * time.Millisecond

// --- Messages ---

// seasonMsg carries the resolved season id (the client returns the fallback id
// even on error, so seasonID is always usable).
type seasonMsg struct {
	seasonID int
	err      error
}

// scheduleMsg is the result of a full season schedule fetch.
type scheduleMsg struct {
	matches []domain.Match
	err     error
}

// liveMsg is the result of a live-feed fetch plus per-match incidents.
type liveMsg struct {
	live      []domain.Match
	incidents map[int][]domain.MatchIncident
	err       error
}

// scheduleTickMsg / liveTickMsg re-arm the two polling loops.
type scheduleTickMsg time.Time
type liveTickMsg time.Time

// --- Commands ---

func resolveSeasonCmd(c *sofascore.Client, tournamentID int) tea.Cmd {
	return func() tea.Msg {
		id, err := c.CurrentSeasonID(tournamentID)
		return seasonMsg{seasonID: id, err: err}
	}
}

func fetchScheduleCmd(c *sofascore.Client, tournamentID, seasonID int) tea.Cmd {
	return func() tea.Msg {
		events, err := c.SeasonEvents(tournamentID, seasonID)
		if err != nil {
			return scheduleMsg{err: err}
		}
		return scheduleMsg{matches: domain.MatchesFromEvents(events)}
	}
}

// fetchLiveCmd fetches the live feed (filtered to the tournament) and the
// incidents for each live match. Incident failures are tolerated per match so
// one bad call doesn't sink the whole tick.
func fetchLiveCmd(c *sofascore.Client, tournamentID int) tea.Cmd {
	return func() tea.Msg {
		events, err := c.LiveEvents(tournamentID)
		if err != nil {
			return liveMsg{err: err}
		}
		matches := domain.MatchesFromEvents(events)
		incidents := make(map[int][]domain.MatchIncident, len(matches))
		for i, mt := range matches {
			if i > 0 {
				time.Sleep(incidentDelay)
			}
			raw, err := c.Incidents(mt.ID)
			if err != nil {
				continue
			}
			incidents[mt.ID] = domain.FilterIncidents(raw)
		}
		return liveMsg{live: matches, incidents: incidents}
	}
}

func scheduleTickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return scheduleTickMsg(t) })
}

func liveTickCmd(d time.Duration) tea.Cmd {
	return tea.Tick(d, func(t time.Time) tea.Msg { return liveTickMsg(t) })
}
