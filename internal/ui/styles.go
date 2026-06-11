package ui

import "github.com/charmbracelet/lipgloss"

// Palette. Colors are ANSI-256 so they degrade gracefully across terminals.
var (
	colorLive    = lipgloss.Color("203") // red accent for live matches
	colorAccent  = lipgloss.Color("220") // gold (title/trophy)
	colorDim     = lipgloss.Color("245") // muted gray for secondary text
	colorDimmer  = lipgloss.Color("240")
	colorText    = lipgloss.Color("252")
	colorGreen   = lipgloss.Color("78") // finished/recent accent
	colorYellow  = lipgloss.Color("220")
	colorRedCard = lipgloss.Color("196")
)

type styles struct {
	title       lipgloss.Style
	updated     lipgloss.Style
	stale       lipgloss.Style
	sectionLive lipgloss.Style
	sectionUp   lipgloss.Style
	sectionRec  lipgloss.Style
	liveCard    lipgloss.Style
	upcomingRow lipgloss.Style
	recentRow   lipgloss.Style
	teamName    lipgloss.Style
	score       lipgloss.Style
	scoreLive   lipgloss.Style
	meta        lipgloss.Style
	incident    lipgloss.Style
	help        lipgloss.Style
	empty       lipgloss.Style
}

func newStyles() styles {
	return styles{
		title:   lipgloss.NewStyle().Bold(true).Foreground(colorAccent),
		updated: lipgloss.NewStyle().Foreground(colorDim),
		stale:   lipgloss.NewStyle().Foreground(colorLive).Bold(true),
		sectionLive: lipgloss.NewStyle().Bold(true).Foreground(colorLive).
			Padding(0, 1),
		sectionUp: lipgloss.NewStyle().Bold(true).Foreground(colorDim).
			Padding(0, 1),
		sectionRec: lipgloss.NewStyle().Bold(true).Foreground(colorGreen).
			Padding(0, 1),
		liveCard: lipgloss.NewStyle().
			Border(lipgloss.RoundedBorder()).
			BorderForeground(colorLive).
			Padding(0, 1),
		upcomingRow: lipgloss.NewStyle().Foreground(colorText).Padding(0, 1),
		recentRow:   lipgloss.NewStyle().Foreground(colorDim).Padding(0, 1),
		teamName:    lipgloss.NewStyle().Foreground(colorText),
		score:       lipgloss.NewStyle().Bold(true).Foreground(colorText),
		scoreLive:   lipgloss.NewStyle().Bold(true).Foreground(colorLive),
		meta:        lipgloss.NewStyle().Foreground(colorDimmer),
		incident:    lipgloss.NewStyle().Foreground(colorDim),
		help:        lipgloss.NewStyle().Foreground(colorDimmer),
		empty:       lipgloss.NewStyle().Foreground(colorDimmer).Italic(true),
	}
}
