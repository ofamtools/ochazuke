package bindings

import (
	"cmp"
	_ "embed"
	"encoding/json"
	"fmt"
	"maps"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/tree"
)

// Help section orders (HelpOptions.Order).
const (
	HelpOrderSpecificFirst = "specific-first"
	HelpOrderGeneralFirst  = "general-first"
)

// HelpOptions are the help's settings. The values change grouping and order
// inside the one help outline; none of them selects another renderer.
type HelpOptions struct {
	// GroupByVerb puts the rows of a section under one sub-heading per verb
	// id prefix ("record", "ui.picker", "filter").
	GroupByVerb bool `json:"groupByVerb"`
	// Order is HelpOrderSpecificFirst (the context chain from the focused
	// thing out, as keys resolve) or HelpOrderGeneralFirst (the reverse).
	Order string `json:"order"`
	// ShowOverridden lists rows a more specific row takes the key from,
	// dimmed and marked with what overrides them.
	ShowOverridden bool `json:"showOverridden"`
}

// DefaultHelpOptions groups by verb, puts the most specific section first and
// shows overridden rows.
func DefaultHelpOptions() HelpOptions {
	return HelpOptions{GroupByVerb: true, Order: HelpOrderSpecificFirst, ShowOverridden: true}
}

// HelpLabels name the help's sections. They are data (help_labels.json);
// a host adds or replaces rows with Merge.
type HelpLabels struct {
	Scopes  map[string]string `json:"scopes"`
	Kinds   map[string]string `json:"kinds"`
	Modes   map[string]string `json:"modes"`
	Subject string            `json:"subject"`
	Capture string            `json:"capture"`
	Layer   string            `json:"layer"`
}

//go:embed help_labels.json
var helpLabelsJSON []byte

// DefaultHelpLabels returns the shipped section labels.
func DefaultHelpLabels() HelpLabels {
	var l HelpLabels
	if err := json.Unmarshal(helpLabelsJSON, &l); err != nil {
		panic("bindings: help_labels.json: " + err.Error())
	}
	return l
}

// Merge returns l with every non-empty row of over on top.
func (l HelpLabels) Merge(over HelpLabels) HelpLabels {
	out := l
	for _, m := range []struct {
		dst *map[string]string
		src map[string]string
	}{{&out.Scopes, over.Scopes}, {&out.Kinds, over.Kinds}, {&out.Modes, over.Modes}} {
		merged := maps.Clone(*m.dst)
		if merged == nil {
			merged = map[string]string{}
		}
		maps.Copy(merged, m.src)
		*m.dst = merged
	}
	for _, s := range []struct {
		dst *string
		src string
	}{{&out.Subject, over.Subject}, {&out.Capture, over.Capture}, {&out.Layer, over.Layer}} {
		if s.src != "" {
			*s.dst = s.src
		}
	}
	return out
}

func fill(tmpl string, vars map[string]string) string {
	for k, v := range vars {
		tmpl = strings.ReplaceAll(tmpl, "{"+k+"}", v)
	}
	return tmpl
}

// frameTitle names one chain level from its own data.
func (l HelpLabels) frameTitle(f core.ContextFrame) string {
	vars := map[string]string{"scope": f.Scope, "title": f.Label}
	if f.Subject != nil {
		kind := f.Subject.Kind
		if label := l.Kinds[kind]; label != "" {
			kind = label
		}
		vars["kind"] = kind
	}
	if t, ok := l.scopeRow(f.Scope); ok {
		return fill(t, vars)
	}
	if f.Subject != nil && l.Subject != "" {
		return fill(l.Subject, vars)
	}
	if f.Label != "" {
		return f.Label
	}
	return f.Scope
}

// scopeRow finds the scope's row: an exact key, else the longest key ending
// in * whose prefix the scope starts with.
func (l HelpLabels) scopeRow(scope string) (string, bool) {
	if t, ok := l.Scopes[scope]; ok {
		return t, true
	}
	best, found := "", ""
	for k, t := range l.Scopes {
		if p, ok := strings.CutSuffix(k, "*"); ok && strings.HasPrefix(scope, p) && len(p) >= len(best) {
			best, found = p, t
		}
	}
	return found, found != ""
}

