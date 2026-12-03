package traits

import (
	"maps"
	"slices"
	"sort"
	"strings"
	"sync"

	"ofam.dev/ochazuke/core"
)

// Navigable is the one handler contract for motion commands. Every content
// widget implements it for the commands of the traits its node declares
// (trait.nav, trait.scroll, trait.motion), doing the arithmetic through
// ViewportStep, ScrollStep and MotionStep. HandleMotion reports whether cmd
// was handled; a handled motion at an edge changes nothing and the widget's
// facts (atTop, atBottom, atFirstBlock, atLastBlock) say so.
//
// A widget's HandleCommand routes these commands through HandleMotion, so a
// host can call either and get the same result.
type Navigable interface {
	HandleMotion(cmd core.Command) bool
}

// TargetRegistry maps node IDs to live Navigable targets, so a host sends a
// motion to the focused target without naming component types. Same shape as
// FilterRegistry.
type TargetRegistry struct {
	items map[string]Navigable
}

// NewTargetRegistry returns an empty TargetRegistry.
func NewTargetRegistry() *TargetRegistry {
	return &TargetRegistry{items: map[string]Navigable{}}
}

// Register binds id to t. Passing nil unregisters id.
func (r *TargetRegistry) Register(id string, t Navigable) {
	if r == nil || id == "" {
		return
	}
	if t == nil {
		delete(r.items, id)
		return
	}
	if r.items == nil {
		r.items = map[string]Navigable{}
	}
	r.items[id] = t
}

// Unregister removes id from the registry.
func (r *TargetRegistry) Unregister(id string) {
	if r == nil || id == "" {
		return
	}
	delete(r.items, id)
}

// Reset clears every registered target (e.g. before a view rebuild).
func (r *TargetRegistry) Reset() {
	if r == nil {
		return
	}
	clear(r.items)
}

// Get returns the target registered under id, or nil.
func (r *TargetRegistry) Get(id string) Navigable {
	if r == nil || id == "" {
		return nil
	}
	return r.items[id]
}

// IDs returns the registered IDs in sorted order.
func (r *TargetRegistry) IDs() []string {
	if r == nil {
		return nil
	}
	ids := slices.Collect(maps.Keys(r.items))
	sort.Strings(ids)
	return ids
}

// Each calls fn for every registered target in ID order.
func (r *TargetRegistry) Each(fn func(id string, t Navigable)) {
	for _, id := range r.IDs() {
		fn(id, r.items[id])
	}
}

// Dispatch offers cmd to the targets registered under ids, in order (pass
// the focused node's ID first, then its ancestors', as ui.TargetPath does),
// and returns the ID of the first target that handled it.
func (r *TargetRegistry) Dispatch(ids []string, cmd core.Command) (id string, handled bool) {
	for _, id := range ids {
		if t := r.Get(id); t != nil && t.HandleMotion(cmd) {
			return id, true
		}
	}
	return "", false
}

// traitCommands is every trait's distinct row commands, in file order, read
// once from the embedded bindings.json.
var traitCommands = sync.OnceValue(func() map[string][]string {
	out := map[string][]string{}
	for name, rows := range TraitBindingRows() {
		for _, b := range rows {
			if b.Command != "" && !slices.Contains(out[name], b.Command) {
				out[name] = append(out[name], b.Command)
			}
		}
	}
	return out
})

// TraitCommands returns the distinct commands the named trait's default rows
// (bindings.json) run, in file order, or nil for an unknown trait.
func TraitCommands(traitName string) []string {
	return slices.Clone(traitCommands()[strings.TrimPrefix(traitName, "trait.")])
}

// TraitsHandle reports whether one of the named traits' default rows runs
// command.
func TraitsHandle(traitNames []string, command string) bool {
	all := traitCommands()
	for _, t := range traitNames {
		if slices.Contains(all[strings.TrimPrefix(t, "trait.")], command) {
			return true
		}
	}
	return false
}
