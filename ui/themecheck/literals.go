// Package themecheck finds colours a repository draws without the theme: colour
// values (hex, ANSI indexes, raw SGR escapes, Lip Gloss colour constructors)
// written outside the roles table of theme data, and tone names no theme
// token set defines. Repositories run it from a root hygiene test with an
// allow list of justified exceptions, so a new colour literal fails the
// build. It reports; it never edits.
package themecheck

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"ofam.dev/ochazuke/config"
	"ofam.dev/ochazuke/ui"
)

// Hit categories.
const (
	CatHex           = "hex"            // a "#rgb"/"#rrggbb" colour outside a roles table
	CatANSIIndex     = "ansi-index"     // an fg/bg that is a bare ANSI index ("0".."255")
	CatSGR           = "sgr"            // a raw SGR colour escape
	CatSGRAttr       = "sgr-attr"       // a raw SGR attribute escape (bold, dim, reverse...)
	CatLipgloss      = "lipgloss"       // a Lip Gloss colour constructor or colour setter
	CatToneStyleGo   = "tonestyle-go"   // a ui.ToneStyle literal with Fg or Bg in Go
	CatToneHex       = "tone-hex"       // a tone in theme data whose fg/bg is a value, not a role
	CatRoleDirect    = "role-direct"    // a colour (role) named where a tone belongs
	CatToneUndefined = "tone-undefined" // a tone name the token set does not define
	CatRoleUndefined = "role-undefined" // a tone in theme data whose fg/bg names no role
)

// Hit is one finding: File is slash-separated and relative to the scanned
// directory; Name is the token name for the name categories.
type Hit struct {
	File     string `json:"file"`
	Line     int    `json:"line"`
	Category string `json:"category"`
	Name     string `json:"name,omitempty"`
	Text     string `json:"text"`
}

// TokenSet is the names a repository may draw with: the colour names
// (roles) and the tone names (with aliases and app tones).
type TokenSet struct {
	Roles map[string]bool
	Tones map[string]bool
}

// DefaultTokenSet is ochazuke's token set (ui.Tokens: roles, tones and
// aliases) plus extraTones, an app's own tone names.
func DefaultTokenSet(extraTones ...string) TokenSet {
	t := ui.Tokens()
	set := TokenSet{Roles: map[string]bool{}, Tones: map[string]bool{}}
	for name := range t.Roles {
		set.Roles[name] = true
	}
	for name := range t.Tones {
		set.Tones[name] = true
	}
	for name := range t.Aliases {
		set.Tones[name] = true
	}
	for _, name := range extraTones {
		set.Tones[name] = true
	}
	return set
}

// AppTones returns the tone names of a document in themes.json form (its
// "tones" object), such as an app's theme_tokens.json.
func AppTones(doc []byte) []string {
	var file struct {
		Tones map[string]json.RawMessage `json:"tones"`
	}
	if json.Unmarshal(config.StripJSONC(doc), &file) != nil {
		return nil
	}
	out := make([]string, 0, len(file.Tones))
	for name := range file.Tones {
		out = append(out, name)
	}
	slices.Sort(out)
	return out
}

var skipDirs = map[string]bool{".git": true, ".worktrees": true, "testdata": true, "explore-out": true, "node_modules": true, ".claude": true}

var (
	hexRe       = regexp.MustCompile(`"#(?:[0-9a-fA-F]{6}|[0-9a-fA-F]{3})"`)
	hexValueRe  = regexp.MustCompile(`^#(?:[0-9a-fA-F]{6}|[0-9a-fA-F]{3})$`)
	ansiIdxRe   = regexp.MustCompile(`(?:\bF[gG]|\bB[gG]|"fg"|"bg")\s*:\s*"(\d{1,3})"`)
	ansiValueRe = regexp.MustCompile(`^\d{1,3}$`)
	escRe       = `(?:\\x1b|\\033|\\u001b|\\e)\[`
	sgrRe       = regexp.MustCompile(escRe + `(?:[0-9;]*;)?(?:3[0-7]|4[0-7]|9[0-7]|10[0-7]|38;[25]|48;[25])[0-9;]*m`)
	sgrAttrRe   = regexp.MustCompile(escRe + `(?:[1-9]|2[1-9])(?:;[0-9]+)*m`)
	lipglossRe  = regexp.MustCompile(`lipgloss\.(?:Color|ANSIColor|AdaptiveColor|CompleteColor|RGBColor)\b|\.(?:Foreground|BorderForeground|BorderBackground)\(|\.Background\([^)]`)
	toneStyleRe = regexp.MustCompile(`ToneStyle\{[^}]*\b(?:Fg|Bg)\s*:\s*"([^"]*)"`)
	toneUseRes  = []*regexp.Regexp{
		regexp.MustCompile(`\b(?:Tone|RowTone|IconTone|ActiveTone|BadgeTone|DefaultTone|Bg)\s*:\s*"([A-Za-z][\w.\-]*)"`),
		regexp.MustCompile(`\.(?:t|tone|bgOf|Tone)\("([A-Za-z][\w.\-]*)"`),
	}
	nameRe = regexp.MustCompile(`^[A-Za-z][\w.\-]*$`)
)