func (l HelpLabels) modeTitle(km *core.Keymap, mode string) string {
	if label := km.ModeLabel(mode); label != mode {
		return label
	}
	if label, ok := l.Modes[mode]; ok {
		return label
	}
	return mode
}

// HelpSource is one listing the help shows: a query, and the keys that lead
// to it (a leader layer's trigger) or "".
type HelpSource struct {
	Query     core.KeyQuery
	KeyPrefix string
}

// HelpEntry is one row of the help: a verb with every key that reaches it in
// one section, or a row a more specific one overrides.
type HelpEntry struct {
	Section    string
	Group      string
	Keys       []string
	Binding    core.Binding
	Overridden bool
	OverBy     string // "key verb · section" of the row that takes the key
}

// Verb is the entry's verb as the help draws it: the command with a single
// fixed argument ("record.new note"), a pushed layer or an alias target.
func (e HelpEntry) Verb() string { return verbText(e.Binding) }

// Help is the bindings help as an outline: sections in context-chain order,
// verb-prefix groups inside them, one row per verb. Its Tree is the shared
// tree widget, so folding, motions, the "/" filter and cursor-on-match are
// the tree's.
type Help struct {
	Tree    *tree.Model
	entries map[string]HelpEntry
}

// QueryFields are the field clauses the help's "/" understands.
var QueryFields = []string{"key", "verb", "mode", "scope", "when", "hint", "status", "as", "section", "group"}

// headingText is a section or group heading's filter text: a NUL, which no
// typed query holds.
const headingText = "\x00"

type helpSection struct {
	key, title string
	rows       []HelpEntry
	// level is the chain position, pos the order the section met in its
	// source, source the source's index: sections sort by them, so a
	// layer's sections sit beside the same level of the plain query.
	level, pos, source int
}

// sectionSet keeps the sections in first-seen order.
type sectionSet struct {
	list  []*helpSection
	index map[string]*helpSection
}

func (ss *sectionSet) get(key, title string, level, source int) *helpSection {
	if sec := ss.index[key]; sec != nil {
		return sec
	}
	pos := 0
	for _, other := range ss.list {
		if other.source == source {
			pos++
		}
	}
	sec := &helpSection{key: key, title: title, level: level, pos: pos, source: source}
	ss.index[key] = sec
	ss.list = append(ss.list, sec)
	return sec
}

// addSource adds one source's listing: a section per chain level, pass and
// mode, in listing order.
func (ss *sectionSet) addSource(km *core.Keymap, si int, src HelpSource, labels HelpLabels, opts HelpOptions) {
	q := src.Query
	listed := km.Listing(q)
	titles := make([]string, len(listed))
	for i, l := range listed {
		titles[i] = sectionTitle(km, q, labels, l, src.KeyPrefix)
	}
	for i, l := range listed {
		b := l.Binding
		if b.Unbind || !continues(b, q.Input.Prefix) || l.Over >= 0 && (!opts.ShowOverridden || sameRow(listed[l.Over].Binding, b)) {
			continue
		}
		sec := ss.get(sectionKey(si, l, len(q.Chain)), titles[i], l.Level, si)
		e := HelpEntry{Section: sec.title, Group: verbGroup(b), Keys: []string{src.KeyPrefix + keyText(b)}, Binding: b}
		if l.Over >= 0 {
			e.Overridden, e.OverBy = true, overText(listed[l.Over].Binding, titles[l.Over])
		}
		sec.add(e)
	}
}

// sectionKey is one section per source, pass and chain level; the any-scope
// level, which holds most rows, has one section per mode.
func sectionKey(source int, l core.Listed, chainLen int) string {
	mode := ""
	if l.Level >= chainLen {
		mode = l.Binding.Mode
	}
	return fmt.Sprintf("%d/%d/%t/%s", source, l.Level, l.Capture, mode)
}

// sameRow reports whether over is b itself, met again at an outer level
// whose scope repeats an inner one (two nodes with one scope): that is not
// an override, so the copy is not listed.
func sameRow(over, b core.Binding) bool { return reflect.DeepEqual(over, b) }

// overText names the row that takes a key: "key verb · section".
func overText(over core.Binding, section string) string {
	what := verbText(over)
	if over.Unbind {
		what = "unbind"
	}
	return keyText(over) + " " + what + " · " + section
}

