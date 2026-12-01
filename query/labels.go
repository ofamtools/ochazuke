package query

import (
	"fmt"
	"strings"
)

// Labeler names a field's value for a chip: its label, tone and icon. An
// app implements it to show a reference by its target's title, never its
// stored id.
type Labeler interface {
	Value(field, value string) (label, tone, icon string)
}

// PlainLabels names every value as itself.
type PlainLabels struct{}

// Value returns value unchanged.
func (PlainLabels) Value(_, value string) (string, string, string) { return value, "", "" }

// OptionLabels names values by the Options of their FieldDefs (and their
// type's chips), and any other value as itself.
type OptionLabels map[string]FieldDef

// Value returns the matching option's label, tone and icon.
func (l OptionLabels) Value(field, value string) (string, string, string) {
	for _, o := range l[field].Chips() {
		if o.Value == value {
			return o.Display(), o.Tone, o.Icon
		}
	}
	return value, "", ""
}

func labelOf(l Labeler, field, value string) string {
	if l == nil {
		return value
	}
	label, _, _ := l.Value(field, value)
	return label
}

// ClauseLabel is a short readable label for a clause token: "status=todo",
// "status=any(todo, doing)", "NOT priority=P1", "priority is empty",
// "due within today".
func ClauseLabel(l Labeler, tok Token) string {
	prefix := ""
	if tok.Invert {
		prefix = "NOT "
	}
	values := make([]string, len(tok.Values))
	for i, v := range tok.Values {
		values[i] = labelOf(l, tok.Field, v)
	}
	return prefix + clauseBody(tok.Field, tok.ClauseOp(), values)
}

func clauseBody(field, op string, values []string) string {
	switch {
	case !OpTakesValues(op):
		return fmt.Sprintf("%s is %s", field, map[string]string{ClauseEmpty: "empty", ClauseNotEmpty: "set"}[op])
	case op == ClauseIn && len(values) == 1:
		return fmt.Sprintf("%s=%s", field, values[0])
	case op == ClauseIn || op == ClauseAll:
		return fmt.Sprintf("%s=%s(%s)", field, quantifierOf(op), strings.Join(values, ", "))
	}
	return fmt.Sprintf("%s %s %s", field, op, strings.Join(values, ", "))
}

func quantifierOf(op string) string {
	if op == ClauseAll {
		return "all"
	}
	return "any"
}

// TokenLabel is the label of one expression token.
func TokenLabel(l Labeler, tok Token) string {
	switch tok.Kind {
	case TokenLParen:
		return GroupQuantifier(tok.Op) + "("
	case TokenRParen:
		return ")"
	case TokenOp:
		return tok.Op
	}
	return ClauseLabel(l, tok)
}

// GroupQuantifier is the quantifier a "(" token's join stands for.
func GroupQuantifier(join string) string {
	switch join {
	case OpOr:
		return "any"
	case OpAnd:
		return "all"
	}
	return ""
}

// Summary is q's field clauses as a readable boolean expression.
func Summary(l Labeler, q Spec) string {
	parts := make([]string, 0, len(q.Tokens))
	for _, tok := range q.Tokens {
		if tok.Kind == TokenClause && !tok.Active() {
			continue
		}
		parts = append(parts, TokenLabel(l, tok))
	}
	return strings.Join(parts, " ")
}

// FilterSummary is Summary with every value named as itself.
func (q Spec) FilterSummary() string { return Summary(PlainLabels{}, q) }
