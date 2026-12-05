package ui

import (
	"sort"
	"strings"

	"ofam.dev/ochazuke/buffer"
	"ofam.dev/ochazuke/traits"
)

// TreeMeta is one right-aligned metadata column on a tree row.
type TreeMeta struct {
	Text string `json:"text"`
	Tone string `json:"tone,omitempty"`
}

// GutterCell is one fixed 1-cell column of a tree row's left gutter.
type GutterCell struct {
	Glyph string `json:"glyph,omitempty"`
	Tone  string `json:"tone,omitempty"`
}

// TreeNode is one node in a ui.KindTree ViewNode's "nodes" prop.
type TreeNode struct {
	Label      string      `json:"label"`
	LabelSpans []ToneSpan  `json:"labelSpans,omitempty"`
	LabelRuns  []InlineRun `json:"labelRuns,omitempty"`
	Children   []TreeNode  `json:"children,omitempty"`
	Expanded   *bool       `json:"expanded,omitempty"`
	Tone       string      `json:"tone,omitempty"`
	RowToken   string      `json:"rowToken,omitempty"`
	Gutter     string      `json:"gutter,omitempty"`
	GutterTone string      `json:"gutterTone,omitempty"`
	// Gutters are the row's gutter columns, left to right. Rows with fewer
	// cells than the tree's column count are padded with blank cells; a row
	// with no Gutters shows the single Gutter/GutterTone in column 0.
	Gutters    []GutterCell `json:"gutters,omitempty"`
	Icon       string       `json:"icon,omitempty"`
	IconTone   string       `json:"iconTone,omitempty"`
	Badge      string       `json:"badge,omitempty"`
	Badges     []Badge      `json:"badges,omitempty"`
	Meta       []TreeMeta   `json:"meta,omitempty"`
	Unread     bool         `json:"unread,omitempty"`
	Editing    bool         `json:"editing,omitempty"`
	EditPrefix string       `json:"editPrefix,omitempty"`
	EditValue  string       `json:"editValue,omitempty"`
	EditCursor int          `json:"editCursor,omitempty"`
	// Fields are the node's field values a query reads (filter, sort, group).
	Fields map[string]any `json:"fields,omitempty"`
}

type treeRow struct {
	itemIdx    int // logical item index, or -1 for visual spacer rows
	spacer     bool
	prefix     string
	prefixW    int
	rails      []string // bar guides: the tone of each rail (outline_rail.go)
	marker     string
	gutterCols int // fixed gutter column count of the tree, 0 when the gutter is off
	gutters    []GutterCell
	icon       string
	iconTone   string
	label      string
	labelSpans []ToneSpan
	labelRuns  []InlineRun
	badge      string
	badges     []Badge
	meta       []TreeMeta
	tone       string
	rowToken   string
	unread     bool
	hasKids    bool
	expanded   bool
	editing    bool
	editPrefix string
	editValue  string
	editCursor int
}