// NewHelp builds the help from the keymap's own listing of each source
// (core.Keymap.Listing), so the order is the resolver's: the focused thing's
// level first, the any-scope modes last.
func NewHelp(km *core.Keymap, sources []HelpSource, labels HelpLabels, opts HelpOptions) *Help {
	ss := &sectionSet{index: map[string]*helpSection{}}
	for si, src := range sources {
		ss.addSource(km, si, src, labels, opts)
	}
	slices.SortStableFunc(ss.list, func(a, b *helpSection) int {
		return cmp.Or(cmp.Compare(a.level, b.level), cmp.Compare(a.pos, b.pos), cmp.Compare(a.source, b.source))
	})
	if opts.Order == HelpOrderGeneralFirst {
		slices.Reverse(ss.list)
	}
	h := &Help{entries: map[string]HelpEntry{}}
	var nodes []tree.Node
	for i, sec := range ss.list {
		nodes = append(nodes, h.sectionNode("s"+strconv.Itoa(i), sec, opts))
	}
	h.Tree = tree.New(nodes)
	h.Tree.PageSize = 30
	if first := h.firstRow(nodes); first != "" {
		h.Tree.SelectedID = first
	}
	return h
}

func (h *Help) firstRow(nodes []tree.Node) string {
	for _, n := range nodes {
		if _, ok := h.entries[n.ID]; ok {
			return n.ID
		}
		if id := h.firstRow(n.Children); id != "" {
			return id
		}
	}
	return ""
}

// add merges e into the row of the same verb and override state, else
// appends it.
func (s *helpSection) add(e HelpEntry) {
	for i, r := range s.rows {
		if r.Overridden == e.Overridden && r.OverBy == e.OverBy && sameAction(&r.Binding, &e.Binding) && r.Binding.As == e.Binding.As && r.Binding.Hint == e.Binding.Hint {
			if !slices.Contains(r.Keys, e.Keys[0]) {
				s.rows[i].Keys = append(s.rows[i].Keys, e.Keys[0])
			}
			return
		}
	}
	s.rows = append(s.rows, e)
}

// sortRows orders a section's rows by group (when grouping), verb, then key.
func sortRows(rows []HelpEntry, byGroup bool) []HelpEntry {
	rows = slices.Clone(rows)
	slices.SortStableFunc(rows, func(a, b HelpEntry) int {
		if c := strings.Compare(a.Group, b.Group); byGroup && c != 0 {
			return c
		}
		if c := strings.Compare(a.Verb(), b.Verb()); c != 0 {
			return c
		}
		return strings.Compare(a.Keys[0], b.Keys[0])
	})
	return rows
}

func (h *Help) sectionNode(id string, sec *helpSection, opts HelpOptions) tree.Node {
	rows := sortRows(sec.rows, opts.GroupByVerb)
	width := 0
	for _, r := range rows {
		width = max(width, len([]rune(strings.Join(r.Keys, keySep))))
	}
	// Headings match no query of their own (headingText): the filter keeps
	// them as the context of the rows that match, and the cursor lands on a
	// row. Every row carries its section and group, so section: and group:
	// clauses and free text over a title narrow to that section's rows.
	n := tree.Node{ID: id, Label: sec.title, Tone: "accent", SearchText: headingText, Facts: map[string]any{"helpSection": true}}
	for j, r := range rows {
		leaf := h.rowNode(id+"/r"+strconv.Itoa(j), r, width)
		if !opts.GroupByVerb || r.Group == "" {
			n.Children = append(n.Children, leaf)
			continue
		}
		gid := id + "/g:" + r.Group
		if last := len(n.Children) - 1; last < 0 || n.Children[last].ID != gid {
			n.Children = append(n.Children, tree.Node{ID: gid, Label: r.Group + ".*", Tone: "muted", SearchText: headingText, Facts: map[string]any{"helpGroup": true}})
		}
		last := &n.Children[len(n.Children)-1]
		last.Children = append(last.Children, leaf)
	}
	return n
}

