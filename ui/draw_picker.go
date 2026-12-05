package ui

import (
	"strings"

	"ofam.dev/ochazuke/buffer"
	"ofam.dev/ochazuke/traits"
)

type pickerItem struct{ label, desc, tone, badge, rowToken string }

func pickerItems(n *ViewNode) []pickerItem {
	var out []pickerItem
	for _, e := range toSlice(n.Props["items"]) {
		switch x := e.(type) {
		case map[string]any:
			out = append(out, pickerItem{
				label:    anyString(firstOf(x, "label", "title", "name", "id")),
				desc:     anyString(firstOf(x, "desc", "description")),
				tone:     anyString(x["tone"]),
				badge:    anyString(x["badge"]),
				rowToken: anyString(x["rowToken"]),
			})
		default:
			out = append(out, pickerItem{label: anyString(e)})
		}
	}
	return out
}

func (c *ctx) pickerLines(rn *rnode, w, h int) ([]string, *buffer.Cursor) {
	n := rn.n
	query := n.propString("query")
	items := pickerItems(n)
	filtering, hasFiltering := n.Props["filtering"].(bool)
	if !hasFiltering {
		filtering = true
	}

	style := c.st.tone("input")
	if rn.onFocus && filtering {
		style = c.st.tone("input.focus")
	}
	promptTone := "accent"
	if !filtering {
		promptTone = "muted"
	}
	qrs := []rune(query)
	ci := len(qrs)
	if v, ok := n.propInt("cursor"); ok {
		ci = clampInt(v, 0, len(qrs))
	}
	right := pickerHeadRight(n, qrs, len(items), filtering, w)
	rows, cl, cc := pickerQueryRows(n, qrs, ci, w-3-strW(right), h)
	out := c.pickerHead(n, rows, right, c.st.t(promptTone, " ❯ "), style, w)

	rowsH := h - len(rows)
	sel := selectedOf(n)
	start := c.windowStart(rn, len(items), rowsH, sel)
	c.noteCursor(sel)
	mode := n.propString("matchMode")
	matcher, _ := traits.CompileFilter(query, traits.MatchMode(mode), traits.FilterConfig{})
	for i := start; i < min(len(items), start+rowsH); i++ {
		it := items[i]
		c.noteItem(i, len(rows)+i-start, it.label)
		c := c.withRowToken(n, it.rowToken, i == sel)
		ts := c.rowStyle(rn, i == sel)
		hit := matcher.MatchRunes(it.label)
		var spans []rspan
		for k, ok := range hit {
			if ok {
				spans = append(spans, rspan{k, k + 1, mergeTone(ts, c.st.tone("match"))})
			}
		}
		rs := []rune(it.label)
		line := c.st.paint("  ", ts) + c.st.runs(rs, 0, len(rs), ts, spans)
		if it.desc != "" {
			ds := ts
			if i != sel {
				ds = c.st.tone("muted")
			} else {
				ds.Dim = true
			}
			line += c.st.paint("  "+it.desc, ds)
		}
		if it.badge != "" {
			line += c.st.paint(" "+it.badge, ts)
		}
		out = append(out, padLine(line, w, c.st.sgr(ts)))
	}

	if !filtering {
		return out, nil
	}
	return out, c.cursorIf(rn, 3+cc, cl, buffer.CursorBar)
}

// pickerHeadRight is what the query line's first row ends with: the count,
// and out of filtering the key that edits the query when it fits.
func pickerHeadRight(n *ViewNode, qrs []rune, items int, filtering bool, w int) string {
	count := itoa(items) + " "
	if filtering {
		return count
	}
	hint := "[/ or i: filter] "
	qw := strW(n.propString("placeholder"))
	if len(qrs) > 0 {
		hint, qw = "[/ or i: edit] ", pickerQueryWidth(n, qrs)
	}
	if 3+qw+strW(hint)+strW(count) <= w {
		return hint + count
	}
	return count
}

// pickerHead draws the query line's rows: the prompt and right on the
// first, continued lines lined up under the prompt, the placeholder when
// the query is empty.
func (c *ctx) pickerHead(n *ViewNode, rows []string, right, prompt string, style ToneStyle, w int) []string {
	ph := ""
	if n.propString("query") == "" {
		ph = n.propString("placeholder")
	}
	out := make([]string, 0, len(rows))
	for i, row := range rows {
		lead, tail := c.st.paint("   ", style), ""
		if i == 0 {
			lead, tail = prompt, right
		}
		body, bw := c.st.paint(row, style), strW(row)
		if ph != "" {
			body, bw = c.st.t("placeholder", ph), strW(ph)
		}
		gap := w - 3 - bw - strW(tail)
		head := lead + body + c.st.paint(spaces(gap), style) + c.st.paint(tail, mergeTone(style, c.st.tone("muted")))
		out = append(out, padLine(head, w, c.st.sgr(style)))
	}
	return out
}

// pickerQueryRows lays the query line out for drawing: one row for a
// single-line picker (a line break shows as ↵, so a pasted one is seen,
// not lost), or, when the node is "multiline", the rows the shared
// multiline input wraps it into (wrapRanges: each line break starts a row,
// a long line wraps at avail), at most half of h, scrolled to keep the
// cursor in view. It returns the rows and the cursor's row and column.
func pickerQueryRows(n *ViewNode, qrs []rune, ci, avail, h int) ([]string, int, int) {
	if !n.propBool("multiline") {
		shown := []rune(strings.ReplaceAll(string(qrs), "\n", "↵"))
		return []string{string(shown)}, 0, runesW(shown[:ci])
	}
	rngs := wrapRanges(qrs, max(1, avail))
	cl, cc := wrapCursor(qrs, rngs, ci)
	most := max(1, h/2)
	start := 0
	if len(rngs) > most {
		start = clampInt(cl-most+1, 0, len(rngs)-most)
	}
	var rows []string
	for i := start; i < min(len(rngs), start+most); i++ {
		rows = append(rows, string(qrs[rngs[i][0]:rngs[i][1]]))
	}
	return rows, cl - start, cc
}

// pickerQueryWidth is the widest row of the query line.
func pickerQueryWidth(n *ViewNode, qrs []rune) int {
	rows, _, _ := pickerQueryRows(n, qrs, 0, 1<<20, 1<<20)
	most := 0
	for _, r := range rows {
		most = max(most, strW(r))
	}
	return most
}

// pickerQueryHeight is how many rows the query line takes at inner width
// iw when nothing limits it (measure).
func pickerQueryHeight(n *ViewNode, iw int) int {
	if !n.propBool("multiline") {
		return 1
	}
	return len(wrapRanges([]rune(n.propString("query")), max(1, iw-3)))
}
