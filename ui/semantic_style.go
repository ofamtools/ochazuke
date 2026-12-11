package ui

// semanticToken resolves only declared theme tones. A missing or empty token
// (including a color literal), or semanticTokens:false, preserves prior styling.
func (c *ctx) semanticToken(n *ViewNode, name string) ToneStyle {
	if name == "" || !n.propBoolDefault("semanticTokens", true) {
		return ToneStyle{}
	}
	if _, ok := c.st.th.Tones[name]; !ok {
		return ToneStyle{}
	}
	return c.st.th.Tone(name)
}

func (c *ctx) semanticBorder(rn *rnode, fallback ToneStyle) ToneStyle {
	ts := c.semanticToken(rn.n, rn.n.propString("borderToken"))
	if ts == (ToneStyle{}) {
		return fallback
	}
	// Preserve semantic colors; focus remains visible through heavy frame
	// glyphs and bold, without inheriting the unfocused border's dim flag.
	return mergeTone(ts, ToneStyle{Bold: rn.onFocus})
}

// withRowToken scopes an overlay to one rendered row. It covers every cell,
// including icons, spans, badges and padding. Selection and editing keep their
// existing styles; a row token never dims or recolors the focused selection.
func (c *ctx) withRowToken(n *ViewNode, name string, selected bool) *ctx {
	if selected {
		return c
	}
	if name == "" {
		name = n.propString("rowToken")
	}
	ts := c.semanticToken(n, name)
	if ts == (ToneStyle{}) {
		return c
	}
	out, st := *c, *c.st
	st.rowOverlay = mergeTone(st.rowOverlay, ts)
	out.st = &st
	return &out
}

func rowSelected(i, selected int, visual bool, from, to int) bool {
	return i == selected || (visual && i >= from && i <= to)
}

func (c *ctx) padSemanticRows(lines []string, w int) []string {
	if c.st.rowOverlay == (ToneStyle{}) {
		return lines
	}
	fill := c.st.sgr(c.st.rowOverlay)
	for i := range lines {
		lines[i] = padLine(lines[i], w, fill)
	}
	return lines
}

func (c *ctx) semanticTreeRowLines(rn *rnode, r treeRow, selected, visual, wrap bool, w int) ([]string, int, int, bool) {
	c = c.withRowToken(rn.n, r.rowToken, selected || visual || r.editing || r.spacer)
	lines, x, y, cursor := c.renderTreeRowLines(rn, r, selected, visual, wrap, w)
	return c.padSemanticRows(lines, w), x, y, cursor
}
