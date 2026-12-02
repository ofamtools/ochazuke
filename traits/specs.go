package traits

import (
	_ "embed"
	"encoding/json"
	"sort"
)

// FactSpec describes one fact a trait or component exposes: its name, a
// short type word (bool, int, string, map) and what it says.
type FactSpec struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

// Spec describes one trait: its name, what it does and the facts its
// frames carry.
type Spec struct {
	Name        string     `json:"name"`
	Description string     `json:"description"`
	Facts       []FactSpec `json:"facts"`
}

//go:embed traits.json
var traitSpecsJSON []byte

// Specs returns a descriptor for every trait, in name order, as loaded from
// the embedded traits.json. The result is a fresh copy each call.
func Specs() []Spec {
	specs, err := ParseSpecs(traitSpecsJSON)
	if err != nil {
		panic("traits: embedded traits.json: " + err.Error())
	}
	return specs
}

// ParseSpecs parses trait descriptors in the traits.json shape
// ({"<trait>": {"description": ..., "facts": [...]}}), in name order.
func ParseSpecs(data []byte) ([]Spec, error) {
	var raw map[string]Spec
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	out := make([]Spec, 0, len(raw))
	for name, s := range raw {
		s.Name = name
		if s.Facts == nil {
			s.Facts = []FactSpec{}
		}
		out = append(out, s)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}
