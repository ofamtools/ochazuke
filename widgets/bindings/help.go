package bindings

import (
	"slices"
	"unicode"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
)

// HelpView renders the live help for a host's ? action as the help outline
// (NewHelp) with the default labels and options. Pass the query from before
// opening help so the caller's mode, frames, facts, modal, layer, and pending
// prefix participate. Every row that applies is listed, the ones a more
// specific row overrides marked; only Unbind rows, which bind nothing, have
// no row.
func (m *Model) HelpView(id string, q core.KeyQuery) ui.ViewNode {
	return NewHelp(m.km, []HelpSource{{Query: q}}, DefaultHelpLabels(), DefaultHelpOptions()).View(id)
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
