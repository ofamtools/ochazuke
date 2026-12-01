package query

import (
	"slices"
	"strconv"
	"strings"
	"time"

	"ofam.dev/ochazuke/traits"
)

// Clause operators: one set for every field type. A type's TypeDef says
// which ones it offers.
const (
	ClauseIn       = "in"       // any of the values (equality, or substring for free text)
	ClauseAll      = "all"      // every value
	ClauseEq       = "eq"       // equals any value
	ClauseContains = "contains" // contains any value
	ClausePrefix   = "prefix"   // starts with any value
	ClauseRegex    = "regex"    // matches any value as a regular expression
	ClauseFuzzy    = "fuzzy"    // fuzzy-matches any value
	ClauseEmpty    = "empty"    // no value
	ClauseNotEmpty = "notEmpty" // some value
	ClauseGt       = "gt"
	ClauseGte      = "gte"
	ClauseLt       = "lt"
	ClauseLte      = "lte"
	ClauseBetween  = "between" // values[0] <= v <= values[1]
	ClauseWithin   = "within"  // a relative date: today, this-week, overdue, 7d (last 7 days), +7d (next 7 days), 2w
)

// ClauseOps lists every clause operator, in the order a picker offers them.
var ClauseOps = []string{
	ClauseIn, ClauseAll, ClauseEq, ClauseContains, ClausePrefix, ClauseRegex, ClauseFuzzy,
	ClauseEmpty, ClauseNotEmpty, ClauseGt, ClauseGte, ClauseLt, ClauseLte, ClauseBetween, ClauseWithin,
}

// OpTakesValues reports whether a clause operator reads values.
func OpTakesValues(op string) bool { return op != ClauseEmpty && op != ClauseNotEmpty }

// predicate is one compiled node of a filter expression.
type predicate func(Getter) bool

// clauseBuilders compile each operator; unknown operators fall back to in.
var clauseBuilders = map[string]func(tok Token, fd FieldDef, now time.Time) func(Value) bool{
	ClauseIn:  func(t Token, fd FieldDef, _ time.Time) func(Value) bool { return anyValue(t.Values, textTest(fd)) },
	ClauseAll: func(t Token, fd FieldDef, _ time.Time) func(Value) bool { return allValues(t.Values, textTest(fd)) },
	ClauseEq:  func(t Token, _ FieldDef, _ time.Time) func(Value) bool { return anyValue(t.Values, equalText) },
	ClauseContains: func(t Token, _ FieldDef, _ time.Time) func(Value) bool {
		return matcherTest(t.Values, traits.MatchSubstring)
	},
	ClausePrefix: func(t Token, _ FieldDef, _ time.Time) func(Value) bool { return anyValue(t.Values, prefixText) },
	ClauseRegex: func(t Token, _ FieldDef, _ time.Time) func(Value) bool {
		return matcherTest(t.Values, traits.MatchRegex)
	},
	ClauseFuzzy: func(t Token, _ FieldDef, _ time.Time) func(Value) bool {
		return matcherTest(t.Values, traits.MatchFuzzy)
	},
	ClauseEmpty:    func(Token, FieldDef, time.Time) func(Value) bool { return Value.IsEmpty },
	ClauseNotEmpty: func(Token, FieldDef, time.Time) func(Value) bool { return func(v Value) bool { return !v.IsEmpty() } },
	ClauseGt: func(t Token, _ FieldDef, _ time.Time) func(Value) bool {
		return compareTest(t.Values, func(c int) bool { return c > 0 })
	},
	ClauseGte: func(t Token, _ FieldDef, _ time.Time) func(Value) bool {
		return compareTest(t.Values, func(c int) bool { return c >= 0 })
	},
	ClauseLt: func(t Token, _ FieldDef, _ time.Time) func(Value) bool {
		return compareTest(t.Values, func(c int) bool { return c < 0 })
	},
	ClauseLte: func(t Token, _ FieldDef, _ time.Time) func(Value) bool {
		return compareTest(t.Values, func(c int) bool { return c <= 0 })
	},
	ClauseBetween: func(t Token, _ FieldDef, _ time.Time) func(Value) bool { return betweenTest(t.Values) },
	ClauseWithin:  func(t Token, _ FieldDef, now time.Time) func(Value) bool { return withinTest(t.Values, now) },
}

// clausePredicate compiles one clause token against its field.
func clausePredicate(tok Token, fd FieldDef, now time.Time) predicate {
	build, ok := clauseBuilders[tok.ClauseOp()]
	if !ok {
		build = clauseBuilders[ClauseIn]
	}
	test, field, invert := build(tok, fd, now), tok.Field, tok.Invert
	return func(get Getter) bool { return test(get(field)) != invert }
}

// textTest is how "in"/"all" compare one value with a text.
func textTest(fd FieldDef) func(text, want string) bool {
	if fd.MatchesBySubstring() {
		return func(text, want string) bool { return strings.Contains(text, want) }
	}
	return equalText
}

func equalText(text, want string) bool  { return text == want }
func prefixText(text, want string) bool { return strings.HasPrefix(text, want) }

