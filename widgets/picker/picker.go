// Package picker is a reusable, filterable list picker widget. It owns the
// query, match mode, selection and marks, handles the standard motion
// commands, and renders itself as a ui.KindPicker ViewNode (or a split with a
// preview panel). It performs no I/O.
//
// picker imports only the standard library, core and ui.
package picker

import (
	"hash/fnv"
	"sort"
	"strconv"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/query"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/input"
)

// MatchMode selects how the query is matched against items.
type MatchMode = traits.MatchMode

// Match modes.
const (
	MatchSubstring = traits.MatchSubstring
	MatchFuzzy     = traits.MatchFuzzy
	MatchRegex     = traits.MatchRegex
)

// Command IDs handled by Model.HandleCommand besides the standard motions.
const (
	CmdConfirm     = "picker.confirm"
	CmdMarkToggle  = "picker.mark.toggle"
	CmdModeCycle   = "picker.mode.cycle"
	CmdFilterStart = "picker.filter.start"
	CmdFilterStop  = "picker.filter.stop"
	CmdFilterClear = "picker.filter.clear"
)

// DefaultPageSize is the page length used when Model.PageSize is zero.
const DefaultPageSize = 10

// Item is one pickable entry. Domain records never appear here; Ref and Data
// let the host map a pick back to one.
type Item struct {
	ID       string
	Title    string
	Subtitle string
	RowToken string
	Badges   []ui.Badge
	Unread   bool
	Ref      *core.Ref
	Scope    string
	Data     any
	Keywords []string
	// Fields are the item's properties by name, drawn or not: the "/" query
	// matches "name:value" clauses against them (a record's status, star,
	// tags, relations), while free text matches Title, Subtitle and Keywords.
	Fields map[string]any
	// HasChildren marks an item a nested picker can drill into (see
	// Model.Children).
	HasChildren bool
}

// Model is the picker state.
type Model struct {
	Title       string
	Items       []Item
	Query       string
	Filtering   bool // true while editing the filter query; false in normal mode
	MatchMode   MatchMode
	FilterErr   string // set while Query is an invalid regex; all items then match
	SelectedIdx int    // index into Filtered()
	Offset      int    // first visible row index
	ScrollOff   int    // vertical context rows kept around selection
	// Wrap makes motion.down on the last row go to the first and motion.up
	// on the first row go to the last (traits.ViewportConfig.Wrap). Every
	// key bound to those motions (j/k, arrows, ctrl+n/ctrl+p) wraps alike.
	Wrap        bool
	MultiSelect bool
	Marked      map[string]bool
	// VisualActive and VisualAnchor hold the standard trait.select visual
	// range (see traits.SelectHandle), like table and tree.
	VisualActive bool
	VisualAnchor int
	PreviewFn    func(Item) *ui.ViewNode

	PageSize int // rows per page for page/half motions; 0 = DefaultPageSize
	// ViewportHeight is the number of list rows the picker is drawn in, set by
	// SetViewportHeight (0 = unknown). When known, it replaces PageSize and the
	// picker owns its drawn offset: View always emits "offset", so the
	// renderer never re-follows it (see viewport.go).
	ViewportHeight int
	Placeholder    string         // shown in the empty prompt
	Badges         []ui.Badge     // node-level badges
	Facts          map[string]any // extra node facts, merged under the picker's own
	Scope          string         // node scope when no item is focused or it has none; default "picker"
	// Trail, when set, is the trail the picker states (a host that swaps
	// the list as the user drills, such as the path picker); nil leaves it
	// to the nested levels (ViewTrail).
	Trail []ui.Crumb

	// Pinned, when set, is the first row of Filtered and View whatever the
	// query. It is not one of Items: it is never filtered, ranked or marked.
	Pinned *Item
	// Rank, when set, orders the matches of a non-empty substring or fuzzy
	// query: lower ranks first, ties keep Items order. It gets the
	// lower-cased query. An empty query and regex mode keep Items order.
	Rank func(it Item, lowerQuery string) int
	// RowFilter, when active, narrows Items by an app predicate on top of the
	// query: an item shows when it passes both. Pinned is never narrowed.
	// See traits.RowFilter.
	RowFilter traits.RowFilter
	// Source, when set, makes the host the query's matcher (QuerySource).
	Source *QuerySource
	// Multiline makes the query line a multi-line input, for a host whose
	// query can run over several lines: the renderer draws it on as many
	// rows as it takes (growing the picker), and the node states the
	// "multiline" fact a newline binding row guards on. Every picker takes
	// input.newline and keeps pasted line breaks; a single-line picker
	// draws a line break as ↵.
	Multiline bool

	// Children makes the picker nested: it returns the level under an item
	// whose HasChildren is set. picker.drill (and confirm, with
	// DrillOnConfirm) replaces the list with that level in place;
	// picker.back steps out one level and refocuses the item. Nil = flat.
	Children func(it Item) (Level, bool)
	// DrillOnConfirm makes confirm on a drillable item drill instead of
	// picking it.
	DrillOnConfirm bool

	levels []savedLevel
	line   input.Line
}

