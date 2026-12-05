package query

import (
	"strings"
	"time"
	"unicode"

	"ofam.dev/ochazuke/traits"
)

// The text form of a Spec, one syntax for the "/" line, the CLI, MCP and
// the chip:
//
//	status:todo,doing      in (any of)          tags:all(a,b)   all of
//	priority:              empty                !priority:      not empty
//	title~auth             contains             title~/^fix/    regex
//	title~~ath             fuzzy                path^src/       prefix
//	priority=P1            equals               due:2026-12-01..2026-12-31  between
//	due<2026-12-10         less (also <=, >, >=)
//	due:overdue            within (time fields: today, this-week, overdue, 7d, +7d)
//	!status:done           NOT on a clause      ! ( a | b )     NOT on a group
//	( a | b ) c            OR, groups, AND by adjacency (& also works)
//	any( a b )  all( a b ) a group whose members join by OR / AND
//	@sort:priority,-updatedAt   @group:project,+status,-due
//	@group:kind,tag=A|C|G       a level with listed values: groups A, C,
//	                            G in that order, then "other"
//	@mode:fuzzy  @field:title   the text clause's match mode and field
//	status!=done  status:!done  same as !status:done
//	prio:P1|P2                  same as prio:P1,P2
//	!draft                      text that must not match
//	P1|P2                       text matching either word
//
// Bare words (and "quoted phrases") are the text clause. A word shaped like
// a clause whose field is not declared stays text, so free text with
// colons still works; with no declared fields every such word is a clause.
// A text word that starts with "!" or holds "|" becomes clauses on
// AnyField (the item's whole text), so it can be negated or OR'd.

// ParseText parses s against fields (nil: any field name is accepted).
func ParseText(s string, fields []FieldDef) Spec {
	return ParseTextWith(s, fields, TextOptions{})
}

// TextOptions are what a host adds to the text form; the zero value is the
// plain syntax above.
//
// Shorthands maps a word prefix to a field name: with {"#": "tag"} the word
// "#urgent" reads as "tag:urgent" and "!#urgent" as "!tag:urgent". The
// longest matching prefix wins. A shorthand word whose clause would not parse
// (the field is not declared, or nothing follows the prefix) stays text, as
// any other word.
type TextOptions struct {
	Shorthands map[string]string `json:"shorthands,omitempty"`
}

// ParseTextWith parses s against fields (nil: any field name is accepted)
// with the host's text options.
func ParseTextWith(s string, fields []FieldDef, opt TextOptions) Spec {
	p := textParser{fields: Fields(fields), open: fields == nil, opt: opt}
	for _, w := range lexText(s) {
		p.word(w)
	}
	p.spec.Text.Query = strings.Join(p.text, " ")
	p.spec.Tokens = withJoins(p.spec.Tokens)
	return p.spec
}

type textParser struct {
	fields map[string]FieldDef
	open   bool
	opt    TextOptions
	spec   Spec
	text   []string
}

// shorthand rewrites a word that starts with a shorthand prefix (after an
// optional "!") as the clause it stands for.
func (o TextOptions) shorthand(w string) (string, bool) {
	neg, body := "", w
	if rest, ok := strings.CutPrefix(w, "!"); ok {
		neg, body = "!", rest
	}
	best := ""
	for prefix := range o.Shorthands {
		if prefix != "" && len(prefix) > len(best) && len(body) > len(prefix) && strings.HasPrefix(body, prefix) {
			best = prefix
		}
	}
	if best == "" || o.Shorthands[best] == "" {
		return "", false
	}
	return neg + o.Shorthands[best] + ":" + body[len(best):], true
}

var structuralWords = map[string]Token{
	"(":    {Kind: TokenLParen},
	"any(": {Kind: TokenLParen, Op: OpOr},
	"all(": {Kind: TokenLParen, Op: OpAnd},
	")":    {Kind: TokenRParen},
	"|":    {Kind: TokenOp, Op: OpOr},
	"&":    {Kind: TokenOp, Op: OpAnd},
	"!":    {Kind: TokenOp, Op: OpNot},
}