func treeRows(n *ViewNode) []treeRow {
	nodes, _ := propDecode[[]TreeNode](n, "nodes")
	look := treeLookOf(n)
	gutterCols := treeGutterCols(n, nodes)
	rowRuns := treeLabelRuns(n)
	var out []treeRow
	itemIdx := 0
	var walk func(ns []TreeNode, depth int, cont string)
	walk = func(ns []TreeNode, depth int, cont string) {
		for i, nd := range ns {
			prefix, prefixW, rails := look.prefix(depth, i == len(ns)-1, cont)
			if i > 0 && TreeGapBefore(look.gapTop, look.gapBranches, depth, i, len(nd.Children) > 0, len(ns[i-1].Children) > 0) {
				out = append(out, treeRow{itemIdx: -1, spacer: true, rails: rails})
			}
			last := i == len(ns)-1
			exp := nd.Expanded == nil || *nd.Expanded
			marker := "· "
			if len(nd.Children) > 0 {
				marker = "▸ "
				if exp {
					marker = "▾ "
				}
			}
			runs := rowRuns(&nd, itemIdx)
			label := nd.Label
			if len(runs) > 0 {
				label, _, _ = CompileInlineRuns(runs, -1)
			}
			out = append(out, treeRow{
				itemIdx:    itemIdx,
				prefix:     prefix,
				prefixW:    prefixW,
				rails:      rails,
				marker:     marker,
				gutterCols: gutterCols,
				gutters:    treeNodeGutters(&nd),
				icon:       nd.Icon,
				iconTone:   nd.IconTone,
				label:      label,
				labelSpans: nd.LabelSpans,
				labelRuns:  runs,
				badge:      nd.Badge,
				badges:     nd.Badges,
				meta:       nd.Meta,
				tone:       nd.Tone,
				rowToken:   nd.RowToken,
				unread:     nd.Unread,
				hasKids:    len(nd.Children) > 0,
				expanded:   exp,
				editing:    nd.Editing,
				editPrefix: nd.EditPrefix,
				editValue:  nd.EditValue,
				editCursor: nd.EditCursor,
			})
			if len(nd.Children) > 0 {
				look.branch(&out[len(out)-1], depth)
			}
			itemIdx++
			if len(nd.Children) > 0 && exp {
				next := cont
				if depth > 0 {
					if last {
						next += "   "
					} else {
						next += "│  "
					}
				}
				walk(nd.Children, depth+1, next)
			}
		}
	}
	walk(nodes, 0, "")
	return out
}

func withBg(ts ToneStyle, bg string) ToneStyle {
	if ts.Bg == "" && bg != "" {
		ts.Bg = bg
	}
	return ts
}

func wrapLabelRanges(rs []rune, firstW, contW int) [][2]int {
	firstW = max(firstW, 1)
	contW = max(contW, 1)
	if firstW == contW {
		return wrapRanges(rs, contW)
	}
	var out [][2]int
	ps := 0
	pi := 0
	for i := 0; i <= len(rs); i++ {
		if i == len(rs) || rs[i] == '\n' {
			if pi == 0 {
				rngs := wrapPara(rs, ps, i, firstW)
				out = append(out, rngs[0])
				if len(rngs) > 1 {
					out = append(out, wrapPara(rs, rngs[1][0], i, contW)...)
				}
			} else {
				out = append(out, wrapPara(rs, ps, i, contW)...)
			}
			ps = i + 1
			pi++
		}
	}
	return out
}

func resolveTreeRowLabel(r treeRow, selected bool, activeLink int) (string, []ToneSpan) {
	if len(r.labelRuns) == 0 {
		return r.label, r.labelSpans
	}
	al := -1
	if selected && activeLink >= 0 {
		al = activeLink
	}
	plain, spans, _ := CompileInlineRuns(r.labelRuns, al)
	if len(r.labelSpans) > 0 {
		spans = append(spans, r.labelSpans...)
	}
	return plain, spans
}

// treeGutterCell clamps s to strictly 1 display cell for the fixed column-0
// tree gutter, padding empty or wide-only values to a single space.
func treeGutterCell(s string) (cell string, blank bool) {
	if s == "" {
		return " ", true
	}
	var sb strings.Builder
	w := 0
	for _, r := range s {
		if r < 0x20 || r == 0x7f || (r >= 0x80 && r < 0xa0) {
			continue
		}
		rw := runeW(r)
		if rw == 0 {
			if w == 1 {
				cand := sb.String() + string(r)
				if strW(cand) == 1 {
					sb.WriteRune(r)
				}
			}
			continue
		}
		if w+rw > 1 {
			break
		}
		sb.WriteRune(r)
		w += rw
	}
	if w == 0 {
		return " ", true
	}
	out := sb.String()
	if out == " " {
		return " ", true
	}
	return out, false
}

// treeGutterCols returns the tree's fixed gutter column count: 0 when the
// "gutter" prop is off, else the larger of the "gutterCols" prop and the
// longest Gutters list of any node (expanded or not), and at least 1.
func treeGutterCols(n *ViewNode, nodes []TreeNode) int {
	if !n.propBool("gutter") {
		return 0
	}
	cols, _ := n.propInt("gutterCols")
	var walk func(ns []TreeNode)
	walk = func(ns []TreeNode) {
		for i := range ns {
			cols = max(cols, len(ns[i].Gutters))
			walk(ns[i].Children)
		}
	}
	walk(nodes)
	return max(cols, 1)
}