// New returns a Model over items with substring matching.
func New(title string, items []Item) *Model {
	return &Model{Title: title, Items: items, MatchMode: MatchSubstring}
}

func (m *Model) mode() MatchMode {
	if m.MatchMode == "" {
		return MatchSubstring
	}
	return m.MatchMode
}

// SetItems replaces the items, drops marks of vanished items and re-clamps.
func (m *Model) SetItems(items []Item) {
	m.Items = items
	if len(m.Marked) > 0 {
		ids := map[string]bool{}
		for _, it := range items {
			ids[it.ID] = true
		}
		for id := range m.Marked {
			if !ids[id] {
				delete(m.Marked, id)
			}
		}
	}
	m.refresh()
}

// SetMatchMode changes the match mode and re-filters.
func (m *Model) SetMatchMode(mode MatchMode) {
	m.MatchMode = mode
	m.refresh()
}

// SetQuery replaces the query, puts the cursor at the end, and resets selection.
func (m *Model) SetQuery(q string) {
	m.Query = q
	m.line.Set(q)
	m.SelectedIdx = 0
	m.Offset = 0
	m.refresh()
}

// QueryCursor returns the rune offset of the query cursor.
func (m *Model) QueryCursor() int {
	m.line.Sync(m.Query)
	return m.line.Cursor
}

// AppendQuery inserts text at the query cursor.
func (m *Model) AppendQuery(s string) {
	m.line.Sync(m.Query)
	if m.line.Insert(s) {
		m.Query = m.line.Value()
		m.SelectedIdx = 0
		m.Offset = 0
		m.refresh()
	}
}

// BackspaceQuery removes the rune before the query cursor.
func (m *Model) BackspaceQuery() {
	m.line.Sync(m.Query)
	if changed, _ := m.line.HandleCommand(core.Command{ID: input.CmdBackspace}); changed {
		m.Query = m.line.Value()
		m.SelectedIdx = 0
		m.Offset = 0
		m.refresh()
	}
}

// CycleMatchMode advances substring -> fuzzy -> regex -> substring.
func (m *Model) CycleMatchMode() {
	m.MatchMode = traits.CycleMatchMode(m.MatchMode, traits.FilterConfig{})
	m.SelectedIdx = 0
	m.Offset = 0
	m.refresh()
}

// refresh recomputes FilterErr and clamps the selection.
func (m *Model) refresh() {
	f, err := m.match()
	m.FilterErr = err
	m.clampTo(len(f) + m.pinnedRows())
	m.notifySource()
}

func (m *Model) pinnedRows() int {
	if m.Pinned != nil {
		return 1
	}
	return 0
}

// rows counts the rows of Filtered without ranking them.
func (m *Model) rows() int {
	f, _ := m.match()
	return len(f) + m.pinnedRows()
}

func (m *Model) viewportState(n int) traits.ViewportState {
	return traits.ViewportState{Cursor: m.SelectedIdx, Offset: m.Offset, Total: n, Height: m.page()}
}

func (m *Model) viewportConfig() traits.ViewportConfig {
	return traits.ViewportConfig{ScrollOff: m.ScrollOff, Wrap: m.Wrap}
}

func (m *Model) clamp() { m.clampTo(m.rows()) }

func (m *Model) clampTo(n int) {
	st := traits.ViewportClamp(m.viewportState(n), m.viewportConfig())
	m.SelectedIdx, m.Offset = st.Cursor, st.Offset
}