func lowered(values []string) []string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = strings.ToLower(v)
	}
	return out
}

// hasText reports whether any of v's texts passes test against want.
func hasText(v Value, want string, test func(text, want string) bool) bool {
	return slices.ContainsFunc(v.Texts, func(t string) bool { return test(strings.ToLower(t), want) })
}

func anyValue(values []string, test func(text, want string) bool) func(Value) bool {
	want := lowered(values)
	return func(v Value) bool {
		return slices.ContainsFunc(want, func(w string) bool { return hasText(v, w, test) })
	}
}

func allValues(values []string, test func(text, want string) bool) func(Value) bool {
	want := lowered(values)
	return func(v Value) bool {
		return len(want) > 0 && !slices.ContainsFunc(want, func(w string) bool { return !hasText(v, w, test) })
	}
}

func matcherTest(values []string, mode traits.MatchMode) func(Value) bool {
	ms := make([]traits.Matcher, 0, len(values))
	for _, s := range values {
		m, _ := traits.CompileFilter(s, mode, traits.FilterConfig{})
		ms = append(ms, m)
	}
	return func(v Value) bool {
		return slices.ContainsFunc(ms, func(m traits.Matcher) bool {
			return !v.IsEmpty() && m.MatchAny(v.Texts...)
		})
	}
}

func compareTest(values []string, ok func(int) bool) func(Value) bool {
	if len(values) == 0 {
		return func(Value) bool { return true }
	}
	want := values[0]
	return func(v Value) bool {
		c, comparable := compareValue(v, want)
		return comparable && ok(c)
	}
}

func betweenTest(values []string) func(Value) bool {
	if len(values) < 2 {
		return compareTest(values, func(c int) bool { return c >= 0 })
	}
	lo, hi := values[0], values[1]
	return func(v Value) bool {
		a, okA := compareValue(v, lo)
		b, okB := compareValue(v, hi)
		return okA && okB && a >= 0 && b <= 0
	}
}

// compareValue compares v with s: as numbers when both are, as times when
// v is a time and s a date, else as lower-cased text. Empty never compares.
func compareValue(v Value, s string) (int, bool) {
	if v.IsEmpty() {
		return 0, false
	}
	if n, err := strconv.ParseFloat(strings.TrimSpace(s), 64); err == nil && v.HasNum {
		return cmpFloat(v.Num, n), true
	}
	if t, ok := parseTime(s); ok && !v.Time.IsZero() {
		return v.Time.Compare(t), true
	}
	return strings.Compare(strings.ToLower(v.First()), strings.ToLower(s)), true
}

func cmpFloat(a, b float64) int {
	switch {
	case a < b:
		return -1
	case a > b:
		return 1
	}
	return 0
}

func parseTime(s string) (time.Time, bool) {
	s = strings.TrimSpace(s)
	for _, layout := range []string{time.RFC3339, DateLayout} {
		if t, err := time.Parse(layout, s); err == nil {
			return t, true
		}
	}
	return time.Time{}, false
}

func withinTest(values []string, now time.Time) func(Value) bool {
	var windows [][2]time.Time
	for _, s := range values {
		if w, ok := Window(s, now); ok {
			windows = append(windows, w)
		}
	}
	return func(v Value) bool {
		return !v.Time.IsZero() && slices.ContainsFunc(windows, func(w [2]time.Time) bool {
			return !v.Time.Before(w[0]) && v.Time.Before(w[1])
		})
	}
}

// Window returns the half-open [from, to) span a relative date names at
// now: "today", "this-week" (Monday on), "overdue" (before today), "Nd" or
// "Nw" (the last N days or weeks up to now), "+Nd" or "+Nw" (the next N).
func Window(s string, now time.Time) ([2]time.Time, bool) {
	day := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, now.Location())
	switch s = strings.ToLower(strings.TrimSpace(s)); s {
	case "today":
		return [2]time.Time{day, day.AddDate(0, 0, 1)}, true
	case "this-week", "this week":
		start := day.AddDate(0, 0, -((int(day.Weekday()) + 6) % 7))
		return [2]time.Time{start, start.AddDate(0, 0, 7)}, true
	case "overdue":
		return [2]time.Time{time.Unix(0, 0).AddDate(-1000, 0, 0), day}, true
	}
	return relativeWindow(s, now)
}

func relativeWindow(s string, now time.Time) ([2]time.Time, bool) {
	ahead := strings.HasPrefix(s, "+")
	s = strings.TrimLeft(s, "+-")
	if len(s) < 2 {
		return [2]time.Time{}, false
	}
	n, err := strconv.Atoi(s[:len(s)-1])
	unit := map[byte]int{'d': 1, 'w': 7}[s[len(s)-1]]
	if err != nil || unit == 0 {
		return [2]time.Time{}, false
	}
	span := time.Duration(n*unit) * 24 * time.Hour
	if ahead {
		return [2]time.Time{now, now.Add(span)}, true
	}
	return [2]time.Time{now.Add(-span), now.Add(time.Nanosecond)}, true
}
