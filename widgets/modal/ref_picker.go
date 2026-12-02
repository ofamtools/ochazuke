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
	StartKind   string     // open drilled into this kind's records (esc steps out to the kinds)
	Multi       bool       // a many-valued field: picks add and remove; else a pick sets
	Selected    []core.Ref // the field's current refs
	Resolver    RefResolver
	CloseOnPick bool // a pick closes the picker (default: stay open until esc)
	WidthPct    int
	HeightPct   int
	OnChange    func(RefChange) Result
	OnClose     func(reason CloseReason)
}

// refPicker is the state behind NewRefPicker.
type refPicker struct {
	opts     RefPickerOptions
	selected []core.Ref
	titles   map[core.Ref]string
	kind     string // the kind drilled into, "" at the kinds level
}

// NewRefPicker returns a nested picker for a reference field: the kinds
// (nouns) at the root, each drilling into its records (picker.Children,
// DrillOnConfirm). A record pick sets a single field or adds/removes on a
// many-valued one, and refpicker.remove / refpicker.clear drop refs. Every
// change goes to OnChange. The picker stays open until esc steps out of
// the records and closes it, unless CloseOnPick. The current refs show as
// chips (badges with tone "ref", theme token badge.ref).
func NewRefPicker(opts RefPickerOptions) *PickerModal {
	if opts.ID == "" {
		opts.ID = RefPickerScope
	}
	rp := &refPicker{opts: opts, selected: slices.Clone(opts.Selected), titles: map[core.Ref]string{}}
	pm := picker.New("kind", rp.kindItems())
	pm.Scope = RefPickerScope
	pm.Children = rp.records
	pm.DrillOnConfirm = true
	mod := NewPickerModal(pm, PickerOptions{
		ID:            opts.ID,
		Scope:         RefPickerScope,
		Title:         opts.Title,
		StartInFilter: true,
		WidthPct:      opts.WidthPct,
		HeightPct:     opts.HeightPct,
		Badges:        rp.chips,
		Facts:         rp.facts,
		OnCommand:     rp.command,
		OnClose:       opts.OnClose,
	})
	mod.opts.OnConfirm = func(it picker.Item) Result { return rp.pick(pm, it) }
	if opts.StartKind != "" {
		if i := slices.IndexFunc(pm.Items, func(it picker.Item) bool { return it.ID == opts.StartKind }); i >= 0 {
			pm.DrillInto(pm.Items[i])
		}
	}
	return mod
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

// facts are the ref picker's facts. It also turns the picker's
// multi-select on at the records level only (a many-valued field), so the
// kinds never show checkboxes; PickerModal reads Facts before drawing.
func (rp *refPicker) facts(pm *picker.Model) map[string]any {
	pm.MultiSelect = rp.opts.Multi && pm.Depth() > 0
	level, kind := "kind", ""
	if pm.Depth() > 0 {
		level, kind = "record", rp.kind
	}
	return map[string]any{
		"refLevel":    level,
		"refKind":     kind,
		"refField":    rp.opts.Field,
		"refMulti":    rp.opts.Multi,
		"refSelected": len(rp.selected),
	}
}

// kindItems are the root level: one drillable item per kind.
func (rp *refPicker) kindItems() []picker.Item {
	if rp.opts.Resolver == nil {
		return nil
	}
	var items []picker.Item
	for _, k := range rp.opts.Resolver.RefKindChoices(rp.opts.Kinds) {
		title := k.Title
		if title == "" {
			title = k.Kind
		}
		it := picker.Item{ID: k.Kind, Title: title, Subtitle: k.Subtitle, Keywords: []string{k.Kind}, HasChildren: true}
		if k.Count > 0 {
			it.Badges = []ui.Badge{{Text: strconv.Itoa(k.Count)}}
		}
		items = append(items, it)
	}
	return items
}

// records is the level under a kind: its records, each carrying its ref,
// marked when the field holds it.
func (rp *refPicker) records(kindItem picker.Item) (picker.Level, bool) {
	if rp.opts.Resolver == nil {
		return picker.Level{}, false
	}
	kind := kindItem.ID
	items := rp.opts.Resolver.RefItems(kind)
	for i := range items {
		r := itemRef(kind, items[i])
		items[i].Ref = &r
		rp.titles[r] = items[i].Title
	}
	rp.kind = kind
	return picker.Level{Title: kindItem.Title, Items: rp.marked(items)}, true
}

// currentRefBadge marks the records the field holds.
var currentRefBadge = ui.Badge{Text: "current", Tone: "ref"}

func itemRef(kind string, it picker.Item) core.Ref {
	if it.Ref != nil {
		return *it.Ref
	}
	return core.Ref{Kind: kind, ID: it.ID}
}

// marked returns items with a "current" badge on the field's refs.
func (rp *refPicker) marked(items []picker.Item) []picker.Item {
	out := slices.Clone(items)
	for i, it := range out {
		out[i].Badges = slices.DeleteFunc(slices.Clone(it.Badges), func(b ui.Badge) bool { return b == currentRefBadge })
		if it.Ref != nil && slices.Contains(rp.selected, *it.Ref) {
			out[i].Badges = append(out[i].Badges, currentRefBadge)
		}
	}
	return out
}

// sync redraws the record level's marks and badges after a change.
func (rp *refPicker) sync(pm *picker.Model) {
	if pm.Depth() == 0 {
		return
	}
	pm.Marked = map[string]bool{}
	for _, it := range pm.Items {
		if rp.opts.Multi && it.Ref != nil && slices.Contains(rp.selected, *it.Ref) {
			pm.Marked[it.ID] = true
		}
	}
	pm.SetItems(rp.marked(pm.Items))
}

// pick applies a confirmed record: set a single field, or toggle the
// record in a many-valued one. A kind with no records reaches here
// undrilled and changes nothing.
func (rp *refPicker) pick(pm *picker.Model, it picker.Item) Result {
	if it.Ref == nil {
		return Result{Handled: true}
	}
	r := *it.Ref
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
	res := rp.changed(pm, RefChange{Op: op, Ref: r})
	if rp.opts.CloseOnPick {
		res.Close, res.CloseReason = true, CloseSubmit
	}
	return res
}

// command handles refpicker.remove, refpicker.clear and, on a many-valued
// field, the picker's mark toggle (space), which toggles the focused
// record like a pick.
func (rp *refPicker) command(m *picker.Model, cmd core.Command) (Result, bool) {
	focused, hasFocus := m.Focused()
	switch {
	case cmd.ID == CmdRefClear:
		rp.selected = nil
		return rp.changed(m, RefChange{Op: RefOpClear}), true
	case cmd.ID == CmdRefRemove && hasFocus && focused.Ref != nil && slices.Contains(rp.selected, *focused.Ref):
		r := *focused.Ref
		rp.selected = slices.DeleteFunc(rp.selected, func(x core.Ref) bool { return x == r })
		return rp.changed(m, RefChange{Op: RefOpRemove, Ref: r}), true
	case cmd.ID == CmdRefRemove:
		return Result{Handled: true}, true
	case cmd.ID == picker.CmdMarkToggle && rp.opts.Multi && hasFocus && focused.Ref != nil:
		return rp.pick(m, focused), true
	}
	return Result{}, false
}

func (rp *refPicker) changed(pm *picker.Model, ch RefChange) Result {
	rp.sync(pm)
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
