package query

import "slices"

// Draft is a query being edited: the spec and the editing state its next
// key reads. It is a pure value object; every transition is a method, and
// a UI only asks it what to show.
type Draft struct {
	Mode          string // ModeFilter | ModeGroup | ModeSort
	SelectedField string // the field whose values Filter mode offers
	Query         Spec
	QuantAll      bool   // the next clause matches all its values, not any
	InvertNext    bool   // the next clause is negated
	PendingOp     string // the join of the next operand: AND or OR
	NextOp        string // the clause operator of the next clause ("" = the field type's default)
}

// NewDraft starts a draft of q in mode, selecting the first field of fields
// that offers chips (or the first field).
func NewDraft(mode string, q Spec, fields []FieldDef) Draft {
	d := Draft{Query: q.Clone(), PendingOp: OpAnd}
	for _, fd := range fields {
		if len(fd.Chips()) > 0 {
			d.SelectedField = fd.Name
			break
		}
	}
	if d.SelectedField == "" && len(fields) > 0 {
		d.SelectedField = fields[0].Name
	}
	d.SetMode(mode)
	return d
}

// SetMode switches the part being edited. An unknown mode is Filter.
func (d *Draft) SetMode(mode string) {
	switch mode {
	case ModeGroup, ModeSort:
		d.Mode = mode
	default:
		d.Mode = ModeFilter
	}
}

// ShowsField reports whether the current mode offers fd: Group mode only
// groupable fields, Sort mode sortable fields and the group fields (whose
// direction orders the groups).
func (d Draft) ShowsField(fd FieldDef) bool {
	switch d.Mode {
	case ModeGroup:
		return fd.CanGroup()
	case ModeSort:
		return fd.CanSort() || d.Query.GroupIndex(fd.Name) > 0
	}
	return true
}

// FieldActive reports whether fd is what the current mode has chosen.
func (d Draft) FieldActive(fd FieldDef) bool {
	switch d.Mode {
	case ModeGroup:
		return d.Query.GroupIndex(fd.Name) > 0
	case ModeSort:
		return d.Query.SortIndex(fd.Name) > 0 || d.groupDir(fd.Name) != ""
	}
	return fd.Name == d.SelectedField
}

// ShowsValues reports whether the draft offers values: only Filter mode,
// with a field selected.
func (d Draft) ShowsValues() bool { return d.Mode == ModeFilter && d.SelectedField != "" }

// SelectField picks field the way the current mode means: Filter selects
// it for its values; Group adds it as the next level, or removes it; Sort
// cycles a group field's direction (ordering the groups), else cycles the
// field's sort key asc, desc, off, appending a new key last.
func (d *Draft) SelectField(field string) {
	switch {
	case d.Mode == ModeGroup:
		d.toggleGroup(field)
	case d.Mode == ModeSort && d.Query.GroupIndex(field) > 0:
		i := d.Query.GroupIndex(field) - 1
		d.Query.Group[i].Dir = nextDir(d.Query.Group[i].Dir)
	case d.Mode == ModeSort:
		d.cycleSort(field)
	default:
		d.SelectedField = field
	}
}

func (d *Draft) cycleSort(field string) {
	i := d.Query.SortIndex(field) - 1
	if i < 0 {
		d.Query.Sort = append(d.Query.Sort, Key{Field: field, Dir: DirAsc})
		return
	}
	if dir := nextDir(d.Query.Sort[i].Dir); dir != "" {
		d.Query.Sort[i].Dir = dir
		return
	}
	d.Query.Sort = slices.Delete(slices.Clone(d.Query.Sort), i, i+1)
}

// nextDir cycles off -> asc -> desc -> off.
func nextDir(dir string) string {
	switch dir {
	case "":
		return DirAsc
	case DirAsc:
		return DirDesc
	}
	return ""
}

func (d *Draft) toggleGroup(field string) {
	if i := d.Query.GroupIndex(field) - 1; i >= 0 {
		d.Query.Group = slices.Delete(slices.Clone(d.Query.Group), i, i+1)
		return
	}
	d.Query.Group = append(d.Query.Group, Key{Field: field})
}

func (d Draft) groupDir(field string) string {
	if i := d.Query.GroupIndex(field) - 1; i >= 0 {
		return d.Query.Group[i].Dir
	}
	return ""
}

// SetText sets the text clause (what the "/" line edits).
func (d *Draft) SetText(text TextClause) { d.Query.Text = text }

// ActiveValues are the values the filter's clauses on field hold.
func (d Draft) ActiveValues(field string) map[string]bool {
	out := map[string]bool{}
	for _, tok := range d.Query.Tokens {
		if tok.Kind == TokenClause && tok.Field == field {
			for _, v := range tok.Values {
				out[v] = true
			}
		}
	}
	return out
}

