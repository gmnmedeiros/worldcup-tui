package domain

import (
	"strconv"
	"strings"
	"time"

	"github.com/gabrielmedeiros/worldcup-tui/internal/sofascore"
)

// Period base minutes: the elapsed clock within a period is added to these.
const (
	baseFirstHalf  = 0
	baseSecondHalf = 45
	baseExtra1     = 90
	baseExtra2     = 105
)

// ClockLabel renders the short clock string shown on a match card:
//   - ""            not started
//   - "23'" / "78'" live, computed from the current period anchor
//   - "HT"          halftime
//   - "Pens"        penalty shootout in progress
//   - "FT"          ended in normal time
//   - "AET"         ended after extra time
//   - "FT (pen)"    ended on penalties
//
// The live minute is period base + minutes since time.currentPeriodStartTimestamp,
// per the plan; HT/FT/pens come from status.description.
func ClockLabel(status sofascore.Status, t sofascore.EventTime, now time.Time) string {
	d := strings.ToLower(strings.TrimSpace(status.Description))
	switch status.Type {
	case "notstarted":
		return ""
	case "finished":
		switch {
		case strings.Contains(d, "penalt"):
			return "FT (pen)"
		case strings.Contains(d, "extra") || d == "aet":
			return "AET"
		default:
			return "FT"
		}
	case "inprogress":
		switch {
		case strings.Contains(d, "halftime"), d == "ht":
			return "HT"
		case strings.Contains(d, "penalt"):
			return "Pens"
		case strings.Contains(d, "break"):
			// e.g. "Extra time" break before ET kicks off.
			return status.Description
		default:
			if m, ok := LiveMinute(status, t, now); ok {
				return strconv.Itoa(m) + "'"
			}
			return status.Description
		}
	default:
		return status.Description
	}
}

// LiveMinute computes the displayed match minute for an in-progress period.
// It returns ok=false when there is no current-period anchor to compute from.
func LiveMinute(status sofascore.Status, t sofascore.EventTime, now time.Time) (int, bool) {
	if t.CurrentPeriodStartTimestamp == 0 {
		return 0, false
	}
	base := periodBase(status.Description)
	elapsed := now.Unix() - t.CurrentPeriodStartTimestamp
	if elapsed < 0 {
		elapsed = 0
	}
	// Football shows a 1-based minute: the first 60s of a half reads "1'".
	minute := base + int(elapsed/60) + 1

	// Clamp to the end of the period so stoppage time doesn't run away
	// (regular halves are 45 min, extra-time halves 15 min).
	ceiling := base + 45
	if base >= baseExtra1 {
		ceiling = base + 15
	}
	if minute > ceiling {
		minute = ceiling
	}
	if minute < base+1 {
		minute = base + 1
	}
	return minute, true
}

// periodBase infers the period's base minute from the status description.
func periodBase(description string) int {
	d := strings.ToLower(description)
	switch {
	case strings.Contains(d, "2nd extra"), strings.Contains(d, "second extra"):
		return baseExtra2
	case strings.Contains(d, "extra"):
		return baseExtra1
	case strings.Contains(d, "2nd half"), strings.Contains(d, "second half"):
		return baseSecondHalf
	default:
		// "1st half" or any unrecognized active-play description.
		return baseFirstHalf
	}
}
