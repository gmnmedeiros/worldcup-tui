// Package flags maps national teams to emoji flags. Most teams resolve from
// their ISO alpha-2 country code to a pair of Unicode regional-indicator runes;
// the GB home nations have no alpha-2 flag and use Unicode tag sequences keyed
// by team code/name. Anything unknown falls back to a soccer ball.
package flags

import "strings"

// Fallback is shown when no flag can be resolved.
const Fallback = "⚽"

// GB home-nation flags (Unicode tag sequences: 🏴 + subdivision tags + cancel).
// These render correctly in modern terminals (iTerm2/Ghostty) and as a black
// flag elsewhere.
const (
	flagEngland  = "\U0001F3F4\U000E0067\U000E0062\U000E0065\U000E006E\U000E0067\U000E007F" // gbeng
	flagScotland = "\U0001F3F4\U000E0067\U000E0062\U000E0073\U000E0063\U000E0074\U000E007F" // gbsct
	flagWales    = "\U0001F3F4\U000E0067\U000E0062\U000E0077\U000E006C\U000E0073\U000E007F" // gbwls
)

// homeNations maps Sofascore nameCodes/names to their tag-sequence flags. They
// must be matched before alpha-2, because Sofascore reports bogus alpha-2 codes
// for them (England "EN", Scotland "SX" — the latter is actually Sint Maarten).
var homeNations = map[string]string{
	"ENG":      flagEngland,
	"SCO":      flagScotland,
	"WAL":      flagWales,
	"ENGLAND":  flagEngland,
	"SCOTLAND": flagScotland,
	"WALES":    flagWales,
}

// Flag returns the emoji flag for a team given its alpha-2 country code, name,
// and nameCode. Resolution order: GB home nations (by code/name) → alpha-2
// regional indicators → Fallback.
func Flag(alpha2, name, nameCode string) string {
	if f, ok := homeNations[strings.ToUpper(strings.TrimSpace(nameCode))]; ok {
		return f
	}
	if f, ok := homeNations[strings.ToUpper(strings.TrimSpace(name))]; ok {
		return f
	}
	if f, ok := regionalIndicator(alpha2); ok {
		return f
	}
	return Fallback
}

// regionalIndicator converts a two-letter ISO alpha-2 code into its emoji flag
// (two regional-indicator symbols). It returns ok=false for anything that
// isn't exactly two ASCII letters.
func regionalIndicator(alpha2 string) (string, bool) {
	cc := strings.ToUpper(strings.TrimSpace(alpha2))
	if len(cc) != 2 {
		return "", false
	}
	var b strings.Builder
	for _, r := range cc {
		if r < 'A' || r > 'Z' {
			return "", false
		}
		b.WriteRune(0x1F1E6 + (r - 'A'))
	}
	return b.String(), true
}
