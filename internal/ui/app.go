package ui

import (
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gmnmedeiros/worldcup-tui/internal/domain"
	"github.com/gmnmedeiros/worldcup-tui/internal/sofascore"
)

// Config tunes the live-data behavior of an app Model.
type Config struct {
	TournamentID     int
	SeasonID         int // 0 = resolve at startup, fall back to the documented id
	ScheduleInterval time.Duration
	LiveInterval     time.Duration
	LiveWindow       time.Duration // arm the live tick when a kickoff is this close
}

// DefaultConfig returns the standard World Cup polling configuration.
func DefaultConfig() Config {
	return Config{
		TournamentID:     sofascore.WorldCupTournamentID,
		SeasonID:         0,
		ScheduleInterval: 5 * time.Minute,
		LiveInterval:     30 * time.Second,
		LiveWindow:       10 * time.Minute,
	}
}

// Model is the Bubble Tea model for the single dashboard screen.
type Model struct {
	// Data: the full schedule, overlaid with the live feed by match id.
	schedule  []domain.Match
	liveByID  map[int]domain.Match
	incidents map[int][]domain.MatchIncident

	// Live fetching (nil client => static mode, used by demo/tests).
	client       *sofascore.Client
	tournamentID int
	seasonID     int
	cfg          Config
	liveTicking  bool

	// Status.
	lastUpdated time.Time
	stale       bool
	loading     bool

	// View state.
	width          int
	height         int
	upcomingOffset int
	styles         styles
	nowFn          func() time.Time
	quitting       bool
}

// Option configures a Model.
type Option func(*Model)

// WithNow overrides the clock source (tests pass a fixed time).
func WithNow(fn func() time.Time) Option { return func(m *Model) { m.nowFn = fn } }

// WithLastUpdated sets the "updated HH:MM:SS" header timestamp.
func WithLastUpdated(t time.Time) Option { return func(m *Model) { m.lastUpdated = t } }

// New builds a static Model from a fixed dataset (demo/tests). It does no
// network I/O.
func New(matches []domain.Match, incidents map[int][]domain.MatchIncident, opts ...Option) Model {
	m := Model{
		schedule:  matches,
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

// NewApp builds a live Model that fetches from Sofascore on startup and polls
// adaptively.
func NewApp(client *sofascore.Client, cfg Config, opts ...Option) Model {
	m := Model{
		incidents:    map[int][]domain.MatchIncident{},
		liveByID:     map[int]domain.Match{},
		client:       client,
		tournamentID: cfg.TournamentID,
		seasonID:     cfg.SeasonID,
		cfg:          cfg,
		loading:      true,
		styles:       newStyles(),
		nowFn:        time.Now,
	}
	for _, o := range opts {
		o(&m)
	}
	return m
}

// Init implements tea.Model.
func (m Model) Init() tea.Cmd {
	if m.client == nil {
		return nil // static mode
	}
	if m.seasonID == 0 {
		return resolveSeasonCmd(m.client, m.tournamentID)
	}
	return tea.Batch(
		fetchScheduleCmd(m.client, m.tournamentID, m.seasonID),
		scheduleTickCmd(m.cfg.ScheduleInterval),
	)
}

// Update implements tea.Model.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		return m, nil

	case tea.KeyMsg:
		return m.handleKey(msg)

	case seasonMsg:
		m.seasonID = msg.seasonID
		if msg.err != nil {
			m.stale = true
		}
		return m, tea.Batch(
			fetchScheduleCmd(m.client, m.tournamentID, m.seasonID),
			scheduleTickCmd(m.cfg.ScheduleInterval),
		)

	case scheduleTickMsg:
		return m, tea.Batch(
			fetchScheduleCmd(m.client, m.tournamentID, m.seasonID),
			scheduleTickCmd(m.cfg.ScheduleInterval),
		)

	case scheduleMsg:
		m.loading = false
		if msg.err != nil {
			m.stale = true
			return m, m.maybeArmLive()
		}
		m.schedule = msg.matches
		m.stale = false
		m.lastUpdated = m.nowFn()
		return m, m.maybeArmLive()

	case liveTickMsg:
		if m.shouldPollLive() {
			return m, tea.Batch(
				fetchLiveCmd(m.client, m.tournamentID),
				liveTickCmd(m.cfg.LiveInterval),
			)
		}
		m.liveTicking = false
		return m, nil

	case liveMsg:
		if msg.err != nil {
			m.stale = true
			return m, nil
		}
		m.liveByID = indexByID(msg.live)
		if msg.incidents != nil {
			m.incidents = msg.incidents
		}
		m.stale = false
		m.lastUpdated = m.nowFn()
		return m, nil
	}
	return m, nil
}

func (m Model) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "q", "ctrl+c", "esc":
		m.quitting = true
		return m, tea.Quit
	case "r":
		if m.client == nil {
			return m, nil
		}
		return m, tea.Batch(
			fetchScheduleCmd(m.client, m.tournamentID, m.seasonID),
			fetchLiveCmd(m.client, m.tournamentID),
		)
	case "down", "j":
		m.upcomingOffset = clampOffset(m.upcomingOffset+1, m.countUpcoming())
		return m, nil
	case "up", "k":
		if m.upcomingOffset > 0 {
			m.upcomingOffset--
		}
		return m, nil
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

// maybeArmLive starts the live polling loop if a match is live or a kickoff is
// imminent and the loop isn't already running. Pointer receiver: it flips the
// liveTicking flag on the caller's local copy.
func (m *Model) maybeArmLive() tea.Cmd {
	if m.client == nil || m.liveTicking || !m.shouldPollLive() {
		return nil
	}
	m.liveTicking = true
	return tea.Batch(
		fetchLiveCmd(m.client, m.tournamentID),
		liveTickCmd(m.cfg.LiveInterval),
	)
}

// shouldPollLive reports whether the fast live tick should run: any match in
// progress, or a kickoff within the configured window.
func (m Model) shouldPollLive() bool {
	now := m.nowFn()
	for _, mt := range m.currentMatches() {
		if mt.IsLive() {
			return true
		}
		if mt.IsUpcoming() {
			dt := mt.Kickoff.Sub(now)
			if dt <= m.cfg.LiveWindow && dt > -2*time.Hour {
				return true
			}
		}
	}
	return false
}

// currentMatches merges the live overlay onto the schedule by match id.
func (m Model) currentMatches() []domain.Match {
	if len(m.liveByID) == 0 {
		return m.schedule
	}
	out := make([]domain.Match, 0, len(m.schedule)+len(m.liveByID))
	seen := make(map[int]bool, len(m.schedule))
	for _, s := range m.schedule {
		if lv, ok := m.liveByID[s.ID]; ok {
			out = append(out, lv)
		} else {
			out = append(out, s)
		}
		seen[s.ID] = true
	}
	for id, lv := range m.liveByID {
		if !seen[id] {
			out = append(out, lv)
		}
	}
	return out
}

func (m Model) countUpcoming() int {
	n := 0
	for _, mt := range m.currentMatches() {
		if mt.IsUpcoming() {
			n++
		}
	}
	return n
}

func indexByID(matches []domain.Match) map[int]domain.Match {
	out := make(map[int]domain.Match, len(matches))
	for _, mt := range matches {
		out[mt.ID] = mt
	}
	return out
}

func clampOffset(off, total int) int {
	max := total - maxUpcoming
	if max < 0 {
		max = 0
	}
	if off > max {
		off = max
	}
	if off < 0 {
		off = 0
	}
	return off
}
