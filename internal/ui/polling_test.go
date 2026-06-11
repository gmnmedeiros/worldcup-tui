package ui

import (
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"

	"github.com/gmnmedeiros/worldcup-tui/internal/domain"
)

func appModel() Model {
	cfg := DefaultConfig()
	return NewApp(nil, cfg, WithNow(fixedNow)) // nil client: exercise pure logic only
}

func TestShouldPollLive(t *testing.T) {
	now := fixedNow()

	t.Run("live match", func(t *testing.T) {
		m := appModel()
		m.schedule = []domain.Match{mkMatch(1, domain.Live, now)}
		if !m.shouldPollLive() {
			t.Error("want true with a live match")
		}
	})

	t.Run("kickoff imminent", func(t *testing.T) {
		m := appModel()
		m.schedule = []domain.Match{mkMatch(1, domain.Upcoming, now.Add(5*time.Minute))}
		if !m.shouldPollLive() {
			t.Error("want true with kickoff inside the live window")
		}
	})

	t.Run("kickoff far off", func(t *testing.T) {
		m := appModel()
		m.schedule = []domain.Match{mkMatch(1, domain.Upcoming, now.Add(3*time.Hour))}
		if m.shouldPollLive() {
			t.Error("want false with kickoff well outside the window")
		}
	})

	t.Run("only finished", func(t *testing.T) {
		m := appModel()
		m.schedule = []domain.Match{mkMatch(1, domain.Finished, now.Add(-2*time.Hour))}
		if m.shouldPollLive() {
			t.Error("want false with only finished matches")
		}
	})
}

func TestCurrentMatchesOverlay(t *testing.T) {
	now := fixedNow()
	sched := mkMatch(7, domain.Upcoming, now.Add(time.Hour))
	liveVersion := sched
	liveVersion.Phase = domain.Live
	liveVersion.StatusType = "inprogress"
	liveVersion.HomeScore = 1

	m := appModel()
	m.schedule = []domain.Match{sched, mkMatch(8, domain.Upcoming, now.Add(2*time.Hour))}
	m.liveByID = map[int]domain.Match{7: liveVersion}

	got := m.currentMatches()
	if len(got) != 2 {
		t.Fatalf("want 2 matches, got %d", len(got))
	}
	// Match 7 should reflect the live overlay.
	var seven domain.Match
	for _, x := range got {
		if x.ID == 7 {
			seven = x
		}
	}
	if !seven.IsLive() || seven.HomeScore != 1 {
		t.Errorf("overlay not applied: %+v", seven)
	}
}

func TestScheduleMsgUpdatesState(t *testing.T) {
	m := appModel()
	if !m.loading {
		t.Fatal("app should start in loading state")
	}
	matches := []domain.Match{mkMatch(1, domain.Upcoming, fixedNow().Add(time.Hour))}
	updated, _ := m.Update(scheduleMsg{matches: matches})
	um := updated.(Model)
	if um.loading {
		t.Error("loading should clear after first schedule result")
	}
	if len(um.schedule) != 1 || um.stale {
		t.Errorf("schedule not applied / stale set: %+v", um.schedule)
	}
	if um.lastUpdated.IsZero() {
		t.Error("lastUpdated not set")
	}
}

func TestScheduleMsgErrorMarksStale(t *testing.T) {
	m := appModel()
	m.schedule = []domain.Match{mkMatch(1, domain.Live, fixedNow())}
	updated, _ := m.Update(scheduleMsg{err: errFake})
	um := updated.(Model)
	if !um.stale {
		t.Error("error should mark stale")
	}
	if len(um.schedule) != 1 {
		t.Error("last-good schedule should be retained on error")
	}
}

func TestLiveMsgAppliesOverlay(t *testing.T) {
	m := appModel()
	live := []domain.Match{mkMatch(5, domain.Live, fixedNow())}
	inc := map[int][]domain.MatchIncident{5: {{Kind: domain.Goal, Minute: 10, Player: "X"}}}
	updated, _ := m.Update(liveMsg{live: live, incidents: inc})
	um := updated.(Model)
	if _, ok := um.liveByID[5]; !ok {
		t.Error("live overlay not indexed")
	}
	if len(um.incidents[5]) != 1 {
		t.Error("incidents not stored")
	}
	if um.stale {
		t.Error("successful live msg should clear stale")
	}
}

func TestSeasonMsgSetsID(t *testing.T) {
	m := appModel()
	updated, cmd := m.Update(seasonMsg{seasonID: 58210})
	if updated.(Model).seasonID != 58210 {
		t.Errorf("seasonID = %d, want 58210", updated.(Model).seasonID)
	}
	if cmd == nil {
		t.Error("expected schedule fetch + tick commands after season resolves")
	}
}

func TestClampOffset(t *testing.T) {
	// total 10, page size maxUpcoming → max offset is 10-maxUpcoming.
	maxOff := 10 - maxUpcoming
	if maxOff < 0 {
		maxOff = 0
	}
	if got := clampOffset(100, 10); got != maxOff {
		t.Errorf("clampOffset(100,10) = %d, want %d", got, maxOff)
	}
	if got := clampOffset(-5, 10); got != 0 {
		t.Errorf("clampOffset(-5,10) = %d, want 0", got)
	}
	if got := clampOffset(2, 3); got != 0 {
		t.Errorf("clampOffset(2,3) = %d, want 0 (fits on one page)", got)
	}
}

func TestScrollKeysAdjustOffset(t *testing.T) {
	m := appModel()
	// 12 upcoming matches → scrolling is possible.
	now := fixedNow()
	for i := 0; i < 12; i++ {
		m.schedule = append(m.schedule, mkMatch(i, domain.Upcoming, now.Add(time.Duration(i)*time.Hour)))
	}
	down, _ := m.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'j'}})
	if down.(Model).upcomingOffset != 1 {
		t.Errorf("offset after 'j' = %d, want 1", down.(Model).upcomingOffset)
	}
	up, _ := down.(Model).Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{'k'}})
	if up.(Model).upcomingOffset != 0 {
		t.Errorf("offset after 'k' = %d, want 0", up.(Model).upcomingOffset)
	}
}

var errFake = fakeErr("boom")

type fakeErr string

func (e fakeErr) Error() string { return string(e) }
