package ui

import (
	"encoding/json"
	"errors"
	"fmt"
	"hash/fnv"
	"slices"
	"strconv"

	"ofam.dev/ochazuke/expr"
)

// OverrideRule changes every node it matches in a built view tree. A rule
// matches by ID (the node's ID, or its synthetic path ID "~/0/2" when it has
// none), by When (an expression over the node), or both; a rule with
// neither matches every node. Set and Unset change any path in the node's
// JSON form, so every ViewNode field is reachable, including facts, props,
// box, kind, traits and children. Parent and Index move the node.
type OverrideRule struct {
	// ID matches a node's ID (a fast map lookup).
	ID string `json:"id,omitempty"`
	// When is an expr predicate over the caller's env plus "node": {id,
	// kind, scope, ref: {kind, id}, traits (effective), facts, title, path,
	// focusable}.
	When string `json:"when,omitempty"`
	// Set maps a JSON path to its new value. Path segments are separated by
	// "."; a number indexes an array (one past the end appends); "\." is a
	// literal dot inside a key. Examples: "traits", "props.scrollOff",
	// "facts.atBottom", "box.fixedW", "props.rows.41.title". A path to a
	// field the ViewNode schema does not have (say "box.offsetX" before
	// the layout reads one) is kept in the rule and its provenance but has
	// no effect on the node until the schema gains the field: rules are
	// data, so they start applying with no change once it does.
	Set map[string]any `json:"set,omitempty"`
	// Unset lists JSON paths to remove (an array element is removed).
	Unset []string `json:"unset,omitempty"`
	// Parent moves the matched node under the node with this ID; Index is
	// its position among the new parent's children (nil appends; out of
	// range clamps).
	Parent string `json:"parent,omitempty"`
	Index  *int   `json:"index,omitempty"`
	// Source labels where the rule came from ("tweak:<name>"); it is what
	// Provenance reports.
	Source string `json:"source,omitempty"`
}

// Provenance says, for each node ID (real or synthetic path ID) a rule
// changed, which rule source set each path. A moved node reports "parent"
// (and "index" when the rule sets one).
type Provenance map[string]map[string]string

func (p Provenance) note(id, path, source string) {
	m := p[id]
	if m == nil {
		m = map[string]string{}
		p[id] = m
	}
	m[path] = source
}

// Overrides is a compiled rule set: compile once per rule-set change, apply
// on every frame.
type Overrides struct {
	rules   []compiledRule
	byID    map[string][]int // rule indexes with an ID and no When
	scan    []int            // rule indexes that need a per-node test
	hasWhen bool
	hasMove bool
	hash    uint64
}

type compiledRule struct {
	OverrideRule
	when     expr.Expr
	set      [][]string // parsed Set paths, sorted by their source text
	setKeys  []string
	unset    [][]string
	children bool // a Set or Unset path starts at "children"
}

// CompileOverrides compiles rules. A rule whose When does not parse is
// left out and its error returned (joined with the others); the rest still
// apply.
func CompileOverrides(rules []OverrideRule) (*Overrides, error) {
	o := &Overrides{byID: map[string][]int{}}
	var errs []error
	for i, r := range rules {
		cr, err := compileRule(r)
		if err != nil {
			errs = append(errs, fmt.Errorf("override rule %d (%s): %w", i, r.Source, err))
			continue
		}
		k := len(o.rules)
		o.rules = append(o.rules, cr)
		switch {
		case r.When == "" && r.ID != "":
			o.byID[r.ID] = append(o.byID[r.ID], k)
		default:
			o.scan = append(o.scan, k)
			o.hasWhen = o.hasWhen || r.When != ""
		}
		o.hasMove = o.hasMove || r.Parent != ""
	}
	o.hash = rulesHash(o.rules)
	return o, errors.Join(errs...)
}

func compileRule(r OverrideRule) (compiledRule, error) {
	w, err := expr.Parse(r.When)
	if err != nil {
		return compiledRule{}, fmt.Errorf("when: %w", err)
	}
	cr := compiledRule{OverrideRule: r, when: w}
	for k := range r.Set {
		cr.setKeys = append(cr.setKeys, k)
	}
	slices.Sort(cr.setKeys)
	for _, k := range cr.setKeys {
		p := splitPath(k)
		cr.set = append(cr.set, p)
		cr.children = cr.children || p[0] == "children"
	}
	for _, k := range r.Unset {
		p := splitPath(k)
		cr.unset = append(cr.unset, p)
		cr.children = cr.children || p[0] == "children"
	}
	return cr, nil
}

func rulesHash(rules []compiledRule) uint64 {
	h := fnv.New64a()
	for _, r := range rules {
		b, _ := json.Marshal(r.OverrideRule)
		h.Write(b)
		h.Write([]byte{0})
	}
	return h.Sum64() | 1
}