func haystack(it Item) string {
	return strings.Join(itemTexts(it), " ")
}

// itemTexts are the strings an item draws: title, subtitle, keywords.
func itemTexts(it Item) []string {
	return append([]string{it.Title, it.Subtitle}, it.Keywords...)
}

// match returns the matching items in Items order and a regex error message
// ("" when none). An invalid regex matches everything so the list never
// blanks mid-typing. The query runs through the row query every list shares
// (query.CompileRowQuery): free text over what the item draws, clauses
// such as "status:open" over its Fields.
func (m *Model) match() ([]Item, string) {
	if m.Source != nil {
		return m.sourceMatch()
	}
	items := m.rowFiltered()
	if m.Query == "" {
		return items, ""
	}
	fields := query.RowFieldDefs(m.Query, nil, func(yield func(traits.RowSubject) bool) {
		for _, it := range items {
			if !yield(traits.RowSubject{Fields: it.Fields}) {
				return
			}
		}
	})
	q := query.CompileRowQuery(m.Query, m.mode(), "", fields)
	if q.Err() != "" {
		return items, q.Err()
	}
	var out []Item
	for _, it := range items {
		if q.Match(itemSubject(it)) {
			out = append(out, it)
		}
	}
	return out, ""
}

// filter is match ordered by Rank when it applies; with no Rank, items
// whose title holds the whole query as one phrase come first, so a line of
// several words still puts the entry it names on top. A host-matched picker
// (Source) keeps the host's order.
func (m *Model) filter() ([]Item, string) {
	out, errMsg := m.match()
	if m.Query != "" && m.mode() != MatchRegex && m.Source == nil {
		q := strings.ToLower(m.Query)
		rank := m.Rank
		if rank == nil {
			phrase, _ := traits.CompileFilter(m.Query, MatchSubstring, traits.FilterConfig{})
			rank = func(it Item, _ string) int {
				if phrase.Match(it.Title) {
					return 0
				}
				return 1
			}
		}
		ranked := make([]struct {
			it   Item
			rank int
		}, len(out))
		for i, it := range out {
			ranked[i].it, ranked[i].rank = it, rank(it, q)
		}
		sort.SliceStable(ranked, func(i, j int) bool { return ranked[i].rank < ranked[j].rank })
		for i := range ranked {
			out[i] = ranked[i].it
		}
	}
	return out, errMsg
}

// Filtered returns Pinned (when set) followed by the items matching the
// query, in original order or by Rank.
func (m *Model) Filtered() []Item {
	out, _ := m.filter()
	if m.Pinned != nil {
		return append([]Item{*m.Pinned}, out...)
	}
	return out
}

// Focused returns the highlighted item.
func (m *Model) Focused() (Item, bool) {
	f := m.Filtered()
	if m.SelectedIdx < 0 || m.SelectedIdx >= len(f) {
		return Item{}, false
	}
	return f[m.SelectedIdx], true
}

// ToggleMark toggles the mark of the focused item (MultiSelect only).
func (m *Model) ToggleMark() {
	it, ok := m.Focused()
	if !ok || !m.MultiSelect || (m.Pinned != nil && m.SelectedIdx == 0) {
		return
	}
	if m.Marked == nil {
		m.Marked = map[string]bool{}
	}
	if m.Marked[it.ID] {
		delete(m.Marked, it.ID)
	} else {
		m.Marked[it.ID] = true
	}
}

// visibleIDs returns the IDs of Filtered in row order; the Pinned row is ""
// so trait.select never marks it.
func (m *Model) visibleIDs() []string {
	f := m.Filtered()
	ids := make([]string, len(f))
	for i, it := range f {
		if i < m.pinnedRows() {
			continue
		}
		ids[i] = it.ID
	}
	return ids
}

// MarkedItems returns the marked items in original order.
func (m *Model) MarkedItems() []Item {
	var out []Item
	for _, it := range m.Items {
		if m.Marked[it.ID] {
			out = append(out, it)
		}
	}
	return out
}

func (m *Model) page() int {
	if m.ViewportHeight > 0 {
		return m.ViewportHeight
	}
	if m.PageSize > 0 {
		return m.PageSize
	}
	return DefaultPageSize
}