// toneKeys are the JSON keys whose string value names a tone.
var toneKeys = map[string]bool{"tone": true, "rowTone": true, "iconTone": true, "defaultTone": true, "bg": true, "rowToken": true, "borderToken": true, "token": true, "bgTone": true, "fgTone": true}

// Scan walks dir and returns every hit in non-test Go files and in JSON or
// JSONC data. Colour values inside a "roles" object are theme data and
// never hits; fg/bg inside a "tones" or "defaults" object must name roles.
func Scan(dir string, set TokenSet) ([]Hit, error) {
	var hits []Hit
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != dir && skipDirs[d.Name()] {
				return filepath.SkipDir
			}
			return nil
		}
		name := d.Name()
		isGo := strings.HasSuffix(name, ".go") && !strings.HasSuffix(name, "_test.go")
		isJSON := strings.HasSuffix(name, ".json") || strings.HasSuffix(name, ".jsonc")
		if !isGo && !isJSON {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(dir, path)
		rel = filepath.ToSlash(rel)
		if isGo {
			hits = append(hits, scanGo(rel, string(src), set)...)
		} else {
			hits = append(hits, scanJSON(rel, src, set)...)
		}
		return nil
	})
	return hits, err
}

func scanGo(file, src string, set TokenSet) []Hit {
	var hits []Hit
	for i, line := range strings.Split(src, "\n") {
		s := strings.TrimSpace(line)
		if strings.HasPrefix(s, "//") {
			continue
		}
		for _, f := range goLineHits(line, set) {
			hits = append(hits, Hit{File: file, Line: i + 1, Category: f[0], Name: f[1], Text: s})
		}
	}
	return hits
}

// goLineHits returns the (category, name) findings of one Go source line.
func goLineHits(line string, set TokenSet) [][2]string {
	var out [][2]string
	for _, p := range []struct {
		re  *regexp.Regexp
		cat string
	}{{hexRe, CatHex}, {ansiIdxRe, CatANSIIndex}, {toneStyleRe, CatToneStyleGo}} {
		if p.re.MatchString(line) {
			out = append(out, [2]string{p.cat, ""})
		}
	}
	if cat := sgrCategory(line); cat != "" {
		out = append(out, [2]string{cat, ""})
	}
	if lipglossRe.MatchString(line) && !strings.Contains(line, "context.Background()") {
		out = append(out, [2]string{CatLipgloss, ""})
	}
	for _, re := range toneUseRes {
		for _, m := range re.FindAllStringSubmatch(line, -1) {
			if cat := set.nameCategory(m[1]); cat != "" {
				out = append(out, [2]string{cat, m[1]})
			}
		}
	}
	return out
}

// sgrCategory returns sgr for a raw colour escape in s, sgr-attr for a raw
// attribute escape, else "".
func sgrCategory(s string) string {
	switch {
	case sgrRe.MatchString(s):
		return CatSGR
	case sgrAttrRe.MatchString(s):
		return CatSGRAttr
	}
	return ""
}

// nameCategory returns "" when name is a tone (or alias, or the suffix of a
// badge tone, or a prefix that code completes), else role-direct for a role
// and tone-undefined otherwise.
func (set TokenSet) nameCategory(name string) string {
	switch {
	case set.Tones[name], set.Tones["badge."+name], strings.HasSuffix(name, "."):
		return ""
	case set.Roles[name]:
		return CatRoleDirect
	}
	return CatToneUndefined
}

// jsonFrame is one open object or array while scanning JSON: the key being
// read (objects) and the previous string element (arrays).
type jsonFrame struct {
	obj  bool
	key  string
	prev string
}

func scanJSON(file string, src []byte, set TokenSet) []Hit {
	text := string(config.StripJSONC(src))
	lines := strings.Split(string(src), "\n")
	var hits []Hit
	var stack []jsonFrame
	line := 1
	add := func(ln int, cat, name string) {
		s := ""
		if ln-1 < len(lines) {
			s = strings.TrimSpace(lines[ln-1])
		}
		hits = append(hits, Hit{File: file, Line: ln, Category: cat, Name: name, Text: s})
	}
	for i := 0; i < len(text); i++ {
		switch c := text[i]; c {
		case '\n':
			line++
		case '{', '[':
			stack = append(stack, jsonFrame{obj: c == '{'})
		case '}', ']':
			stack = stack[:max(len(stack)-1, 0)]
		case '"':
			raw, end, isKey := readJSONString(text, i)
			i = end
			stack = jsonString(stack, raw, isKey, set, func(cat, name string) { add(line, cat, name) })
		}
	}
	return hits
}

