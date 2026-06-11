package domain

import (
	"testing"

	"github.com/gabrielmedeiros/worldcup-tui/internal/sofascore"
)

func TestFilterIncidents(t *testing.T) {
	raw := []sofascore.Incident{
		{IncidentType: "period", Text: "First half", AddedTime: 999},
		{IncidentType: "goal", IncidentClass: "regular", Time: 23, IsHome: true,
			Player: sofascore.Player{Name: "Vinicius Junior", ShortName: "Vinicius"}},
		{IncidentType: "card", IncidentClass: "yellow", Time: 70, IsHome: false,
			Player: sofascore.Player{ShortName: "Tchouaméni"}},
		{IncidentType: "substitution", Time: 60},
		{IncidentType: "card", IncidentClass: "red", Time: 88, IsHome: true,
			Player: sofascore.Player{ShortName: "Casemiro"}},
		{IncidentType: "card", IncidentClass: "yellow", Time: 50, Rescinded: true,
			Player: sofascore.Player{ShortName: "VAR Overturned"}},
		{IncidentType: "goal", IncidentClass: "penalty", Time: 90, AddedTime: 2, IsHome: false,
			Player: sofascore.Player{ShortName: "Mbappé"}},
	}

	got := FilterIncidents(raw)
	if len(got) != 4 {
		t.Fatalf("want 4 incidents (2 goals, 2 cards), got %d: %+v", len(got), got)
	}

	// First goal: home, 23', short name preferred.
	if got[0].Kind != Goal || got[0].Minute != 23 || !got[0].IsHome || got[0].Player != "Vinicius" {
		t.Errorf("goal[0] unexpected: %+v", got[0])
	}
	// Yellow card.
	if got[1].Kind != YellowCard || got[1].Player != "Tchouaméni" {
		t.Errorf("card[1] unexpected: %+v", got[1])
	}
	// Red card.
	if got[2].Kind != RedCard {
		t.Errorf("card[2] kind = %v, want RedCard", got[2].Kind)
	}
	// Penalty goal carries added time and class.
	if got[3].Kind != Goal || got[3].Class != "penalty" || got[3].AddedTime != 2 {
		t.Errorf("goal[3] unexpected: %+v", got[3])
	}
}

func TestCardKindSecondYellowIsRed(t *testing.T) {
	if cardKind("yellowRed") != RedCard {
		t.Error("yellowRed should map to RedCard")
	}
	if cardKind("yellow") != YellowCard {
		t.Error("yellow should map to YellowCard")
	}
}

func TestNormalizeAddedTime(t *testing.T) {
	for _, tc := range []struct{ in, want int }{
		{0, 0}, {-1, 0}, {999, 0}, {3, 3},
	} {
		if got := normalizeAddedTime(tc.in); got != tc.want {
			t.Errorf("normalizeAddedTime(%d) = %d, want %d", tc.in, got, tc.want)
		}
	}
}