// ToggleValue toggles value of the selected field: off when a clause holds
// it, into the trailing clause on the field (any(A, C, E)), or as a new
// clause joined by the pending operator.
func (d *Draft) ToggleValue(value string) {
	field := d.SelectedField
	if field == "" || value == "" {
		return
	}
	if d.removeValue(field, value) {
		return
	}
	if tok := d.trailingClause(); tok != nil && tok.Field == field && !d.InvertNext && tok.Op == d.NextOp {
		tok.Values = append(tok.Values, value)
		return
	}
	d.appendOperand(Token{Kind: TokenClause, Field: field, Values: []string{value}, All: d.QuantAll, Invert: d.InvertNext, Op: d.NextOp})
	d.InvertNext = false
}

// AddClause appends a clause on the selected field with op and values (an
// op such as empty or notEmpty takes none), joined by the pending
// operator, negated when InvertNext is set.
func (d *Draft) AddClause(op string, values ...string) {
	if d.SelectedField == "" {
		return
	}
	d.appendOperand(Token{Kind: TokenClause, Field: d.SelectedField, Values: slices.Clone(values), Invert: d.InvertNext, Op: op})
	d.InvertNext = false
}

// SetClauseOp sets the operator of the next clause ("" = the default).
func (d *Draft) SetClauseOp(op string) { d.NextOp = op }

func (d *Draft) removeValue(field, value string) bool {
	for i := range d.Query.Tokens {
		tok := &d.Query.Tokens[i]
		if tok.Kind != TokenClause || tok.Field != field {
			continue
		}
		if j := slices.Index(tok.Values, value); j >= 0 {
			tok.Values = slices.Delete(slices.Clone(tok.Values), j, j+1)
			if len(tok.Values) == 0 {
				d.Query.Tokens = slices.Delete(d.Query.Tokens, i, i+1)
				d.normalize()
			}
			return true
		}
	}
	return false
}

// CanCombine reports whether AND / OR mean anything yet: there is a clause
// to combine with.
func (d Draft) CanCombine() bool {
	return slices.ContainsFunc(d.Query.Tokens, func(t Token) bool { return t.Kind == TokenClause })
}

// SetOperator makes op (AND or OR) the join of the next operand, replacing
// a trailing operator. It does nothing while there is nothing to combine.
func (d *Draft) SetOperator(op string) {
	if !d.CanCombine() || (op != OpAnd && op != OpOr) {
		return
	}
	d.PendingOp = op
	last := d.last()
	switch {
	case last == nil:
	case isBinaryOp(*last):
		last.Op = op
	case last.Kind == TokenClause || last.Kind == TokenRParen:
		d.Query.Tokens = append(d.Query.Tokens, Token{Kind: TokenOp, Op: op})
	}
}

// ToggleInvert negates (or stops negating) the next clause.
func (d *Draft) ToggleInvert() { d.InvertNext = !d.InvertNext }

// SetQuantifier picks any or all: for a group just opened, how its members
// join (any( is OR, all( is AND); otherwise for the next clause's values,
// and for the trailing clause on the selected field.
func (d *Draft) SetQuantifier(all bool) {
	if last := d.last(); last != nil && last.Kind == TokenLParen {
		last.Op = OpOr
		if all {
			last.Op = OpAnd
		}
		return
	}
	d.QuantAll = all
	if tok := d.trailingClause(); tok != nil && tok.Field == d.SelectedField {
		tok.All = all
	}
}

// OpenParens counts the groups opened and not yet closed.
func (d Draft) OpenParens() int {
	n := 0
	for _, tok := range d.Query.Tokens {
		switch tok.Kind {
		case TokenLParen:
			n++
		case TokenRParen:
			n = max(0, n-1)
		}
	}
	return n
}

// CanCloseParen reports whether a group is open to close.
func (d Draft) CanCloseParen() bool { return d.OpenParens() > 0 }

// OpenParen opens a group, joined to what precedes it by the pending
// operator.
func (d *Draft) OpenParen() { d.appendOperand(Token{Kind: TokenLParen}) }

// CloseParen closes the innermost open group; an empty group is dropped.
func (d *Draft) CloseParen() {
	if !d.CanCloseParen() {
		return
	}
	for last := d.last(); last != nil && isBinaryOp(*last); last = d.last() {
		d.Query.Tokens = d.Query.Tokens[:len(d.Query.Tokens)-1]
	}
	if last := d.last(); last != nil && last.Kind == TokenLParen {
		d.Query.Tokens = d.Query.Tokens[:len(d.Query.Tokens)-1]
		return
	}
	d.Query.Tokens = append(d.Query.Tokens, Token{Kind: TokenRParen})
}