func treeNodeGutters(nd *TreeNode) []GutterCell {
	if len(nd.Gutters) > 0 {
		return nd.Gutters
	}
	if nd.Gutter != "" {
		return []GutterCell{{Glyph: nd.Gutter, Tone: nd.GutterTone}}
	}
	return nil
}

// treeGutterW is the width every row of the tree reserves for its gutter:
// one cell per column plus one trailing separator space.
func treeGutterW(r *treeRow) int {
	if r.gutterCols <= 0 {
		return 0
	}
	return r.gutterCols + 1
}

// paintTreeGutter draws the row's gutter at exactly treeGutterW cells: each
// column clamped to 1 cell, blank and missing columns kept as spaces, then the
// separator. cellTS styles a non-blank cell from its tone; pad paints blanks.
func (c *ctx) paintTreeGutter(r *treeRow, cellTS func(tone string) ToneStyle, pad func(string) string) string {
	if r.gutterCols <= 0 {
		return ""
	}
	var sb strings.Builder
	blanks := ""
	for i := 0; i < r.gutterCols; i++ {
		var gc GutterCell
		if i < len(r.gutters) {
			gc = r.gutters[i]
		}
		cell, blank := treeGutterCell(gc.Glyph)
		if blank {
			blanks += " "
			continue
		}
		if blanks != "" {
			sb.WriteString(pad(blanks))
			blanks = ""
		}
		ts := cellTS(gc.Tone)
		ts.Strikethrough = false
		sb.WriteString(c.st.paint(cell, ts))
	}
	sb.WriteString(pad(blanks + " "))
	return sb.String()
}

