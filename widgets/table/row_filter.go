package table

import (
	"ofam.dev/ochazuke/query"
	"ofam.dev/ochazuke/traits"
)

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
// cells (as Fields), Facts, its column text as "key:value" lines and its
// drawn cells as Texts.
func (m *Model) RowSubject(r Row) traits.RowSubject {
	pairs := make([]string, 0, 2*len(m.Columns))
	for _, c := range m.Columns {
		pairs = append(pairs, c.Key, Text(r.Cells[c.Key]))
	}
	s := m.querySubject(r)
	s.Text = traits.FormatFilterableText(pairs...)
	return s
}

// querySubject is RowSubject without the "key:value" text, which the query
// does not read.
func (m *Model) querySubject(r Row) traits.RowSubject {
	texts := make([]string, len(m.Columns))
	for i, c := range m.Columns {
		texts[i] = Text(r.Cells[c.Key])
	}
	return traits.RowSubject{ID: r.ID, Ref: r.Ref, Scope: r.Scope, Values: r.Values, Fields: r.Cells, Facts: r.Facts, Texts: texts}
}

// queryIndices returns the indices of the rows the "/" line (Query, in
// MatchMode, over FilterField when set) keeps, through the one row query
// every list shares (query.CompileRowQuery): free text over the drawn
// cells, "field:value" clauses over any cell or fact of the row.
func (m *Model) queryIndices() []int {
	fields := query.RowFieldDefs(m.Query, m.QueryFields, func(yield func(traits.RowSubject) bool) {
		for i := range m.Rows {
			if !yield(traits.RowSubject{Values: m.Rows[i].Values, Fields: m.Rows[i].Cells, Facts: m.Rows[i].Facts}) {
				return
			}
		}
	})
	q := query.CompileRowQuery(m.Query, m.MatchMode, m.FilterField, fields)
	m.FilterErr = q.Err()
	var idx []int
	for i := range m.Rows {
		if q.Match(m.querySubject(m.Rows[i])) {
			idx = append(idx, i)
		}
	}
	return idx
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
