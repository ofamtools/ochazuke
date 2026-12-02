package modal

import (
	"slices"
	"strconv"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/picker"
)

// Ref picker command IDs (see BindingRows for their default keys).
const (
	CmdRefRemove = "refpicker.remove" // drop the focused record from the field
	CmdRefClear  = "refpicker.clear"  // drop every record from the field
)

// Ref change operations reported to RefPickerOptions.OnChange.
const (
	RefOpSet    = "set"    // a single ref field now points at Ref
	RefOpAdd    = "add"    // Ref joined a many-valued field
	RefOpRemove = "remove" // Ref left the field
	RefOpClear  = "clear"  // the field is empty
)

// RefPickerScope is the scope of both ref picker levels; binding rows for
// the ref picker name it and guard on facts.refLevel ("kind" or "record").
const RefPickerScope = "refpicker"

// RefKindChoice is one kind offered at the ref picker's first level.
type RefKindChoice struct {
	Kind     string
	Title    string // shown instead of Kind when set
	Subtitle string
	Count    int // records of the kind, shown when > 0
}

// RefResolver supplies a ref picker's data. The app implements it over its
// own store; the picker holds no store access and no app logic.
type RefResolver interface {
	// RefKindChoices returns the kinds to offer. allowed is the field's
	// allowed kinds; empty means any kind.
	RefKindChoices(allowed []string) []RefKindChoice
	// RefItems returns the records of kind as picker items with their
	// titles. An item's Ref names the record; when nil the ref is
	// {kind, item.ID}.
	RefItems(kind string) []picker.Item
}

// RefTitler is an optional RefResolver method: the title of a ref the
// picker has not loaded yet (a current value of another kind), for its chip.
type RefTitler interface {
	RefTitle(r core.Ref) string
}

// RefResolverFuncs adapts two functions to RefResolver.
type RefResolverFuncs struct {
	Kinds func(allowed []string) []RefKindChoice
	Items func(kind string) []picker.Item
}

// RefKindChoices calls Kinds.
func (f RefResolverFuncs) RefKindChoices(allowed []string) []RefKindChoice {
	if f.Kinds == nil {
		return nil
	}
	return f.Kinds(allowed)
}

// RefItems calls Items.
func (f RefResolverFuncs) RefItems(kind string) []picker.Item {
	if f.Items == nil {
		return nil
	}
	return f.Items(kind)
}

// RefChange reports one edit made in a ref picker.
type RefChange struct {
	Field string
	Op    string     // RefOpSet, RefOpAdd, RefOpRemove or RefOpClear
	Ref   core.Ref   // the ref set, added or removed (zero for clear)
	Refs  []core.Ref // every ref of the field after the change
}

// RefPickerOptions configures NewRefPicker.
type RefPickerOptions struct {
	ID          string
	Title       string
	Field       string
	Kinds       []string   // allowed kinds; empty means any
	StartKind   string     // open on this kind's records; the kind level stays under it
	Multi       bool       // a many-valued field: picks add and remove; else a pick sets
	Selected    []core.Ref // the field's current refs
	Resolver    RefResolver
	CloseOnPick bool   // a pick closes every level (default: stay open until esc)
	Layout      string // NestedLayoutColumns or NestedLayoutStack
	WidthPct    int
	HeightPct   int
	OnChange    func(RefChange) Result
	OnClose     func(reason CloseReason)
}

// refPicker is the state behind NewRefPicker's levels.
type refPicker struct {
	opts     RefPickerOptions
	selected []core.Ref
	titles   map[core.Ref]string
	nested   *NestedModal
}

