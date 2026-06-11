package ui

import (
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/charmbracelet/lipgloss"

	"github.com/gmnmedeiros/worldcup-tui/internal/domain"
	"github.com/gmnmedeiros/worldcup-tui/internal/flags"
)

const (
	defaultCardWidth = 48 // inner content width of a match card
	minCardWidth     = 32
	maxCardWidth     = 64
	maxRecent        = 5 // finished matches shown
	maxUpcoming      = 8 // upcoming matches shown before truncating
	scoreFieldWidth  = 9 // " 2 – 1 "
)

// groupMatches splits matches into the three dashboard sections, each sorted
// for display: live and upcoming by kickoff ascending, recent (finished) by
// kickoff descending and capped.
func groupMatches(matches []domain.Match) (live, upcoming, recent []domain.Match) {
	for _, m := range matches {
		switch {
		case m.IsLive():
			live = append(live, m)
		case m.IsUpcoming():
			upcoming = append(upcoming, m)
		case m.IsFinished():
			recent = append(recent, m)
		}
	}
	sort.SliceStable(live, func(i, j int) bool { return live[i].Kickoff.Before(live[j].Kickoff) })
	sort.SliceStable(upcoming, func(i, j int) bool { return upcoming[i].Kickoff.Before(upcoming[j].Kickoff) })
	sort.SliceStable(recent, func(i, j int) bool { return recent[i].Kickoff.After(recent[j].Kickoff) })
	if len(recent) > maxRecent {
		recent = recent[:maxRecent]
	}
	return live, upcoming, recent
}

