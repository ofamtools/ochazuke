package picker

import (
	"strings"

	"ofam.dev/ochazuke/traits"
)

// The picker implements traits.Filterable over its query, so a host's one
// filter path (traits.FilterRegistry) narrows a picker as it narrows a table
// or tree. The node already declares traits.TraitFilter.

var _ traits.Filterable = (*Model)(nil)

// Filter sets the query (and the match mode, when mode is set) and reports
// whether any item matches.
func (m *Model) Filter(query string, mode traits.MatchMode) bool {
	if mode != "" {
		m.MatchMode = mode
	}
	m.SetQuery(query)
	return len(m.Filtered()) > 0
}

// FilterQuery returns the query.
func (m *Model) FilterQuery() string { return m.Query }

// FilterMode returns the match mode in effect.
func (m *Model) FilterMode() traits.MatchMode { return m.mode() }

// FilterError returns the error of an invalid regex query, or "".
func (m *Model) FilterError() string { return m.FilterErr }

// IsFiltered reports whether a non-blank query narrows the items.
func (m *Model) IsFiltered() bool { return strings.TrimSpace(m.Query) != "" }
