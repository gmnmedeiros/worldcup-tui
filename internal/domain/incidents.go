package domain

import "github.com/gabrielmedeiros/worldcup-tui/internal/sofascore"

// IncidentKind is the subset of incident types the dashboard shows.
type IncidentKind int

const (
	Goal IncidentKind = iota
	YellowCard
	RedCard
)

// addedTimeSentinel is Sofascore's "no added time" marker on period rows.
const addedTimeSentinel = 999

// MatchIncident is a goal or card, ready to render on a live card.
type MatchIncident struct {
	Kind      IncidentKind
	Minute    int
	AddedTime int    // 0 when none
	IsHome    bool   // which side; drives left/right column placement
	Player    string // scorer or booked player
	Class     string // raw class: "penalty"/"ownGoal" for goals, etc.
}

// FilterIncidents keeps only goals and cards from a raw incidents timeline,
// dropping periods, substitutions, injury time markers, and rescinded cards.
// Order is preserved (the API returns newest-first).
func FilterIncidents(raw []sofascore.Incident) []MatchIncident {
	out := make([]MatchIncident, 0, len(raw))
	for _, inc := range raw {
		switch inc.IncidentType {
		case "goal":
			out = append(out, MatchIncident{
				Kind:      Goal,
				Minute:    inc.Time,
				AddedTime: normalizeAddedTime(inc.AddedTime),
				IsHome:    inc.IsHome,
				Player:    playerName(inc.Player),
				Class:     inc.IncidentClass,
			})
		case "card":
			if inc.Rescinded {
				continue
			}
			out = append(out, MatchIncident{
				Kind:      cardKind(inc.IncidentClass),
				Minute:    inc.Time,
				AddedTime: normalizeAddedTime(inc.AddedTime),
				IsHome:    inc.IsHome,
				Player:    playerName(inc.Player),
				Class:     inc.IncidentClass,
			})
		}
	}
	return out
}

// cardKind maps a card's class to yellow/red. A second yellow ("yellowRed")
// and a straight red both render as a red card.
func cardKind(class string) IncidentKind {
	if class == "yellow" {
		return YellowCard
	}
	return RedCard
}

func normalizeAddedTime(at int) int {
	if at <= 0 || at == addedTimeSentinel {
		return 0
	}
	return at
}

func playerName(p sofascore.Player) string {
	if p.ShortName != "" {
		return p.ShortName
	}
	return p.Name
}