// stepTraits applies the standard trait.nav/trait.scroll motions (through
// HandleMotion) and, in MultiSelect mode, the trait.select commands; it
// reports whether cmd was one.
func (m *Model) stepTraits(cmd core.Command) bool {
	if m.HandleMotion(cmd) {
		return true
	}
	if !m.MultiSelect {
		return false
	}
	st := traits.SelectState{Marked: m.Marked, VisualActive: m.VisualActive, VisualAnchor: m.VisualAnchor}
	next, _, ok := traits.SelectHandle(st, m.visibleIDs(), m.SelectedIdx, cmd)
	if ok {
		m.Marked, m.VisualActive, m.VisualAnchor = next.Marked, next.VisualActive, next.VisualAnchor
	}
	return ok
}

// HandleCommand applies a picker command. handled reports whether cmd was
// one the picker understands; picked is non-nil only for picker.confirm on a
// focused item (or the first marked item in MultiSelect mode when no item is
// focused).
func (m *Model) HandleCommand(cmd core.Command) (picked *Item, handled bool) {
	if m.stepTraits(cmd) || m.handleNested(cmd) {
		return nil, true
	}
	switch cmd.ID {
	case CmdConfirm:
		return m.confirmed(), true
	case CmdMarkToggle:
		m.ToggleMark()
	case CmdModeCycle:
		m.CycleMatchMode()
	case CmdFilterStart:
		m.Filtering = true
	case CmdFilterStop:
		m.Filtering = false
	case CmdFilterClear:
		m.SetQuery("")
		m.Filtering = false
	default:
		if EditsQuery(cmd.ID) {
			m.line.Sync(m.Query)
			if changed, _ := m.line.HandleCommand(cmd); changed {
				m.Query = m.line.Value()
				m.SelectedIdx = 0
				m.Offset = 0
				m.refresh()
			}
			return nil, true
		}
		return nil, false
	}
	return nil, true
}

// EditsQuery reports whether a command edits a picker's query line: an
// insert, a line break (input.newline), or a Readline command.
func EditsQuery(id string) bool {
	return id == input.CmdInsert || id == input.CmdNewline || input.IsReadlineCommand(id)
}

// confirmed is the item a confirm picks: the focused one, else the first
// marked one of a multi-select picker, else nil.
func (m *Model) confirmed() *Item {
	if it, ok := m.Focused(); ok {
		return &it
	}
	if marked := m.MarkedItems(); m.MultiSelect && len(marked) > 0 {
		return &marked[0]
	}
	return nil
}

func itoa(i int) string { return strconv.Itoa(i) }

// Hash returns a deterministic key over everything that affects the list
// rendering. It is never zero.
func (m *Model) hash(f []Item) uint64 {
	h := fnv.New64a()
	w := func(s string) { h.Write([]byte(s)); h.Write([]byte{0}) }
	w(m.Title)
	w(m.Query)
	w(strconv.FormatBool(m.Filtering))
	w(itoa(m.QueryCursor()))
	w(string(m.mode()))
	w(m.FilterErr)
	w(itoa(m.SelectedIdx))
	w(itoa(m.Offset))
	w(itoa(m.ScrollOff))
	w(itoa(m.ViewportHeight))
	w(m.Placeholder)
	w(strconv.FormatBool(m.MultiSelect))
	w(strconv.FormatBool(m.Multiline))
	w(m.viewTitle())
	for _, c := range m.ViewTrail() {
		w(c.Text() + "|" + c.Command + "|" + itoa(c.Count))
	}
	for _, b := range m.Badges {
		w(b.Text + "|" + b.Tone)
	}
	for _, it := range f {
		w(it.ID)
		w(it.Title)
		w(it.Subtitle)
		w(it.RowToken)
		w(strconv.FormatBool(it.Unread))
		w(strconv.FormatBool(m.Marked[it.ID]))
		for _, b := range it.Badges {
			w(b.Text + "|" + b.Tone)
		}
	}
	if v := h.Sum64(); v != 0 {
		return v
	}
	return 1
}

