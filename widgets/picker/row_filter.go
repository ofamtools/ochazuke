package picker

import "ofam.dev/ochazuke/traits"

var _ traits.RowFilterable = (*Model)(nil)

// SetRowFilter implements traits.RowFilterable: it sets the item predicate,
// resets the selection to the first row and re-clamps, as a new query does.
func (m *Model) SetRowFilter(f traits.RowFilter) {
	m.RowFilter = f
	m.SelectedIdx, m.Offset = 0, 0
	m.refresh()
}

// ActiveRowFilter implements traits.RowFilterable.
func (m *Model) ActiveRowFilter() traits.RowFilter { return m.RowFilter }

// itemSubject returns what a row predicate sees of it: its ID, Ref, Scope,
// Fields, Data and the text the query matches.
func itemSubject(it Item) traits.RowSubject {
	return traits.RowSubject{ID: it.ID, Ref: it.Ref, Scope: it.Scope, Fields: it.Fields, Data: it.Data, Text: haystack(it), Texts: itemTexts(it)}
}

// rowFiltered returns the Items RowFilter keeps, or Items itself when it is
// inactive.
func (m *Model) rowFiltered() []Item {
	if !m.RowFilter.Active() {
		return m.Items
	}
	var out []Item
	for _, it := range m.Items {
		if m.RowFilter.Keep(itemSubject(it)) {
			out = append(out, it)
		}
	}
	return out
}

func (m *Model) rowFilterFacts() map[string]any {
	matches := 0
	if m.RowFilter.Active() {
		matches = len(m.rowFiltered())
	}
	return traits.RowFilterFacts(m.RowFilter, matches, len(m.Items))
}
