package query

import (
	"maps"
	"slices"
	"strings"

	"ofam.dev/ochazuke/traits"
)

// RowQuery is a list's "/" line compiled once, the one matcher every list
// model (table, tree, picker, form) runs: the line is read with ParseText
// against the fields its rows carry, so "status:open", "!starStatus:" or
// "tag:x,y" narrow by any field a row holds, drawn or not, and the free text
// left over matches what the row draws (traits.RowSubject.Texts) through the
// trait matcher in the list's match mode. In regex mode the whole line is
// one regular expression over the drawn text.
//
// The zero value matches every row.
type RowQuery struct {
	line     string
	compiled Compiled
	active   bool
	err      string
	text     string
}

// RowFieldNames are the names every row answers besides its own Fields
// and Facts: its id, its ref's kind and its scope.
var RowFieldNames = []string{"id", "kind", "scope"}

// CompileRowQuery compiles line under mode over fields (see RowFieldDefs).
// A non-empty textField makes the free text match that one field only (a
// table's filter field) instead of the row's drawn text.
func CompileRowQuery(line string, mode traits.MatchMode, textField string, fields []FieldDef) RowQuery {
	q := RowQuery{line: line}
	if strings.TrimSpace(line) == "" {
		return q
	}
	q.active = true
	var spec Spec
	if mode == traits.MatchRegex {
		spec = Spec{Text: TextClause{Query: line, Mode: mode, Field: textField}}
	} else {
		spec = ParseText(line, fields)
		if spec.Text.Mode == "" {
			spec.Text.Mode = mode
		}
		if spec.Text.Field == "" {
			spec.Text.Field = textField
		}
		if spec.Text.Mode == traits.MatchFuzzy {
			for i, tok := range spec.Tokens {
				if tok.Kind == TokenClause && tok.Field == AnyField && tok.Op == ClauseContains {
					spec.Tokens[i].Op = ClauseFuzzy
				}
			}
		}
	}
	q.text = spec.Text.Query
	q.compiled = Compile(spec, fields)
	q.err = q.compiled.TextError()
	return q
}

// ToggleWord removes word from line when line holds it as a word, else
// appends it: how a key turns a clause such as starStatus=starred on and off
// in any "/" line.
func ToggleWord(line, word string) string {
	words := strings.Fields(line)
	if i := slices.Index(words, word); i >= 0 {
		return strings.Join(slices.Delete(words, i, i+1), " ")
	}
	return strings.Join(append(words, word), " ")
}

// Active reports whether the line narrows anything.
func (q RowQuery) Active() bool { return q.active }

// Err is the compile error of an invalid regular expression, or "".
func (q RowQuery) Err() string { return q.err }

// Line is the line the query was compiled from.
func (q RowQuery) Line() string { return q.line }

// TextQuery is the free text of the line (what match highlighting marks).
func (q RowQuery) TextQuery() string { return q.text }

// Match reports whether s passes the query.
func (q RowQuery) Match(s traits.RowSubject) bool {
	return !q.active || q.compiled.Match(SubjectGetter(s))
}

// SubjectGetter answers a query field for one row: its Values, then its
// Fields, then its Facts (exact name first, then any case), then id, kind
// (the ref's kind)
// and scope. AnyField is the row's whole text: its "*" field when it has
// one (an app's every-property text), else Texts, else Text.
func SubjectGetter(s traits.RowSubject) Getter {
	return func(field string) Value {
		if field == AnyField {
			return subjectText(s)
		}
		for _, m := range []map[string]any{s.Values, s.Fields, s.Facts} {
			if v, ok := lookupFold(m, field); ok {
				return Of(v)
			}
		}
		return subjectOwn(s, field)
	}
}

// subjectText is a row's whole text: its "*" field, else Texts, else Text.
func subjectText(s traits.RowSubject) Value {
	if v, ok := s.Fields[AnyField]; ok {
		return Of(v)
	}
	if len(s.Texts) > 0 {
		return Text(s.Texts...)
	}
	return Text(s.Text)
}

// subjectOwn answers the names every row has: id, kind and scope.
func subjectOwn(s traits.RowSubject, field string) Value {
	switch strings.ToLower(field) {
	case "id":
		if s.ID == "" && s.Ref != nil {
			return Text(s.Ref.ID)
		}
		return Text(s.ID)
	case "kind":
		if s.Ref != nil {
			return Text(s.Ref.Kind)
		}
	case "scope":
		return Text(s.Scope)
	}
	return Value{}
}

func lookupFold(m map[string]any, field string) (any, bool) {
	if v, ok := m[field]; ok {
		return v, true
	}
	for k, v := range m {
		if strings.EqualFold(k, field) {
			return v, true
		}
	}
	return nil, false
}

// RowFieldDefs returns the fields line can name over rows: declared (when
// given; they win) followed by every key of the rows' Values, Fields and Facts in
// sorted order and RowFieldNames. The rows are walked once, and only when
// line has a clause operator in it (a line of plain words names no field).
func RowFieldDefs(line string, declared []FieldDef, rows func(yield func(traits.RowSubject) bool)) []FieldDef {
	seen := map[string]bool{AnyField: true}
	out := make([]FieldDef, 0, len(declared))
	for _, fd := range declared {
		seen[fd.Name] = true
		out = append(out, fd)
	}
	keys := map[string]bool{}
	if rows != nil && strings.ContainsAny(line, ":=<>~^") {
		rows(func(s traits.RowSubject) bool {
			for k := range s.Values {
				keys[k] = true
			}
			for k := range s.Fields {
				keys[k] = true
			}
			for k := range s.Facts {
				keys[k] = true
			}
			return true
		})
	}
	for _, k := range RowFieldNames {
		keys[k] = true
	}
	for _, k := range slices.Sorted(maps.Keys(keys)) {
		if !seen[k] {
			seen[k] = true
			out = append(out, FieldDef{Name: k})
		}
	}
	return out
}