// Len is the number of compiled rules.
func (o *Overrides) Len() int {
	if o == nil {
		return 0
	}
	return len(o.rules)
}

// Hash identifies the compiled rule set; it is what Apply mixes into the
// CacheKey of every node it changes and of each keyed ancestor.
func (o *Overrides) Hash() uint64 {
	if o == nil {
		return 0
	}
	return o.hash
}

// ApplyOverrides compiles rules and applies them to root (see
// Overrides.Apply). Rules that do not compile are skipped; use
// CompileOverrides to see why, and to compile once for many frames.
func ApplyOverrides(root ViewNode, rules []OverrideRule, env map[string]any) (ViewNode, Provenance) {
	o, _ := CompileOverrides(rules)
	return o.Apply(root, env)
}

// Apply returns root with the rules applied, in rule order (a later rule
// wins on the same path), and the provenance of every change. root is not
// mutated: only changed nodes and their ancestors are copied, so memoized
// trees stay as they were. env is the caller's expression environment
// (page, modal, settings, ...); Apply adds "node" for each node.
func (o *Overrides) Apply(root ViewNode, env map[string]any) (ViewNode, Provenance) {
	prov := Provenance{}
	if o.Len() == 0 {
		return root, prov
	}
	w := &overrideWalk{o: o, prov: prov}
	if o.hasWhen {
		w.env = make(map[string]any, len(env)+1)
		for k, v := range env {
			w.env[k] = v
		}
	}
	rootPath := "~"
	if root.Kind == KindOverlay {
		rootPath = "~/0" // Render wraps an overlay root (effectiveRoot)
	}
	out, _ := w.walk(root, rootPath)
	if o.hasMove {
		out = w.moves(out)
	}
	return out, prov
}

type overrideWalk struct {
	o     *Overrides
	prov  Provenance
	env   map[string]any
	moved []pendingMove
}

type pendingMove struct {
	id   string // the node's ID (real or path) after pass one
	rule *compiledRule
}

// walk applies the matching rules to n, then to its children.
func (w *overrideWalk) walk(n ViewNode, path string) (ViewNode, bool) {
	changed := false
	if hits := w.match(&n, path); len(hits) > 0 {
		n, changed = w.apply(n, path, hits)
	}
	var kids []ViewNode
	for i := range n.Children {
		c, ch := w.walk(n.Children[i], path+"/"+strconv.Itoa(i))
		if !ch {
			continue
		}
		if kids == nil {
			kids = slices.Clone(n.Children)
		}
		kids[i] = c
		changed = true
	}
	if kids != nil {
		n.Children = kids
	}
	if changed && n.CacheKey != 0 {
		n.CacheKey = stamp(n.CacheKey, int(w.o.hash), int(w.o.hash>>32))
	}
	return n, changed
}

// match returns the indexes of the rules matching n, in rule order.
func (w *overrideWalk) match(n *ViewNode, path string) []int {
	id := nodeID(n, path)
	hits := slices.Clone(w.o.byID[id])
	if len(w.o.scan) == 0 {
		return hits
	}
	if w.env != nil {
		w.env["node"] = overrideNodeEnv(n, path)
	}
	for _, k := range w.o.scan {
		r := &w.o.rules[k]
		if r.ID != "" && r.ID != id {
			continue
		}
		if r.When != "" && !r.when.Eval(w.env) {
			continue
		}
		hits = append(hits, k)
	}
	if len(hits) > 1 {
		slices.Sort(hits)
	}
	return hits
}

func overrideNodeEnv(n *ViewNode, path string) map[string]any {
	m := map[string]any{
		"id":        nodeID(n, path),
		"kind":      n.Kind,
		"scope":     n.Scope,
		"traits":    n.EffectiveTraits(),
		"facts":     n.Facts,
		"title":     n.Title,
		"path":      path,
		"focusable": n.Focusable,
	}
	if n.Ref != nil {
		m["ref"] = map[string]any{"kind": n.Ref.Kind, "id": n.Ref.ID}
	}
	return m
}

// apply sets and unsets the paths of the matched rules on n's JSON form,
// and queues their moves. It reports whether n changed: a rule that only
// moves leaves the node as it is in this pass.
func (w *overrideWalk) apply(n ViewNode, path string, hits []int) (ViewNode, bool) {
	withKids, edits := w.shape(hits)
	if !edits {
		w.queueMoves(nodeID(&n, path), hits)
		return n, false
	}
	doc, ok := nodeDoc(n, withKids)
	if !ok {
		return n, false
	}
	doc, notes := w.edit(doc, hits)
	out, ok := docNode(doc, n, withKids)
	if !ok {
		return n, false
	}
	id := nodeID(&out, path)
	for _, nt := range notes {
		w.prov.note(id, nt[0], nt[1])
	}
	w.queueMoves(id, hits)
	return out, true
}