// NewRefPicker returns a two-level picker for a reference field: first the
// kind (noun), then a record of that kind. A pick sets a single field or
// adds/removes on a many-valued one, and refpicker.remove / refpicker.clear
// drop refs. Every change goes to OnChange. Levels stay open until esc
// walks out of them, unless CloseOnPick. The current refs show as chips
// (badges with tone "ref", theme token badge.ref) on both levels.
func NewRefPicker(opts RefPickerOptions) *NestedModal {
	if opts.ID == "" {
		opts.ID = RefPickerScope
	}
	rp := &refPicker{opts: opts, selected: slices.Clone(opts.Selected), titles: map[core.Ref]string{}}
	rp.nested = NewNested(rp.kindLevel(), NestedOptions{
		ID:        opts.ID,
		Scope:     RefPickerScope,
		Title:     opts.Title,
		Layout:    opts.Layout,
		WidthPct:  opts.WidthPct,
		HeightPct: opts.HeightPct,
		OnClose:   opts.OnClose,
	})
	if opts.StartKind != "" {
		rp.nested.Push(rp.recordLevel(opts.StartKind, opts.StartKind))
	}
	return rp.nested
}

// RefChips returns one chip per ref, labelled by title(ref) when it gives
// one, else "kind:id".
func RefChips(refs []core.Ref, title func(core.Ref) string) []ui.Badge {
	out := make([]ui.Badge, 0, len(refs))
	for _, r := range refs {
		label := ""
		if title != nil {
			label = title(r)
		}
		if label == "" {
			label = r.Kind + ":" + r.ID
		}
		out = append(out, ui.Badge{Text: label, Tone: "ref"})
	}
	return out
}

func (rp *refPicker) chips(*picker.Model) []ui.Badge {
	return RefChips(rp.selected, rp.title)
}

// title is the chip label of r: its loaded item title, else the
// resolver's RefTitle when it has one.
func (rp *refPicker) title(r core.Ref) string {
	if t := rp.titles[r]; t != "" {
		return t
	}
	if t, ok := rp.opts.Resolver.(RefTitler); ok {
		return t.RefTitle(r)
	}
	return ""
}

func (rp *refPicker) facts(level, kind string) func(*picker.Model) map[string]any {
	return func(*picker.Model) map[string]any {
		return map[string]any{
			"refLevel":    level,
			"refKind":     kind,
			"refField":    rp.opts.Field,
			"refMulti":    rp.opts.Multi,
			"refSelected": len(rp.selected),
		}
	}
}

func (rp *refPicker) kindLevel() *PickerModal {
	var items []picker.Item
	if rp.opts.Resolver != nil {
		for _, k := range rp.opts.Resolver.RefKindChoices(rp.opts.Kinds) {
			title := k.Title
			if title == "" {
				title = k.Kind
			}
			it := picker.Item{ID: k.Kind, Title: title, Subtitle: k.Subtitle, Keywords: []string{k.Kind}, Data: k.Kind}
			if k.Count > 0 {
				it.Badges = []ui.Badge{{Text: strconv.Itoa(k.Count)}}
			}
			items = append(items, it)
		}
	}
	pm := picker.New("kind", items)
	pm.Scope = RefPickerScope
	return NewPickerModal(pm, PickerOptions{
		ID:            rp.opts.ID + ".kind",
		Scope:         RefPickerScope,
		StartInFilter: true,
		Badges:        rp.chips,
		Facts:         rp.facts("kind", ""),
		OnCommand:     rp.command(""),
		OnConfirm: func(it picker.Item) Result {
			return Result{Handled: true, Push: rp.recordLevel(it.ID, it.Title)}
		},
	})
}

func (rp *refPicker) recordLevel(kind, title string) *PickerModal {
	var items []picker.Item
	if rp.opts.Resolver != nil {
		items = rp.opts.Resolver.RefItems(kind)
	}
	for i := range items {
		r := itemRef(kind, items[i])
		items[i].Ref = &r
		rp.titles[r] = items[i].Title
	}
	pm := picker.New(title, items)
	pm.Scope = RefPickerScope
	pm.MultiSelect = rp.opts.Multi
	var pmRef *picker.Model
	mod := NewPickerModal(pm, PickerOptions{
		ID:            rp.opts.ID + ".record." + kind,
		Scope:         RefPickerScope,
		StartInFilter: true,
		Badges:        rp.chips,
		Facts:         rp.facts("record", kind),
		OnCommand:     rp.command(kind),
		OnConfirm:     func(it picker.Item) Result { return rp.pick(pmRef, kind, it) },
	})
	pmRef = mod.Model()
	rp.markSelected(pmRef, kind)
	return mod
}

