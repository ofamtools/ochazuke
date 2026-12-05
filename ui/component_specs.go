package ui

import (
	"slices"
	"sort"

	"ofam.dev/ochazuke/traits"
)

// PropSpec describes one ViewNode.Props key a component reads: its name, a
// short type word and what it does.
type PropSpec struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// ComponentSpec describes one ViewNode kind: what it draws, the traits a
// node of the kind declares by default, the facts its frames carry and the
// props it reads. It is a view of one kind table row (KindSpec); there is no
// second table.
type ComponentSpec struct {
	Kind        string            `json:"kind"`
	Description string            `json:"description"`
	Traits      []string          `json:"traits"`
	Facts       []traits.FactSpec `json:"facts"`
	Props       []PropSpec        `json:"props"`
}

// ComponentSpecs returns a descriptor for every kind in the library's kind
// table (the embedded kind_traits.json), in kind order. The result is a
// fresh copy each call.
func ComponentSpecs() []ComponentSpec {
	return ComponentSpecsOf(DefaultKindTraits())
}

// ParseComponentSpecs parses a kind table in the kind_traits.json shape and
// returns its component descriptors, in kind order.
func ParseComponentSpecs(data []byte) ([]ComponentSpec, error) {
	t, err := ParseKindTraits(data)
	if err != nil {
		return nil, err
	}
	return ComponentSpecsOf(t), nil
}

// ComponentSpecsOf returns the component descriptors of a kind table (for
// example the KindTraits in use, after an app replaced or edited rows), in
// kind order.
func ComponentSpecsOf(table map[string]KindSpec) []ComponentSpec {
	out := make([]ComponentSpec, 0, len(table))
	for kind, row := range table {
		s := ComponentSpec{
			Kind:        kind,
			Description: row.Description,
			Traits:      slices.Clone(row.Traits),
			Facts:       slices.Clone(row.Facts),
			Props:       slices.Clone(row.Props),
		}
		if s.Traits == nil {
			s.Traits = []string{}
		}
		if s.Facts == nil {
			s.Facts = []traits.FactSpec{}
		}
		if s.Props == nil {
			s.Props = []PropSpec{}
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Kind < out[j].Kind })
	return out
}
