package ui

import (
	_ "embed"
	"encoding/json"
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

// ComponentSpec describes one ViewNode kind: what it draws, the traits
// the library's widgets declare for it, the facts its frames carry and the
// props it reads.
type ComponentSpec struct {
	Kind        string            `json:"kind"`
	Description string            `json:"description"`
	Traits      []string          `json:"traits"`
	Facts       []traits.FactSpec `json:"facts"`
	Props       []PropSpec        `json:"props"`
}

//go:embed components.json
var componentSpecsJSON []byte

// ComponentSpecs returns a descriptor for every Kind* constant, in kind
// order, as loaded from the embedded components.json. The result is a fresh
// copy each call.
func ComponentSpecs() []ComponentSpec {
	specs, err := ParseComponentSpecs(componentSpecsJSON)
	if err != nil {
		panic("ui: embedded components.json: " + err.Error())
	}
	return specs
}

// ParseComponentSpecs parses component descriptors in the components.json
// shape ({"<kind>": {"description": ..., "traits": [...], ...}}), in kind
// order.
func ParseComponentSpecs(data []byte) ([]ComponentSpec, error) {
	var raw map[string]ComponentSpec
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	out := make([]ComponentSpec, 0, len(raw))
	for kind, s := range raw {
		s.Kind = kind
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
	return out, nil
}