func (h *Help) rowNode(id string, e HelpEntry, width int) tree.Node {
	h.entries[id] = e
	b := e.Binding
	keys := strings.Join(e.Keys, keySep)
	label := keys + strings.Repeat(" ", max(0, width-len([]rune(keys)))) + "  " + e.Verb()
	verbAt := len([]rune(label)) - len([]rune(e.Verb()))
	if b.Hint != "" {
		label += "  " + b.Hint
	}
	status := ""
	tone := ""
	spans := []ui.ToneSpan{{From: 0, To: len([]rune(keys)), Tone: "accent"}, {From: verbAt + len([]rune(e.Verb())), Tone: "muted"}}
	if e.Overridden {
		status, tone = "overridden", "muted"
		label += "  · overridden by " + e.OverBy
		spans = nil
	}
	scope, mode := b.Scope, b.Mode
	fields := map[string]any{"key": keys, "verb": e.Verb(), "mode": mode, "scope": scope, "when": b.When, "hint": b.Hint,
		"status": status, "as": b.As, "section": e.Section, "group": e.Group}
	search := []string{label, e.Section, e.Group, mode, scope, b.When}
	return tree.Node{ID: id, Label: label, LabelSpans: spans, Tone: tone, Fields: fields, SearchText: strings.Join(search, "\n"),
		Facts: map[string]any{"overridden": e.Overridden}}
}

// Entry returns the help row of a tree node ID.
func (h *Help) Entry(id string) (HelpEntry, bool) {
	e, ok := h.entries[id]
	return e, ok
}

// Focused returns the row under the cursor; false on a section or group
// heading.
func (h *Help) Focused() (HelpEntry, bool) {
	row, ok := h.Tree.Focused()
	if !ok {
		return HelpEntry{}, false
	}
	return h.Entry(row.ID)
}

// View renders the outline. It declares a filter, so "/" narrows it through
// the host's filter trait.
func (h *Help) View(id string) ui.ViewNode {
	v := h.Tree.View(id)
	v.Filter = &ui.FilterSpec{ID: id, Fields: QueryFields}
	return v
}

func sectionTitle(km *core.Keymap, q core.KeyQuery, labels HelpLabels, l core.Listed, prefix string) string {
	mode := labels.modeTitle(km, l.Binding.Mode)
	var title string
	if l.Level >= len(q.Chain) {
		title = mode
	} else {
		title = labels.frameTitle(q.Chain[l.Level])
	}
	if l.Capture && labels.Capture != "" {
		title = fill(labels.Capture, map[string]string{"title": title})
	}
	if p := strings.TrimSpace(prefix); p != "" && labels.Layer != "" {
		title = fill(labels.Layer, map[string]string{"title": title, "keys": p})
	}
	return title
}

// continues reports whether b is reachable after the pending prefix: every
// row when nothing is pending, else a keyed row that extends it.
func continues(b core.Binding, prefix []string) bool {
	if len(prefix) == 0 {
		return true
	}
	return len(b.Keys) > len(prefix) && reflect.DeepEqual(b.Keys[:len(prefix)], prefix)
}

func keyText(b core.Binding) string {
	if b.Class != "" {
		return "<" + b.Class + ">"
	}
	return strings.Join(b.Keys, " ")
}

// verbText is the verb with one fixed argument, so two rows of one command
// stay apart ("record.new note").
func verbText(b core.Binding) string {
	v := bindingTarget(b)
	if b.Layer != nil || b.As != "" || len(b.Args) != 1 {
		return v
	}
	for k, a := range b.Args {
		if s := fmt.Sprint(a); k != "via" && !strings.HasPrefix(s, "$") {
			v += " " + s
		}
	}
	return v
}

// verbGroup is the verb id without its last segment: "record" for
// record.star, "ui.picker" for ui.picker.next; "" for a one-word verb,
// which sits in its section with no group heading.
func verbGroup(b core.Binding) string {
	id := b.Command
	switch {
	case b.Layer != nil:
		return "layer"
	case b.As != "":
		return "alias"
	}
	if i := strings.LastIndex(id, "."); i > 0 {
		return id[:i]
	}
	return ""
}

// Find returns the ID of the first drawn row match accepts, for a host or a
// test that moves the cursor to a verb (Tree.SelectedID).
func (h *Help) Find(match func(HelpEntry) bool) (string, bool) {
	for _, r := range h.Tree.Flatten() {
		if e, ok := h.entries[r.ID]; ok && match(e) {
			return r.ID, true
		}
	}
	return "", false
}

// keySep separates a verb's keys in its row: a space already joins the
// strokes of one sequence ("g g").
const keySep = ", "
