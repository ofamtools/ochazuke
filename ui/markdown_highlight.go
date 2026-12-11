package ui

import (
	"strings"
	"unicode/utf8"
)

// MarkdownHighlightLine returns the zero-based rendered row of the first
// literal highlight in text at the given width and heading layout. It uses
// the Markdown renderer's line layout, including unwrapped fenced code.
func MarkdownHighlightLine(text, term string, width int, outline bool) (int, bool) {
	opts := mdRenderOpts{activeLink: -1, activeCheck: -1, outline: outline, highlight: term}
	return markdownHighlightLine(text, width, opts)
}

func markdownHighlightLine(text string, width int, opts mdRenderOpts) (int, bool) {
	if opts.highlight == "" {
		return 0, false
	}
	line := -1
	opts.firstMatchLine = &line
	mdLinesWith(nil, text, width, opts)
	return max(0, line), line >= 0
}

type mdHighlight struct {
	term        string
	inlineTerms []string
	tone        ToneStyle
}

func newMdHighlight(st *styler, opts mdRenderOpts) mdHighlight {
	h := mdHighlight{term: opts.highlight}
	if h.term == "" {
		return h
	}
	h.tone = mdHighlightTone(st, opts.highlightTone)
	if strings.Contains(h.term, "\n") {
		for _, line := range strings.Split(h.term, "\n") {
			if part := strings.TrimSpace(line); part != "" {
				h.inlineTerms = append(h.inlineTerms, part)
			}
		}
	}
	return h
}

func mdHighlightTone(st *styler, name string) ToneStyle {
	if st == nil {
		return ToneStyle{}
	}
	name = toneOr(name, "search.current")
	// A row overlay can style even an unresolved tone. Check availability
	// before applying the overlay so it does not suppress the fallback.
	base := *st
	base.rowOverlay = ToneStyle{}
	if base.tone(name) == (ToneStyle{}) {
		name = "search.current"
	}
	return st.tone(name)
}

func (h mdHighlight) inlineSpans(rs []rune) []rspan {
	if h.term == "" {
		return nil
	}
	text := string(rs)
	if spans := mdLiteralSpans(text, h.term, h.tone); len(spans) > 0 {
		return spans
	}
	if len(h.inlineTerms) == 0 {
		return nil
	}
	return h.inlineFallbackSpans(text)
}

// inlineFallbackSpans tries the trimmed lines in a multiline term as
// alternatives, consuming the longest matching line at each position.
func (h mdHighlight) inlineFallbackSpans(text string) []rspan {
	var spans []rspan
	from, end := 0, 0
	for i := range text {
		if i >= end {
			size := 0
			for _, term := range h.inlineTerms {
				if len(term) > size && strings.HasPrefix(text[i:], term) {
					size = len(term)
				}
			}
			if size > 0 {
				end = i + size
				spans = append(spans, rspan{from: from, to: from + utf8.RuneCountInString(text[i:end]), ts: h.tone})
			}
		}
		from++
	}
	return spans
}

func mdLiteralSpans(text, term string, tone ToneStyle) []rspan {
	if term == "" {
		return nil
	}
	var spans []rspan
	length := utf8.RuneCountInString(term)
	from := 0
	for {
		i := strings.Index(text, term)
		if i < 0 {
			return spans
		}
		from += utf8.RuneCountInString(text[:i])
		spans = append(spans, rspan{from: from, to: from + length, ts: tone})
		from += length
		text = text[i+len(term):]
	}
}

func (s *mdRenderState) recordHighlight(spans []rspan, rng [2]int, row int) {
	if s == nil || s.opts.firstMatchLine == nil || rng[0] >= rng[1] {
		return
	}
	first := s.opts.firstMatchLine
	if *first >= 0 && *first <= row {
		return
	}
	for _, span := range spans {
		if span.from < rng[1] && span.to > rng[0] {
			*first = row
			return
		}
	}
}

// mdCodeBlockEnd returns the closing fence position, or the number of lines
// if the fence is unterminated. The opening and closing fences are not drawn.
func mdCodeBlockEnd(lines []string, from int) int {
	for i := from; i < len(lines); i++ {
		if strings.HasPrefix(strings.TrimLeft(lines[i], " "), "```") {
			return i
		}
	}
	return len(lines)
}

func (h mdHighlight) codeSpans(lines []string) []rspan {
	if h.term == "" {
		return nil
	}
	term := mdNormalizeCode(h.term)
	text := mdNormalizeCode(strings.Join(lines, "\n"))
	return mdLiteralSpans(text, term, h.tone)
}

func mdNormalizeCode(text string) string {
	return strings.TrimSuffix(strings.ReplaceAll(text, "\r\n", "\n"), "\r")
}

// mdCodeRowSpans projects code matches to one line, accounting for its
// leading padding column. Newline characters themselves have no cells.
func mdCodeRowSpans(matches []rspan, from, to int) []rspan {
	var spans []rspan
	for _, span := range matches {
		if span.from >= to {
			break
		}
		a, b := max(span.from, from), min(span.to, to)
		if a < b {
			spans = append(spans, rspan{from: a - from + 1, to: b - from + 1, ts: span.ts})
		}
	}
	return spans
}

func renderMdCodeBlock(st *styler, lines []string, width int, state *mdRenderState) []string {
	base := st.tone("md.code")
	fill := st.sgr(base)
	matches := state.highlight.codeSpans(lines)
	out := make([]string, len(lines))
	from := 0
	for i, line := range lines {
		raw := strings.TrimSuffix(line, "\r")
		to := from + utf8.RuneCountInString(raw)
		for len(matches) > 0 && matches[0].to <= from {
			matches = matches[1:]
		}
		spans := mdCodeRowSpans(matches, from, to)
		out[i] = padLine(renderMdCodeLine(st, raw, base, spans, state, i), width, fill)
		from = to + 1
	}
	return out
}

func renderMdCodeLine(st *styler, raw string, base ToneStyle, spans []rspan, state *mdRenderState, row int) string {
	plain := " " + strings.TrimRight(raw, " \t\r")
	if len(spans) == 0 {
		return st.paint(plain, base)
	}
	rs := []rune(" " + raw)
	end := max(utf8.RuneCountInString(plain), spans[len(spans)-1].to)
	state.recordHighlight(spans, [2]int{0, end}, state.blockStart+row)
	return st.runs(rs, 0, end, base, spans)
}
