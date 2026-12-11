package ui

import (
	"image/color"
	"strconv"
	"strings"

	"charm.land/lipgloss/v2"
)

// ToneStyle is one semantic style. Fg and Bg may be "#RRGGBB", an ANSI index
// ("0".."255"), or a role name defined in Theme.Roles.
type ToneStyle struct {
	Fg            string `json:"fg,omitempty"`
	Bg            string `json:"bg,omitempty"`
	Bold          bool   `json:"bold,omitempty"`
	Dim           bool   `json:"dim,omitempty"`
	Italic        bool   `json:"italic,omitempty"`
	Underline     bool   `json:"underline,omitempty"`
	Strikethrough bool   `json:"strikethrough,omitempty"`
	Reverse       bool   `json:"reverse,omitempty"`
}

// Theme densities: how much vertical space forms and cards use. The empty
// Density means DensityBalanced; unknown values also render as balanced.
const (
	DensityCompact  = "compact"  // one row per form field, no card spacing
	DensityBalanced = "balanced" // three rows per form field, a spacer under card heads
	DensitySpacious = "spacious" // four rows per form field, padded cards
)

// Theme border styles: the glyphs frames are drawn with. The empty
// BorderStyle means BorderRounded; unknown values also render as rounded.
// Every style keeps the same one-cell frame geometry, so layout never
// depends on it.
const (
	BorderRounded = "rounded" // ╭─╮ corners, heavy ┏━┓ frame on focus
	BorderSharp   = "sharp"   // ┌─┐ corners, heavy ┏━┓ frame on focus
	BorderMinimal = "minimal" // top and bottom hairlines, open sides, ┃ on the left on focus
	BorderNone    = "none"    // no border glyphs; titles and spacing only
)

// Card border styles: how KindCard draws its frame chrome. The empty
// CardBorderStyle (CardBorderAuto) follows Theme.BorderStyle so existing
// themes keep their default bordered card behavior. Every style keeps the same
// one-cell frame ring geometry, so layout never depends on it.
const (
	CardBorderAuto    = ""        // follow Theme.BorderStyle (default)
	CardBorderSubtle  = "subtle"  // quiet left rail (┃ on focus, │ unfocused), no 4-sided box
	CardBorderMinimal = "minimal" // top and bottom hairlines, ┃ on the left on focus
	CardBorderRounded = "rounded" // traditional 4-sided rounded box border
	CardBorderNone    = "none"    // open sides with a left focus indicator and background tint
)

// Theme maps semantic roles and tones to concrete styles. Bump Version
// whenever Roles or Tones change so renderer caches are invalidated; Name,
// Version, Density, BorderStyle, CardBorderStyle and the resolved focus color
// together key the renderer caches. A "canvas" tone with a background, when present, paints every cell
// that has no background of its own; the light preset uses it so its dark text
// stays legible on a dark terminal.
type Theme struct {
	Name            string               `json:"name"`
	Dark            bool                 `json:"dark"`
	Version         uint64               `json:"version,omitempty"`
	Density         string               `json:"density,omitempty"`         // DensityCompact, DensityBalanced (default), DensitySpacious
	BorderStyle     string               `json:"borderStyle,omitempty"`     // BorderRounded (default), BorderSharp, BorderMinimal, BorderNone
	CardBorderStyle string               `json:"cardBorderStyle,omitempty"` // CardBorderAuto (default), CardBorderSubtle, CardBorderMinimal, CardBorderRounded, CardBorderNone
	Roles           map[string]string    `json:"roles"`                     // text, muted, accent, border, surface, error, ...
	Tones           map[string]ToneStyle `json:"tones"`                     // unread, state.working, state.needs-input, badge.*, ...
}

// EffectiveDensity returns the density the renderer uses: Density when it is
// a known value, else DensityBalanced. The theme itself is not changed.
func (t Theme) EffectiveDensity() string {
	switch t.Density {
	case DensityCompact, DensitySpacious:
		return t.Density
	}
	return DensityBalanced
}

// EffectiveBorderStyle returns the border style the renderer uses:
// BorderStyle when it is a known value, else BorderRounded.
func (t Theme) EffectiveBorderStyle() string {
	switch t.BorderStyle {
	case BorderSharp, BorderMinimal, BorderNone:
		return t.BorderStyle
	}
	return BorderRounded
}

// EffectiveCardBorderStyle returns the card border style the renderer uses:
// CardBorderStyle when it is a known value, else CardBorderAuto.
func (t Theme) EffectiveCardBorderStyle() string {
	switch t.CardBorderStyle {
	case CardBorderSubtle, CardBorderMinimal, CardBorderRounded, CardBorderNone:
		return t.CardBorderStyle
	}
	return CardBorderAuto
}

type focusRoleAlias struct {
	role string
	bg   bool
}

// focusRoleAliases names the camelCase role a theme may set to colour a
// focus chrome tone; the tone's own style is theme data (the presets, and
// the token set's defaults in tokens.json).
var focusRoleAliases = map[string]focusRoleAlias{
	"focus.border":     {role: "focusBorder"},
	"focus.bg":         {role: "focusBg", bg: true},
	"focus.fg":         {role: "focusFg"},
	"focus.title":      {role: "focusTitleFg"},
	"unfocused.border": {role: "unfocusedBorder"},
	"unfocused.fg":     {role: "unfocusedFg"},
}

