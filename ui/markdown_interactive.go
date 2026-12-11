package ui

import (
	"strings"
	"unicode"
)

// MarkdownLink describes one [label](href) link in Markdown source order.
type MarkdownLink struct {
	Index int    `json:"index"`
	Label string `json:"label"`
	Href  string `json:"href"`
	Line  int    `json:"line"` // 0-based source line
}

// MarkdownCheckbox describes one GFM task-list checkbox (- [ ] / - [x]) in
// Markdown source order. ByteOffset points directly at the status byte inside
// the brackets so toggling rewrites one byte without disturbing surrounding text.
type MarkdownCheckbox struct {
	Index      int    `json:"index"`
	Checked    bool   `json:"checked"`
	Text       string `json:"text"`
	Line       int    `json:"line"`       // 0-based source line
	ByteOffset int    `json:"byteOffset"` // byte offset of ' ', 'x', or 'X' in src
}

// parseTaskMarker checks whether a trimmed list line starts with a GFM task
// checkbox ("- [ ] ", "* [x] ", "+ [X] "). Returns (checked, body, boxColInTrim, ok).
func parseTaskMarker(trim string) (bool, string, int, bool) {
	if len(trim) < 6 {
		return false, "", 0, false
	}
	if (trim[0] != '-' && trim[0] != '*' && trim[0] != '+') || trim[1] != ' ' {
		return false, "", 0, false
	}
	if trim[2] != '[' || trim[4] != ']' || trim[5] != ' ' {
		return false, "", 0, false
	}
	switch trim[3] {
	case ' ':
		return false, trim[6:], 3, true
	case 'x', 'X':
		return true, trim[6:], 3, true
	}
	return false, "", 0, false
}

// MarkdownCheckboxes lists every GFM task checkbox in src, skipping fenced code blocks.
func MarkdownCheckboxes(src string) []MarkdownCheckbox {
	var out []MarkdownCheckbox
	inCode := false
	offset := 0
	lineIdx := 0
	for offset <= len(src) {
		end := strings.IndexByte(src[offset:], '\n')
		var raw string
		nextOffset := len(src) + 1
		if end >= 0 {
			raw = src[offset : offset+end]
			nextOffset = offset + end + 1
		} else {
			raw = src[offset:]
		}
		line := strings.TrimRight(raw, "\r")
		trim := strings.TrimLeft(line, " \t")
		leadBytes := len(line) - len(trim)
		if strings.HasPrefix(trim, "```") {
			inCode = !inCode
		} else if !inCode {
			if checked, body, boxCol, ok := parseTaskMarker(trim); ok {
				out = append(out, MarkdownCheckbox{
					Index:      len(out),
					Checked:    checked,
					Text:       strings.TrimSpace(body),
					Line:       lineIdx,
					ByteOffset: offset + leadBytes + boxCol,
				})
			}
		}
		offset = nextOffset
		lineIdx++
	}
	return out
}

// ToggleMarkdownCheckbox flips the index-th GFM task checkbox in src between
// "[ ]" and "[x]". It rewrites only that single byte and returns the updated
// source, the new checked state, and whether index was valid.
func ToggleMarkdownCheckbox(src string, index int) (string, bool, bool) {
	checks := MarkdownCheckboxes(src)
	if index < 0 || index >= len(checks) {
		return src, false, false
	}
	c := checks[index]
	if c.ByteOffset < 0 || c.ByteOffset >= len(src) {
		return src, false, false
	}
	nextChecked := !c.Checked
	ch := byte(' ')
	if nextChecked {
		ch = 'x'
	}
	b := []byte(src)
	b[c.ByteOffset] = ch
	return string(b), nextChecked, true
}

