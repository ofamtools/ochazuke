package ui

import (
	"slices"
	"strings"

	"ofam.dev/ochazuke/core"
)

// Ancestors returns the path from the focused node up to n (innermost first),
// or nil when focusID is empty or not present in n's subtree.
func (n *ViewNode) Ancestors(focusID string) []*ViewNode {
	if n == nil || focusID == "" {
		return nil
	}
	var path []*ViewNode
	if !findPath(n, focusID, &path) {
		return nil
	}
	slices.Reverse(path)
	return path
}

// ContextFrames returns the context frames contributed by n alone: its own
// Scope/Ref frame (when set) followed by one deduped "trait.<name>" frame per
// trait: the declared Traits, then "trait.filter" when Filter is set,
// "trait.ref" when Ref is set and "trait.overlay" for a KindOverlay.
func (n *ViewNode) ContextFrames() []core.ContextFrame {
	if n == nil {
		return nil
	}
	var frames []core.ContextFrame
	if n.Scope != "" || n.Ref != nil {
		frames = append(frames, n.contextFrame(n.ownScope()))
	}
	scopes := n.traitScopes()
	if len(scopes) == 0 {
		return frames
	}
	facts := n.traitFacts()
	for _, scope := range scopes {
		frames = append(frames, n.traitFrame(scope, facts))
	}
	return frames
}

// Trait scopes a node gains from its own shape, with no declaration.
const (
	traitScopeFilter  = "trait.filter"
	traitScopeRef     = "trait.ref"
	traitScopeOverlay = "trait.overlay"
)

// traitScopes returns n's deduped trait scopes in frame order: the declared
// Traits first (EffectiveTraits: the kind's defaults when the node declares
// none, see kind_traits.go), then the ones derived from the node itself: "trait.filter"
// for a Filter, "trait.ref" for a Ref, "trait.overlay" for a KindOverlay and
// "trait.trail" for a Trail.
func (n *ViewNode) traitScopes() []string {
	var out []string
	add := func(scope string) {
		if scope != "" && !slices.Contains(out, scope) {
			out = append(out, scope)
		}
	}
	for _, tr := range n.EffectiveTraits() {
		add(normalizeTraitScope(tr))
	}
	if n.Filter != nil {
		add(traitScopeFilter)
	}
	if n.Ref != nil {
		add(traitScopeRef)
	}
	if n.Kind == KindOverlay {
		add(traitScopeOverlay)
	}
	if len(n.TrailCrumbs()) > 0 {
		add(traitScopeTrail)
	}
	return out
}

// Isolates reports whether n is an isolation boundary: a KindOverlay, or any
// node whose "isolate" fact is true. Nothing outside the boundary enters the
// context chain of a focus inside it, and the topmost boundary that holds a
// focusable node traps the focus (see ContextChain and Focusables).
func (n *ViewNode) Isolates() bool {
	return n != nil && (n.Kind == KindOverlay || n.Facts["isolate"] == true)
}

// IsCollectionKind reports whether kind draws a collection of rows or
// items (a table, tree or picker).
func IsCollectionKind(kind string) bool {
	switch kind {
	case KindTable, KindTree, KindPicker:
		return true
	default:
		return false
	}
}

// traitFacts returns the node's facts plus the derived fact "collection"
// (IsCollectionKind of its kind), which trait rows read to choose between
// filter and search, and with a Trail the trail facts (trailDepth,
// trailPath). A fact the node sets itself wins.
func (n *ViewNode) traitFacts() map[string]any {
	if _, ok := n.Facts["collection"]; ok && len(n.TrailCrumbs()) == 0 {
		return n.Facts
	}
	out := make(map[string]any, len(n.Facts)+3)
	out["collection"] = IsCollectionKind(n.Kind)
	n.trailFacts(out)
	for k, v := range n.Facts {
		out[k] = v
	}
	return out
}

func (n *ViewNode) traitFrame(scope string, facts map[string]any) core.ContextFrame {
	f := n.contextFrame(scope)
	f.Facts = facts
	return f
}

// ContextChain derives the modal context chain for the focused node: for each
// ancestor (innermost first), the node's own frame (when Scope or Ref is set)
// followed by one frame per declared trait ("trait.<name>"), then the app frame.
//
// A frame's Scope is the node's Scope, or its Ref.Kind when only a Ref is set.
// Heterogeneous cards in one feed therefore yield different inner frames with
// no per-row registration. An unknown or empty focusID yields only the app frame.
//
// The walk stops after the first isolation boundary (see Isolates): the
// boundary's own frames are the last before the app frame, so no scope or
// fact of what lies behind an open overlay reaches the chain.
func ContextChain(root ViewNode, focusID string, appFacts map[string]any) []core.ContextFrame {
	var chain []core.ContextFrame
	for _, n := range root.Ancestors(focusID) {
		chain = append(chain, n.ContextFrames()...)
		if n.Isolates() {
			break
		}
	}
	return append(chain, core.ContextFrame{Scope: "app", Facts: appFacts})
}

// ResolveFilterSpec walks root.Ancestors(focusID) innermost-first and returns
// the nearest declared FilterSpec together with its effective registry ID
// (spec.ID when non-empty, otherwise the declaring node's ID). Works uniformly
// across pages, trees, tables, show panels, and modals with zero ID switches.
// Like ContextChain, the walk stops after the first isolation boundary, so a
// focus inside an overlay never resolves the filter of the page behind it.
func ResolveFilterSpec(root ViewNode, focusID string) (*FilterSpec, string) {
	for _, n := range root.Ancestors(focusID) {
		if spec, id := n.filterSpec(); spec != nil {
			return spec, id
		}
		if n.Isolates() {
			break
		}
	}
	return nil, ""
}

// filterSpec returns a copy of n's FilterSpec with its effective registry ID
// filled in, or nil when n declares none or it has no ID to register under.
func (n *ViewNode) filterSpec() (*FilterSpec, string) {
	if n.Filter == nil {
		return nil, ""
	}
	id := n.Filter.ID
	if id == "" {
		id = n.ID
	}
	if id == "" {
		return nil, ""
	}
	cp := *n.Filter
	cp.ID = id
	return &cp, id
}

func (n *ViewNode) ownScope() string {
	if n.Scope != "" {
		return n.Scope
	}
	if n.Ref != nil {
		return n.Ref.Kind
	}
	return ""
}

func (n *ViewNode) contextFrame(scope string) core.ContextFrame {
	var subject *core.Ref
	if n.Ref != nil {
		ref := *n.Ref
		subject = &ref
	}
	return core.ContextFrame{
		Scope:   scope,
		NodeID:  n.ID,
		Subject: subject,
		Facts:   n.Facts,
		Label:   n.Title,
	}
}

func normalizeTraitScope(tr string) string {
	if tr == "" {
		return ""
	}
	if strings.HasPrefix(tr, "trait.") {
		return tr
	}
	return "trait." + tr
}
