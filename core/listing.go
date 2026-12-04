package core

import "strings"

// Listed is one binding row that applies under a query, as Listing returns it.
type Listed struct {
	Binding Binding `json:"binding"`
	// Level is the position in KeyQuery.Chain of the level that holds the
	// row: 0 is the innermost frame, len(Chain) the any-scope level (rows
	// with an empty Scope).
	Level int `json:"level"`
	// Capture is true for a row collected in the capture pass.
	Capture bool `json:"capture,omitempty"`
	// Over is the index in the listing of the row that takes this row's
	// keys first (the same sequence, the same class, or for an alias row any
	// keyed row on its key), or -1 when a key press can reach this row.
	Over int `json:"over"`
}

// Listing returns every row that applies under q, in the order Resolve tries
// them: the active modes of q (or of its pushed layer), the capture pass and
// then the bubble pass over q.Chain, guards evaluated per level and rows
// excluded by the layer's tags left out. It is the same candidate list a key
// press resolves against, for every key at once, so a caller (the bindings
// help) orders and marks rows by the resolver's own rule. Unbind rows are
// listed too: they take keys from the rows after them.
func (km *Keymap) Listing(q KeyQuery) []Listed {
	modes, exclude := km.activeModes(q.Mode, q.Input.Layer)
	pass := q.Input.Layer == nil && len(modes) > 0 && km.modes[modes[0]].Passthrough
	q.Key, q.Text = "", ""
	cands := km.collect(q, modes, exclude, pass, &KeyTrace{})
	out := make([]Listed, len(cands))
	first := map[string]int{}
	for i, c := range cands {
		out[i] = Listed{Binding: c.Binding, Level: c.index, Capture: c.capture, Over: -1}
		id := takeID(c.Binding)
		if id == "" {
			continue
		}
		if j, ok := first[id]; ok {
			out[i].Over = j
		} else {
			first[id] = i
		}
	}
	markAliases(out)
	return out
}

// takeID names what a row takes from the rows after it: its key sequence,
// its class, or for an alias row its key. "" for a row that takes nothing.
func takeID(b Binding) string {
	switch {
	case b.As != "" && len(b.Keys) == 1:
		return "alias\x00" + b.Keys[0]
	case len(b.Keys) > 0:
		return "keys\x00" + strings.Join(b.Keys, "\x00")
	case b.Class != "":
		return "class\x00" + b.Class
	}
	return ""
}

// markAliases points each alias row at the first keyed row on its key: an
// alias applies only when no keyed row claims the key (keyalias.go).
func markAliases(out []Listed) {
	firstKey := map[string]int{}
	for i, l := range out {
		if l.Binding.As == "" && len(l.Binding.Keys) > 0 {
			if _, ok := firstKey[l.Binding.Keys[0]]; !ok {
				firstKey[l.Binding.Keys[0]] = i
			}
		}
	}
	for i := range out {
		b := out[i].Binding
		if b.As == "" || len(b.Keys) != 1 || out[i].Over >= 0 {
			continue
		}
		if j, ok := firstKey[b.Keys[0]]; ok {
			out[i].Over = j
		}
	}
}

// ModeLabel returns the mode's Label, or its name when it has none.
func (km *Keymap) ModeLabel(name string) string {
	if m, ok := km.modes[name]; ok && m.Label != "" {
		return m.Label
	}
	return name
}
