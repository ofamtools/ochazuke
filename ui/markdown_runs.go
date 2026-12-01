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
	var rs []rune
	var segs []mdSeg
	links := 0
	scanMdInlineInto(src, nil, &rs, &segs, &links)
	return rs, segs
}

func scanMdInlineInto(src []rune, tones []string, rs *[]rune, segs *[]mdSeg, links *int) {
	with := func(name string) []string {
		return append(append(make([]string, 0, len(tones)+1), tones...), name)
	}
	nested := func(name string, inner []rune) {
		idx := len(*segs)
		*segs = append(*segs, mdSeg{from: len(*rs), tones: with(name), link: -1})
		scanMdInlineInto(inner, with(name), rs, segs, links)
		(*segs)[idx].to = len(*rs)
	}
	for i := 0; i < len(src); {
		switch {
		case src[i] == '`':
			if end := findClosingBacktick(src, i+1); end > i+1 {
				from := len(*rs)
				*rs = append(*rs, src[i+1:end]...)
				*segs = append(*segs, mdSeg{from: from, to: len(*rs), tones: with(ToneMdCode), link: -1})
				i = end + 1
				continue
			}
		case src[i] == '*' && i+1 < len(src) && src[i+1] == '*':
			if end := findClosingBold(src, i+2); end > i+2 {
				nested(ToneMdBold, src[i+2:end])
				i = end + 2
				continue
			}
		case (src[i] == '*' || src[i] == '_') && i+1 < len(src) && src[i+1] != ' ':
			if src[i] == '_' && i > 0 && isWordRune(src[i-1]) {
				break
			}
			if end := findClosingDelim(src, i+1, src[i]); end > i+1 {
				nested(ToneMdEm, src[i+1:end])
				i = end + 1
				continue
			}
		case src[i] == '[':
			if j, k, ok := matchInlineLink(src, i); ok {
				from := len(*rs)
				*rs = append(*rs, src[i+1:j]...)
				*segs = append(*segs, mdSeg{from: from, to: len(*rs), tones: with(ToneLink), link: *links, href: strings.TrimSpace(string(src[j+2 : k]))})
				*links++
				i = k + 1
				continue
			}
		}
		*rs = append(*rs, src[i])
		i++
	}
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

// markdownLabelRuns returns the Markdown runs of label, or nil when label
// has no inline Markdown (so the row keeps its plain label path).
func markdownLabelRuns(label string) []InlineRun {
	runs := MarkdownInlineRuns(label)
	if len(runs) == 1 && runs[0].Tone == "" {
		return nil
	}
	return runs
}