// ClearFilter drops every clause, operator and group, and the text clause.
func (d *Draft) ClearFilter() {
	d.Query.Tokens = nil
	d.Query.Text = TextClause{}
	d.InvertNext = false
}

// ClearGroup stops grouping.
func (d *Draft) ClearGroup() { d.Query.Group = nil }

// ClearSort drops every sort key and the groups' directions.
func (d *Draft) ClearSort() {
	d.Query.Sort = nil
	for i := range d.Query.Group {
		d.Query.Group[i].Dir = ""
	}
}

// RemoveClause removes the i-th clause (from 0) and whatever it leaves
// dangling.
func (d *Draft) RemoveClause(i int) {
	seen := 0
	for at, tok := range d.Query.Tokens {
		if tok.Kind != TokenClause {
			continue
		}
		if seen == i {
			d.Query.Tokens = slices.Delete(d.Query.Tokens, at, at+1)
			d.normalize()
			return
		}
		seen++
	}
}

// InvertClause negates (or stops negating) the i-th clause (from 0).
func (d *Draft) InvertClause(i int) {
	seen := 0
	for at, tok := range d.Query.Tokens {
		if tok.Kind != TokenClause {
			continue
		}
		if seen == i {
			d.Query.Tokens[at].Invert = !tok.Invert
			return
		}
		seen++
	}
}

// Reset clears filter, group and sort and the editing state, keeping the
// mode and selected field.
func (d *Draft) Reset() {
	d.Query = Spec{}
	d.QuantAll, d.InvertNext = false, false
	d.PendingOp, d.NextOp = OpAnd, ""
}

// Compile compiles the drafted query: the same predicate the preview, an
// applied component and a replayed preset ask.
func (d Draft) Compile(fields []FieldDef) Compiled { return Compile(d.Query, fields) }

func (d *Draft) last() *Token {
	if len(d.Query.Tokens) == 0 {
		return nil
	}
	return &d.Query.Tokens[len(d.Query.Tokens)-1]
}

func (d *Draft) trailingClause() *Token {
	if last := d.last(); last != nil && last.Kind == TokenClause {
		return last
	}
	return nil
}

// join is the operator the next operand is joined by: the innermost open
// group's quantifier, else the pending operator.
func (d Draft) join() string {
	depth, joins := 0, []string{}
	for _, tok := range d.Query.Tokens {
		switch tok.Kind {
		case TokenLParen:
			joins = append(joins[:depth], tok.Op)
			depth++
		case TokenRParen:
			depth = max(0, depth-1)
		}
	}
	if depth > 0 && joins[depth-1] != "" {
		return joins[depth-1]
	}
	if d.PendingOp == OpOr {
		return OpOr
	}
	return OpAnd
}

// appendOperand appends tok, joined by an operator when it follows one.
func (d *Draft) appendOperand(tok Token) {
	if last := d.last(); last != nil && (last.Kind == TokenClause || last.Kind == TokenRParen) {
		d.Query.Tokens = append(d.Query.Tokens, Token{Kind: TokenOp, Op: d.join()})
	}
	d.Query.Tokens = append(d.Query.Tokens, tok)
}

func isBinaryOp(tok Token) bool {
	return tok.Kind == TokenOp && (tok.Op == OpAnd || tok.Op == OpOr)
}

// normalize drops what a removal leaves dangling: operators with no
// operand on one side, and empty groups.
func (d *Draft) normalize() {
	for changed := true; changed; {
		changed = false
		toks := d.Query.Tokens
		for i := range toks {
			if d.dangling(i) {
				d.Query.Tokens = slices.Delete(toks, i, i+1)
				changed = true
				break
			}
			if toks[i].Kind == TokenLParen && i+1 < len(toks) && toks[i+1].Kind == TokenRParen {
				d.Query.Tokens = slices.Delete(toks, i, i+2)
				changed = true
				break
			}
		}
	}
}

// dangling reports whether token i is an operator missing an operand.
func (d Draft) dangling(i int) bool {
	toks := d.Query.Tokens
	tok := toks[i]
	if tok.Kind != TokenOp {
		return false
	}
	next := i + 1
	if next == len(toks) || toks[next].Kind == TokenRParen || isBinaryOp(toks[next]) {
		return true
	}
	if !isBinaryOp(tok) {
		return false
	}
	return i == 0 || toks[i-1].Kind == TokenLParen || toks[i-1].Kind == TokenOp
}