func (p *textParser) word(w string) {
	if tok, ok := structuralWords[strings.ToLower(w)]; ok {
		p.spec.Tokens = append(p.spec.Tokens, tok)
		return
	}
	if p.setting(w) {
		return
	}
	if clause, ok := p.opt.shorthand(w); ok {
		if tok, ok := p.clause(clause); ok {
			p.spec.Tokens = append(p.spec.Tokens, tok)
			return
		}
	}
	if tok, ok := p.clause(w); ok {
		p.spec.Tokens = append(p.spec.Tokens, tok)
		return
	}
	if rest, ok := strings.CutPrefix(w, "!"); ok && p.negatesStructure(rest) {
		return
	}
	if p.textWord(w) {
		return
	}
	p.text = append(p.text, w)
}

// textWord reads a free-text word that negates ("!draft", "!=draft") or
// offers alternatives ("P1|P2") as clauses on AnyField; it reports false
// for a plain word, which joins the text clause.
func (p *textParser) textWord(w string) bool {
	if strings.HasPrefix(w, `"`) {
		return false
	}
	rest, neg := strings.CutPrefix(w, "!=")
	if !neg {
		rest, neg = strings.CutPrefix(w, "!")
	}
	alts := splitAlternatives(rest)
	if len(alts) == 0 || (!neg && !strings.Contains(rest, "|")) {
		return false
	}
	if neg {
		p.spec.Tokens = append(p.spec.Tokens, Token{Kind: TokenOp, Op: OpNot})
	}
	if len(alts) == 1 {
		p.spec.Tokens = append(p.spec.Tokens, anyFieldClause(alts[0]))
		return true
	}
	p.spec.Tokens = append(p.spec.Tokens, Token{Kind: TokenLParen})
	for i, alt := range alts {
		if i > 0 {
			p.spec.Tokens = append(p.spec.Tokens, Token{Kind: TokenOp, Op: OpOr})
		}
		p.spec.Tokens = append(p.spec.Tokens, anyFieldClause(alt))
	}
	p.spec.Tokens = append(p.spec.Tokens, Token{Kind: TokenRParen})
	return true
}

// anyFieldClause matches v against the item's whole text, as the text
// clause does.
func anyFieldClause(v string) Token {
	return Token{Kind: TokenClause, Field: AnyField, Op: ClauseContains, Values: []string{v}}
}

func splitAlternatives(s string) []string {
	var out []string
	for _, part := range strings.Split(s, "|") {
		if part != "" {
			out = append(out, part)
		}
	}
	return out
}

// negatesStructure handles "!(" and "!any(" written as one word.
func (p *textParser) negatesStructure(rest string) bool {
	tok, ok := structuralWords[strings.ToLower(rest)]
	if !ok || tok.Kind != TokenLParen {
		return false
	}
	p.spec.Tokens = append(p.spec.Tokens, Token{Kind: TokenOp, Op: OpNot}, tok)
	return true
}

// setting reads @sort:, @group:, @mode: and @field: words.
func (p *textParser) setting(w string) bool {
	name, val, ok := strings.Cut(strings.TrimPrefix(w, "@"), ":")
	if !strings.HasPrefix(w, "@") || !ok {
		return false
	}
	switch strings.ToLower(name) {
	case "sort":
		p.spec.Sort = parseKeys(val, DirAsc)
	case "group":
		p.spec.Group = parseGroupKeys(val)
	case "mode":
		p.spec.Text.Mode = traits.MatchMode(val)
	case "field":
		p.spec.Text.Field = val
	default:
		return false
	}
	return true
}

// parseKeys reads "a,-b,+c": "-" is descending, "+" ascending, none def.
func parseKeys(s, def string) []Key {
	var out []Key
	for _, part := range splitValues(s) {
		k := Key{Field: part, Dir: def}
		if f, ok := strings.CutPrefix(part, "-"); ok {
			k = Key{Field: f, Dir: DirDesc}
		} else if f, ok := strings.CutPrefix(part, "+"); ok {
			k = Key{Field: f, Dir: DirAsc}
		}
		if k.Field != "" {
			out = append(out, k)
		}
	}
	return out
}