func (c *ctx) renderTreeRowLines(rn *rnode, r treeRow, selected, visual, wrap bool, w int) (lines []string, curX, curLine int, hasCur bool) {
	if r.spacer {
		return []string{c.st.paintRails(r.rails, "")}, 0, 0, false
	}
	gutterW := treeGutterW(&r)
	if r.editing {
		style := c.st.tone("input.edit")
		fill := c.st.sgr(style)
		lead := r.prefix + r.marker + r.editPrefix
		leadW := gutterW + strW(lead)
		gutterLead := c.paintTreeGutter(&r,
			func(tone string) ToneStyle { return c.st.tone(toneOr(tone, "muted")) },
			func(s string) string { return s })
		styledLead := gutterLead + c.paintTreePrefix(&r, c.st.tone("border"), "") + c.st.t("accent", r.marker) + c.st.t("muted", r.editPrefix)
		if wrap || strings.Contains(r.editValue, "\n") {
			avail := max(1, w-leadW)
			rs := []rune(fieldTextMultiline(r.editValue))
			ci := clampInt(r.editCursor, 0, len(rs))
			rngs := wrapRanges(rs, avail)
			cl, cc := wrapCursor(rs, rngs, ci)
			out := make([]string, len(rngs))
			for li, rng := range rngs {
				seg := string(rs[rng[0]:rng[1]])
				body := padLine(c.st.paint(seg, style), avail, fill)
				if li == 0 {
					out[li] = styledLead + body
				} else {
					out[li] = spaces(leadW) + body
				}
			}
			return out, min(leadW+cc, max(0, w-1)), cl, true
		}
		rs := []rune(r.editValue)
		ci := clampInt(r.editCursor, 0, len(rs))
		avail := max(1, w-leadW-1)
		startRune := 0
		for startRune < ci && runesW(rs[startRune:ci]) > avail-1 {
			startRune++
		}
		line := styledLead + padLine(c.st.paint(string(rs[startRune:]), style), max(1, w-leadW), fill)
		return []string{line}, leadW + runesW(rs[startRune:ci]), 0, true
	}

	activeLink := -1
	if v, ok := rn.n.propInt("activeLink"); ok {
		activeLink = v
	}
	rawLabel, labelSpans := resolveTreeRowLabel(r, selected, activeLink)

	// Compute right-aligned meta width and optional label truncation/wrapping.
	var metas []TreeMeta
	metaW := 0
	for _, m := range r.meta {
		if m.Text == "" {
			continue
		}
		if len(metas) > 0 {
			metaW += 2
		}
		metaW += strW(m.Text)
		metas = append(metas, m)
	}
	badgesW := 0
	if r.badge != "" {
		badgesW += 1 + strW(r.badge)
	}
	for _, b := range r.badges {
		badgesW += 1 + strW(b.Text) + 2
	}
	iconW := 0
	if r.icon != "" {
		iconW = strW(r.icon)
		if rawLabel != "" {
			iconW++
		}
	}
	leadW := gutterW + strW(r.prefix) + strW(r.marker) + iconW
	doWrap := wrap || strings.Contains(rawLabel, "\n")
	showMeta := false
	metaGap := 0
	truncMaxW := 0
	var labelRunes []rune
	var labelRanges [][2]int

	if doWrap {
		cleanLabel := fieldTextMultiline(rawLabel)
		availCont := max(1, w-leadW)
		availFirst := max(1, w-leadW-badgesW)
		if metaW > 0 {
			firstPara := cleanLabel
			if nl := strings.IndexByte(firstPara, '\n'); nl >= 0 {
				firstPara = firstPara[:nl]
			}
			minLabel := min(strW(firstPara), 4)
			if leadW+minLabel+badgesW+2+metaW <= w {
				showMeta = true
				availFirst = max(1, w-leadW-badgesW-2-metaW)
			}
		}
		labelRunes = []rune(cleanLabel)
		labelRanges = wrapLabelRanges(labelRunes, availFirst, availCont)
		if showMeta {
			firstW := runesW(labelRunes[labelRanges[0][0]:labelRanges[0][1]])
			metaGap = max(0, w-(leadW+firstW+badgesW)-metaW)
		}
	} else {
		labelRunes = []rune(rawLabel)
		labelRanges = [][2]int{{0, len(labelRunes)}}
		if metaW > 0 {
			minLabel := min(strW(rawLabel), 4)
			if leadW+minLabel+badgesW+2+metaW <= w {
				showMeta = true
				availLabel := w - leadW - badgesW - 2 - metaW
				visW := strW(rawLabel)
				if visW > availLabel {
					truncMaxW = availLabel
					visW = strW(truncate(rawLabel, availLabel))
				}
				metaGap = w - (leadW + visW + badgesW) - metaW
			}
		}
	}

	rowTS := c.st.tone(toneOr(r.tone, "text"))
	paintLabelSeg := func(segIdx int, labelTS ToneStyle, rsp []rspan) string {
		if segIdx == 0 && truncMaxW > 0 {
			s, _ := paintSpannedText(c.st, rawLabel, truncMaxW, labelTS, labelSpans)
			return s
		}
		rng := labelRanges[segIdx]
		if rng[0] >= rng[1] {
			return ""
		}
		if len(rsp) == 0 {
			return c.st.paint(string(labelRunes[rng[0]:rng[1]]), labelTS)
		}
		return c.st.runs(labelRunes, rng[0], rng[1], labelTS, rsp)
	}
	hasLabel := len(labelRunes) > 0 || len(labelRanges) > 1

	if selected || visual {
		selTS := c.st.tone("selected.inactive")
		if selected {
			selTS = c.rowStyle(rn, true)
		}
		selPadTS := selTS
		selPadTS.Strikethrough = false
		labelTS := selPadTS
		labelTS.Strikethrough = rowTS.Strikethrough
		var rsp []rspan
		if len(labelSpans) > 0 && truncMaxW == 0 {
			rsp = c.st.resolveSpans(labelSpans, labelTS)
		}

		var sb strings.Builder
		sb.WriteString(c.paintTreeGutter(&r,
			func(tone string) ToneStyle {
				var resolved ToneStyle
				switch {
				case tone != "":
					resolved = c.st.tone(tone)
				case r.tone != "":
					resolved = c.st.tone(r.tone)
				}
				ts := selPadTS
				if resolved.Fg != "" {
					ts.Fg = resolved.Fg
				}
				ts.Bg = selTS.Bg
				ts.Bold = selTS.Bold || resolved.Bold
				return ts
			},
			func(s string) string { return c.st.paint(s, selPadTS) }))
		sb.WriteString(c.paintTreePrefix(&r, selPadTS, ""))
		if r.marker != "" {
			sb.WriteString(c.st.paint(r.marker, selPadTS))
		}
		if r.icon != "" {
			var resolvedIcon ToneStyle
			switch {
			case r.iconTone != "":
				resolvedIcon = c.st.tone(r.iconTone)
			case r.tone != "":
				resolvedIcon = c.st.tone(r.tone)
			}
			iconTS := selPadTS
			if resolvedIcon.Fg != "" {
				iconTS.Fg = resolvedIcon.Fg
			}
			iconTS.Bg = selTS.Bg
			iconTS.Bold = selTS.Bold || resolvedIcon.Bold
			iconTS.Strikethrough = false
			sb.WriteString(c.st.paint(r.icon, iconTS))
			if hasLabel {
				sb.WriteString(c.st.paint(" ", selPadTS))
			}
		}
		if seg := paintLabelSeg(0, labelTS, rsp); seg != "" {
			sb.WriteString(seg)
		}
		if r.badge != "" {
			sb.WriteString(c.st.paint(" "+r.badge, selPadTS))
		}
		for _, b := range r.badges {
			sb.WriteString(c.st.paint(" ", selPadTS))
			bs := c.st.badgeStyle(b.Tone)
			if bs.Bg == "" {
				bs.Bg = selTS.Bg
			}
			bs.Strikethrough = false
			sb.WriteString(c.st.paint(" "+b.Text+" ", bs))
		}
		if showMeta {
			if metaGap > 0 {
				sb.WriteString(c.st.paint(spaces(metaGap), selPadTS))
			}
			for mi, m := range metas {
				if mi > 0 {
					sb.WriteString(c.st.paint("  ", selPadTS))
				}
				mt := c.st.tone(toneOr(m.Tone, "muted"))
				mTS := ToneStyle{
					Fg:     mt.Fg,
					Bg:     selTS.Bg,
					Bold:   mt.Bold,
					Dim:    mt.Dim,
					Italic: mt.Italic,
				}
				if mTS.Fg == "" {
					mTS.Fg = selTS.Fg
				}
				sb.WriteString(c.st.paint(m.Text, mTS))
			}
		}
		out := make([]string, 0, len(labelRanges))
		out = append(out, padLine(sb.String(), w, c.st.sgr(selPadTS)))
		for li := 1; li < len(labelRanges); li++ {
			cont := c.st.paint(spaces(leadW), selPadTS)
			if seg := paintLabelSeg(li, labelTS, rsp); seg != "" {
				cont += seg
			}
			out = append(out, padLine(cont, w, c.st.sgr(selPadTS)))
		}
		return out, 0, 0, false
	}

	padTS := ToneStyle{Bg: rowTS.Bg}
	labelTS := rowTS
	if r.unread {
		labelTS = withBg(c.st.tone("unread"), rowTS.Bg)
	}
	var rsp []rspan
	if len(labelSpans) > 0 && truncMaxW == 0 {
		rsp = c.st.resolveSpans(labelSpans, labelTS)
	}
	var sb strings.Builder
	sb.WriteString(c.paintTreeGutter(&r,
		func(tone string) ToneStyle { return withBg(c.st.tone(toneOr(tone, "muted")), rowTS.Bg) },
		func(s string) string { return c.st.paint(s, padTS) }))
	sb.WriteString(c.paintTreePrefix(&r, withBg(c.st.tone("border"), rowTS.Bg), rowTS.Bg))
	if r.marker != "" {
		markerTone := "accent"
		if !r.hasKids {
			markerTone = "muted"
		}
		sb.WriteString(c.st.paint(r.marker, withBg(c.st.tone(markerTone), rowTS.Bg)))
	}
	if r.icon != "" {
		iconToneName := toneOr(r.iconTone, toneOr(r.tone, "text"))
		iconTS := withBg(c.st.tone(iconToneName), rowTS.Bg)
		iconTS.Strikethrough = false
		sb.WriteString(c.st.paint(r.icon, iconTS))
		if hasLabel {
			sb.WriteString(c.st.paint(" ", padTS))
		}
	}
	if seg := paintLabelSeg(0, labelTS, rsp); seg != "" {
		sb.WriteString(seg)
	}
	if r.badge != "" {
		sb.WriteString(c.st.paint(" "+r.badge, withBg(c.st.tone("muted"), rowTS.Bg)))
	}
	for _, b := range r.badges {
		sb.WriteString(c.st.paint(" ", padTS))
		sb.WriteString(c.st.badgeText(b))
	}
	if showMeta {
		if metaGap > 0 {
			sb.WriteString(c.st.paint(spaces(metaGap), padTS))
		}
		for mi, m := range metas {
			if mi > 0 {
				sb.WriteString(c.st.paint("  ", padTS))
			}
			mTS := withBg(c.st.tone(toneOr(m.Tone, "muted")), rowTS.Bg)
			sb.WriteString(c.st.paint(m.Text, mTS))
		}
	}
	out := make([]string, 0, len(labelRanges))
	line := sb.String()
	if rowTS.Bg != "" {
		line = padLine(line, w, c.st.sgr(padTS))
	}
	out = append(out, line)
	for li := 1; li < len(labelRanges); li++ {
		cont := c.st.paint(spaces(leadW), padTS)
		if seg := paintLabelSeg(li, labelTS, rsp); seg != "" {
			cont += seg
		}
		if rowTS.Bg != "" {
			cont = padLine(cont, w, c.st.sgr(padTS))
		}
		out = append(out, cont)
	}
	return out, 0, 0, false
}

func isPrintableASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] < 0x20 || s[i] >= 0x7f {
			return false
		}
	}
	return true
}

func plainW(s string) int {
	if isPrintableASCII(s) {
		return len(s)
	}
	return strW(s)
}

func treeRowMetaAndBadgesW(r *treeRow) (metaW, badgesW int) {
	metaCount := 0
	for _, m := range r.meta {
		if m.Text == "" {
			continue
		}
		if metaCount > 0 {
			metaW += 2
		}
		metaW += plainW(m.Text)
		metaCount++
	}
	if r.badge != "" {
		badgesW += 1 + plainW(r.badge)
	}
	for _, b := range r.badges {
		badgesW += 1 + plainW(b.Text) + 2
	}
	return metaW, badgesW
}

func treeRowLeadW(r *treeRow, rawLabel string) int {
	gutterW := treeGutterW(r)
	iconW := 0
	if r.icon != "" {
		iconW = plainW(r.icon)
		if rawLabel != "" {
			iconW++
		}
	}
	// marker is always one of "· ", "▸ ", "▾ " (display width 2).
	return gutterW + r.prefixW + 2 + iconW
}

// treeRowLineCount returns the exact wrapped visual line count of a non-editing
// treeRow without allocating or painting ANSI styling.
func treeRowLineCount(r *treeRow, wrap bool, w int) int {
	if r.spacer {
		return 1
	}
	rawLabel := r.label
	if !wrap && !strings.Contains(rawLabel, "\n") {
		return 1
	}
	metaW, badgesW := treeRowMetaAndBadgesW(r)
	leadW := treeRowLeadW(r, rawLabel)
	availCont := max(1, w-leadW)
	availFirst := max(1, w-leadW-badgesW)
	if isPrintableASCII(rawLabel) {
		if metaW > 0 {
			minLabel := min(len(rawLabel), 4)
			if leadW+minLabel+badgesW+2+metaW <= w {
				availFirst = max(1, w-leadW-badgesW-2-metaW)
			}
		}
		if len(rawLabel) <= availFirst {
			return 1
		}
		return len(wrapLabelRanges([]rune(rawLabel), availFirst, availCont))
	}
	cleanLabel := fieldTextMultiline(rawLabel)
	if metaW > 0 {
		firstPara := cleanLabel
		if nl := strings.IndexByte(firstPara, '\n'); nl >= 0 {
			firstPara = firstPara[:nl]
		}
		minLabel := min(plainW(firstPara), 4)
		if leadW+minLabel+badgesW+2+metaW <= w {
			availFirst = max(1, w-leadW-badgesW-2-metaW)
		}
	}
	return len(wrapLabelRanges([]rune(cleanLabel), availFirst, availCont))
}