// matchInlineLink checks whether src[i:] starts a valid [label](href) link
// without crossing nested brackets or inline code backticks.
func matchInlineLink(src []rune, i int) (labelEnd, hrefEnd int, ok bool) {
	if i >= len(src) || src[i] != '[' || (i > 0 && src[i-1] == '!') {
		return 0, 0, false
	}
	j := -1
	for p := i + 1; p < len(src); p++ {
		if src[p] == '[' || src[p] == '`' || src[p] == '\n' {
			return 0, 0, false
		}
		if src[p] == ']' {
			if p+1 < len(src) && src[p+1] == '(' {
				j = p
			}
			break
		}
	}
	if j < 0 {
		return 0, 0, false
	}
	k := -1
	for p := j + 2; p < len(src); p++ {
		if src[p] == '\n' || src[p] == ')' {
			if src[p] == ')' {
				k = p
			}
			break
		}
	}
	if k <= j+2 || strings.TrimSpace(string(src[j+2:k])) == "" {
		return 0, 0, false
	}
	return j, k, true
}

// MarkdownLinks lists every inline [label](href) link in src in exact
// rendering order, skipping fenced code blocks and inline code spans.
func MarkdownLinks(src string) []MarkdownLink {
	var out []MarkdownLink
	inCode := false
	for lineIdx, raw := range strings.Split(src, "\n") {
		trim := strings.TrimSpace(raw)
		if strings.HasPrefix(trim, "```") {
			inCode = !inCode
			continue
		}
		if inCode {
			continue
		}
		runes := []rune(raw)
		for i := 0; i < len(runes); {
			if runes[i] == '`' {
				end := -1
				for j := i + 1; j < len(runes); j++ {
					if runes[j] == '`' {
						end = j
						break
					}
				}
				if end > i+1 {
					i = end + 1
					continue
				}
			}
			if j, k, ok := matchInlineLink(runes, i); ok {
				href := strings.TrimSpace(string(runes[j+2 : k]))
				if href != "" {
					out = append(out, MarkdownLink{
						Index: len(out),
						Label: string(runes[i+1 : j]),
						Href:  href,
						Line:  lineIdx,
					})
				}
				i = k + 1
				continue
			}
			i++
		}
	}
	return out
}

type mdRenderOpts struct {
	activeLink     int  // 0-based active link index, or -1
	activeCheck    int  // 0-based active checkbox index, or -1
	outline        bool // headingLayout "outline": sections indented on rails
	highlight      string
	highlightTone  string
	firstMatchLine *int
}

type mdRenderState struct {
	opts       mdRenderOpts
	highlight  mdHighlight
	blockStart int
	linkIdx    int
	checkIdx   int
}

func (c *ctx) markdownLines(rn *rnode, w int) []string {
	return mdLinesWith(c.st, rn.n.propString("markdown"), w, markdownRenderOpts(rn))
}

func markdownRenderOpts(rn *rnode) mdRenderOpts {
	n := rn.n
	opts := mdRenderOpts{
		activeLink:    -1,
		activeCheck:   -1,
		outline:       n.propString("headingLayout") == HeadingOutline,
		highlight:     n.propString("highlight"),
		highlightTone: n.propString("highlightTone"),
	}
	if rn.onFocus {
		if v, ok := n.propInt("activeLink"); ok {
			opts.activeLink = v
		}
		if v, ok := n.propInt("activeCheck"); ok {
			opts.activeCheck = v
		}
	}
	return opts
}

