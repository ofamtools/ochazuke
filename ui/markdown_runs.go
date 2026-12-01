package ui

import "strings"

// Inline Markdown scan shared by Markdown pages (mdLinesWith paints it with
// resolved styles) and any text that carries InlineRuns (MarkdownInlineRuns,
// for example tree labels with labelFormat "markdown").

// Inline Markdown tone names, defined by the theme.
const (
	ToneMdCode = "md.code"
	ToneMdBold = "md.bold"
	ToneMdEm   = "md.em"
	ToneLink   = "link"
)

// mdSeg is one inline Markdown span over the scanned text [from, to). tones
// lists the tone names from the outermost span to this one; link is the
// 0-based link index within the text, or -1; href is the link target.
type mdSeg struct {
	from, to int
	tones    []string
	link     int
	href     string
}

// scanMdInline parses inline Markdown into its shown text and its spans,
// outer spans before the spans nested in them. Unclosed markers stay literal.
func scanMdInline(src []rune) ([]rune, []mdSeg) {
	sc := &mdScanner{}
	sc.scan(src, nil)
	return sc.rs, sc.segs
}

type mdScanner struct {
	rs    []rune
	segs  []mdSeg
	links int
}

func (sc *mdScanner) scan(src []rune, tones []string) {
	for i := 0; i < len(src); {
		if n := sc.span(src, i, tones); n > 0 {
			i += n
			continue
		}
		sc.rs = append(sc.rs, src[i])
		i++
	}
}

// span scans one inline span starting at src[i] and returns the runes it
// consumed, or 0 when src[i] opens none.
func (sc *mdScanner) span(src []rune, i int, tones []string) int {
	switch {
	case src[i] == '`':
		return sc.code(src, i, tones)
	case src[i] == '*' && i+1 < len(src) && src[i+1] == '*':
		end := findClosingBold(src, i+2)
		if end <= i+2 {
			return 0
		}
		sc.nested(ToneMdBold, src[i+2:end], tones)
		return end + 2 - i
	case src[i] == '[':
		return sc.link(src, i, tones)
	}
	return sc.em(src, i, tones)
}

func (sc *mdScanner) code(src []rune, i int, tones []string) int {
	end := findClosingBacktick(src, i+1)
	if end <= i+1 {
		return 0
	}
	from := len(sc.rs)
	sc.rs = append(sc.rs, src[i+1:end]...)
	sc.segs = append(sc.segs, mdSeg{from: from, to: len(sc.rs), tones: withTone(tones, ToneMdCode), link: -1})
	return end + 1 - i
}

func (sc *mdScanner) em(src []rune, i int, tones []string) int {
	if (src[i] != '*' && src[i] != '_') || i+1 >= len(src) || src[i+1] == ' ' {
		return 0
	}
	if src[i] == '_' && i > 0 && isWordRune(src[i-1]) {
		return 0
	}
	end := findClosingDelim(src, i+1, src[i])
	if end <= i+1 {
		return 0
	}
	sc.nested(ToneMdEm, src[i+1:end], tones)
	return end + 1 - i
}

func (sc *mdScanner) link(src []rune, i int, tones []string) int {
	j, k, ok := matchInlineLink(src, i)
	if !ok {
		return 0
	}
	from := len(sc.rs)
	sc.rs = append(sc.rs, src[i+1:j]...)
	sc.segs = append(sc.segs, mdSeg{from: from, to: len(sc.rs), tones: withTone(tones, ToneLink), link: sc.links, href: strings.TrimSpace(string(src[j+2 : k]))})
	sc.links++
	return k + 1 - i
}

func (sc *mdScanner) nested(tone string, inner []rune, tones []string) {
	tones = withTone(tones, tone)
	idx := len(sc.segs)
	sc.segs = append(sc.segs, mdSeg{from: len(sc.rs), tones: tones, link: -1})
	sc.scan(inner, tones)
	sc.segs[idx].to = len(sc.rs)
}

func withTone(tones []string, name string) []string {
	return append(append(make([]string, 0, len(tones)+1), tones...), name)
}

// MarkdownInlineRuns turns inline Markdown (`code`, **bold**, *em*, _em_,
// [label](href)) into InlineRuns without the markers: plain text runs, toned
// runs (md.code, md.bold, md.em; nested emphasis carries the innermost tone)
// and link runs with Href. Text with no Markdown returns one plain run.
func MarkdownInlineRuns(text string) []InlineRun {
	rs, segs := scanMdInline([]rune(text))
	owner := make([]int, len(rs)) // innermost span index per rune, -1 = plain
	for i := range owner {
		owner[i] = -1
	}
	for si, g := range segs {
		for p := g.from; p < g.to; p++ {
			owner[p] = si
		}
	}
	var out []InlineRun
	for p := 0; p < len(rs); {
		q := p
		for q < len(rs) && owner[q] == owner[p] {
			q++
		}
		run := InlineRun{Text: string(rs[p:q])}
		if si := owner[p]; si >= 0 {
			g := segs[si]
			run.Tone = g.tones[len(g.tones)-1]
			if g.link >= 0 {
				run.Kind, run.Href = "link", g.href
			}
		}
		out = append(out, run)
		p = q
	}
	return out
}

// Tree label formats (ui.KindTree props "labelFormat" and
// "labelFormatCursor"). With "markdown", a row with no LabelRuns of its own
// shows its Label as inline Markdown; the row being edited always shows its
// raw EditValue, and with labelFormatCursor "raw" the selected row shows its
// raw Label too (Vim 'concealcursor' without n).
const (
	LabelFormatPlain    = "plain"
	LabelFormatMarkdown = "markdown"
	LabelCursorRendered = "rendered"
	LabelCursorRaw      = "raw"
)

// treeLabelRuns returns, for tree n, the function that gives a row's label
// runs: its own LabelRuns, else its Markdown runs when labelFormat is
// "markdown" (not for the edited row, nor the selected row with
// labelFormatCursor "raw").
func treeLabelRuns(n *ViewNode) func(nd *TreeNode, itemIdx int) []InlineRun {
	markdown := n.propString("labelFormat") == LabelFormatMarkdown
	rawItem := -1
	if n.propString("labelFormatCursor") == LabelCursorRaw {
		rawItem = selectedOf(n)
	}
	return func(nd *TreeNode, itemIdx int) []InlineRun {
		if !markdown || len(nd.LabelRuns) > 0 || nd.Editing || itemIdx == rawItem {
			return nd.LabelRuns
		}
		return markdownLabelRuns(nd.Label)
	}
}

// markdownLabelRuns returns the Markdown runs of label, or nil when label
// has no inline Markdown (so the row keeps its plain label path).
func markdownLabelRuns(label string) []InlineRun {
	runs := MarkdownInlineRuns(label)
	if len(runs) == 1 && runs[0].Tone == "" {
		return nil
	}
	return runs
}
