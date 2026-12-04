package form

import (
	"strconv"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/query"
	"ofam.dev/ochazuke/traits"
)

// Filtering: Model implements traits.Filterable. A field is shown when it is
// visible under VisibleWhen (reactive.go) and its name, description and
// displayed value match the query (query.CompileRowQuery; see Filter). Filtering only hides rows: Values never
// change, Validate, TypedValues and Submit still cover every visible field,
// and clearing the query shows every field again. A form declares the
// filter trait on its node only when FilterSpec is set.

var _ traits.Filterable = (*Model)(nil)

type filterState struct {
	query string
	mode  traits.MatchMode
	err   string
	rq    query.RowQuery
}

// fieldRowNames are the names a form row answers in a "/" clause
// ("type:bool", "value:true", "name~auto").
var fieldRowNames = []query.FieldDef{{Name: "name"}, {Name: "description"}, {Name: "value"}, {Name: "type"}, {Name: "section"}}

// Filter applies line under mode (the current mode when empty), keeps the
// active row when it still shows, and reports whether any field shows. The
// line runs through the row query every list shares
// (query.CompileRowQuery): free text over a field's name, description and
// shown value (and its section's title); clauses over name, description,
// value, type and section.
func (m *Model) Filter(line string, mode traits.MatchMode) bool {
	anchor, hadAnchor := m.activeRow()
	m.filter.query = line
	if mode != "" {
		m.filter.mode = mode
	}
	m.filter.rq = query.CompileRowQuery(line, m.FilterMode(), "", fieldRowNames)
	m.filter.err = m.filter.rq.Err()
	if m.paned() {
		m.sec.selected = m.SelectedSection() // a section with no match gives way to the first with one
	}
	m.reanchor(anchor, hadAnchor)
	if row, _ := m.activeRow(); m.paned() && hadAnchor && row != anchor {
		m.firstField()
	}
	return len(m.shownIndices()) > 0
}

// fieldSubject is what the query sees of field idx; with a section pane
// (index non-nil) its section's title is part of it.
func (m *Model) fieldSubject(idx int, index map[string]string) traits.RowSubject {
	s := m.Specs[idx]
	shown := m.displayedValue(s)
	subj := traits.RowSubject{
		ID:     s.Name,
		Fields: map[string]any{"name": s.Name, "description": s.Description, "value": shown, "type": string(s.Type)},
		Texts:  []string{s.Name, s.Description, shown},
	}
	if index != nil {
		section := m.sectionTitle(m.sectionOf(idx, index))
		subj.Fields["section"] = section
		subj.Texts = append(subj.Texts, section)
	}
	return subj
}

// FilterQuery returns the current filter query.
func (m *Model) FilterQuery() string { return m.filter.query }

// FilterMode returns the match mode (substring when unset).
func (m *Model) FilterMode() traits.MatchMode {
	if m.filter.mode == "" {
		return traits.MatchSubstring
	}
	return m.filter.mode
}

// FilterError returns the query's compile error ("" when valid).
func (m *Model) FilterError() string { return m.filter.err }

// IsFiltered reports whether a non-blank query is applied.
func (m *Model) IsFiltered() bool { return strings.TrimSpace(m.filter.query) != "" }

// FilterableText is the text field idx is matched against.
func (m *Model) FilterableText(idx int) string {
	if idx < 0 || idx >= len(m.Specs) {
		return ""
	}
	var index map[string]string
	if m.paned() {
		index = m.sectionIndex()
	}
	return m.filterText(idx, index)
}

// filterText is FilterableText with the section index built once per pass
// (nil without a section pane): the section's title is part of the text.
func (m *Model) filterText(idx int, index map[string]string) string {
	s := m.Specs[idx]
	value := m.labelledValue(s, m.displayedValue(s))
	if index != nil {
		return traits.FormatFilterableText("name", s.Name, "description", s.Description, "value", value, "section", m.sectionTitle(m.sectionOf(idx, index)))
	}
	return traits.FormatFilterableText("name", s.Name, "description", s.Description, "value", value)
}

func (m *Model) displayedValue(s core.ParamSpec) string {
	switch v := m.Values[s.Name].(type) {
	case bool:
		return strconv.FormatBool(v)
	case []string:
		return strings.Join(v, ", ")
	case string:
		return v
	case nil:
		return ""
	default:
		return displayScalar(s, v)
	}
}

// shownIndices returns VisibleIndices narrowed by the filter and, with a
// section pane, to the selected section (sections.go).
func (m *Model) shownIndices() []int {
	matched := m.matchedIndices()
	if !m.paned() {
		return matched
	}
	return m.inSelectedSection(matched)
}

// matchedIndices returns VisibleIndices narrowed by the filter.
func (m *Model) matchedIndices() []int {
	vis := m.VisibleIndices()
	if !m.IsFiltered() {
		return vis
	}
	var index map[string]string
	if m.paned() {
		index = m.sectionIndex()
	}
	out := vis[:0]
	for _, i := range vis {
		if m.filter.rq.Match(m.fieldSubject(i, index)) {
			out = append(out, i)
		}
	}
	return out
}
