package ui

import (
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/gmnmedeiros/worldcup-tui/internal/domain"
)

var ansiRE = regexp.MustCompile(`\x1b\[[0-9;]*m`)

func stripANSI(s string) string { return ansiRE.ReplaceAllString(s, "") }

func mkMatch(id int, phase domain.Phase, kickoff time.Time) domain.Match {
	return domain.Match{
		ID:         id,
		Home:       domain.Team{Name: "Home", Code: "HOM", Alpha2: "BR"},
		Away:       domain.Team{Name: "Away", Code: "AWY", Alpha2: "FR"},
		Phase:      phase,
		StatusType: map[domain.Phase]string{domain.Live: "inprogress", domain.Upcoming: "notstarted", domain.Finished: "finished"}[phase],
		Kickoff:    kickoff,
	}
}

func TestGroupMatches(t *testing.T) {
	base := time.Unix(1781200000, 0).UTC()
	matches := []domain.Match{
		mkMatch(1, domain.Upcoming, base.Add(2*time.Hour)),
		mkMatch(2, domain.Live, base.Add(1*time.Hour)),
		mkMatch(3, domain.Upcoming, base.Add(1*time.Hour)),
		mkMatch(4, domain.Finished, base.Add(-1*time.Hour)),
		mkMatch(5, domain.Finished, base.Add(-2*time.Hour)),
		mkMatch(6, domain.Live, base.Add(30*time.Minute)),
	}
	live, upcoming, recent := groupMatches(matches)

	if len(live) != 2 || live[0].ID != 6 || live[1].ID != 2 {
		t.Errorf("live order wrong: %v", ids(live))
	}
	if len(upcoming) != 2 || upcoming[0].ID != 3 || upcoming[1].ID != 1 {
		t.Errorf("upcoming order wrong: %v", ids(upcoming))
	}
	// Recent newest-first.
	if len(recent) != 2 || recent[0].ID != 4 || recent[1].ID != 5 {
		t.Errorf("recent order wrong: %v", ids(recent))
	}
}

func TestGroupMatchesCapsRecent(t *testing.T) {
	base := time.Unix(1781200000, 0).UTC()
	var matches []domain.Match
	for i := 0; i < maxRecent+3; i++ {
		matches = append(matches, mkMatch(i, domain.Finished, base.Add(time.Duration(-i)*time.Hour)))
	}
	_, _, recent := groupMatches(matches)
	if len(recent) != maxRecent {
		t.Errorf("recent len = %d, want %d", len(recent), maxRecent)
	}
}

func TestIncidentLabel(t *testing.T) {
	cases := []struct {
		inc  domain.MatchIncident
		want string
	}{
		{domain.MatchIncident{Kind: domain.Goal, Minute: 23, Player: "Vinicius"}, "⚽ 23' Vinicius"},
		{domain.MatchIncident{Kind: domain.YellowCard, Minute: 70, Player: "Tchouaméni"}, "🟨 70' Tchouaméni"},
		{domain.MatchIncident{Kind: domain.RedCard, Minute: 88, Player: "Casemiro"}, "🟥 88' Casemiro"},
		{domain.MatchIncident{Kind: domain.Goal, Minute: 90, AddedTime: 3, Player: "Kane"}, "⚽ 90+3' Kane"},
		{domain.MatchIncident{Kind: domain.Goal, Minute: 55, Player: "Messi", Class: "penalty"}, "⚽ 55' Messi (P)"},
		{domain.MatchIncident{Kind: domain.Goal, Minute: 12, Player: "Smith", Class: "ownGoal"}, "⚽ 12' Smith (OG)"},
	}
	for _, tc := range cases {
		if got := incidentLabel(tc.inc); got != tc.want {
			t.Errorf("incidentLabel = %q, want %q", got, tc.want)
		}
	}
}

func TestFormatKickoff(t *testing.T) {
	now := time.Date(2026, 6, 11, 12, 0, 0, 0, time.Local)
	cases := []struct {
		kickoff time.Time
		want    string
	}{
		{time.Date(2026, 6, 11, 16, 0, 0, 0, time.Local), "Today 16:00"},
		{time.Date(2026, 6, 12, 9, 30, 0, 0, time.Local), "Tomorrow 09:30"},
		{time.Date(2026, 6, 10, 20, 0, 0, 0, time.Local), "Yesterday 20:00"},
	}
	for _, tc := range cases {
		if got := formatKickoff(tc.kickoff, now); got != tc.want {
			t.Errorf("formatKickoff(%v) = %q, want %q", tc.kickoff, got, tc.want)
		}
	}
	// A far date uses the weekday/date form.
	far := formatKickoff(time.Date(2026, 6, 20, 18, 0, 0, 0, time.Local), now)
	if !strings.Contains(far, "18:00") || strings.HasPrefix(far, "Today") {
		t.Errorf("far kickoff format unexpected: %q", far)
	}
}

func TestFinishedLabel(t *testing.T) {
	cases := []struct {
		desc string
		want string
	}{
		{"Ended", "FT"},
		{"AET", "AET"},
		{"Ended after extra time", "AET"},
		{"Ended after penalties", "FT (pen)"},
	}
	for _, tc := range cases {
		m := domain.Match{StatusDescription: tc.desc}
		if got := finishedLabel(m); got != tc.want {
			t.Errorf("finishedLabel(%q) = %q, want %q", tc.desc, got, tc.want)
		}
	}
}

func ids(ms []domain.Match) []int {
	out := make([]int, len(ms))
	for i, m := range ms {
		out[i] = m.ID
	}
	return out
}