func treeMultiLineRevealSpan(rows []treeRow, rowStarts, rowEnds []int, selRow, h int, cur *buffer.Cursor) (traits.ItemSpan, bool) {
	if selRow >= 0 && selRow < len(rows) {
		selStart, selEnd := rowStarts[selRow], rowEnds[selRow]
		if cur != nil && selEnd-selStart+1 > h {
			return traits.ItemSpan{Y: cur.Y, H: 1}, true
		}
		return traits.ItemSpan{Y: selStart, H: selEnd - selStart + 1}, true
	}
	if cur != nil {
		return traits.ItemSpan{Y: cur.Y, H: 1}, true
	}
	return traits.ItemSpan{}, false
}

func treeMultiLineFollowStart(rowStarts, rowEnds []int, selRow, seed, total, h int, cur *buffer.Cursor) int {
	visStart := min(max(seed, 0), max(0, total-h))
	if selRow >= 0 && selRow < len(rowStarts) {
		visStart = clampVisStartToSelection(visStart, rowStarts[selRow], rowEnds[selRow], h, cur == nil)
	}
	if cur != nil {
		visStart = clampVisStartToLine(visStart, cur.Y, h)
	}
	return min(max(visStart, 0), max(0, total-h))
}

func clampVisStartToSelection(visStart, selStart, selEnd, h int, allowFallback bool) int {
	if selEnd-selStart+1 <= h {
		if selEnd >= visStart+h {
			visStart = selEnd - h + 1
		}
		if selStart < visStart {
			visStart = selStart
		}
		return visStart
	}
	if allowFallback && (selStart >= visStart+h || selEnd < visStart) {
		return selStart
	}
	return visStart
}