// parseGroupKeys reads group levels: "a,-b,+c" as parseKeys (with no
// default direction), and a level "field=v1|v2" (or "-field=v1|v2") lists
// its values. Levels are split at "," outside quotes; a level without "="
// may also be split at "|", as before.
func parseGroupKeys(s string) []Key {
	var out []Key
	for _, part := range splitOutsideQuotes(s, ',') {
		field, vals, listed := strings.Cut(part, "=")
		if !listed {
			out = append(out, parseKeys(part, "")...)
			continue
		}
		keys := parseKeys(field, "")
		if len(keys) != 1 {
			continue
		}
		k := keys[0]
		for _, v := range splitValues(vals) {
			k.Values = append(k.Values, unquote(v))
		}
		out = append(out, k)
	}
	return out
}

// splitOutsideQuotes splits s at sep where sep is outside "quotes"; quotes
// stay in the parts.
func splitOutsideQuotes(s string, sep rune) []string {
	var out []string
	var cur strings.Builder
	inQuote := false
	for _, r := range s {
		switch {
		case r == '"':
			inQuote = !inQuote
			cur.WriteRune(r)
		case r == sep && !inQuote:
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteRune(r)
		}
	}
	return append(out, cur.String())
}

// clauseOperators, longest first, with how each reads its value.
var clauseOperators = []struct {
	sym, op string
}{
	{"~~", ClauseFuzzy}, {"<=", ClauseLte}, {">=", ClauseGte}, {"!=", clauseNotIn},
	{"~", ClauseContains}, {"^", ClausePrefix}, {"<", ClauseLt}, {">", ClauseGt},
	{"=", ClauseEq}, {":", ClauseIn},
}

func (p *textParser) clause(w string) (Token, bool) {
	invert := false
	if rest, ok := strings.CutPrefix(w, "!"); ok {
		w, invert = rest, true
	}
	field, sym, op, val, ok := splitClause(w)
	if !ok || !p.knows(field) {
		return Token{}, false
	}
	if op == clauseNotIn {
		sym, op, invert = ":", ClauseIn, !invert
	}
	tok := Token{Kind: TokenClause, Field: p.fieldName(field), Op: op, Invert: invert}
	if sym == ":" {
		p.colonValue(&tok, val)
	} else {
		tok.Values = operatorValues(op, val, &tok)
	}
	return tok, true
}

func splitClause(w string) (field, sym, op, val string, ok bool) {
	end := strings.IndexFunc(w, func(r rune) bool { return !isFieldRune(r) })
	if end <= 0 {
		return "", "", "", "", false
	}
	rest := w[end:]
	for _, o := range clauseOperators {
		if v, found := strings.CutPrefix(rest, o.sym); found {
			return w[:end], o.sym, o.op, v, true
		}
	}
	return "", "", "", "", false
}

func isFieldRune(r rune) bool {
	return unicode.IsLetter(r) || unicode.IsDigit(r) || r == '_' || r == '.' || r == '-'
}

func (p *textParser) knows(field string) bool {
	if p.open {
		return true
	}
	_, ok := p.lookup(field)
	return ok
}

func (p *textParser) lookup(field string) (FieldDef, bool) {
	if fd, ok := p.fields[field]; ok {
		return fd, true
	}
	for _, fd := range p.fields {
		if strings.EqualFold(fd.Name, field) || strings.EqualFold(fd.Label, field) {
			return fd, true
		}
	}
	return FieldDef{}, false
}

func (p *textParser) fieldName(field string) string {
	if fd, ok := p.lookup(field); ok {
		return fd.Name
	}
	return field
}