// renderDashboard produces the full screen.
func renderDashboard(m Model) string {
	st := m.styles
	cardW := clampWidth(m.width)
	now := m.nowFn()

	var b strings.Builder
	b.WriteString(renderHeader(m, cardW))
	b.WriteString("\n\n")

	live, upcoming, recent := groupMatches(m.currentMatches())

	if len(live) == 0 && len(upcoming) == 0 && len(recent) == 0 {
		if m.loading {
			b.WriteString(st.empty.Render("Loading World Cup matches…"))
		} else {
			b.WriteString(st.empty.Render("No World Cup matches to show yet."))
		}
		b.WriteString("\n\n")
		b.WriteString(renderHelp(st, false))
		return b.String()
	}

	// LIVE
	if len(live) > 0 {
		b.WriteString(st.sectionLive.Render("● LIVE"))
		b.WriteString("\n")
		for _, mt := range live {
			b.WriteString(renderLiveCard(st, mt, m.incidents[mt.ID], now, cardW))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	// UPCOMING (scrollable with ↑/↓ when it overflows the cap)
	scrollable := false
	if len(upcoming) > 0 {
		b.WriteString(st.sectionUp.Render("UPCOMING"))
		b.WriteString("\n")

		total := len(upcoming)
		offset := clampOffset(m.upcomingOffset, total)
		end := offset + maxUpcoming
		if end > total {
			end = total
		}
		if offset > 0 {
			b.WriteString(st.meta.Render(fmt.Sprintf("   ↑ %d earlier", offset)))
			b.WriteString("\n")
		}
		for _, mt := range upcoming[offset:end] {
			b.WriteString(renderUpcomingRow(st, mt, now, cardW))
			b.WriteString("\n")
		}
		if behind := total - end; behind > 0 {
			b.WriteString(st.meta.Render(fmt.Sprintf("   ↓ %d more", behind)))
			b.WriteString("\n")
		}
		scrollable = total > maxUpcoming
		b.WriteString("\n")
	}

	// RECENT
	if len(recent) > 0 {
		b.WriteString(st.sectionRec.Render("RECENT"))
		b.WriteString("\n")
		for _, mt := range recent {
			b.WriteString(renderRecentRow(st, mt, cardW))
			b.WriteString("\n")
		}
		b.WriteString("\n")
	}

	b.WriteString(renderHelp(st, scrollable))
	return b.String()
}

func renderHeader(m Model, width int) string {
	st := m.styles
	left := st.title.Render("🏆 FIFA World Cup 2026")
	var right string
	if m.stale {
		right = st.stale.Render("stale — last updated " + m.lastUpdated.Local().Format("15:04:05"))
	} else if !m.lastUpdated.IsZero() {
		right = st.updated.Render("updated " + m.lastUpdated.Local().Format("15:04:05"))
	}
	return placeApart(left, right, width+4) // +4 to span the card border width
}

// renderLiveCard renders a bordered live match card with incidents.
func renderLiveCard(st styles, m domain.Match, incidents []domain.MatchIncident, now time.Time, w int) string {
	lines := []string{
		scoreLine(st, m, st.scoreLive.Render(scoreText(m)), w),
		st.meta.Render(joinMeta(m.Clock(now), m.StageLabel())),
	}
	lines = append(lines, incidentLines(st, incidents, w)...)
	content := lipgloss.JoinVertical(lipgloss.Left, lines...)
	return st.liveCard.Render(content)
}

// renderUpcomingRow renders a two-line dim entry for an upcoming match.
func renderUpcomingRow(st styles, m domain.Match, now time.Time, w int) string {
	vs := st.meta.Render("vs")
	top := scoreLine(st, m, vs, w)
	meta := st.meta.Render("   " + joinMeta(formatKickoff(m.Kickoff, now), m.StageLabel()))
	return st.upcomingRow.Render(lipgloss.JoinVertical(lipgloss.Left, top, meta))
}

// renderRecentRow renders a compact one-line finished match.
func renderRecentRow(st styles, m domain.Match, w int) string {
	status := finishedLabel(m)
	line := scoreLine(st, m, st.score.Render(scoreText(m)), w)
	return st.recentRow.Render(line + "  " + st.meta.Render(status))
}

// scoreLine lays out "🏳 Home   <mid>   Away 🏳" with the score/vs centered and
// flags pinned to the outer edges (so flag-width quirks don't shift the score).
func scoreLine(st styles, m domain.Match, mid string, w int) string {
	side := (w - scoreFieldWidth) / 2
	if side < 6 {
		side = 6
	}
	homeText := flags.Flag(m.Home.Alpha2, m.Home.Name, m.Home.Code) + " " + teamLabel(m.Home)
	awayText := teamLabel(m.Away) + " " + flags.Flag(m.Away.Alpha2, m.Away.Name, m.Away.Code)

	left := lipgloss.NewStyle().Width(side).Render(st.teamName.Render(homeText))
	center := lipgloss.NewStyle().Width(scoreFieldWidth).Align(lipgloss.Center).Render(mid)
	right := lipgloss.NewStyle().Width(side).Align(lipgloss.Right).Render(st.teamName.Render(awayText))
	return left + center + right
}

// incidentLines pairs home incidents (left column) with away incidents (right
// column), one of each per row, in chronological order within each side.
func incidentLines(st styles, incidents []domain.MatchIncident, w int) []string {
	if len(incidents) == 0 {
		return nil
	}
	var home, away []domain.MatchIncident
	for _, inc := range incidents {
		if inc.IsHome {
			home = append(home, inc)
		} else {
			away = append(away, inc)
		}
	}
	sortByMinute(home)
	sortByMinute(away)

	rows := len(home)
	if len(away) > rows {
		rows = len(away)
	}
	col := w / 2
	var out []string
	for i := 0; i < rows; i++ {
		var l, r string
		if i < len(home) {
			l = incidentLabel(home[i])
		}
		if i < len(away) {
			r = incidentLabel(away[i])
		}
		left := lipgloss.NewStyle().Width(col).Render(l)
		right := lipgloss.NewStyle().Width(w - col).Render(r)
		out = append(out, st.incident.Render(left+right))
	}
	return out
}

func incidentLabel(inc domain.MatchIncident) string {
	icon := "⚽"
	switch inc.Kind {
	case domain.YellowCard:
		icon = "🟨"
	case domain.RedCard:
		icon = "🟥"
	}
	minute := fmt.Sprintf("%d'", inc.Minute)
	if inc.AddedTime > 0 {
		minute = fmt.Sprintf("%d+%d'", inc.Minute, inc.AddedTime)
	}
	label := fmt.Sprintf("%s %s %s", icon, minute, inc.Player)
	if inc.Kind == domain.Goal && (inc.Class == "penalty" || inc.Class == "ownGoal") {
		label += penaltySuffix(inc.Class)
	}
	return strings.TrimSpace(label)
}

func penaltySuffix(class string) string {
	switch class {
	case "penalty":
		return " (P)"
	case "ownGoal":
		return " (OG)"
	default:
		return ""
	}
}

// --- small helpers ---

func teamLabel(t domain.Team) string {
	if t.Name != "" {
		return t.Name
	}
	return t.Code
}

func scoreText(m domain.Match) string {
	return fmt.Sprintf("%d – %d", m.HomeScore, m.AwayScore)
}

func joinMeta(parts ...string) string {
	var nonEmpty []string
	for _, p := range parts {
		if strings.TrimSpace(p) != "" {
			nonEmpty = append(nonEmpty, p)
		}
	}
	return strings.Join(nonEmpty, " · ")
}

func finishedLabel(m domain.Match) string {
	d := strings.ToLower(m.StatusDescription)
	switch {
	case strings.Contains(d, "penalt"):
		return "FT (pen)"
	case strings.Contains(d, "extra") || d == "aet":
		return "AET"
	default:
		return "FT"
	}
}

func sortByMinute(xs []domain.MatchIncident) {
	sort.SliceStable(xs, func(i, j int) bool {
		if xs[i].Minute != xs[j].Minute {
			return xs[i].Minute < xs[j].Minute
		}
		return xs[i].AddedTime < xs[j].AddedTime
	})
}

// formatKickoff renders a kickoff time in local tz with a friendly day prefix.
func formatKickoff(kickoff, now time.Time) string {
	k := kickoff.Local()
	n := now.Local()
	var day string
	switch {
	case sameDay(k, n):
		day = "Today"
	case sameDay(k, n.AddDate(0, 0, 1)):
		day = "Tomorrow"
	case sameDay(k, n.AddDate(0, 0, -1)):
		day = "Yesterday"
	default:
		day = k.Format("Mon 02 Jan")
	}
	return day + " " + k.Format("15:04")
}

func sameDay(a, b time.Time) bool {
	ay, am, ad := a.Date()
	by, bm, bd := b.Date()
	return ay == by && am == bm && ad == bd
}

func renderHelp(st styles, scrollable bool) string {
	help := "q quit · r refresh"
	if scrollable {
		help = "q quit · r refresh · ↑/↓ scroll upcoming"
	}
	return st.help.Render(help)
}

// placeApart left-aligns a and right-aligns b within total display width.
func placeApart(a, b string, total int) string {
	gap := total - lipgloss.Width(a) - lipgloss.Width(b)
	if gap < 1 {
		gap = 1
	}
	return a + strings.Repeat(" ", gap) + b
}

func clampWidth(termWidth int) int {
	w := defaultCardWidth
	if termWidth > 0 {
		// Leave room for the card border + padding (4 cols).
		w = termWidth - 6
	}
	if w < minCardWidth {
		w = minCardWidth
	}
	if w > maxCardWidth {
		w = maxCardWidth
	}
	return w
}