func clampVisStartToLine(visStart, y, h int) int {
	if y >= visStart+h {
		visStart = y - h + 1
	}
	if y < visStart {
		visStart = y
	}
	return visStart
}

func (c *ctx) treeMultiLineVisStart(rn *rnode, rows []treeRow, rowStarts, rowEnds []int, selRow, total, h int, cur *buffer.Cursor) int {
	seed := 0
	if o, ok := rn.n.propInt("offset"); ok && len(rows) > 0 {
		oi := clampInt(o, 0, len(rows)-1)
		seed = rowStarts[oi]
	}
	if !c.followStateless(rn) {
		span, hasSpan := treeMultiLineRevealSpan(rows, rowStarts, rowEnds, selRow, h, cur)
		return c.revealScroll(rn, total, h, seed, span, hasSpan)
	}
	visStart := treeMultiLineFollowStart(rowStarts, rowEnds, selRow, seed, total, h, cur)
	if !IsSyntheticID(rn.id) {
		c.r.rememberScroll(rn.id, rn.n.propString("scrollKey"), visStart)
	}
	return visStart
}

func (c *ctx) renderTreeWindow(rn *rnode, rows []treeRow, rowStarts, rowEnds []int, editLines map[int][]string, selRow, vFrom, vTo int, hasVisual, wrap bool, w, visStart, visEnd int) []string {
	if visEnd <= visStart || len(rows) == 0 {
		return nil
	}
	win := make([]string, 0, visEnd-visStart)
	firstRow := sort.Search(len(rows), func(i int) bool { return rowEnds[i] >= visStart })
	for i := firstRow; i < len(rows) && rowStarts[i] < visEnd; i++ {
		var rLines []string
		if cached, ok := editLines[i]; ok {
			rLines = cached
		} else {
			inVis := hasVisual && !rows[i].spacer && rows[i].itemIdx >= vFrom && rows[i].itemIdx <= vTo
			rLines, _, _, _ = c.semanticTreeRowLines(rn, rows[i], i == selRow, inVis, wrap, w)
		}
		c.noteTreeRow(&rows[i], rowStarts[i]-visStart)
		lo := max(0, visStart-rowStarts[i])
		hi := min(len(rLines), visEnd-rowStarts[i])
		if lo < hi {
			win = append(win, rLines[lo:hi]...)
		}
	}
	return win
}