// mdLinesWith renders Markdown with optional active-link and active-checkbox
// focus highlights (using the theme's "selected" tone). Headings use the
// tone heading.N (N up to 6); with opts.outline each section's lines are
// narrowed and drawn on the outline rails of their depth (outline_rail.go).
func mdLinesWith(st *styler, text string, fullW int, opts mdRenderOpts) []string {
	fullW = max(fullW, 1)
	w := fullW
	marks := &outlineMarks{on: opts.outline}
	state := &mdRenderState{opts: opts, highlight: newMdHighlight(st, opts)}
	var out []string
	var para []string
	blank := func() {
		if len(out) > 0 && out[len(out)-1] != "" {
			out = append(out, "")
		}
	}
	flush := func() {
		if len(para) > 0 {
			state.blockStart = len(out)
			out = append(out, mdInlineWith(st, strings.Join(para, " "), w, "", "", state, false)...)
			para = nil
		}
	}
	rule := func() string { return st.t("border", strings.Repeat("─", w)) }
	lines := strings.Split(text, "\n")
	for i := 0; i < len(lines); i++ {
		raw := lines[i]
		line := strings.TrimRight(raw, " \t\r")
		trim := strings.TrimLeft(line, " ")
		indent := (len(line) - len(trim)) / 2 * 2
		switch {
		case strings.HasPrefix(trim, "```"):
			flush()
			state.blockStart = len(out)
			end := mdCodeBlockEnd(lines, i+1)
			out = append(out, renderMdCodeBlock(st, lines[i+1:end], w, state)...)
			i = end
		case trim == "":
			flush()
			blank()
		case strings.Trim(trim, "-*_") == "" && len(trim) >= 3:
			flush()
			out = append(out, rule())
		default:
			if lvl, txt, ok := headingOf(trim); ok {
				flush()
				marks.at(len(out), lvl-1)
				w = marks.width(fullW, lvl-1)
				blank()
				state.blockStart = len(out)
				hs := st.tone(DepthTone(HeadingTones, lvl-1))
				out = append(out, mdInlineWithBase(st, txt, w, "", "", state, hs)...)
				if lvl == 1 {
					out = append(out, rule())
				}
				marks.at(len(out), lvl)
				w = marks.width(fullW, lvl)
				continue
			}
			if strings.HasPrefix(trim, "> ") {
				flush()
				state.blockStart = len(out)
				q := st.t("md.quote", "│ ")
				out = append(out, mdInlineWith(st, trim[2:], max(1, w-2), q, q, state, false)...)
				continue
			}
			if tbl, consumed, ok := parseMarkdownTable(lines, i); ok {
				flush()
				blank()
				state.blockStart = len(out)
				out = append(out, renderMarkdownTable(st, tbl, w, state)...)
				blank()
				i += consumed - 1
				continue
			}
			if checked, body, _, ok := parseTaskMarker(trim); ok {
				flush()
				state.blockStart = len(out)
				curCheck := state.checkIdx
				state.checkIdx++
				focused := opts.activeCheck >= 0 && curCheck == opts.activeCheck
				boxGlyph := "☐ "
				boxTone := "accent"
				if checked {
					boxGlyph = "☑ "
					boxTone = "success"
				}
				mw := strW(boxGlyph)
				if focused {
					selTS := st.tone("selected")
					if selTS == (ToneStyle{}) {
						selTS = mergeTone(st.tone("focus.fg"), st.tone("focus.bg"))
					}
					selFill := st.sgr(selTS)
					first := st.paint(spaces(indent)+"▸ "+boxGlyph, selTS)
					rest := st.paint(spaces(indent+2+mw), selTS)
					lines := mdInlineWith(st, body, max(1, w-indent-2-mw), first, rest, state, true)
					for _, ln := range lines {
						out = append(out, padLine(ln, w, selFill))
					}
				} else {
					first := spaces(indent) + st.t(boxTone, boxGlyph)
					rest := spaces(indent + mw)
					out = append(out, mdInlineWith(st, body, max(1, w-indent-mw), first, rest, state, false)...)
				}
				continue
			}
			marker, body := "", ""
			switch {
			case len(trim) > 2 && (trim[0] == '-' || trim[0] == '*' || trim[0] == '+') && trim[1] == ' ':
				marker, body = "• ", trim[2:]
			case orderedRe.MatchString(trim):
				loc := orderedRe.FindString(trim)
				marker, body = loc, trim[len(loc):]
			}
			if marker != "" {
				flush()
				state.blockStart = len(out)
				mw := strW(marker)
				first := spaces(indent) + st.t("md.bullet", marker)
				rest := spaces(indent + mw)
				out = append(out, mdInlineWith(st, body, max(1, w-indent-mw), first, rest, state, false)...)
				continue
			}
			para = append(para, trim)
		}
	}
	flush()
	for len(out) > 0 && out[len(out)-1] == "" {
		out = out[:len(out)-1]
	}
	return marks.apply(st, out)
}

type mdParsedInline struct {
	rs      []rune
	base    ToneStyle
	rsp     []rspan
	matches []rspan
}

