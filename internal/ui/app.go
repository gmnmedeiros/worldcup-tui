package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gmnmedeiros/worldcup-tui/internal/domain"
)

// Model is the Bubble Tea model for the single dashboard screen. In this step
// it renders a static dataset; live polling is wired in step 6.
type Model struct {
	matches     []domain.Match
	incidents   map[int][]domain.MatchIncident // keyed by match ID
	lastUpdated time.Time
	stale       bool

	width  int
	height int

	styles styles
	nowFn  func() time.Time

	quitting bool
}

// Option configures a Model.
type Option func(*Model)

// WithNow overrides the clock source (tests pass a fixed time).
func WithNow(fn func() time.Time) Option { return func(m *Model) { m.nowFn = fn } }

// WithLastUpdated sets the "updated HH:MM:SS" header timestamp.
func WithLastUpdated(t time.Time) Option { return func(m *Model) { m.lastUpdated = t } }

// New builds a Model from a static dataset.
func New(matches []domain.Match, incidents map[int][]domain.MatchIncident, opts ...Option) Model {
	m := Model{
		matches:   matches,
		incidents: incidents,
		styles:    newStyles(),
		nowFn:     time.Now,
	}
	if m.incidents == nil {
		m.incidents = map[int][]domain.MatchIncident{}
	}
	for _, o := range opts {
		o(&m)
	}
	return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd { return nil }

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c", "esc":
			m.quitting = true
			return m, tea.Quit
		case "r":
			// Manual refresh is wired to a fetch command in step 6.
			return m, nil
		}
	}
	return m, nil
}

// View implements tea.Model.
func (m Model) View() string {
	if m.quitting {
		return ""
	}
	return renderDashboard(m)
}
