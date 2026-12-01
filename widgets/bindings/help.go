package bindings

import (
	"reflect"
	"slices"
	"unicode"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/table"
)

// HelpView renders the live help table for a host's ? action. Pass the query
// from before opening help so the caller's mode, frames, facts, modal, layer,
// and pending prefix participate in resolution. Every binding that resolves is
// listed; only Unbind rows, which bind nothing, have no row.
func (m *Model) HelpView(id string, q core.KeyQuery) ui.ViewNode {
	var rows []table.Row
	seen := map[*core.Binding]bool{}
	var samples []string
	for i, b := range m.current {
		if b.Unbind {
			continue
		}
		if b.As != "" {
			if aliasApplies(m.km, q, b) {
				rows = append(rows, m.rows[i])
			}
			continue
		}
		hit := m.helpHit(q, b, &samples)
		if hit != nil && !seen[hit] && reflect.DeepEqual(hit, &b) {
			seen[hit] = true
			rows = append(rows, m.rows[i])
		}
	}
	return table.New(columns(), rows).View(id)
}

// helpHit returns the binding that wins b's keys under q (for a class row,
// the first sample key of the class that b wins), or nil.
func (m *Model) helpHit(q core.KeyQuery, b core.Binding, samples *[]string) *core.Binding {
	if b.Class == "" {
		return winner(m.km, q, b.Keys)
	}
	if len(q.Input.Prefix) > 0 {
		return nil
	}
	if *samples == nil {
		*samples = classSamples(m.current)
	}
	for _, key := range *samples {
		if !core.ClassMatches(b.Class, key) {
			continue
		}
		if found := winner(m.km, q, []string{key}); reflect.DeepEqual(found, &b) {
			return found
		}
	}
	return nil
}

// aliasApplies reports whether alias row b is the alias that resolves its
// key under q (an explicit row or another alias row did not win, and the
// target does something here).
func aliasApplies(km *core.Keymap, q core.KeyQuery, b core.Binding) bool {
	if len(b.Keys) != 1 {
		return false
	}
	q.Key, q.Text = b.Keys[0], core.KeyText(b.Keys[0])
	res := km.Resolve(q)
	return res.Trace.AliasOf != "" && reflect.DeepEqual(res.Trace.Alias, &b)
}

// Exact first strokes may mask a class. For the remaining keys, resolution
// depends only on class membership. Include the finite digit and paste sets,
// and one unoccupied representative of each open-ended class intersection.
func classSamples(bindings []core.Binding) []string {
	used := map[string]bool{}
	var keys []string
	for _, b := range bindings {
		if len(b.Keys) > 0 && !used[b.Keys[0]] {
			keys = append(keys, b.Keys[0])
			used[b.Keys[0]] = true
		}
	}
	keys = append(keys, "paste", "space")
	for _, r := range "0123456789" {
		keys = append(keys, string(r))
	}
	for _, predicate := range []func(rune) bool{unicode.IsLetter, func(r rune) bool { return unicode.IsPrint(r) && !unicode.IsLetter(r) && (r < '0' || r > '9') }} {
		for r := rune('!'); r <= unicode.MaxRune; r++ {
			if predicate(r) && !used[string(r)] {
				keys = append(keys, string(r))
				break
			}
		}
	}
	other := "f1"
	for slices.Contains(keys, other) {
		other += "-other"
	}
	return append(keys, other)
}