// noteTreeRow notes row r, starting on output line line, as a drawn item
// (spacer rows are not items).
func (c *ctx) noteTreeRow(r *treeRow, line int) {
	if !r.spacer {
		c.noteItem(r.itemIdx, line, r.label)
	}
}

func (c *ctx) treeLines(rn *rnode, w, h int) ([]string, *buffer.Cursor) {
	rows := treeRows(rn.n)
	selItem := selectedOf(rn.n)
	c.noteCursor(selItem)
	selRow := -1
	for i, r := range rows {
		if !r.spacer && r.itemIdx == selItem {
			selRow = i
			break
		}
	}
	vFrom, hasVFrom := rn.n.propInt("visualFrom")
	vTo, hasVTo := rn.n.propInt("visualTo")
	hasVisual := hasVFrom && hasVTo && vFrom <= vTo
	wrap := rn.n.propBool("wrap")
	anyMultiLine := wrap
	if !anyMultiLine {
		for _, r := range rows {
			if strings.Contains(r.label, "\n") || (r.editing && strings.Contains(r.editValue, "\n")) {
				anyMultiLine = true
				break
			}
		}
	}
	if !anyMultiLine {
		start := c.windowStart(rn, len(rows), h, selRow)
		var out []string
		var cur *buffer.Cursor
		for i := start; i < min(len(rows), start+h); i++ {
			c.noteTreeRow(&rows[i], i-start)
			inVis := hasVisual && !rows[i].spacer && rows[i].itemIdx >= vFrom && rows[i].itemIdx <= vTo
			rLines, cx, cl, hasCur := c.semanticTreeRowLines(rn, rows[i], i == selRow, inVis, false, w)
			if hasCur {
				cur = c.cursorIf(rn, cx, i-start+cl, buffer.CursorBar)
			}
			out = append(out, rLines...)
		}
		return out, cur
	}

	var cur *buffer.Cursor
	var editLines map[int][]string
	rowStarts := make([]int, len(rows))
	rowEnds := make([]int, len(rows))
	total := 0
	for i := range rows {
		rowStarts[i] = total
		if rows[i].editing {
			inVis := hasVisual && !rows[i].spacer && rows[i].itemIdx >= vFrom && rows[i].itemIdx <= vTo
			rLines, cx, cl, hasCur := c.semanticTreeRowLines(rn, rows[i], i == selRow, inVis, wrap, w)
			if hasCur {
				cur = c.cursorIf(rn, cx, rowStarts[i]+cl, buffer.CursorBar)
			}
			if editLines == nil {
				editLines = map[int][]string{}
			}
			editLines[i] = rLines
			total += len(rLines)
		} else {
			total += treeRowLineCount(&rows[i], wrap, w)
		}
		rowEnds[i] = total - 1
	}

	if h <= 0 || total <= h {
		if !IsSyntheticID(rn.id) {
			c.r.rememberScroll(rn.id, rn.n.propString("scrollKey"), 0)
		}
		return c.renderTreeWindow(rn, rows, rowStarts, rowEnds, editLines, selRow, vFrom, vTo, hasVisual, wrap, w, 0, total), cur
	}

	visStart := c.treeMultiLineVisStart(rn, rows, rowStarts, rowEnds, selRow, total, h, cur)
	visEnd := min(total, visStart+h)
	win := c.renderTreeWindow(rn, rows, rowStarts, rowEnds, editLines, selRow, vFrom, vTo, hasVisual, wrap, w, visStart, visEnd)
	if cur != nil {
		cur.Y -= visStart
		if cur.Y < 0 || cur.Y >= len(win) {
			cur = nil
		}
	}
	return win, cur
}