// Tone resolves a tone name to a concrete style whose Fg/Bg are "#RRGGBB" or
// ANSI indexes. A name the theme does not define resolves through the token
// set (tokens.json): an alias draws the tone it names, and a tone with a
// default draws that default. Other names fall back to a role name or a
// literal color as foreground, else the zero style. Focus and unfocused
// chrome tones also honor user-friendly camelCase role aliases (focusBorder,
// focusBg, focusFg, focusTitleFg, unfocusedBorder, unfocusedFg) when defined
// in Theme.Roles.
func (t Theme) Tone(name string) ToneStyle {
	ts, hasTone := t.toneFor(name)
	if !hasTone && name != "" {
		if _, ok := t.Roles[name]; ok || colorOf(name) != nil {
			ts = ToneStyle{Fg: name}
		}
	}
	if alias, ok := focusRoleAliases[name]; ok {
		if _, hasRole := t.Roles[alias.role]; hasRole {
			def := themeTokens.Defaults[name]
			if alias.bg {
				if ts.Bg == "" || ts.Bg == def.Bg {
					ts.Bg = alias.role
				}
			} else {
				if ts.Fg == "" || ts.Fg == def.Fg {
					ts.Fg = alias.role
				}
			}
		}
	}
	ts.Fg = t.resolveColor(ts.Fg)
	ts.Bg = t.resolveColor(ts.Bg)
	return ts
}

// Color resolves a role name, hex string or ANSI index to a concrete color string.
func (t Theme) Color(c string) string { return t.resolveColor(c) }

func (t Theme) resolveColor(c string) string {
	for i := 0; i < 4 && c != ""; i++ {
		r, ok := t.Roles[c]
		if !ok {
			break
		}
		c = r
	}
	if colorOf(c) == nil {
		return ""
	}
	return c
}

func colorOf(s string) color.Color {
	if s == "" {
		return nil
	}
	if s[0] == '#' {
		if len(s) != 7 {
			return nil
		}
		if _, err := strconv.ParseUint(s[1:], 16, 32); err != nil {
			return nil
		}
		return lipgloss.Color(s)
	}
	if n, err := strconv.Atoi(s); err == nil && n >= 0 && n <= 255 {
		return lipgloss.Color(s)
	}
	return nil
}

// mergeTone overlays b on a: non-empty colors and set flags in b win.
func mergeTone(a, b ToneStyle) ToneStyle {
	if b.Fg != "" {
		a.Fg = b.Fg
	}
	if b.Bg != "" {
		a.Bg = b.Bg
	}
	a.Bold = a.Bold || b.Bold
	a.Dim = a.Dim || b.Dim
	a.Italic = a.Italic || b.Italic
	a.Underline = a.Underline || b.Underline
	a.Strikethrough = a.Strikethrough || b.Strikethrough
	a.Reverse = a.Reverse || b.Reverse
	return a
}

const reset = "\x1b[0m"

// styler turns tones into ANSI. A nil *styler produces unstyled text, which the
// measuring code uses to count lines without allocating a theme.
type styler struct {
	th         Theme
	sgrs       map[ToneStyle]string
	rowOverlay ToneStyle
	lift       map[string]ToneStyle // tones redrawn inside a focused row; never cached
}

func newStyler(th Theme) *styler {
	return &styler{th: th, sgrs: map[ToneStyle]string{}}
}

func (s *styler) tone(name string) ToneStyle {
	if s == nil {
		return ToneStyle{}
	}
	if ts, ok := s.lift[name]; ok {
		return mergeTone(ts, s.rowOverlay)
	}
	return mergeTone(s.th.Tone(name), s.rowOverlay)
}

// bgOf returns the background color a tone name denotes: its Bg, else its Fg.
func (s *styler) bgOf(name string) string {
	ts := s.tone(name)
	if ts.Bg != "" {
		return ts.Bg
	}
	return ts.Fg
}

func (s *styler) sgr(ts ToneStyle) string {
	if s == nil {
		return ""
	}
	ts = mergeTone(ts, s.rowOverlay)
	if ts == (ToneStyle{}) {
		return ""
	}
	if p, ok := s.sgrs[ts]; ok {
		return p
	}
	st := lipgloss.NewStyle()
	if c := colorOf(ts.Fg); c != nil {
		st = st.Foreground(c)
	}
	if c := colorOf(ts.Bg); c != nil {
		st = st.Background(c)
	}
	st = st.Bold(ts.Bold).Faint(ts.Dim).Italic(ts.Italic).Underline(ts.Underline).Strikethrough(ts.Strikethrough).Reverse(ts.Reverse)
	out := st.Render("X")
	prefix := ""
	if i := strings.Index(out, "X"); i > 0 {
		prefix = out[:i]
	}
	s.sgrs[ts] = prefix
	return prefix
}

func (s *styler) paint(text string, ts ToneStyle) string {
	p := s.sgr(ts)
	if p == "" || text == "" {
		return text
	}
	return p + text + reset
}

// t paints text with the named tone.
func (s *styler) t(name, text string) string { return s.paint(text, s.tone(name)) }