// colonValue reads the value after ":": empty, all(...), a..b, a relative
// date on a time field, or a list of values.
func (p *textParser) colonValue(tok *Token, val string) {
	if rest, ok := strings.CutPrefix(val, "!"); ok && rest != "" {
		val, tok.Invert = rest, !tok.Invert
	}
	switch {
	case val == "":
		tok.Op = ClauseEmpty
		if tok.Invert {
			tok.Op, tok.Invert = ClauseNotEmpty, false
		}
	case strings.HasPrefix(strings.ToLower(val), "all(") && strings.HasSuffix(val, ")"):
		tok.Op, tok.Values = ClauseAll, splitValues(val[4:len(val)-1])
	case strings.HasPrefix(strings.ToLower(val), "any(") && strings.HasSuffix(val, ")"):
		tok.Op, tok.Values = ClauseIn, splitValues(val[4:len(val)-1])
	case strings.Contains(val, ".."):
		lo, hi, _ := strings.Cut(val, "..")
		tok.Op, tok.Values = ClauseBetween, []string{unquote(lo), unquote(hi)}
	default:
		tok.Values = splitValues(val)
		if p.isWithin(tok.Field, tok.Values) {
			tok.Op = ClauseWithin
		}
	}
	if tok.Op == ClauseIn {
		tok.Op = "" // the default operator stays implicit, as the draft writes it
	}
}

func (p *textParser) isWithin(field string, values []string) bool {
	fd, known := p.lookup(field)
	if known && fd.Type != "time" {
		return false
	}
	for _, v := range values {
		if _, ok := Window(v, time.Time{}); !ok {
			return false
		}
	}
	return len(values) > 0
}

func operatorValues(op, val string, tok *Token) []string {
	if op == ClauseContains && len(val) >= 2 && strings.HasPrefix(val, "/") && strings.HasSuffix(val, "/") {
		tok.Op = ClauseRegex
		return []string{val[1 : len(val)-1]}
	}
	return splitValues(val)
}

// withJoins inserts AND between adjacent operands, the way the draft
// writes them, so a parsed spec reads like an edited one.
func withJoins(toks []Token) []Token {
	var out []Token
	for _, tok := range toks {
		if len(out) > 0 && endsOperand(out[len(out)-1]) && startsOperand(tok) {
			out = append(out, Token{Kind: TokenOp, Op: OpAnd})
		}
		out = append(out, tok)
	}
	return out
}

func endsOperand(t Token) bool { return t.Kind == TokenClause || t.Kind == TokenRParen }

func startsOperand(t Token) bool {
	return t.Kind == TokenClause || t.Kind == TokenLParen || (t.Kind == TokenOp && t.Op == OpNot)
}

// lexText splits s into words at spaces outside quotes; "(" at a word's
// start and ")" outside a word's own parentheses are words of their own.
func lexText(s string) []string {
	var lx lexer
	for _, r := range s {
		lx.rune(r)
	}
	lx.flush()
	return lx.words
}

type lexer struct {
	words   []string
	cur     strings.Builder
	inQuote bool
	depth   int
}

func (lx *lexer) flush() {
	if lx.cur.Len() > 0 {
		lx.words = append(lx.words, lx.cur.String())
		lx.cur.Reset()
	}
	lx.depth = 0
}

func (lx *lexer) rune(r rune) {
	switch {
	case r == '"':
		lx.inQuote = !lx.inQuote
		lx.cur.WriteRune(r)
	case lx.inQuote:
		lx.cur.WriteRune(r)
	case unicode.IsSpace(r):
		lx.flush()
	case r == '(' && lx.cur.Len() == 0:
		lx.words = append(lx.words, "(")
	case r == '(':
		lx.depth++
		lx.cur.WriteRune(r)
	case r == ')' && lx.depth > 0:
		lx.depth--
		lx.cur.WriteRune(r)
	case r == ')':
		lx.flush()
		lx.words = append(lx.words, ")")
	default:
		lx.cur.WriteRune(r)
	}
}

// clauseNotIn marks the "!=" spelling of an inverted "in" clause while
// parsing; no token carries it.
const clauseNotIn = "!in"

// splitValues splits a list at "," or "|", keeping "quoted, values" whole.
func splitValues(s string) []string {
	var out []string
	var cur strings.Builder
	inQuote := false
	flush := func() {
		if v := strings.TrimSpace(cur.String()); v != "" {
			out = append(out, v)
		}
		cur.Reset()
	}
	for _, r := range s {
		switch {
		case r == '"':
			inQuote = !inQuote
		case (r == ',' || r == '|') && !inQuote:
			flush()
		default:
			cur.WriteRune(r)
		}
	}
	flush()
	return out
}

func unquote(s string) string { return strings.Trim(strings.TrimSpace(s), `"`) }