// currentRefBadge marks the records the field holds.
var currentRefBadge = ui.Badge{Text: "current", Tone: "ref"}

func itemRef(kind string, it picker.Item) core.Ref {
	if it.Ref != nil {
		return *it.Ref
	}
	return core.Ref{Kind: kind, ID: it.ID}
}

// markSelected shows which items are the field's refs: marks on a
// many-valued field, a "current" badge on a single one.
func (rp *refPicker) markSelected(pm *picker.Model, kind string) {
	pm.Marked = map[string]bool{}
	items := slices.Clone(pm.Items)
	for i, it := range items {
		on := slices.Contains(rp.selected, itemRef(kind, it))
		if rp.opts.Multi && on {
			pm.Marked[it.ID] = true
		}
		items[i].Badges = slices.DeleteFunc(slices.Clone(it.Badges), func(b ui.Badge) bool { return b == currentRefBadge })
		if on {
			items[i].Badges = append(items[i].Badges, currentRefBadge)
		}
	}
	pm.SetItems(items)
}

// pick applies a confirmed record: set a single field, or toggle the
// record in a many-valued one.
func (rp *refPicker) pick(pm *picker.Model, kind string, it picker.Item) Result {
	r := itemRef(kind, it)
	op := RefOpSet
	switch {
	case !rp.opts.Multi:
		rp.selected = []core.Ref{r}
	case slices.Contains(rp.selected, r):
		op = RefOpRemove
		rp.selected = slices.DeleteFunc(rp.selected, func(x core.Ref) bool { return x == r })
	default:
		op = RefOpAdd
		rp.selected = append(rp.selected, r)
	}
	if rp.opts.CloseOnPick {
		rp.nested.CloseAll(CloseSubmit)
	}
	return rp.changed(pm, kind, RefChange{Op: op, Ref: r})
}

// command handles refpicker.remove, refpicker.clear and, on a many-valued
// record level, the picker's mark toggle (space), which toggles the
// focused record like a pick.
func (rp *refPicker) command(kind string) func(*picker.Model, core.Command) (Result, bool) {
	return func(m *picker.Model, cmd core.Command) (Result, bool) {
		focused, hasFocus := m.Focused()
		switch {
		case cmd.ID == CmdRefClear:
			rp.selected = nil
			return rp.changed(m, kind, RefChange{Op: RefOpClear}), true
		case cmd.ID == CmdRefRemove && hasFocus && focused.Ref != nil && slices.Contains(rp.selected, *focused.Ref):
			r := *focused.Ref
			rp.selected = slices.DeleteFunc(rp.selected, func(x core.Ref) bool { return x == r })
			return rp.changed(m, kind, RefChange{Op: RefOpRemove, Ref: r}), true
		case cmd.ID == CmdRefRemove:
			return Result{Handled: true}, true
		case cmd.ID == picker.CmdMarkToggle && rp.opts.Multi && hasFocus && focused.Ref != nil:
			return rp.pick(m, kind, focused), true
		}
		return Result{}, false
	}
}

func (rp *refPicker) changed(pm *picker.Model, kind string, ch RefChange) Result {
	if pm != nil && kind != "" {
		rp.markSelected(pm, kind)
	}
	ch.Field = rp.opts.Field
	ch.Refs = slices.Clone(rp.selected)
	res := Result{Handled: true}
	if rp.opts.OnChange != nil {
		res = rp.opts.OnChange(ch)
		res.Handled = true
	}
	res.Close, res.Push = false, nil
	return res
}
