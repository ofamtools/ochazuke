package themecheck

import (
	"fmt"
	"regexp"
	"slices"
	"strconv"
	"strings"

	"ofam.dev/ochazuke/ui"
)

var sgrSeqRe = regexp.MustCompile("\x1b\\[([0-9;:]*)m")

// ThemeColours returns the concrete colours th's roles resolve to
// ("#rrggbb" in lower case, or an ANSI index), the only colours a frame
// drawn with th may hold.
func ThemeColours(th ui.Theme) map[string]bool {
	out := map[string]bool{}
	for role := range th.Roles {
		if c := th.Color(role); c != "" {
			out[strings.ToLower(c)] = true
		}
	}
	return out
}

// FrameColours returns every foreground and background colour the SGR
// sequences of an ANSI frame set: "#rrggbb" for 24-bit colours, the index
// for 256-colour ones, and "sgr:N" for the basic 16 (30-37, 40-47, 90-97,
// 100-107). Defaults (39, 49) and attributes are not colours.
func FrameColours(frame string) []string {
	seen := map[string]bool{}
	for _, m := range sgrSeqRe.FindAllStringSubmatch(frame, -1) {
		for _, c := range sgrColours(strings.FieldsFunc(m[1], func(r rune) bool { return r == ';' || r == ':' })) {
			seen[c] = true
		}
	}
	out := make([]string, 0, len(seen))
	for c := range seen {
		out = append(out, c)
	}
	slices.Sort(out)
	return out
}

func sgrColours(params []string) []string {
	var out []string
	for i := 0; i < len(params); i++ {
		n, _ := strconv.Atoi(params[i])
		if n == 38 || n == 48 {
			c, used := extendedColour(params[i+1:])
			if c != "" {
				out = append(out, c)
			}
			i += used
		} else if basicColour(n) {
			out = append(out, "sgr:"+params[i])
		}
	}
	return out
}

// extendedColour reads the colour after a 38 or 48: "2;r;g;b" or "5;n". It
// returns the colour and how many parameters it read.
func extendedColour(rest []string) (string, int) {
	switch {
	case len(rest) >= 4 && rest[0] == "2":
		r, _ := strconv.Atoi(rest[1])
		g, _ := strconv.Atoi(rest[2])
		b, _ := strconv.Atoi(rest[3])
		return fmt.Sprintf("#%02x%02x%02x", r, g, b), 4
	case len(rest) >= 2 && rest[0] == "5":
		return rest[1], 2
	}
	return "", 0
}

func basicColour(n int) bool {
	return (n >= 30 && n <= 37) || (n >= 40 && n <= 47) || (n >= 90 && n <= 97) || (n >= 100 && n <= 107)
}

// ForeignColours returns the colours of frame that th's roles do not
// resolve to: a colour drawn without the theme.
func ForeignColours(frame string, th ui.Theme) []string {
	allowed := ThemeColours(th)
	var out []string
	for _, c := range FrameColours(frame) {
		if !allowed[c] {
			out = append(out, c)
		}
	}
	return out
}
