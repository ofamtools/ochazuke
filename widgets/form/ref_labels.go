package form

import (
	"strconv"
	"strings"

	"ofam.dev/ochazuke/core"
)

// Ref fields (and any field whose RefKinds name the nouns it points at) hold
// their value as editable text ("kind:id", or a bare id when
// the field allows one kind), so a pasted or typed id always works. A host
// that can name the records those refs point at sets Model.RefLabel; the
// form then sends each ref value's label in the node's "valueLabels" prop
// and the renderer draws the label in place of the text, with the text after
// it, muted, while Model.RefIDs is set. The field being typed into shows its
// text. Nothing about the value changes: TypedValues, Submit and drafts read
// the text as before.

// ParseRef reads a ref field's text: "kind:id", or a bare id when spec
// allows exactly one kind. ok is false for empty or unreadable text.
func ParseRef(spec core.ParamSpec, txt string) (core.Ref, bool) {
	txt = strings.TrimSpace(txt)
	if kind, id, ok := strings.Cut(txt, ":"); ok && kind != "" && id != "" {
		return core.Ref{Kind: kind, ID: id}, true
	}
	if txt != "" && len(spec.RefKinds) == 1 {
		return core.Ref{Kind: spec.RefKinds[0], ID: txt}, true
	}
	return core.Ref{}, false
}

// RefValueLabels returns the label of every ref value the form holds, per
// field name: one entry for a single field, one per item for a repeatable
// field ("" where RefLabel names nothing). Nil without a RefLabel.
func (m *Model) RefValueLabels() map[string][]string {
	if m.RefLabel == nil {
		return nil
	}
	out := map[string][]string{}
	for i := range m.Specs {
		if labels := m.refLabelsOf(m.Specs[i]); labels != nil {
			out[m.Specs[i].Name] = labels
		}
	}
	return out
}

// refLabelsOf labels the values of field s when it names records (a ref
// field, or any field whose RefKinds name the nouns it points at); nil when
// it names none.
func (m *Model) refLabelsOf(s core.ParamSpec) []string {
	if m.RefLabel == nil || (KindFor(s) != KindRef && len(s.RefKinds) == 0) {
		return nil
	}
	texts := []string{m.text(s.Name)}
	if s.Repeatable {
		texts = m.repeatableItems(s.Name)
	}
	labels := make([]string, len(texts))
	named := false
	for j, txt := range texts {
		if r, ok := ParseRef(s, txt); ok {
			labels[j] = m.RefLabel(r)
			named = named || labels[j] != ""
		}
	}
	if !named {
		return nil
	}
	return labels
}

// refLabelProps adds the ref value labels and the RefIDs choice to a form
// node's props, and returns a key of both for the node's cache key.
func (m *Model) refLabelProps(props map[string]any) string {
	labels := m.RefValueLabels()
	if len(labels) == 0 {
		return ""
	}
	props["valueLabels"] = labels
	props["valueIds"] = m.RefIDs
	var b strings.Builder
	b.WriteString(strconv.FormatBool(m.RefIDs))
	for i := range m.Specs {
		for _, l := range labels[m.Specs[i].Name] {
			b.WriteString("\x00" + l)
		}
	}
	return b.String()
}

// labelledValue is a field's displayed value with its ref labels in front,
// for the form filter: "/" finds a ref field by its record's title or id.
func (m *Model) labelledValue(s core.ParamSpec, shown string) string {
	labels := m.refLabelsOf(s)
	if len(labels) == 0 {
		return shown
	}
	return strings.TrimSpace(strings.Join(labels, ", ") + " " + shown)
}
