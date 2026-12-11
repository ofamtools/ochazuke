package ui

import (
	_ "embed"
	"encoding/json"
	"maps"
	"slices"
)

// ThemeTokens is the finite theme token set (tokens.json): the colour names
// (Roles) every theme gives a value, the tone names (Tones) every surface
// draws with, other names for tones (Aliases), and the style a tone takes
// when a theme does not define it (Defaults), and the tones a theme may leave
// out (Optional). Roles and Tones map each name to its meaning.
type ThemeTokens struct {
	About    string               `json:"about,omitempty"`
	Roles    map[string]string    `json:"roles"`
	Tones    map[string]string    `json:"tones"`
	Aliases  map[string]string    `json:"aliases"`
	Defaults map[string]ToneStyle `json:"defaults"`
	Optional []string             `json:"optional,omitempty"`
}

//go:embed tokens.json
var themeTokensJSON []byte

var themeTokens = loadThemeTokens()

func loadThemeTokens() ThemeTokens {
	var t ThemeTokens
	if err := json.Unmarshal(themeTokensJSON, &t); err != nil {
		panic("ui: embedded tokens.json: " + err.Error())
	}
	return t
}

// Tokens returns the finite theme token set. The result owns its maps.
func Tokens() ThemeTokens {
	t := themeTokens
	t.Roles = maps.Clone(t.Roles)
	t.Tones = maps.Clone(t.Tones)
	t.Aliases = maps.Clone(t.Aliases)
	t.Defaults = maps.Clone(t.Defaults)
	t.Optional = slices.Clone(t.Optional)
	return t
}

// TokensJSON returns tokens.json as embedded, for tools and checks that read
// the token set as data.
func TokensJSON() []byte { return slices.Clone(themeTokensJSON) }

// ColourNames returns the colour names (roles) of the token set, sorted.
func ColourNames() []string { return slices.Sorted(maps.Keys(themeTokens.Roles)) }

// ToneNames returns the tone names of the token set, sorted.
func ToneNames() []string { return slices.Sorted(maps.Keys(themeTokens.Tones)) }

// TokenIssue is one way a theme departs from the token set.
type TokenIssue struct {
	Kind string `json:"kind"` // missing-role, unknown-role, missing-tone, unknown-tone, tone-value, unknown-colour
	Name string `json:"name"`
	Note string `json:"note,omitempty"`
}

// CheckTokens reports how th departs from the token set: roles and tones
// the set has that th does not define (an optional tone may be left out),
// names th defines that the set does not have, and tones whose fg or bg is
// a colour value or names no role (colour values belong in roles). extraTones are app tones (in the same
// shape) that th may also define. It reports; it never changes th.
func (th Theme) CheckTokens(extraTones ...string) []TokenIssue {
	out := missingNames("missing-role", ColourNames(), th.Roles)
	for _, name := range slices.Sorted(maps.Keys(th.Roles)) {
		if _, ok := themeTokens.Roles[name]; !ok && !isRoleAliasName(name) {
			out = append(out, TokenIssue{Kind: "unknown-role", Name: name})
		}
	}
	for _, issue := range missingNames("missing-tone", ToneNames(), th.Tones) {
		if !slices.Contains(themeTokens.Optional, issue.Name) {
			out = append(out, issue)
		}
	}
	for _, name := range slices.Sorted(maps.Keys(th.Tones)) {
		_, known := themeTokens.Tones[name]
		_, alias := themeTokens.Aliases[name]
		if !known && !alias && !slices.Contains(extraTones, name) {
			out = append(out, TokenIssue{Kind: "unknown-tone", Name: name})
		}
		out = append(out, th.toneColourIssues(name)...)
	}
	return out
}

func missingNames[V any](kind string, names []string, have map[string]V) []TokenIssue {
	var out []TokenIssue
	for _, name := range names {
		if _, ok := have[name]; !ok {
			out = append(out, TokenIssue{Kind: kind, Name: name})
		}
	}
	return out
}

// toneColourIssues reports a tone's fg or bg that is a colour value, or that
// names no colour of th.
func (th Theme) toneColourIssues(name string) []TokenIssue {
	var out []TokenIssue
	ts := th.Tones[name]
	for _, c := range []string{ts.Fg, ts.Bg} {
		if c == "" {
			continue
		}
		if colorOf(c) != nil {
			out = append(out, TokenIssue{Kind: "tone-value", Name: name, Note: c})
		} else if _, ok := th.Roles[c]; !ok {
			out = append(out, TokenIssue{Kind: "unknown-colour", Name: name, Note: c})
		}
	}
	return out
}

// isRoleAliasName reports whether name is one of the camelCase focus chrome
// role names a theme may set (focusBorder, focusBg, ...).
func isRoleAliasName(name string) bool {
	for _, a := range focusRoleAliases {
		if a.role == name {
			return true
		}
	}
	return false
}

// toneFor returns the style th gives name before colours resolve: th's own
// tone, else the tone an alias points at, else the token set's default. The
// zero Theme (no roles, no tones) stays the theme that draws nothing.
func (th Theme) toneFor(name string) (ToneStyle, bool) {
	if s, ok := th.Tones[name]; ok {
		return s, true
	}
	if len(th.Roles) == 0 && len(th.Tones) == 0 {
		return ToneStyle{}, false
	}
	if target, ok := themeTokens.Aliases[name]; ok {
		if s, ok := th.Tones[target]; ok {
			return s, true
		}
		name = target
	}
	if s, ok := themeTokens.Defaults[name]; ok {
		return s, true
	}
	return ToneStyle{}, false
}

// SGR returns the escape sequence that starts the named tone's style, or ""
// when the tone draws unstyled. Code that writes styled text outside the
// renderer (terminal overlays, CLI output) uses it so every colour still
// comes from the theme; end the styled text with "\x1b[0m".
func (th Theme) SGR(tone string) string {
	return newStyler(th).sgr(th.Tone(tone))
}