func (m *Model) props(f []Item, sel int) map[string]any {
	items := make([]any, len(f))
	for i, it := range f {
		label := m.drillLabel(it, it.Title)
		if it.Unread {
			label = "● " + label
		}
		switch {
		case m.MultiSelect && i < m.pinnedRows():
			label = "    " + label // Pinned is never markable; keep columns aligned
		case m.MultiSelect:
			if m.Marked[it.ID] {
				label = "[x] " + label
			} else {
				label = "[ ] " + label
			}
		}
		e := map[string]any{"label": label, "rowToken": it.RowToken}
		if it.Subtitle != "" {
			e["desc"] = it.Subtitle
		}
		if len(it.Badges) > 0 {
			var bs []string
			for _, b := range it.Badges {
				bs = append(bs, b.Text)
			}
			e["badge"] = strings.Join(bs, " ")
			if it.Badges[0].Tone != "" {
				e["tone"] = it.Badges[0].Tone
			}
		}
		items[i] = e
	}
	p := map[string]any{
		"items":     items,
		"query":     m.Query,
		"cursor":    m.QueryCursor(),
		"matchMode": string(m.mode()),
		"selected":  sel,
		"filtering": m.Filtering,
		"multiline": m.Multiline,
	}
	m.viewportProps(p)
	if m.Placeholder != "" {
		p["placeholder"] = m.Placeholder
	}
	return p
}

// View renders the picker as a focusable ui.KindPicker node with ID id. When
// PreviewFn returns a node for the focused item, the result is a split whose
// first child is the picker (still ID id) and whose second is a preview panel.
func (m *Model) View(id string) ui.ViewNode {
	f := m.Filtered()
	m.clampTo(len(f))
	sel := -1
	if len(f) > 0 {
		sel = min(max(m.SelectedIdx, 0), len(f)-1)
	}
	scope := m.Scope
	if scope == "" {
		scope = "picker"
	}
	var ref *core.Ref
	var focused *Item
	if sel >= 0 {
		it := f[sel]
		focused = &it
		if it.Scope != "" {
			scope = it.Scope
		}
		if it.Ref != nil {
			r := *it.Ref
			ref = &r
		}
	}
	facts := traits.MergeFacts(nil, m.Facts)
	facts = traits.MergeFacts(facts, traits.ViewportFacts(m.viewportState(len(f)), m.viewportConfig()))
	facts = traits.MergeFacts(facts, traits.FilterFacts(traits.FilterState{
		Query: m.Query, Cursor: m.QueryCursor(), Active: m.Filtering, Mode: m.mode(), Err: m.FilterErr,
	}, traits.FilterConfig{}))
	facts["queryAtEnd"] = m.QueryCursor() >= len([]rune(m.Query)) // right/ctrl+f cannot move the query cursor
	facts["count"] = len(f) - m.pinnedRows()                      // matching Items; Pinned is not counted
	facts["total"] = len(m.Items)                                 // all Items; Pinned is not one
	facts["pinned"] = m.Pinned != nil
	facts = traits.MergeFacts(facts, m.rowFilterFacts())
	facts["selected"] = sel
	facts = traits.MergeFacts(facts, m.nestedFacts())
	facts["multiSelect"] = m.MultiSelect
	facts["multiline"] = m.Multiline
	facts["marked"] = len(m.MarkedItems())
	if focused != nil {
		facts["focusedId"] = focused.ID
	}
	list := ui.ViewNode{
		ID: id, Kind: ui.KindPicker, Scope: scope,
		Traits: append([]string{traits.TraitNav, traits.TraitScroll, traits.TraitFilter, traits.TraitSelect}, m.nestedTraits()...),
		Ref:    ref, Facts: facts,
		Focusable: true, Title: m.viewTitle(), Badges: m.Badges,
		CacheKey: m.hash(f), Props: m.props(f, sel),
	}
	list.SetTrail(m.ViewTrail())
	if focused != nil && m.PreviewFn != nil {
		if pv := m.PreviewFn(*focused); pv != nil {
			return ui.ViewNode{
				ID: id + ".split", Kind: ui.KindSplit, Ratio: 0.5, Gap: 1,
				Children: []ui.ViewNode{list, {
					ID: id + ".preview", Kind: ui.KindPanel, Title: focused.Title,
					Children: []ui.ViewNode{*pv},
				}},
			}
		}
	}
	return list
}
