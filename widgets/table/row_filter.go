package table

import "ofam.dev/ochazuke/traits"

var _ traits.RowFilterable = (*Model)(nil)

// SetRowFilter implements traits.RowFilterable: it sets the row predicate and
// resets the cursor to the first row, as a new text query does.
func (m *Model) SetRowFilter(f traits.RowFilter) {
	m.RowFilter = f
	m.SelectedIdx, m.Offset = 0, 0
}

// ActiveRowFilter implements traits.RowFilterable.
func (m *Model) ActiveRowFilter() traits.RowFilter { return m.RowFilter }

// RowSubject returns what a row predicate sees of r: its ID, Ref, Scope,
// cells (as Fields), Facts and its column text as "key:value" lines.
func (m *Model) RowSubject(r Row) traits.RowSubject {
	pairs := make([]string, 0, 2*len(m.Columns))
	for _, c := range m.Columns {
		pairs = append(pairs, c.Key, Text(r.Cells[c.Key]))
	}
	return traits.RowSubject{
		ID: r.ID, Ref: r.Ref, Scope: r.Scope, Fields: r.Cells, Facts: r.Facts,
		Text: traits.FormatFilterableText(pairs...),
	}
}

// applyRowFilter narrows the text-filtered indices idx (every row when
// unfiltered) to the rows RowFilter keeps. It also returns how many rows of
// Rows pass RowFilter alone.
func (m *Model) applyRowFilter(idx []int, unfiltered bool) ([]int, int) {
	pass := make([]bool, len(m.Rows))
	matches := 0
	for i := range m.Rows {
		if m.RowFilter.Keep(m.RowSubject(m.Rows[i])) {
			pass[i] = true
			matches++
		}
	}
	var out []int
	if unfiltered {
		for i, ok := range pass {
			if ok {
				out = append(out, i)
			}
		}
		return out, matches
	}
	for _, i := range idx {
		if pass[i] {
			out = append(out, i)
		}
	}
	return out, matches
}

// rowFilterMatches returns how many rows pass RowFilter alone.
func (m *Model) rowFilterMatches() int {
	m.cachedFilteredWithIdx()
	return m.cache.rowMatches
}
