// Package query is the field-addressable query model every collection
// shares: a Spec holds the text clause (what the "/" line edits), field
// clauses joined by AND/OR/NOT with parentheses, sort keys and group
// levels. Compile turns a Spec into one predicate, ordering and grouping
// over a Getter, so a table, a tree, a picker, a CLI and an MCP call agree
// on what matches. The package has no app words: an app describes its
// fields as FieldDefs (or registered FieldSets) and answers values through
// a Getter.
package query

import (
	"encoding/json"
	"slices"
	"strings"

	"ofam.dev/ochazuke/traits"
)

// Modes of a Draft: which part of the query is being edited.
const (
	ModeFilter = "filter"
	ModeGroup  = "group"
	ModeSort   = "sort"
)

// TokenKind identifies one token of a filter expression.
type TokenKind string

// Token kinds.
const (
	TokenClause TokenKind = "clause"
	TokenOp     TokenKind = "op"
	TokenLParen TokenKind = "lparen"
	TokenRParen TokenKind = "rparen"
)

// Boolean operators of a filter expression. NOT is a prefix operator that
// negates the operand after it; a clause's own Invert flag is the same
// thing written on the clause.
const (
	OpAnd = "AND"
	OpOr  = "OR"
	OpNot = "NOT"
)

// Sort and group directions. An empty direction on a group key keeps the
// groups in the order their first item appears.
const (
	DirAsc  = "asc"
	DirDesc = "desc"
)

// Token is one clause, boolean operator or parenthesis.
//
// Op means: on an op token, the operator (AND, OR, NOT); on a "(" token,
// the join its quantifier implies (OR for any(, AND for all(, empty for a
// plain group); on a clause, the clause operator (ClauseIn when empty, or
// ClauseAll when All is set).
type Token struct {
	Kind   TokenKind `json:"kind"`
	Field  string    `json:"field,omitempty"`
	Values []string  `json:"values,omitempty"`
	All    bool      `json:"all,omitempty"` // a clause matches all its values, not any
	Invert bool      `json:"invert,omitempty"`
	Op     string    `json:"op,omitempty"`
}

// ClauseOp returns the clause operator of a clause token.
func (t Token) ClauseOp() string {
	switch {
	case t.Op != "":
		return t.Op
	case t.All:
		return ClauseAll
	default:
		return ClauseIn
	}
}

// Active reports whether a clause token can narrow anything: it has values,
// or its operator takes none (empty, notEmpty).
func (t Token) Active() bool {
	return t.Kind == TokenClause && (len(t.Values) > 0 || !OpTakesValues(t.ClauseOp()))
}

// TextClause is the "/" clause: free text matched against any field (or
// one field) in substring, fuzzy or regex mode, with the "/" line's
// syntax (space-separated terms ANDed, "quoted phrases" whole).
type TextClause struct {
	Query string           `json:"query,omitempty"`
	Mode  traits.MatchMode `json:"mode,omitempty"`
	Field string           `json:"field,omitempty"` // "" = any field
}

// Key is one sort key or group level. Values, on a group level, lists the
// values that get a group of their own, in that order; an item with none
// of them goes to the level's no-value group ("other"), so nothing is
// hidden. Sort keys ignore it.
type Key struct {
	Field  string   `json:"field"`
	Dir    string   `json:"dir,omitempty"`    // DirAsc, DirDesc, or "" (groups: first-seen order)
	Values []string `json:"values,omitempty"` // group levels: the listed values, in order
}

// Desc reports whether the key orders descending.
func (k Key) Desc() bool { return k.Dir == DirDesc }

// Spec is the serializable query: the text clause, ANDed in front of the
// field-clause tokens, then sort keys (outermost first) and group levels
// (outermost first).
type Spec struct {
	Text   TextClause `json:"text,omitzero"`
	Tokens []Token    `json:"tokens,omitempty"`
	Sort   []Key      `json:"sort,omitempty"`
	Group  []Key      `json:"group,omitempty"`
}

// Clone is a deep copy of q: editing it never reaches q.
func (q Spec) Clone() Spec {
	out := q
	out.Tokens = nil
	for _, tok := range q.Tokens {
		tok.Values = slices.Clone(tok.Values)
		out.Tokens = append(out.Tokens, tok)
	}
	out.Sort = cloneKeys(q.Sort)
	out.Group = cloneKeys(q.Group)
	return out
}

func cloneKeys(keys []Key) []Key {
	if keys == nil {
		return nil
	}
	out := make([]Key, len(keys))
	for i, k := range keys {
		k.Values = slices.Clone(k.Values)
		out[i] = k
	}
	return out
}

// HasText reports whether the text clause is set.
func (q Spec) HasText() bool { return strings.TrimSpace(q.Text.Query) != "" }

// HasClauses reports whether any field clause can narrow.
func (q Spec) HasClauses() bool { return slices.ContainsFunc(q.Tokens, Token.Active) }

// HasFilter reports whether the text clause or any field clause narrows.
func (q Spec) HasFilter() bool { return q.HasText() || q.HasClauses() }

// IsEmpty reports whether the spec has no filter, sort or group.
func (q Spec) IsEmpty() bool { return !q.HasFilter() && len(q.Sort) == 0 && len(q.Group) == 0 }

// ClauseCount is the number of active field clauses, plus one for a text
// clause.
func (q Spec) ClauseCount() int {
	n := 0
	for _, tok := range q.Tokens {
		if tok.Active() {
			n++
		}
	}
	if q.HasText() {
		n++
	}
	return n
}

// SortIndex returns the 1-based position of field among the sort keys, 0
// when it is not one.
func (q Spec) SortIndex(field string) int { return keyIndex(q.Sort, field) + 1 }

// GroupIndex returns the 1-based level of field among the group keys, 0
// when it is not one.
func (q Spec) GroupIndex(field string) int { return keyIndex(q.Group, field) + 1 }

func keyIndex(keys []Key, field string) int {
	return slices.IndexFunc(keys, func(k Key) bool { return k.Field == field })
}

// legacySpec is the JSON shape before multi-key sort and multi-level group.
type legacySpec struct {
	GroupBy      string `json:"groupBy"`
	SortBy       string `json:"sortBy"`
	SortDir      string `json:"sortDir"`
	GroupSortDir string `json:"groupSortDir"`
}

type specJSON Spec

// UnmarshalJSON reads the current shape and the old one: groupBy and
// groupSortDir become Group[0], sortBy and sortDir Sort[0] (when the new
// keys are absent).
func (q *Spec) UnmarshalJSON(data []byte) error {
	var cur specJSON
	if err := json.Unmarshal(data, &cur); err != nil {
		return err
	}
	var old legacySpec
	if err := json.Unmarshal(data, &old); err != nil {
		return err
	}
	if len(cur.Group) == 0 && old.GroupBy != "" {
		cur.Group = []Key{{Field: old.GroupBy, Dir: old.GroupSortDir}}
	}
	if len(cur.Sort) == 0 && old.SortBy != "" {
		cur.Sort = []Key{{Field: old.SortBy, Dir: defaultDir(old.SortDir)}}
	}
	*q = Spec(cur)
	return nil
}

func defaultDir(dir string) string {
	if dir == DirDesc {
		return DirDesc
	}
	return DirAsc
}
