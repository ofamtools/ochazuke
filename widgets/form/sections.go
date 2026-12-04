package form

import (
	"fmt"
	"slices"
	"strconv"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

// Sections: a geometry of the one form renderer. Model.Sections names
// parts of the field list (data the host supplies); with SectionWidth > 0 the
// form draws as a split: on the left, a table of the sections that hold a
// shown field (title, count, and a mark on a section with a field whose
// value differs from its default); on the right, the form itself, narrowed
// to the selected section, with its GroupBy outline inside it. With
// SectionWidth 0 the sections are not used and the form draws every field as
// before, so a host's single-pane value is the same form with the list off.
//
// The left table is a focus node of its own (ID: the form's ID plus
// SectionsNodeSuffix, scope SectionsScope) and moves the selection with every
// viewport motion; the right pane follows the cursor. focus.next moves the
// focus from the list into the fields, focus.prev back (the form's
// bindings.json binds enter and l on the list, esc on the fields). j at the
// last row of a section and k at the first spill into the next or previous
// section, so line motions walk every field in drawing order.
//
// The filter is one query over every field (the section's title is part of
// each field's filterable text): the list keeps the sections with a match,
// each with its match count, and the right pane shows the selected section's
// matches; a selection with no match moves to the first section that has
// one. Fields no section names are drawn in a last section titled
// SectionOther, so no field is ever left out.

// Section is one named part of a form's fields. Fields lists field names;
// a field belongs to the first section that names it.
type Section struct {
	ID     string   `json:"id"`
	Title  string   `json:"title"`
	Fields []string `json:"fields"`
}

// SectionsScope is the scope of the section list's node; SectionsNodeSuffix
// is appended to the form node's ID to name it.
const (
	SectionsScope      = "form.sections"
	SectionsNodeSuffix = ".sections"
)

// otherSectionID is the ID of the section that holds the fields no Section
// names.
const otherSectionID = "\x00other"

// sectionState is the section geometry's view state: the selected section
// and whether the focus is on the list.
type sectionState struct {
	selected string
	onList   bool
}

// sectionEntry is one drawn row of the section list.
type sectionEntry struct {
	id, title string
	count     int // shown fields in the section
}

// paned reports whether the form draws its sections beside its fields.
func (m *Model) paned() bool { return len(m.Sections) > 0 && m.SectionWidth > 0 }

// OnSections reports whether the focus is on the section list.
func (m *Model) OnSections() bool { return m.paned() && m.sec.onList }

// SelectedSection returns the ID of the section the right pane shows ("" when
// the form has no section pane or no section holds a shown field).
func (m *Model) SelectedSection() string {
	if !m.paned() {
		return ""
	}
	return m.selectedIn(m.sectionList())
}

// FocusNodeID returns the ID of the node that holds the focus inside a form
// drawn with ID id: the section list's node while the focus is on it, else
// id.
func (m *Model) FocusNodeID(id string) string {
	if m.OnSections() {
		return id + SectionsNodeSuffix
	}
	return id
}

// sectionIndex maps each field name to its section's ID.
func (m *Model) sectionIndex() map[string]string {
	out := make(map[string]string, len(m.Specs))
	for _, s := range m.Sections {
		for _, f := range s.Fields {
			if _, ok := out[f]; !ok {
				out[f] = s.ID
			}
		}
	}
	return out
}

// sectionOf returns field idx's section ID (otherSectionID when no section
// names it).
func (m *Model) sectionOf(idx int, index map[string]string) string {
	if id, ok := index[m.Specs[idx].Name]; ok {
		return id
	}
	return otherSectionID
}

// sectionTitle returns the title of section id.
func (m *Model) sectionTitle(id string) string {
	if id == otherSectionID {
		if m.SectionOther != "" {
			return m.SectionOther
		}
		return "Other"
	}
	for _, s := range m.Sections {
		if s.ID == id {
			if s.Title != "" {
				return s.Title
			}
			return s.ID
		}
	}
	return id
}

// sectionList lists the sections that hold a field matching the filter, in
// Sections order, then the other section.
func (m *Model) sectionList() []sectionEntry {
	index := m.sectionIndex()
	byID := map[string]*sectionEntry{}
	for _, i := range m.matchedIndices() {
		id := m.sectionOf(i, index)
		e := byID[id]
		if e == nil {
			e = &sectionEntry{id: id, title: m.sectionTitle(id)}
			byID[id] = e
		}
		e.count++
	}
	out := make([]sectionEntry, 0, len(byID))
	for _, s := range m.Sections {
		if e := byID[s.ID]; e != nil {
			out = append(out, *e)
			delete(byID, s.ID)
		}
	}
	if e := byID[otherSectionID]; e != nil {
		out = append(out, *e)
	}
	return out
}

// selectedIn returns the selected section when list holds it, else the
// first section of list ("" for an empty list).
func (m *Model) selectedIn(list []sectionEntry) string {
	for _, e := range list {
		if e.id == m.sec.selected {
			return e.id
		}
	}
	if len(list) == 0 {
		return ""
	}
	return list[0].id
}

// differsFromDefault reports whether field idx holds a value other than its
// spec's default.
func (m *Model) differsFromDefault(idx int) bool {
	s := m.Specs[idx]
	return fmt.Sprint(display(s, s.Default)) != fmt.Sprint(m.Values[s.Name])
}

// changedSections marks the sections with a field whose value differs from
// its default.
func (m *Model) changedSections() map[string]bool {
	index := m.sectionIndex()
	out := map[string]bool{}
	for _, i := range m.VisibleIndices() {
		if id := m.sectionOf(i, index); !out[id] && m.differsFromDefault(i) {
			out[id] = true
		}
	}
	return out
}

// inSelectedSection narrows matched field indices to the selected section.
func (m *Model) inSelectedSection(matched []int) []int {
	sel := m.selectedIn(m.sectionList())
	index := m.sectionIndex()
	out := make([]int, 0, len(matched))
	for _, i := range matched {
		if m.sectionOf(i, index) == sel {
			out = append(out, i)
		}
	}
	return out
}

// selectSection shows section id in the right pane, its first field
// active.
func (m *Model) selectSection(id string) {
	if id == m.sec.selected && m.SelectedSection() == id {
		return
	}
	m.sec.selected = id
	m.finishEditing()
	m.ActiveIdx, m.Offset, m.OffsetHeld = 0, 0, false
	m.firstField()
}

// firstField moves the active row off group headers to the first field.
func (m *Model) firstField() {
	rows := m.navRows()
	for i, r := range rows {
		if r.Kind != rowGroup {
			m.ActiveIdx = i
			return
		}
	}
}

// selectFieldSection selects the section field name is drawn in and moves
// the focus to the fields.
func (m *Model) selectFieldSection(name string) {
	if !m.paned() {
		return
	}
	idx := slices.IndexFunc(m.Specs, func(s core.ParamSpec) bool { return s.Name == name })
	if idx < 0 {
		return
	}
	m.sec.selected = m.sectionOf(idx, m.sectionIndex())
	m.sec.onList = false
}

// activeRowCommands are the commands that act on the active field; the
// section list leaves them alone (handled, nothing changes).
var activeRowCommands = map[string]bool{
	CmdEdit: true, CmdToggle: true, CmdCycle: true, CmdInsert: true, CmdBackspace: true,
	CmdPick: true, CmdItemAdd: true, CmdItemRemove: true,
}

// handleSection applies the section geometry's commands: focus.next and
// focus.prev move between the list and the fields; on the list, viewport
// motions move the selection and the active-row commands do nothing. ok is
// false for every other command.
func (m *Model) handleSection(cmd core.Command) bool {
	if !m.paned() {
		return false
	}
	switch cmd.ID {
	case core.CmdFocusNext:
		if m.sec.onList {
			m.sec.onList = false
			m.sec.selected = m.SelectedSection()
		}
		return true
	case core.CmdFocusPrev:
		if !m.sec.onList {
			m.finishEditing()
			m.sec.selected, m.sec.onList = m.SelectedSection(), true
		}
		return true
	}
	if !m.sec.onList {
		return false
	}
	if activeRowCommands[cmd.ID] {
		return true
	}
	list := m.sectionList()
	cur := slices.IndexFunc(list, func(e sectionEntry) bool { return e.id == m.selectedIn(list) })
	h := m.PageSize
	if h <= 0 {
		h = defaultPageSize
	}
	next, _, handled := traits.ViewportStep(traits.ViewportState{Cursor: max(cur, 0), Total: len(list), Height: h}, traits.ViewportConfig{}, cmd)
	if !handled {
		return false
	}
	if next.Cursor >= 0 && next.Cursor < len(list) {
		m.selectSection(list[next.Cursor].id)
	}
	return true
}

// handleView applies the commands that move the view rather than change a
// value: the section geometry's, the viewport and object motions, and folds.
func (m *Model) handleView(cmd core.Command) bool {
	return m.handleSection(cmd) || m.HandleMotion(cmd) || m.handleFold(cmd)
}

// spillSection moves a line motion that would stop at the edge of the
// selected section into the next or previous section (its first or last
// row). It reports whether it moved.
func (m *Model) spillSection(cmd core.Command) bool {
	if !m.paned() || m.sec.onList {
		return false
	}
	var step int
	switch {
	case cmd.ID == "motion.down" && m.ActiveIdx >= m.maxIdx():
		step = 1
	case cmd.ID == "motion.up" && m.ActiveIdx <= 0:
		step = -1
	default:
		return false
	}
	list := m.sectionList()
	cur := slices.IndexFunc(list, func(e sectionEntry) bool { return e.id == m.selectedIn(list) })
	to := cur + step
	if cur < 0 || to < 0 || to >= len(list) {
		return false
	}
	m.sec.selected = list[to].id
	m.finishEditing()
	m.Offset, m.OffsetHeld = 0, false
	m.ActiveIdx = 0
	if step < 0 {
		m.ActiveIdx = m.maxIdx()
	}
	return true
}

// sectionKey is the section geometry's part of the cache key.
func (m *Model) sectionKey() string {
	if !m.paned() {
		return ""
	}
	return "\x00sec:" + m.SelectedSection() + "\x00list:" + strconv.FormatBool(m.sec.onList) + "\x00pane:" + strconv.FormatFloat(m.SectionWidth, 'g', -1, 64)
}

// sectionsView draws the form as the section geometry: a split of the
// section list and the form node fields, which keeps the form's ID.
func (m *Model) sectionsView(id string, fields ui.ViewNode) ui.ViewNode {
	list := m.sectionList()
	sel := m.selectedIn(list)
	changed := m.changedSections()
	rows := make([]any, len(list))
	selected := -1
	for i, e := range list {
		mark := ""
		if changed[e.id] {
			mark = "•"
		}
		rows[i] = []any{e.title, strconv.Itoa(e.count), mark}
		if e.id == sel {
			selected = i
		}
	}
	h := m.PageSize
	if h <= 0 {
		h = defaultPageSize
	}
	st := traits.ViewportState{Cursor: max(selected, 0), Total: len(list), Height: h}
	facts := map[string]any{"onSections": true, "section": sel, "count": len(list)}
	for k, v := range traits.ViewportFacts(st, traits.ViewportConfig{}) {
		if slices.Contains(viewportFactKeys, k) {
			facts[k] = v
		}
	}
	// The list filters through the form's own filter (one query over every
	// field), registered under the form's ID.
	var filter *ui.FilterSpec
	if m.FilterSpec != nil {
		cp := *m.FilterSpec
		if cp.ID == "" {
			cp.ID = id
		}
		filter = &cp
	}
	sections := ui.ViewNode{
		ID:        id + SectionsNodeSuffix,
		Kind:      ui.KindTable,
		Scope:     SectionsScope,
		Traits:    []string{traits.TraitNav, traits.TraitScroll, traits.TraitFilter, traits.TraitSelect},
		Filter:    filter,
		Focusable: true,
		Facts:     facts,
		Props: map[string]any{
			"columns": []any{
				map[string]any{"title": "section"},
				map[string]any{"title": "#", "align": "right"},
				map[string]any{"title": "", "width": 1},
			},
			"rows":     rows,
			"selected": selected,
		},
	}
	fields.Facts["sectioned"] = true
	fields.Facts["section"] = sel
	return ui.ViewNode{
		ID:       id + ".split",
		Kind:     ui.KindSplit,
		Ratio:    m.SectionWidth,
		Gap:      1,
		Children: []ui.ViewNode{sections, fields},
	}
}
