package form

import (
	"strconv"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

// Filtering: Model implements traits.Filterable. A field is shown when it is
// visible under VisibleWhen (reactive.go) and its name, description and
// displayed value match the query (traits.CompileMultiTerm over
// traits.FormatFilterableText). Filtering only hides rows: Values never
// change, Validate, TypedValues and Submit still cover every visible field,
// and clearing the query shows every field again. A form declares the
// filter trait on its node only when FilterSpec is set.

var _ traits.Filterable = (*Model)(nil)

type filterState struct {
	query string
	mode  traits.MatchMode
	err   string
	mm    traits.MultiMatcher
}

// Filter applies query under mode (the current mode when empty), keeps the
// active row when it still shows, and reports whether any field shows.
func (m *Model) Filter(query string, mode traits.MatchMode) bool {
	anchor, hadAnchor := m.activeRow()
	m.filter.query = query
	if mode != "" {
		m.filter.mode = mode
	}
	m.filter.mm, m.filter.err = traits.CompileMultiTerm(query, m.FilterMode(), traits.FilterConfig{})
	m.reanchor(anchor, hadAnchor)
	return len(m.shownIndices()) > 0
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
	s := m.Specs[idx]
	return traits.FormatFilterableText("name", s.Name, "description", s.Description, "value", m.displayedValue(s))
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

// shownIndices returns VisibleIndices narrowed by the filter.
func (m *Model) shownIndices() []int {
	vis := m.VisibleIndices()
	if !m.IsFiltered() {
		return vis
	}
	out := vis[:0]
	for _, i := range vis {
		if m.filter.mm.Match(m.FilterableText(i)) {
			out = append(out, i)
		}
	}
	return out
}
