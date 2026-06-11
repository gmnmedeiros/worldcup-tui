package flags

import "testing"

func TestFlagRegularNations(t *testing.T) {
	cases := []struct {
		alpha2, name, code, want string
	}{
		{"BR", "Brazil", "BRA", "🇧🇷"},
		{"FR", "France", "FRA", "🇫🇷"},
		{"DE", "Germany", "GER", "🇩🇪"},
		{"za", "South Africa", "RSA", "🇿🇦"}, // lowercase input normalizes
		{"MX", "Mexico", "MEX", "🇲🇽"},
	}
	for _, tc := range cases {
		if got := Flag(tc.alpha2, tc.name, tc.code); got != tc.want {
			t.Errorf("Flag(%q,%q,%q) = %q, want %q", tc.alpha2, tc.name, tc.code, got, tc.want)
		}
	}
}

func TestFlagHomeNations(t *testing.T) {
	// Sofascore reports bogus alpha-2 for these ("EN", "SX") — the home-nation
	// special case must win over the alpha-2 path.
	if got := Flag("EN", "England", "ENG"); got != flagEngland {
		t.Errorf("England flag = %q, want tag sequence", got)
	}
	if got := Flag("SX", "Scotland", "SCO"); got != flagScotland {
		t.Errorf("Scotland flag = %q, want tag sequence (not Sint Maarten)", got)
	}
	if got := Flag("", "Wales", "WAL"); got != flagWales {
		t.Errorf("Wales flag = %q, want tag sequence", got)
	}
}

func TestFlagByNameWhenCodeMissing(t *testing.T) {
	if got := Flag("", "England", ""); got != flagEngland {
		t.Errorf("England by name = %q, want tag sequence", got)
	}
}

func TestFlagFallback(t *testing.T) {
	cases := []struct{ alpha2, name, code string }{
		{"", "Unknown", ""},                             // nothing to go on
		{"X", "Bad", "XX"},                              // one letter alpha-2
		{"X1", "Bad", "YY"},                             // non-letter alpha-2
		{"GBR", "Britain", "GBR"},                       // three letters, not alpha-2
		{"Northern Ireland", "Northern Ireland", "NIR"}, // no standard emoji
	}
	for _, tc := range cases {
		if got := Flag(tc.alpha2, tc.name, tc.code); got != Fallback {
			t.Errorf("Flag(%q,%q,%q) = %q, want fallback %q", tc.alpha2, tc.name, tc.code, got, Fallback)
		}
	}
}

func TestRegionalIndicatorRejectsBadInput(t *testing.T) {
	for _, in := range []string{"", "U", "USA", "U1", "12"} {
		if _, ok := regionalIndicator(in); ok {
			t.Errorf("regionalIndicator(%q) ok=true, want false", in)
		}
	}
	if got, ok := regionalIndicator("us"); !ok || got != "🇺🇸" {
		t.Errorf("regionalIndicator(us) = %q,%v, want 🇺🇸,true", got, ok)
	}
}
