package domain

import (
	"testing"
	"time"

	"github.com/gabrielmedeiros/worldcup-tui/internal/sofascore"
)

// anchorAt builds an EventTime whose current period started `ago` before now.
func anchorAt(now time.Time, ago time.Duration) sofascore.EventTime {
	return sofascore.EventTime{CurrentPeriodStartTimestamp: now.Add(-ago).Unix()}
}

func TestClockLabel(t *testing.T) {
	now := time.Unix(1781200000, 0).UTC()
	cases := []struct {
		name   string
		status sofascore.Status
		t      sofascore.EventTime
		want   string
	}{
		{"not started", sofascore.Status{Type: "notstarted", Description: "Not started"}, sofascore.EventTime{}, ""},
		{"first half 23'", sofascore.Status{Type: "inprogress", Description: "1st half"}, anchorAt(now, 22*time.Minute+30*time.Second), "23'"},
		{"second half 78'", sofascore.Status{Type: "inprogress", Description: "2nd half"}, anchorAt(now, 32*time.Minute+10*time.Second), "78'"},
		{"halftime", sofascore.Status{Type: "inprogress", Description: "Halftime"}, anchorAt(now, 1*time.Minute), "HT"},
		{"penalty shootout", sofascore.Status{Type: "inprogress", Description: "Penalties"}, anchorAt(now, 1*time.Minute), "Pens"},
		{"extra time first period", sofascore.Status{Type: "inprogress", Description: "Extra time"}, anchorAt(now, 3*time.Minute), "94'"},
		{"finished normal", sofascore.Status{Type: "finished", Description: "Ended"}, sofascore.EventTime{}, "FT"},
		{"finished AET", sofascore.Status{Type: "finished", Description: "AET"}, sofascore.EventTime{}, "AET"},
		{"finished on pens", sofascore.Status{Type: "finished", Description: "Ended after penalties"}, sofascore.EventTime{}, "FT (pen)"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			if got := ClockLabel(tc.status, tc.t, now); got != tc.want {
				t.Errorf("ClockLabel = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLiveMinuteClampsAndFloors(t *testing.T) {
	now := time.Unix(1781200000, 0).UTC()

	// Deep into first-half stoppage: clamp to 45'.
	status := sofascore.Status{Type: "inprogress", Description: "1st half"}
	if m, ok := LiveMinute(status, anchorAt(now, 50*time.Minute), now); !ok || m != 45 {
		t.Errorf("first-half clamp: got (%d,%v), want (45,true)", m, ok)
	}

	// Second half just kicked off → 46', not 45'.
	status2 := sofascore.Status{Type: "inprogress", Description: "2nd half"}
	if m, ok := LiveMinute(status2, anchorAt(now, 5*time.Second), now); !ok || m != 46 {
		t.Errorf("second-half floor: got (%d,%v), want (46,true)", m, ok)
	}

	// No anchor → not computable.
	if _, ok := LiveMinute(status, sofascore.EventTime{}, now); ok {
		t.Error("expected ok=false with no period anchor")
	}
}
