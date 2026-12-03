package palette

import (
	"strings"

	"ofam.dev/ochazuke/widgets/picker"
)

// The palette's filter is its command list's (widgets/picker implements
// traits.Filterable); these methods make the palette itself Filterable, so a
// host registers the palette, not its picker. The match mode type is the
// picker's (traits.MatchMode).

// Filter narrows the command list and reports whether any command matches.
func (m *Model) Filter(query string, mode picker.MatchMode) bool {
	if m.Picker == nil {
		return false
	}
	ok := m.Picker.Filter(query, mode)
	m.Sync()
	return ok
}

// FilterQuery returns the list's query.
func (m *Model) FilterQuery() string {
	if m.Picker == nil {
		return ""
	}
	return m.Picker.FilterQuery()
}

// FilterMode returns the list's match mode.
func (m *Model) FilterMode() picker.MatchMode {
	if m.Picker == nil {
		return ""
	}
	return m.Picker.FilterMode()
}

// FilterError returns the list's query error, or "".
func (m *Model) FilterError() string {
	if m.Picker == nil {
		return ""
	}
	return m.Picker.FilterError()
}

// IsFiltered reports whether a non-blank query narrows the list.
func (m *Model) IsFiltered() bool { return m.Picker != nil && strings.TrimSpace(m.Picker.Query) != "" }
