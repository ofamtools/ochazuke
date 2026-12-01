package core

import (
	"errors"
	"unicode"
	"unicode/utf8"
)

// Key aliases.
//
// An alias row is a Binding with As set and no command: its one key acts as
// the As key. It is eligible like any row (scope, mode, when, phase), and
// resolution goes:
//
//  1. A keyed row (or an unbind row) for the pressed key at the current
//     prefix wins; an alias never overrides an explicit row.
//  2. Otherwise the first eligible alias row for the key replaces it with As,
//     and resolution runs again for As from the start: the cancel key, layers,
//     prefixes and keyed rows. So an alias of esc cancels a pending prefix.
//  3. When As reaches no keyed row there (unmatched, passthrough, only a class
//     row such as typed text, or a held fallback), the alias is skipped and the
//     pressed key resolves as if the alias row did not exist. On passthrough
//     the widget gets As when the row says Widget, else the pressed key.
//  4. One hop: As is not aliased again.

// AliasRowError reports what is wrong with an alias row (As or Widget set),
// or nil. Rows without As and Widget are not alias rows and return nil.
func AliasRowError(b Binding) error {
	if b.As == "" && !b.Widget {
		return nil
	}
	switch {
	case b.As == "":
		return errors.New("widget needs as")
	case b.Command != "" || b.Layer != nil || b.Unbind:
		return errors.New("as excludes command, layer and unbind")
	case b.Class != "" || len(b.Keys) != 1:
		return errors.New("as needs exactly one key")
	case b.Keys[0] == b.As:
		return errors.New("as names the key itself")
	}
	return nil
}

// BindingActionError reports a row that does nothing (no command, layer,
// unbind or as) or a bad alias row (AliasRowError), or nil.
func BindingActionError(b Binding) error {
	if b.As == "" && !b.Widget && !b.Unbind && b.Command == "" && b.Layer == nil {
		return errors.New("needs command, layer, unbind or as")
	}
	return AliasRowError(b)
}

// Resolve applies one key to the input state (spec section 3.3), applying
// alias rows as described above. It is pure.
func (km *Keymap) Resolve(q KeyQuery) Resolution {
	res, cands, explicit := km.resolve(q)
	if explicit {
		return res
	}
	alias := firstAlias(cands, q.Key)
	if alias == nil {
		return res
	}
	tq := q
	tq.Key, tq.Text = alias.As, KeyText(alias.As)
	tres, _, _ := km.resolve(tq)
	if aliasTook(tres) {
		tres.Trace.AliasOf, tres.Trace.Alias = q.Key, &alias.Binding
		return tres
	}
	if res.Outcome == PassThrough && alias.Widget {
		res.Key, res.Text = tq.Key, tq.Text
		res.Trace.AliasOf, res.Trace.Alias = q.Key, &alias.Binding
	}
	return res
}

func firstAlias(cands []*cand, key string) *cand {
	for _, c := range cands {
		if c.As != "" && len(c.Keys) == 1 && c.Keys[0] == key {
			return c
		}
	}
	return nil
}

// aliasTook reports whether the alias target reached a keyed row (or the
// cancel key) rather than falling through to a class row, a fallback or
// nothing.
func aliasTook(r Resolution) bool {
	switch r.Outcome {
	case Cancelled, Pending:
		return true
	case Matched, PushedLayer:
		return !r.Replay && r.Trace.Match != "class"
	}
	return false
}

// KeyText is the text a key inserts: the key itself for one printable rune,
// a space for "space", and "" for named keys.
func KeyText(key string) string {
	if key == "space" {
		return " "
	}
	r, size := utf8.DecodeRuneInString(key)
	if key != "" && size == len(key) && unicode.IsPrint(r) {
		return key
	}
	return ""
}

// AliasWarning is a finding about a valid alias row that does less than it
// reads: Kind is "alias-chain" (its target is itself an alias key, and only
// one hop is taken) or "alias-shadowed" (an explicit row of the same key
// covers every scope, mode and guard the alias has, so it never fires).
// Other is the index of the related row.
type AliasWarning struct {
	Index   int
	Kind    string
	Other   int
	Message string
}

// AliasWarnings lists the alias-chain and alias-shadowed findings of rows.
func AliasWarnings(rows []Binding) []AliasWarning {
	var out []AliasWarning
	for i, a := range rows {
		if a.As == "" || len(a.Keys) != 1 {
			continue
		}
		for j, b := range rows {
			if w, ok := aliasWarning(i, a, j, b); ok {
				out = append(out, w)
			}
		}
	}
	return out
}

func aliasWarning(i int, a Binding, j int, b Binding) (AliasWarning, bool) {
	if i == j || len(b.Keys) != 1 || !aliasOverlap(a, b) {
		return AliasWarning{}, false
	}
	switch {
	case b.As != "" && b.Keys[0] == a.As:
		return AliasWarning{i, "alias-chain", j, "alias target " + a.As + " is itself an alias (one hop only)"}, true
	case b.As == "" && !b.Unbind && b.Keys[0] == a.Keys[0] && covers(b, a):
		return AliasWarning{i, "alias-shadowed", j, "explicit row for " + a.Keys[0] + " always wins over this alias"}, true
	}
	return AliasWarning{}, false
}

func aliasOverlap(a, b Binding) bool {
	return (a.Scope == b.Scope || a.Scope == "" || b.Scope == "") && (a.Mode == b.Mode || a.Mode == "" || b.Mode == "")
}

// covers reports whether row b is eligible wherever row a is.
func covers(b, a Binding) bool {
	return (b.Scope == "" || b.Scope == a.Scope) && (b.Mode == "" || b.Mode == a.Mode) && (b.When == "" || b.When == a.When)
}