// readJSONString reads the string literal that starts at text[i]: its raw
// text, the index of its closing quote, and whether a colon follows (a key).
func readJSONString(text string, i int) (raw string, end int, isKey bool) {
	j := i + 1
	for j < len(text) && text[j] != '"' {
		if text[j] == '\\' {
			j++
		}
		j++
	}
	raw = text[i+1 : min(j, len(text))]
	k := j + 1
	for k < len(text) && strings.ContainsRune(" \t\r\n", rune(text[k])) {
		k++
	}
	return raw, j, k < len(text) && text[k] == ':'
}

// jsonString records a key on the open object, or classifies a value and
// remembers it as the open array's previous element.
func jsonString(stack []jsonFrame, raw string, isKey bool, set TokenSet, add func(cat, name string)) []jsonFrame {
	n := len(stack)
	if n > 0 && stack[n-1].obj && isKey {
		stack[n-1].key = raw
		return stack
	}
	for _, h := range jsonValueHits(newJSONPlace(stack), raw, set) {
		add(h[0], h[1])
	}
	if n > 0 && !stack[n-1].obj {
		stack[n-1].prev = raw
	}
	return stack
}

// jsonPlace is where a JSON string value sits: its key (in an object) or
// the previous element (in an array), and whether an enclosing object is a
// theme's roles table or a tones (or defaults) table.
type jsonPlace struct {
	key, prev       string
	inRoles, inTone bool
}

func newJSONPlace(stack []jsonFrame) jsonPlace {
	var p jsonPlace
	if n := len(stack); n > 0 {
		if stack[n-1].obj {
			p.key = stack[n-1].key
		} else {
			p.prev = stack[n-1].prev
		}
	}
	for _, f := range stack[:max(len(stack)-1, 0)] {
		p.inRoles = p.inRoles || f.key == "roles"
		p.inTone = p.inTone || f.key == "tones" || f.key == "defaults"
	}
	return p
}

// jsonValueHits classifies one string value by where it sits. It returns
// (category, name) pairs.
func jsonValueHits(p jsonPlace, raw string, set TokenSet) [][2]string {
	var out [][2]string
	if !p.inRoles {
		if cat := jsonColourCategory(p, raw, set); cat != "" {
			out = append(out, [2]string{cat, raw})
		}
	}
	if cat := sgrCategory(raw); cat != "" {
		out = append(out, [2]string{cat, ""})
	}
	return out
}

// jsonColourCategory classifies a value outside a roles table: a colour
// value, or a name that should be a role (in a tone) or a tone.
func jsonColourCategory(p jsonPlace, raw string, set TokenSet) string {
	colourKey := p.key == "fg" || p.key == "bg"
	if colourKey && p.inTone {
		return toneColourCategory(raw, set)
	}
	switch {
	case hexValueRe.MatchString(raw):
		return CatHex
	case colourKey && ansiValueRe.MatchString(raw):
		return CatANSIIndex
	case !nameRe.MatchString(raw):
		return ""
	case toneKeys[p.key] || p.prev == "rowToken" || p.prev == "borderToken":
		return set.nameCategory(raw)
	}
	return ""
}

// toneColourCategory classifies the fg or bg of a tone in theme data: it
// must name a role, never hold a colour value.
func toneColourCategory(raw string, set TokenSet) string {
	switch {
	case hexValueRe.MatchString(raw) || ansiValueRe.MatchString(raw):
		return CatToneHex
	case set.Roles[raw]:
		return ""
	}
	return CatRoleUndefined
}

// Allow is one justified exception: hits in Path (a file, or a directory
// when it ends in "/") of Category ("*" for any) are allowed for Reason.
type Allow struct {
	Path     string `json:"path"`
	Category string `json:"category"`
	Reason   string `json:"reason"`
}

// LoadAllow reads an allow list: a JSON (or JSONC) array of Allow.
func LoadAllow(doc []byte) ([]Allow, error) {
	var out []Allow
	err := json.Unmarshal(config.StripJSONC(doc), &out)
	return out, err
}

func (a Allow) matches(h Hit) bool {
	if a.Category != "*" && a.Category != h.Category {
		return false
	}
	return a.Path == h.File || (strings.HasSuffix(a.Path, "/") && strings.HasPrefix(h.File, a.Path))
}

// Filter splits hits into those no entry allows, and returns the entries
// that allowed nothing (stale entries a list should drop).
func Filter(hits []Hit, allow []Allow) (kept []Hit, unused []Allow) {
	used := make([]bool, len(allow))
	for _, h := range hits {
		ok := false
		for i, a := range allow {
			if a.matches(h) {
				ok, used[i] = true, true
			}
		}
		if !ok {
			kept = append(kept, h)
		}
	}
	for i, a := range allow {
		if !used[i] {
			unused = append(unused, a)
		}
	}
	return kept, unused
}
