package query

import (
	_ "embed"
	"encoding/json"
	"maps"
	"slices"
	"sync"
)

// TypeDef describes a field type as data: the clause operators it offers
// (and the default one), how "in"/"all" compare values (Match: "equal" or
// "substring"), whether it groups and sorts, and its fixed value chips
// (dates: today, this week, overdue; bools: true, false).
type TypeDef struct {
	Name      string   `json:"name,omitempty"`
	Ops       []string `json:"ops,omitempty"`
	DefaultOp string   `json:"defaultOp,omitempty"`
	Match     string   `json:"match,omitempty"`
	Groupable bool     `json:"groupable,omitempty"`
	Sortable  bool     `json:"sortable,omitempty"`
	Chips     []Option `json:"chips,omitempty"`
}

// Match values of a TypeDef.
const (
	MatchEqual     = "equal"
	MatchSubstring = "substring"
)

// TypeString is the type a field with an unknown or empty type uses.
const TypeString = "string"

//go:embed types.json
var typesJSON []byte

var (
	typesMu sync.RWMutex
	types   = mustParseTypes(typesJSON)
)

func mustParseTypes(data []byte) map[string]TypeDef {
	out, err := ParseTypes(data)
	if err != nil {
		panic("query: embedded types.json: " + err.Error())
	}
	return out
}

// ParseTypes reads type definitions in the types.json shape
// ({"<type>": TypeDef}); each TypeDef's Name is set from its key.
func ParseTypes(data []byte) (map[string]TypeDef, error) {
	var raw map[string]TypeDef
	if err := json.Unmarshal(data, &raw); err != nil {
		return nil, err
	}
	for name, td := range raw {
		td.Name = name
		raw[name] = td
	}
	return raw, nil
}

// RegisterTypes adds or replaces type definitions (an app's own data,
// through the same reader as the library's types.json).
func RegisterTypes(defs map[string]TypeDef) {
	typesMu.Lock()
	defer typesMu.Unlock()
	for name, td := range defs {
		td.Name = name
		types[name] = td
	}
}

// Types returns every registered type, keyed by name.
func Types() map[string]TypeDef {
	typesMu.RLock()
	defer typesMu.RUnlock()
	return maps.Clone(types)
}

// LookupType returns the named type, falling back to TypeString for an
// unknown or empty name.
func LookupType(name string) TypeDef {
	typesMu.RLock()
	defer typesMu.RUnlock()
	if td, ok := types[name]; ok {
		return td
	}
	return types[TypeString]
}

// OffersOp reports whether the type offers op.
func (td TypeDef) OffersOp(op string) bool { return slices.Contains(td.Ops, op) }
