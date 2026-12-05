package ui

import (
	_ "embed"
	"encoding/json"
	"slices"

	"ofam.dev/ochazuke/traits"
)

// KindSpec is one row of the kind table (kind_traits.json): what the kind
// draws, the traits a node of the kind declares when it declares none, the
// shape the generic node adapter (NodeTargets) reads to move its cursor or
// offset, and the facts and props the kind's nodes carry and read. It is
// also the component descriptor (ComponentSpecs): one table per kind.
type KindSpec struct {
	// Description says what a node of the kind draws.
	Description string `json:"description,omitempty"`
	// Traits are the kind's default traits. An empty list means the kind
	// declares none (Note says why).
	Traits []string `json:"traits"`
	// AnyNode applies Traits to every node of the kind; without it only a
	// focusable node gets them.
	AnyNode bool `json:"anyNode,omitempty"`
	// Mode is the adapter's viewport mode: "cursor" (default; Cursor and
	// Items name the props) or "offset" (the drawn offset moves).
	Mode string `json:"mode,omitempty"`
	// Cursor names the prop holding the cursor index ("selected", "active").
	Cursor string `json:"cursor,omitempty"`
	// Items names the prop holding the item list ("rows", "nodes").
	Items string `json:"items,omitempty"`
	// Children names an item's nested item list; Open names the item key
	// that hides its children when false (absent counts as open).
	Children string `json:"children,omitempty"`
	Open     string `json:"open,omitempty"`
	// Note says what the row means, for readers of the table.
	Note string `json:"note,omitempty"`
	// Facts are the facts the kind's context frames carry.
	Facts []traits.FactSpec `json:"facts,omitempty"`
	// Props are the ViewNode.Props keys the kind reads.
	Props []PropSpec `json:"props,omitempty"`
}

//go:embed kind_traits.json
var kindTraitsJSON []byte

// DefaultKindTraits returns a fresh copy of the library's kind table, loaded
// from the embedded kind_traits.json.
func DefaultKindTraits() map[string]KindSpec {
	t, err := ParseKindTraits(kindTraitsJSON)
	if err != nil {
		panic("ui: embedded kind_traits.json: " + err.Error())
	}
	return t
}

// ParseKindTraits parses a kind table in the kind_traits.json shape
// ({"<kind>": KindSpec}), so an app can load its own table through the same
// reader.
func ParseKindTraits(data []byte) (map[string]KindSpec, error) {
	var t map[string]KindSpec
	if err := json.Unmarshal(data, &t); err != nil {
		return nil, err
	}
	return t, nil
}

// KindTraits is the kind table in use: the default traits and adapter shape
// per ViewNode kind. An app may replace it (ParseKindTraits) or edit rows; a
// kind with no row declares nothing by default and is not adapted.
var KindTraits = DefaultKindTraits()

// KindDefaultTraits turns on the kind table's default traits for nodes that
// declare none (default true). Set it to false and only declared traits make
// context frames, as before the kind table existed.
var KindDefaultTraits = true

// EffectiveTraits returns the traits n declares, or, when n.Traits is nil
// and KindDefaultTraits is on, its kind's default traits (for a focusable
// node, or any node when the kind's row sets AnyNode). An explicit empty
// Traits list declares none.
func (n *ViewNode) EffectiveTraits() []string {
	if n == nil {
		return nil
	}
	if n.Traits != nil || !KindDefaultTraits {
		return n.Traits
	}
	spec, ok := KindTraits[n.Kind]
	if !ok || (!n.Focusable && !spec.AnyNode) {
		return nil
	}
	return slices.Clone(spec.Traits)
}
