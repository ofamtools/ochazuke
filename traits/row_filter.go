package traits

import (
	"reflect"

	"ofam.dev/ochazuke/core"
)

// RowSubject is what a RowFilter predicate sees of one row of a list model
// (a table row, a tree node or a picker item), in one shape for every model
// so one predicate works on any of them. Parts a model does not have stay
// zero: today only a table row has Fields (its cells), and a picker item has
// no Facts. Ref is the dependable join key to an app's records.
type RowSubject struct {
	ID     string
	Ref    *core.Ref
	Scope  string
	Fields map[string]any // field values by key (table: the row's cells)
	Facts  map[string]any // row or node facts
	Data   any            // picker item data
	Text   string         // the row's searchable text ("key:value" lines when the model has them)
	// Texts are the strings the "/" line's free text matches: what the row
	// draws (a table's column cells, a node's label and badges, an item's
	// title, subtitle and keywords). Empty means Text.
	Texts []string
	// Values are the properties of the thing the row shows (a record's
	// fields, relations and statuses), drawn or not; a query reads a name
	// here before Fields and Facts.
	Values map[string]any
}

// RowFilter is an optional row predicate an app sets on a list model to
// narrow its rows by anything it knows about them (for example a compiled
// zero-field query), without building its own rows. It composes with the
// model's text query: a row shows when it passes both. The zero value is
// inactive and keeps every row.
//
// Key identifies the predicate for the models' caches: set a new Key (the
// query's text is a good one) whenever Match starts to answer differently.
// Label is free text for badges.
type RowFilter struct {
	Key   string
	Label string
	Match func(RowSubject) bool
}

// Active reports whether f narrows rows.
func (f RowFilter) Active() bool { return f.Match != nil }

// Keep reports whether s passes f. An inactive filter keeps every row.
func (f RowFilter) Keep(s RowSubject) bool { return f.Match == nil || f.Match(s) }

// Signature returns a comparable identity of f for cache signatures: its Key
// plus the predicate's code pointer.
func (f RowFilter) Signature() RowFilterSignature {
	sig := RowFilterSignature{Active: f.Active(), Key: f.Key}
	if f.Match != nil {
		sig.Func = reflect.ValueOf(f.Match).Pointer()
	}
	return sig
}

// RowFilterSignature is the comparable cache identity of a RowFilter.
type RowFilterSignature struct {
	Active bool
	Key    string
	Func   uintptr
}

// RowFilterable is implemented by list models that accept a RowFilter. The
// table, tree and picker models implement it; a FilterRegistry entry that
// implements it is a list a row filter can narrow.
type RowFilterable interface {
	SetRowFilter(f RowFilter)
	ActiveRowFilter() RowFilter
}

// RowFilterFacts derives truthful read-only facts about f: whether it is
// active, its key and label and, while it is active, how many rows pass it
// alone (rowFilterMatches) out of how many the model holds (rowFilterTotal).
// An inactive filter reports no counts, so models skip counting.
func RowFilterFacts(f RowFilter, matches, total int) map[string]any {
	facts := map[string]any{
		"rowFilterActive": f.Active(),
		"rowFilterKey":    f.Key,
		"rowFilterLabel":  f.Label,
	}
	if f.Active() {
		facts["rowFilterMatches"] = matches
		facts["rowFilterTotal"] = total
	}
	return facts
}

// SetRowFilter sets f on the list registered under id and reports whether
// that list accepts a row filter. Pass the zero RowFilter to clear it. The
// text query is left as it is.
func (r *FilterRegistry) SetRowFilter(id string, f RowFilter) bool {
	rf, ok := r.Get(id).(RowFilterable)
	if !ok {
		return false
	}
	rf.SetRowFilter(f)
	return true
}

// RowFilterOf returns the row filter of the list registered under id and
// whether that list accepts one.
func (r *FilterRegistry) RowFilterOf(id string) (RowFilter, bool) {
	rf, ok := r.Get(id).(RowFilterable)
	if !ok {
		return RowFilter{}, false
	}
	return rf.ActiveRowFilter(), true
}
