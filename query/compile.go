package query

import (
	"strings"
	"time"

	"ofam.dev/ochazuke/traits"
)

// Compiled is a Spec parsed once against its fields: the one predicate,
// ordering and grouping a preview, an applied component, a replayed preset,
// the CLI and MCP all ask, so they agree on what matches.
//
// Precedence is NOT > AND > OR, and parentheses group. Compiling never
// fails, because a spec is edited one token at a time: a clause that cannot
// narrow is ignored, an operator with a missing operand is dropped, two
// operands with no operator between them are joined by AND, an unclosed "("
// is closed at the end, and a ")" that closes nothing is skipped.
type Compiled struct {
	spec    Spec
	fields  map[string]FieldDef
	order   []string // declared field names, for the text clause
	match   predicate
	textErr string
}

// Compile compiles spec against fields at the current time (for "within").
func Compile(spec Spec, fields []FieldDef) Compiled { return CompileAt(spec, fields, time.Now()) }

// CompileAt compiles spec against fields, reading relative dates at now.
func CompileAt(spec Spec, fields []FieldDef, now time.Time) Compiled {
	c := Compiled{spec: spec.Clone(), fields: Fields(fields)}
	for _, fd := range fields {
		c.order = append(c.order, fd.Name)
	}
	p := exprParser{fields: c.fields, now: now}
	for _, tok := range spec.Tokens {
		if tok.Kind != TokenClause || tok.Active() {
			p.toks = append(p.toks, tok)
		}
	}
	c.match = allOf(c.textPredicate(), p.expression())
	return c
}

// textPredicate compiles the text clause: every term must match the item's
// AnyField text, or (when that is empty) some field's text.
func (c *Compiled) textPredicate() predicate {
	text := c.spec.Text
	if strings.TrimSpace(text.Query) == "" {
		return nil
	}
	mm, errMsg := traits.CompileMultiTerm(text.Query, text.Mode, traits.FilterConfig{})
	c.textErr = errMsg
	if text.Field != "" {
		return func(get Getter) bool { return mm.MatchAny(get(text.Field).Texts...) }
	}
	return func(get Getter) bool { return mm.MatchAny(c.itemTexts(get)...) }
}

func (c Compiled) itemTexts(get Getter) []string {
	if all := get(AnyField); !all.IsEmpty() {
		return all.Texts
	}
	var out []string
	for _, name := range c.order {
		out = append(out, get(name).Texts...)
	}
	return out
}

// Spec returns the query this was compiled from.
func (c Compiled) Spec() Spec { return c.spec.Clone() }

// TextError is the text clause's compile error (an invalid regex), or "".
func (c Compiled) TextError() string { return c.textErr }

// HasFilter reports whether the compiled filter can exclude an item.
func (c Compiled) HasFilter() bool { return c.match != nil }

// Match reports whether the item passes the filter. It parses nothing.
func (c Compiled) Match(get Getter) bool { return c.match == nil || c.match(get) }

// Filter returns the indexes of p's items that match, in order.
func (c Compiled) Filter(p FieldProvider) []int {
	out := make([]int, 0, p.QueryLen())
	for i := range p.QueryLen() {
		if c.Match(p.QueryItem(i)) {
			out = append(out, i)
		}
	}
	return out
}

// exprParser is a recursive-descent parser over filter tokens. Every parse
// step returns nil for "no operand here", which its caller skips.
type exprParser struct {
	toks   []Token
	pos    int
	fields map[string]FieldDef
	now    time.Time
}

func (p *exprParser) peek() (Token, bool) {
	if p.pos >= len(p.toks) {
		return Token{}, false
	}
	return p.toks[p.pos], true
}

func (p *exprParser) atOp(op string) bool {
	tok, ok := p.peek()
	return ok && tok.Kind == TokenOp && strings.EqualFold(strings.TrimSpace(tok.Op), op)
}

// startsOperand reports whether the next token can begin an operand, which
// is what makes two adjacent operands an implicit AND.
func (p *exprParser) startsOperand() bool {
	tok, ok := p.peek()
	return ok && (tok.Kind == TokenClause || tok.Kind == TokenLParen || p.atOp(OpNot))
}

// expression parses the whole token list. A ")" that closes nothing is
// skipped, and what follows it is joined by AND.
func (p *exprParser) expression() predicate {
	var out predicate
	for p.pos < len(p.toks) {
		before := p.pos
		out = allOf(out, p.or())
		if p.pos == before {
			p.pos++
		}
	}
	return out
}

func (p *exprParser) or() predicate {
	left := p.and()
	for p.atOp(OpOr) {
		p.pos++
		left = anyOf(left, p.and())
	}
	return left
}

func (p *exprParser) and() predicate {
	left := p.not()
	for {
		switch {
		case p.atOp(OpAnd):
			p.pos++
		case !p.startsOperand():
			return left
		}
		left = allOf(left, p.not())
	}
}

func (p *exprParser) not() predicate {
	negate := false
	for p.atOp(OpNot) {
		p.pos++
		negate = !negate
	}
	operand := p.atom()
	if !negate || operand == nil {
		return operand
	}
	return func(get Getter) bool { return !operand(get) }
}

func (p *exprParser) atom() predicate {
	tok, ok := p.peek()
	if !ok {
		return nil
	}
	switch tok.Kind {
	case TokenClause:
		p.pos++
		return clausePredicate(tok, p.fields[tok.Field], p.now)
	case TokenLParen:
		p.pos++
		inner := p.or()
		if next, ok := p.peek(); ok && next.Kind == TokenRParen {
			p.pos++
		}
		return inner
	case TokenOp:
		if !p.atOp(OpAnd) && !p.atOp(OpOr) {
			p.pos++ // an operator nobody knows: skip it
			return p.atom()
		}
	}
	return nil // ")" or a binary operator: no operand here
}

// allOf is left AND right; a missing side leaves the other.
func allOf(left, right predicate) predicate {
	if left == nil {
		return right
	}
	if right == nil {
		return left
	}
	return func(get Getter) bool { return left(get) && right(get) }
}

// anyOf is left OR right; a missing side leaves the other.
func anyOf(left, right predicate) predicate {
	if left == nil {
		return right
	}
	if right == nil {
		return left
	}
	return func(get Getter) bool { return left(get) || right(get) }
}
