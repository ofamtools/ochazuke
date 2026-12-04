package picker

import (
	"slices"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

// Nested picker commands: drill into the focused item's children, and step
// back out to the level above. Default keys are trait rows (traits
// bindings.json, trait "nested").
const (
	CmdDrill = "picker.drill"
	CmdBack  = "picker.back"
)

// Level is one level of a nested picker: the items it lists and its title
// and placeholder.
type Level struct {
	Title       string
	Placeholder string
	Items       []Item
}

// savedLevel is a level the picker drilled out of, with the item that was
// focused there so stepping back out restores it.
type savedLevel struct {
	title       string
	placeholder string
	items       []Item
	focusedID   string
}

// Nested reports whether the picker drills: Children is set.
func (m *Model) Nested() bool { return m.Children != nil }

// Depth returns how many levels deep the picker is (0 at the root).
func (m *Model) Depth() int { return len(m.levels) }

// CanDrill reports whether it can be drilled into: the picker is nested and
// the item says it has children.
func (m *Model) CanDrill(it Item) bool { return m.Nested() && it.HasChildren }

// Crumbs returns the level titles from the root to the current level.
func (m *Model) Crumbs() []string {
	out := make([]string, 0, len(m.levels)+1)
	for _, lv := range m.levels {
		out = append(out, lv.title)
	}
	return append(out, m.Title)
}

// DrillFocused drills into the focused item. It reports whether it did.
func (m *Model) DrillFocused() bool {
	it, ok := m.Focused()
	return ok && m.DrillInto(it)
}

// DrillInto replaces the list with it's children (from Children), keeping
// the current level to step back to. It reports false, changing nothing,
// when it cannot be drilled or has no children.
func (m *Model) DrillInto(it Item) bool {
	if !m.CanDrill(it) {
		return false
	}
	lv, ok := m.Children(it)
	if !ok || len(lv.Items) == 0 {
		return false
	}
	m.levels = append(m.levels, savedLevel{title: m.Title, placeholder: m.Placeholder, items: m.Items, focusedID: it.ID})
	m.Title, m.Placeholder = lv.Title, lv.Placeholder
	m.SetItems(lv.Items)
	m.SetQuery("")
	return true
}

// StepOut returns to the level above, focusing the item that was drilled
// into. It reports false at the root.
func (m *Model) StepOut() bool {
	if len(m.levels) == 0 {
		return false
	}
	prev := m.levels[len(m.levels)-1]
	m.levels = m.levels[:len(m.levels)-1]
	m.Title, m.Placeholder = prev.title, prev.placeholder
	m.SetItems(prev.items)
	m.SetQuery("")
	if i := slices.IndexFunc(m.Filtered(), func(x Item) bool { return x.ID == prev.focusedID }); i >= 0 {
		m.SelectedIdx = i
	}
	return true
}

// handleNested runs picker.drill, picker.back, and a confirm that drills
// when DrillOnConfirm is set. ok is false for other commands.
func (m *Model) handleNested(cmd core.Command) bool {
	switch cmd.ID {
	case CmdDrill:
		m.DrillFocused()
		return true
	case CmdBack:
		for range cmd.Times() { // a count steps out that many levels
			if !m.StepOut() {
				break
			}
		}
		return true
	case CmdConfirm:
		return m.DrillOnConfirm && m.DrillFocused()
	}
	return false
}

// nestedFacts are the facts nested pickers' rows guard on.
func (m *Model) nestedFacts() map[string]any {
	if !m.Nested() {
		return nil
	}
	canDrill := false
	if it, ok := m.Focused(); ok {
		canDrill = m.CanDrill(it)
	}
	return map[string]any{
		"nestedPicker": true,
		"pickerDepth":  len(m.levels),
		"pickerPath":   strings.Join(m.Crumbs(), " › "),
		"canDrillDown": canDrill,
		"canStepBack":  len(m.levels) > 0,
		"queryEmpty":   m.Query == "",
	}
}

// viewTitle is the node title: the current level's Title. Where the picker
// stands is its trail (ViewTrail), drawn by the renderer.
func (m *Model) viewTitle() string { return m.Title }

// ViewTrail is the trail the picker states: Trail when set, else, once a
// nested picker has drilled, one crumb per level (Crumbs) whose verb is
// picker.back with the count of levels to step out; nil at the root.
func (m *Model) ViewTrail() []ui.Crumb {
	if m.Trail != nil {
		return m.Trail
	}
	if len(m.levels) == 0 {
		return nil
	}
	labels := m.Crumbs()
	out := make([]ui.Crumb, len(labels))
	for i, l := range labels {
		out[i] = ui.Crumb{Label: l}
		if up := len(labels) - 1 - i; up > 0 {
			out[i].Command, out[i].Count = CmdBack, up
		}
	}
	return out
}

// nestedTraits is trait "nested" when the picker drills, else nothing.
func (m *Model) nestedTraits() []string {
	if m.Nested() {
		return []string{traits.TraitNested}
	}
	return nil
}

// drillLabel marks an item that can be drilled into with a trailing ›.
func (m *Model) drillLabel(it Item, label string) string {
	if m.CanDrill(it) {
		return label + " ›"
	}
	return label
}
