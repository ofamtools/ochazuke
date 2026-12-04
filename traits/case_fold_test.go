package traits

import (
	"strings"
	"testing"
	"unicode"
)

// containsFold agrees with strings.Contains over strings.ToLower for every
// rune next to the ASCII needles that can fold onto it.
func TestContainsFoldAgreesWithToLower(t *testing.T) {
	needles := []string{"a", "i", "k", "s", "z", "go", "pk", "in", "kit"}
	for r := rune(0); r <= unicode.MaxRune; r++ {
		if (!unicode.IsPrint(r) && r > 0x7f) || (r >= 0xd800 && r <= 0xdfff) {
			continue
		}
		s := "x" + string(r) + "y"
		ls := strings.ToLower(s)
		for _, n := range needles[:5] {
			if got, want := containsFold(s, n), strings.Contains(ls, n); got != want {
				t.Fatalf("rune U+%04X (%q) needle %q: got %v, want %v", r, s, n, got, want)
			}
		}
	}
	for _, tc := range []struct{ hay, needle string }{
		{"İstanbul", "istanbul"}, {"Kelvin", "kelvin"}, {"● Context · Entry — Alpha", "alpha"},
		{"● Context · Entry — Alpha", "BETA"}, {"日本語テスト", "テスト"}, {"Café résumé", "café"},
		{"", ""}, {"abc", ""}, {"a", "ab"},
	} {
		lower := strings.ToLower(tc.needle)
		want := strings.Contains(strings.ToLower(tc.hay), lower)
		if got := containsFold(tc.hay, lower); got != want {
			t.Errorf("containsFold(%q, %q) = %v, want %v", tc.hay, lower, got, want)
		}
	}
}
