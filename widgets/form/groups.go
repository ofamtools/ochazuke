package form

import (
	"slices"
	"sort"
	"strconv"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

// Grouping: Model.GroupBy turns the field list into an outline of foldable
// groups. GroupFlat ("", the default) keeps today's flat list; GroupPrefix
// groups fields by the text before the first "." of their name (a name
// without a dot is a group of its own). Groups keep the order in which their
// first field appears; fields keep spec order inside a group. Each group
// draws a header row (a nav row) before its fields; folding a group hides its
// fields and keeps the header. While filtering, a group shows when any of its
// fields match and hides when none do. An unknown GroupBy value is flat.

// GroupBy values.
const (
	GroupFlat   = ""
	GroupPrefix = "prefix"
)

// Fold command IDs the form handles on a grouped form, besides the
// traits.FoldCmd* IDs: the tree's verbs, so the same bindings fold both.
const (
	CmdFoldToggle   = "tree.fold.toggle"
	CmdFoldOpen     = "tree.fold.open"
	CmdFoldClose    = "tree.fold.close"
	CmdFoldOpenAll  = "tree.fold.open.all"
	CmdFoldCloseAll = "tree.fold.close.all"
	CmdFoldIn       = "tree.fold.in"
	CmdFoldOut      = "tree.fold.out"
)

var foldCommands = map[string]string{
	CmdFoldToggle: traits.FoldCmdToggle, traits.FoldCmdToggle: traits.FoldCmdToggle,
	CmdFoldOpen: traits.FoldCmdOpen, traits.FoldCmdOpen: traits.FoldCmdOpen, CmdFoldIn: traits.FoldCmdOpen,
	CmdFoldClose: traits.FoldCmdClose, traits.FoldCmdClose: traits.FoldCmdClose, CmdFoldOut: traits.FoldCmdClose,
	CmdFoldOpenAll: traits.FoldCmdOpenAll, traits.FoldCmdOpenAll: traits.FoldCmdOpenAll,
	CmdFoldCloseAll: traits.FoldCmdCloseAll, traits.FoldCmdCloseAll: traits.FoldCmdCloseAll,
}

// foldConfig folds a field's group when a fold command runs on the field.
var foldConfig = traits.FoldConfig{LeafFoldsParent: true}

type fieldGroup struct {
	name  string
	specs []int
}

// layoutEntry is one drawn entry: a group header or a field (spec index).
type layoutEntry struct {
	group  string
	header bool
	spec   int
}

func (m *Model) grouped() bool { return m.GroupBy == GroupPrefix }

// groupOf returns the group name of field idx.
func (m *Model) groupOf(idx int) string {
	name := m.Specs[idx].Name
	if g, _, ok := strings.Cut(name, "."); ok {
		return g
	}
	return name
}

// groups splits the shown fields into groups, or returns nil when flat.
func (m *Model) groups(shown []int) []fieldGroup {
	if !m.grouped() {
		return nil
	}
	var out []fieldGroup
	at := map[string]int{}
	for _, i := range shown {
		g := m.groupOf(i)
		k, ok := at[g]
		if !ok {
			k = len(out)
			at[g] = k
			out = append(out, fieldGroup{name: g})
		}
		out[k].specs = append(out[k].specs, i)
	}
	return out
}

// layout returns the drawn entries in order, with folds applied.
func (m *Model) layout() []layoutEntry {
	shown := m.shownIndices()
	gs := m.groups(shown)
	if gs == nil {
		out := make([]layoutEntry, len(shown))
		for k, i := range shown {
			out[k] = layoutEntry{spec: i}
		}
		return out
	}
	out := make([]layoutEntry, 0, len(shown)+len(gs))
	for _, g := range gs {
		out = append(out, layoutEntry{group: g.name, header: true, spec: -1})
		if m.fold.Collapsed[g.name] {
			continue
		}
		for _, i := range g.specs {
			out = append(out, layoutEntry{group: g.name, spec: i})
		}
	}
	return out
}

// viewLayout returns the drawn fields (effective choices applied) and, for a
// grouped form, the "groups" prop: one ui.FormGroup per header.
func (m *Model) viewLayout() ([]core.ParamSpec, []ui.FormGroup) {
	shown := m.shownIndices()
	gs := m.groups(shown)
	if gs == nil {
		out := make([]core.ParamSpec, len(shown))
		for k, i := range shown {
			out[k] = m.spec(i)
		}
		return out, nil
	}
	var fields []core.ParamSpec
	groups := make([]ui.FormGroup, len(gs))
	for k, g := range gs {
		folded := m.fold.Collapsed[g.name]
		groups[k] = ui.FormGroup{Name: g.name, Count: len(g.specs), Folded: folded}
		if folded {
			continue
		}
		groups[k].Fields = len(g.specs)
		for _, i := range g.specs {
			fields = append(fields, m.spec(i))
		}
	}
	return fields, groups
}

func (m *Model) groupNames() []string {
	gs := m.groups(m.VisibleIndices())
	out := make([]string, len(gs))
	for k, g := range gs {
		out[k] = g.name
	}
	return out
}

// foldTarget is the active row as a fold target: a header, or a field whose
// parent is its group.
func (m *Model) foldTarget() traits.FoldTarget {
	row, ok := m.activeRow()
	switch {
	case !ok:
		return traits.FoldTarget{}
	case row.Kind == rowGroup:
		return traits.FoldTarget{ID: row.Group, HasChildren: true}
	case row.SpecIdx >= 0 && row.SpecIdx < len(m.Specs):
		return traits.FoldTarget{ParentID: m.groupOf(row.SpecIdx)}
	}
	return traits.FoldTarget{}
}

// handleFold applies a fold command on a grouped form. A flat form leaves
// every fold command unhandled.
func (m *Model) handleFold(cmd core.Command) bool {
	id, ok := foldCommands[cmd.ID]
	if !ok || !m.grouped() {
		return false
	}
	anchor, hadAnchor := m.activeRow()
	target := m.foldTarget()
	next, focus, changed, _ := traits.FoldHandle(m.fold, foldConfig, target, m.groupNames(), core.Command{ID: id, Args: cmd.Args})
	m.fold = next
	if changed || focus != "" {
		m.finishEditing()
		m.refocusAfterFold(focus, target.ParentID, anchor, hadAnchor)
	}
	return true
}

// refocusAfterFold focuses the header of group focus (the one FoldHandle
// names); else keeps the active row anchor; else (its group folded) focuses
// the header of its group parent; else reanchors.
func (m *Model) refocusAfterFold(focus, parent string, anchor navRow, hadAnchor bool) {
	var want []navRow
	if focus != "" {
		want = append(want, groupHeaderRow(focus))
	}
	if hadAnchor {
		want = append(want, anchor)
	}
	if parent != "" {
		want = append(want, groupHeaderRow(parent))
	}
	rows := m.navRows()
	for _, w := range want {
		if i := slices.Index(rows, w); i >= 0 {
			m.move(i)
			return
		}
	}
	m.reanchor(anchor, hadAnchor)
}

// groupHeaderRow is the nav row of group g's header (navRows lists it).
func groupHeaderRow(g string) navRow {
	return navRow{Kind: rowGroup, SpecIdx: -1, ItemIdx: -1, Group: g}
}

// groupFacts returns onGroup and, for a grouped form, the fold facts of the
// active row.
func (m *Model) groupFacts() map[string]any {
	row, _ := m.activeRow()
	onGroup := row.Kind == rowGroup
	if !m.grouped() {
		return map[string]any{"onGroup": onGroup}
	}
	facts := traits.FoldFacts(m.fold, m.foldTarget())
	facts["onGroup"] = onGroup
	return facts
}

// layoutKey hashes the view state groups, folds, the filter and the scroll
// margin add to the form's cache key.
func (m *Model) layoutKey() string {
	var b strings.Builder
	b.WriteString(m.GroupBy)
	collapsed := make([]string, 0, len(m.fold.Collapsed))
	for g, on := range m.fold.Collapsed {
		if on {
			collapsed = append(collapsed, g)
		}
	}
	sort.Strings(collapsed)
	for _, g := range collapsed {
		b.WriteString("\x00fold:" + g)
	}
	b.WriteString("\x00q:" + m.filter.query + "\x00m:" + string(m.FilterMode()))
	b.WriteString("\x00so:" + strconv.Itoa(m.ScrollOff))
	return b.String()
}
