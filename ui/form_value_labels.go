package ui

import "ofam.dev/ochazuke/core"

// A form node may carry a label for a field's values ("valueLabels": field
// name to one label per value, one per item for a repeatable field) and
// "valueIds" (draw the value's own text, muted, after its label). A labelled
// value draws its label in place of its text on one line, except while the
// field is being typed into: then its text shows, so what is typed is what is
// seen.

// formValueLabels decodes the "valueLabels" prop.
func formValueLabels(n *ViewNode) map[string][]string {
	l, _ := propDecode[map[string][]string](n, "valueLabels")
	return l
}

// formRowLabel is the label of the value vr draws, or "".
func formRowLabel(labels map[string][]string, vr formVisualRow) string {
	ls := labels[vr.field.Name]
	if vr.group != nil || vr.isAdd || len(ls) == 0 {
		return ""
	}
	i := max(0, vr.itemIdx)
	if i >= len(ls) {
		return ""
	}
	return ls[i]
}

// formEditedRow names the field and item being typed into: the active
// visual row while the form is editing; ok is false otherwise.
func formEditedRow(n *ViewNode, rows []formVisualRow) (field string, item int, ok bool) {
	if !n.propBool("editing") || len(rows) == 0 {
		return "", 0, false
	}
	i := formActive(n, rows)
	if i < 0 || i >= len(rows) {
		return "", 0, false
	}
	return rows[i].field.Name, rows[i].itemIdx, true
}

// formWrapping is the wrapped-text column width of a form w wide (0 when it
// does not wrap) and which values wrap there: text values, except a
// labelled one, which draws its one-line label.
func formWrapping(n *ViewNode, fields []core.ParamSpec, values map[string]any, w int) (int, func(core.ParamSpec, int) bool) {
	if !n.propBool("wrap") || w <= 0 {
		return 0, func(core.ParamSpec, int) bool { return false }
	}
	vrows := formVisualRows(fields, values, formGroups(n), formLabels(n))
	aw := max(0, w-(formLabelWidth(vrows)+2))
	vlabels := formValueLabels(n)
	editField, editItem, editing := formEditedRow(n, vrows)
	return aw, func(f core.ParamSpec, idx int) bool {
		return aw > 0 && len(f.Enum) == 0 && f.Type != core.ParamBool &&
			!formRowShowsLabel(vlabels, formVisualRow{field: f, itemIdx: idx}, editField, editItem, editing)
	}
}

// formRowShowsLabel reports whether vr draws a label in place of its text.
func formRowShowsLabel(labels map[string][]string, vr formVisualRow, editField string, editItem int, editing bool) bool {
	if formRowLabel(labels, vr) == "" {
		return false
	}
	return !editing || vr.field.Name != editField || vr.itemIdx != editItem
}

// formLabeling is what formLines needs to draw labelled values: the labels,
// whether to keep the raw text after them, and the row being typed into.
type formLabeling struct {
	labels    map[string][]string
	ids       bool
	editField string
	editItem  int
	editing   bool
}

func newFormLabeling(n *ViewNode, rows []formVisualRow) formLabeling {
	l := formLabeling{labels: formValueLabels(n), ids: n.propBool("valueIds")}
	l.editField, l.editItem, l.editing = formEditedRow(n, rows)
	return l
}

// formRowControl draws vr's value: its label when it has one and is not
// being typed into (formLabelControl), else the field's control.
func (c *ctx) formRowControl(rn *rnode, vr formVisualRow, lab formLabeling, on, editing, showCursor, wrap bool, aw int, placeholder, inline string, cursor int, fs formStyle) ([]string, int, int) {
	if formRowShowsLabel(lab.labels, vr, lab.editField, lab.editItem, lab.editing) {
		return c.formLabelControl(formRowLabel(lab.labels, vr), vr.value, lab.ids, on, aw, inline), -1, 0
	}
	return c.formControl(rn, vr.field, vr.value, on, editing, showCursor, wrap, aw, placeholder, inline, cursor, fs)
}

// formLabelControl draws a labelled value on one line: the label in the
// input style, then, with showRaw, the value's text muted.
func (c *ctx) formLabelControl(label string, raw any, showRaw, on bool, aw int, inlineErr string) []string {
	iw, tail := formTextInputWidth(aw, inlineErr)
	if iw <= 0 {
		return []string{c.st.t("error", tail)}
	}
	style := c.st.tone("input")
	if on {
		style = c.st.tone("input.focus")
	}
	room := iw - 1
	label = truncate(fieldText(label), room)
	shown := c.st.paint(" "+label, style)
	if rawText := fieldText(anyString(raw)); showRaw && rawText != "" && room-strW(label) > 3 {
		shown += c.st.paint("  "+truncate(rawText, room-strW(label)-2), mergeTone(style, c.st.tone("muted")))
	}
	return []string{padLine(shown, iw, c.st.sgr(style)) + c.st.t("error", tail)}
}
