package traits

import (
	_ "embed"
	"encoding/json"
	"slices"
	"sort"
	"strings"

	"ofam.dev/ochazuke/core"
)

// Canonical trait names declared on ui.ViewNode.Traits.
const (
	TraitScroll  = "scroll"
	TraitNav     = "nav"
	TraitMotion  = "motion"
	TraitFilter  = "filter"
	TraitFold    = "fold"
	TraitSelect  = "select"
	TraitSpill   = "spill"
	TraitDismiss = "dismiss"
	TraitSearch  = "search"
	TraitNested  = "nested"
)

// TraitScope returns the canonical scope name for a trait ("trait.<name>").
// It is idempotent if name already carries the "trait." prefix, and returns ""
// when name is empty.
func TraitScope(name string) string {
	if name == "" {
		return ""
	}
	if strings.HasPrefix(name, "trait.") {
		return name
	}
	return "trait." + name
}

//go:embed bindings.json
var traitBindingsJSON []byte

// TraitBindingRows returns the default rows of every trait, keyed by trait
// name, as loaded from the embedded bindings.json. Rows carry no scope; a
// row with no mode applies in whatever mode it is installed for. The result
// is a fresh copy each call.
func TraitBindingRows() map[string][]core.Binding {
	rows, err := ParseTraitBindingRows(traitBindingsJSON)
	if err != nil {
		panic("traits: embedded bindings.json: " + err.Error())
	}
	return rows
}

// ParseTraitBindingRows parses trait rows in the bindings.json shape
// ({"<trait>": [binding, ...]}), so an app can load its own trait rows
// through the same reader as the library's.
func ParseTraitBindingRows(data []byte) (map[string][]core.Binding, error) {
	var rows map[string][]core.Binding
	if err := json.Unmarshal(data, &rows); err != nil {
		return nil, err
	}
	return rows, nil
}

// DefaultTraitBindings returns the default rows for the named trait in
// mode, scoped to TraitScope(traitName). A row with no mode is given mode;
// a row that names a mode (a query-line row) is returned only when it names
// this one. Unknown trait names return nil.
func DefaultTraitBindings(mode, traitName string) []core.Binding {
	name := strings.TrimPrefix(traitName, "trait.")
	rows, ok := TraitBindingRows()[name]
	if !ok || name == "" {
		return nil
	}
	return scopeTraitRows(rows, TraitScope(name), mode)
}

// AllTraitBindings returns every trait's rows, scoped to their trait, with
// rows that name no mode installed in defaultMode. Traits come in name
// order, rows in file order.
func AllTraitBindings(defaultMode string) []core.Binding {
	rows := TraitBindingRows()
	names := make([]string, 0, len(rows))
	for name := range rows {
		names = append(names, name)
	}
	sort.Strings(names)
	var out []core.Binding
	for _, name := range names {
		for _, b := range rows[name] {
			b.Scope = TraitScope(name)
			if b.Mode == "" {
				b.Mode = defaultMode
			}
			out = append(out, b)
		}
	}
	return out
}

func scopeTraitRows(rows []core.Binding, scope, mode string) []core.Binding {
	out := make([]core.Binding, 0, len(rows))
	for _, b := range rows {
		if b.Mode != "" && b.Mode != mode {
			continue
		}
		b.Scope, b.Mode = scope, mode
		b.Keys = slices.Clone(b.Keys)
		out = append(out, b)
	}
	return out
}