func mdInlineWith(st *styler, text string, w int, first, rest string, state *mdRenderState, rowFocused bool) []string {
	base := st.tone("text")
	if rowFocused {
		if sel := st.tone("selected"); sel != (ToneStyle{}) {
			base = sel
		} else {
			base = mergeTone(st.tone("focus.fg"), st.tone("focus.bg"))
		}
	}
	return mdInlineWithBase(st, text, w, first, rest, state, base)
}

func mdInlineWithBase(st *styler, text string, w int, first, rest string, state *mdRenderState, base ToneStyle) []string {
	parsed := parseMdInline(st, text, base, state)
	var out []string
	for n, r := range wrapRanges(parsed.rs, w) {
		state.recordHighlight(parsed.matches, r, state.blockStart+n)
		prefix := rest
		if n == 0 {
			prefix = first
		}
		out = append(out, prefix+st.runs(parsed.rs, r[0], r[1], parsed.base, parsed.rsp))
	}
	return out
}

// parseMdInline paints inline Markdown (`code`, **bold**, *em*, _em_, and
// [label](href)) from the shared scan (scanMdInline), merging nested tones
// over base and preserving exact MarkdownLinks ordering via state.
func parseMdInline(st *styler, text string, base ToneStyle, state *mdRenderState) mdParsedInline {
	rs, segs := scanMdInline([]rune(text))
	rsp := make([]rspan, 0, len(segs))
	first, links := 0, 0
	if state != nil {
		first = state.linkIdx
	}
	for _, g := range segs {
		ts := base
		for _, name := range g.tones {
			ts = mergeTone(ts, st.tone(name))
		}
		if g.link >= 0 {
			links++
			if state != nil && state.opts.activeLink >= 0 && first+g.link == state.opts.activeLink {
				sel := st.tone("selected")
				if sel == (ToneStyle{}) {
					sel = mergeTone(st.tone("focus.fg"), st.tone("focus.bg"))
				}
				sel.Underline = true
				sel.Bold = true
				ts = sel
			}
		}
		rsp = append(rsp, rspan{from: g.from, to: g.to, ts: ts})
	}
	parsed := mdParsedInline{rs: rs, base: base, rsp: rsp}
	if state != nil {
		state.linkIdx += links
		parsed.matches = state.highlight.inlineSpans(parsed.rs)
		// runs uses the last span covering a rune, so highlights override
		// inline styles on the match while leaving their other cells intact.
		parsed.rsp = append(parsed.rsp, parsed.matches...)
	}
	return parsed
}

func findClosingBacktick(src []rune, from int) int {
	for j := from; j < len(src); j++ {
		if src[j] == '`' {
			return j
		}
	}
	return -1
}

func findClosingBold(src []rune, from int) int {
	for j := from; j < len(src); {
		if src[j] == '`' {
			if end := findClosingBacktick(src, j+1); end > j+1 {
				j = end + 1
				continue
			}
		}
		if src[j] == '[' {
			if _, k, ok := matchInlineLink(src, j); ok {
				j = k + 1
				continue
			}
		}
		if src[j] == '*' && j+1 < len(src) && src[j+1] == '*' {
			for j+2 < len(src) && src[j+2] == '*' {
				j++
			}
			return j
		}
		j++
	}
	return -1
}

func findClosingDelim(src []rune, from int, delim rune) int {
	for j := from; j < len(src); {
		if src[j] == '`' {
			if end := findClosingBacktick(src, j+1); end > j+1 {
				j = end + 1
				continue
			}
		}
		if src[j] == '[' {
			if _, k, ok := matchInlineLink(src, j); ok {
				j = k + 1
				continue
			}
		}
		if delim == '*' && src[j] == '*' && j+1 < len(src) && src[j+1] == '*' {
			if end := findClosingBold(src, j+2); end > j+2 {
				j = end + 2
				continue
			}
		}
		if src[j] == delim {
			if delim == '_' && j+1 < len(src) && isWordRune(src[j+1]) {
				j++
				continue
			}
			return j
		}
		j++
	}
	return -1
}

func isWordRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r)
}