// shape reports whether the hits touch children and whether they edit
// paths at all.
func (w *overrideWalk) shape(hits []int) (withKids, edits bool) {
	for _, k := range hits {
		r := &w.o.rules[k]
		withKids = withKids || r.children
		edits = edits || len(r.set) > 0 || len(r.unset) > 0
	}
	return withKids, edits
}

// edit runs the hits' Set and Unset paths on doc, copying on write, and
// returns the new doc and the (path, source) pairs that took effect.
func (w *overrideWalk) edit(doc map[string]any, hits []int) (map[string]any, [][2]string) {
	var notes [][2]string
	for _, k := range hits {
		r := &w.o.rules[k]
		for i, p := range r.set {
			if nv, ok := setIn(doc, p, r.Set[r.setKeys[i]]); ok {
				doc, notes = nv.(map[string]any), append(notes, [2]string{r.setKeys[i], r.Source})
			}
		}
		for i, p := range r.unset {
			if nv, ok := unsetIn(doc, p); ok {
				doc, notes = nv.(map[string]any), append(notes, [2]string{r.Unset[i], r.Source})
			}
		}
	}
	return doc, notes
}

// queueMoves queues pass two's move of node id for each hit rule with a
// Parent.
func (w *overrideWalk) queueMoves(id string, hits []int) {
	for _, k := range hits {
		if r := &w.o.rules[k]; r.Parent != "" {
			w.moved = append(w.moved, pendingMove{id: id, rule: r})
		}
	}
}

// moves runs pass two: each node a rule gave a Parent is detached and
// inserted under that parent. A move into the node's own subtree, or to a
// parent that is not in the tree, leaves the node where it is.
func (w *overrideWalk) moves(root ViewNode) ViewNode {
	for _, m := range w.moved {
		var ok bool
		if root, ok = moveNode(root, m.id, m.rule.Parent, m.rule.Index, w.o.hash); !ok {
			continue
		}
		w.prov.note(m.id, "parent", m.rule.Source)
		if m.rule.Index != nil {
			w.prov.note(m.id, "index", m.rule.Source)
		}
	}
	return root
}

func moveNode(root ViewNode, id, parent string, index *int, hash uint64) (ViewNode, bool) {
	rootPath := "~"
	if root.Kind == KindOverlay {
		rootPath = "~/0"
	}
	from := locate(&root, rootPath, id)
	to := locate(&root, rootPath, parent)
	if len(from) == 0 || to == nil || isPrefix(from, to) {
		return root, false
	}
	node := *nodeAt(&root, from)
	root = cowEdit(root, from[:len(from)-1], hash, func(p *ViewNode) {
		i := from[len(from)-1]
		p.Children = slices.Delete(slices.Clone(p.Children), i, i+1)
	})
	// The removal shifts later siblings of the moved node down by one.
	if d := len(from) - 1; len(to) > d && isPrefix(from[:d], to) && to[d] > from[d] {
		to = slices.Clone(to)
		to[d]--
	}
	return cowEdit(root, to, hash, func(p *ViewNode) {
		at := len(p.Children)
		if index != nil {
			at = min(max(*index, 0), len(p.Children))
		}
		p.Children = slices.Insert(slices.Clone(p.Children), at, node)
	}), true
}

// locate returns the child-index path of the node whose ID (real or
// synthetic, from path) is id; nil when absent; an empty path is the root.
func locate(n *ViewNode, path, id string) []int {
	if nodeID(n, path) == id {
		return []int{}
	}
	for i := range n.Children {
		if sub := locate(&n.Children[i], path+"/"+strconv.Itoa(i), id); sub != nil {
			return append([]int{i}, sub...)
		}
	}
	return nil
}

func nodeAt(n *ViewNode, idx []int) *ViewNode {
	for _, i := range idx {
		n = &n.Children[i]
	}
	return n
}

func isPrefix(prefix, of []int) bool {
	return len(prefix) <= len(of) && slices.Equal(prefix, of[:len(prefix)])
}

// cowEdit copies the nodes along idx, runs fn on the last one and mixes
// hash into the CacheKey of every keyed node on the way.
func cowEdit(n ViewNode, idx []int, hash uint64, fn func(*ViewNode)) ViewNode {
	if len(idx) == 0 {
		fn(&n)
	} else {
		kids := slices.Clone(n.Children)
		kids[idx[0]] = cowEdit(kids[idx[0]], idx[1:], hash, fn)
		n.Children = kids
	}
	if n.CacheKey != 0 {
		n.CacheKey = stamp(n.CacheKey, int(hash), int(hash>>32))
	}
	return n
}
