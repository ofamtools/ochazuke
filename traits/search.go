package traits

import "strings"

// SearchScope names how far a search looks: the focused component, the
// whole page (every component in drawing order) or the global store.
type SearchScope string

// Standard search scopes.
const (
	SearchScopeComponent SearchScope = "component"
	SearchScopePage      SearchScope = "page"
	SearchScopeGlobal    SearchScope = "global"
)

// SearchDirection is the direction "next" moves in. SearchBack flips the
// sign of every step, the way Vim's "?" makes "n" move up.
type SearchDirection string

// Standard search directions.
const (
	SearchForward SearchDirection = "forward"
	SearchBack    SearchDirection = "back"
)

// RuneRange is a half-open [Start, End) span of rune offsets in one text.
type RuneRange struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

// SearchMatch is one hit of a search: Key names the row, node or line that
// matched (whatever the walker uses as an id), Pos its place in drawing
// order, and Ranges the matched rune spans in its text.
type SearchMatch struct {
	Key    string      `json:"key"`
	Pos    int         `json:"pos"`
	Ranges []RuneRange `json:"ranges,omitempty"`
}

// SearchState is the value of one search: the query and how it matches,
// how far it looks, the matches found (in drawing order), the current match
// and whether the last step wrapped. Search never hides anything; it is
// state for highlighting and stepping only.
type SearchState struct {
	Query     string          `json:"query"`
	Mode      MatchMode       `json:"mode,omitempty"`
	Scope     SearchScope     `json:"scope,omitempty"`
	Direction SearchDirection `json:"direction,omitempty"`
	Active    bool            `json:"active,omitempty"` // the search line is open
	Matches   []SearchMatch   `json:"matches,omitempty"`
	Index     int             `json:"index"` // current match, 0-based; meaningful only with matches
	Wrapped   bool            `json:"wrapped,omitempty"`
	Err       string          `json:"err,omitempty"`
}

// HasSearch reports whether a query is kept.
func (st SearchState) HasSearch() bool { return strings.TrimSpace(st.Query) != "" }

// Current returns the current match, or false when there is none.
func (st SearchState) Current() (SearchMatch, bool) {
	if st.Index < 0 || st.Index >= len(st.Matches) {
		return SearchMatch{}, false
	}
	return st.Matches[st.Index], true
}

// SearchStep moves the current match by steps (negative moves back). A
// SearchBack direction flips the sign, so "next" always follows the
// direction the search was started in. With wrap, stepping past either end
// continues from the other end and sets Wrapped; without it the index stops
// at the end. With no matches the state is returned with Index 0.
func SearchStep(st SearchState, steps int, wrap bool) SearchState {
	n := len(st.Matches)
	st.Wrapped = false
	if n == 0 {
		st.Index = 0
		return st
	}
	if st.Direction == SearchBack {
		steps = -steps
	}
	next := st.Index + steps
	switch {
	case next >= 0 && next < n:
		st.Index = next
	case wrap:
		st.Index = ((next % n) + n) % n
		st.Wrapped = true
	case next < 0:
		st.Index = 0
	default:
		st.Index = n - 1
	}
	return st
}

// SearchFrom returns the index of the first match at or after cursor (a
// drawing-order position) going forward, or at or before it going back.
// When no match lies that way it wraps to the first (forward) or last
// (back) match. It returns -1 when matches is empty.
func SearchFrom(matches []SearchMatch, cursor int, dir SearchDirection) int {
	if len(matches) == 0 {
		return -1
	}
	if dir == SearchBack {
		for i := len(matches) - 1; i >= 0; i-- {
			if matches[i].Pos <= cursor {
				return i
			}
		}
		return len(matches) - 1
	}
	for i, m := range matches {
		if m.Pos >= cursor {
			return i
		}
	}
	return 0
}

// SearchFacts derives truthful read-only facts from st: searching (the line
// is open), hasSearch, searchQuery, searchMode, searchScope, searchError,
// matchCount, matchIndex (1-based, 0 when none) and searchWrapped.
func SearchFacts(st SearchState) map[string]any {
	idx := 0
	if _, ok := st.Current(); ok {
		idx = st.Index + 1
	}
	return map[string]any{
		"searching":     st.Active,
		"hasSearch":     st.HasSearch(),
		"searchQuery":   st.Query,
		"searchMode":    string(resolveMatchMode(st.Mode, FilterConfig{})),
		"searchScope":   string(st.Scope),
		"searchError":   st.Err,
		"matchCount":    len(st.Matches),
		"matchIndex":    idx,
		"searchWrapped": st.Wrapped,
	}
}
