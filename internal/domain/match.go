// Package domain turns raw Sofascore API structs into the small, display-ready
// model the dashboard renders. It is pure (no HTTP) and unit-tested against the
// recorded fixtures.
package domain

import (
	"fmt"
	"time"

	"github.com/gabrielmedeiros/worldcup-tui/internal/sofascore"
)

// Phase is the coarse match state the dashboard groups by.
type Phase int

const (
	Upcoming Phase = iota
	Live
	Finished
)

// Team is the display-ready competitor.
type Team struct {
	ID          int
	Name        string
	ShortName   string
	Code        string // nameCode, e.g. "BRA"
	Alpha2      string // ISO country code, for the emoji flag
	CountryName string
}

// Match is one fixture, ready to render.
type Match struct {
	ID                int
	Slug              string
	Home              Team
	Away              Team
	HomeScore         int
	AwayScore         int
	Phase             Phase
	StatusType        string // raw: notstarted/inprogress/finished
	StatusDescription string
	Kickoff           time.Time // UTC; render in local time
	Round             int
	RoundName         string // knockout stage name, when present
	GroupName         string // group stage label, when present
	WinnerCode        int

	// Raw anchors retained for live-clock computation.
	status sofascore.Status
	time   sofascore.EventTime
}

// FromEvent maps a raw Sofascore event to a Match. It returns ok=false for
// events missing the id or kickoff time (mirrors the reference parser, which
// skips such rows).
func FromEvent(e sofascore.Event) (Match, bool) {
	if e.ID == 0 || e.StartTimestamp == 0 {
		return Match{}, false
	}
	return Match{
		ID:                e.ID,
		Slug:              e.Slug,
		Home:              teamFromEvent(e.HomeTeam),
		Away:              teamFromEvent(e.AwayTeam),
		HomeScore:         e.HomeScore.Current,
		AwayScore:         e.AwayScore.Current,
		Phase:             phaseFromStatus(e.Status.Type),
		StatusType:        e.Status.Type,
		StatusDescription: e.Status.Description,
		Kickoff:           time.Unix(e.StartTimestamp, 0).UTC(),
		Round:             e.RoundInfo.Round,
		RoundName:         e.RoundInfo.Name,
		GroupName:         e.Tournament.GroupName,
		WinnerCode:        e.WinnerCode,
		status:            e.Status,
		time:              e.Time,
	}, true
}

// MatchesFromEvents maps a slice of events, dropping any that fail to map.
func MatchesFromEvents(events []sofascore.Event) []Match {
	out := make([]Match, 0, len(events))
	for _, e := range events {
		if m, ok := FromEvent(e); ok {
			out = append(out, m)
		}
	}
	return out
}

func teamFromEvent(t sofascore.Team) Team {
	return Team{
		ID:          t.ID,
		Name:        t.Name,
		ShortName:   t.ShortName,
		Code:        t.NameCode,
		Alpha2:      t.Country.Alpha2,
		CountryName: t.Country.Name,
	}
}

func phaseFromStatus(statusType string) Phase {
	switch statusType {
	case "inprogress":
		return Live
	case "finished":
		return Finished
	default:
		return Upcoming
	}
}

// IsLive reports whether the match is in progress.
func (m Match) IsLive() bool { return m.Phase == Live }

// IsUpcoming reports whether the match has not started.
func (m Match) IsUpcoming() bool { return m.Phase == Upcoming }

// IsFinished reports whether the match has ended.
func (m Match) IsFinished() bool { return m.Phase == Finished }

// StageLabel is the human stage name for the card: the knockout round name if
// present, else the group label, else "Round N", else "".
func (m Match) StageLabel() string {
	switch {
	case m.RoundName != "":
		return m.RoundName
	case m.GroupName != "":
		return m.GroupName
	case m.Round > 0:
		return fmt.Sprintf("Round %d", m.Round)
	default:
		return ""
	}
}

// Clock returns the short clock label ("78'", "HT", "FT", …) for the match at
// time now. Empty for not-started matches.
func (m Match) Clock(now time.Time) string {
	return ClockLabel(m.status, m.time, now)
}
