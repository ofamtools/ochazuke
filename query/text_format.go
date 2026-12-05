package query

import (
	"strings"

	"ofam.dev/ochazuke/traits"
)

// FormatText writes q in the text form ParseText reads (see text.go):
// the text clause, the field clauses, then @sort and @group. ParseText of
// the result, with the same fields, gives back an equal spec when q's
// clauses are joined the way the draft and ParseText write them.
func FormatText(q Spec) string {
	var parts []string
	for _, w := range lexText(q.Text.Query) {
		parts = append(parts, quoteTextWord(w))
	}
	if m := q.Text.Mode; m != "" && m != traits.MatchSubstring {
		parts = append(parts, "@mode:"+string(m))
	}
	if q.Text.Field != "" {
		parts = append(parts, "@field:"+q.Text.Field)
	}
	for _, tok := range q.Tokens {
		if w := formatToken(tok); w != "" {
			parts = append(parts, w)
		}
	}
	if len(q.Sort) > 0 {
		parts = append(parts, "@sort:"+formatKeys(q.Sort, DirAsc))
	}
	if len(q.Group) > 0 {
		parts = append(parts, "@group:"+formatKeys(q.Group, ""))
	}
	return strings.Join(parts, " ")
}

// quoteTextWord quotes a text word that would otherwise read as a clause,
// an operator or a setting. A quoted single word matches the same text.
func quoteTextWord(w string) string {
	if strings.HasPrefix(w, `"`) {
		return w
	}
	if _, structural := structuralWords[strings.ToLower(w)]; structural || strings.ContainsAny(w, ":~^<>=@()") {
		return `"` + w + `"`
	}
	return w
}

func formatToken(tok Token) string {
	switch tok.Kind {
	case TokenLParen:
		return GroupQuantifier(tok.Op) + "("
	case TokenRParen:
		return ")"
	case TokenOp:
		return map[string]string{OpOr: "|", OpNot: "!"}[strings.ToUpper(tok.Op)]
	}
	if !tok.Active() {
		return ""
	}
	return formatClause(tok)
}

var clauseSymbols = map[string]string{
	ClauseEq: "=", ClauseContains: "~", ClausePrefix: "^", ClauseFuzzy: "~~",
	ClauseGt: ">", ClauseGte: ">=", ClauseLt: "<", ClauseLte: "<=",
}

func formatClause(tok Token) string {
	neg := ""
	if tok.Invert {
		neg = "!"
	}
	op, f := tok.ClauseOp(), tok.Field
	if sym, ok := clauseSymbols[op]; ok {
		return neg + f + sym + joinValues(tok.Values)
	}
	switch op {
	case ClauseEmpty, ClauseNotEmpty:
		return emptyClause(f, op == ClauseNotEmpty != tok.Invert)
	case ClauseRegex:
		return neg + f + "~/" + strings.Join(tok.Values, "") + "/"
	case ClauseAll:
		return neg + f + ":all(" + joinValues(tok.Values) + ")"
	case ClauseBetween:
		return neg + f + ":" + joinValues(tok.Values[:1]) + ".." + joinValues(tok.Values[1:])
	}
	return neg + f + ":" + joinValues(tok.Values)
}

func emptyClause(field string, set bool) string {
	if set {
		return "!" + field + ":"
	}
	return field + ":"
}

func joinValues(values []string) string {
	out := make([]string, len(values))
	for i, v := range values {
		out[i] = quoteValue(v)
	}
	return strings.Join(out, ",")
}

func quoteValue(v string) string {
	if v == "" || strings.ContainsAny(v, " ,|()\t") {
		return `"` + strings.ReplaceAll(v, `"`, "") + `"`
	}
	return v
}

// formatKeys writes keys as "a,-b,+c"; a group level that lists values
// writes them as "field=v1|v2" (sort keys never list values).
func formatKeys(keys []Key, def string) string {
	out := make([]string, len(keys))
	for i, k := range keys {
		switch {
		case k.Dir == def:
			out[i] = k.Field
		case k.Dir == DirDesc:
			out[i] = "-" + k.Field
		default:
			out[i] = "+" + k.Field
		}
		if len(k.Values) > 0 {
			vals := make([]string, len(k.Values))
			for j, v := range k.Values {
				vals[j] = quoteValue(v)
			}
			out[i] += "=" + strings.Join(vals, "|")
		}
	}
	return strings.Join(out, ",")
}
