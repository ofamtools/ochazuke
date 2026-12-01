package query

import (
	"encoding/json"
	"slices"
	"sort"
	"strings"
	"sync"
)

// Option is one value a field offers as a chip: the exact Value a clause
// matches, and how it shows (Label, Tone, Icon). In JSON a bare string is
// an option whose label is its value.
type Option struct {
	Value string `json:"value"`
	Label string `json:"label,omitempty"`
	Tone  string `json:"tone,omitempty"`
	Icon  string `json:"icon,omitempty"`
}

// Display is the option's label, or its value when it has none.
func (o Option) Display() string {
	if o.Label != "" {
		return o.Label
	}
	return o.Value
}

// UnmarshalJSON accepts an object or a bare string.
func (o *Option) UnmarshalJSON(data []byte) error {
	var s string
	if json.Unmarshal(data, &s) == nil {
		*o = Option{Value: s}
		return nil
	}
	type plain Option
	return json.Unmarshal(data, (*plain)(o))
}

// FieldDef describes one queryable field. Type names a TypeDef (ops,
// grouping, sorting, fixed chips); Groupable, Sortable and Substring
// override the type when set. Multi marks a list value (tags, relation
// targets). Hint is an optional preferred hint letter.
type FieldDef struct {
	Name      string   `json:"name"`
	Label     string   `json:"label,omitempty"`
	Type      string   `json:"type,omitempty"`
	Options   []Option `json:"options,omitempty"`
	Multi     bool     `json:"multi,omitempty"`
	Groupable *bool    `json:"groupable,omitempty"`
	Sortable  *bool    `json:"sortable,omitempty"`
	Substring *bool    `json:"substring,omitempty"`
	Hint      string   `json:"hint,omitempty"`
}

// Display is the field's label, or its name when it has none.
func (fd FieldDef) Display() string {
	if fd.Label != "" {
		return fd.Label
	}
	return fd.Name
}

// TypeDef returns the field's type definition.
func (fd FieldDef) TypeDef() TypeDef { return LookupType(fd.Type) }

// CanGroup reports whether items fall into useful groups by the field.
func (fd FieldDef) CanGroup() bool { return orDefault(fd.Groupable, fd.TypeDef().Groupable) }

// CanSort reports whether the field orders items.
func (fd FieldDef) CanSort() bool { return orDefault(fd.Sortable, fd.TypeDef().Sortable) }

// MatchesBySubstring reports whether "in"/"all" compare by substring.
func (fd FieldDef) MatchesBySubstring() bool {
	return orDefault(fd.Substring, fd.TypeDef().Match == MatchSubstring)
}

// Ops is the clause operators the field offers.
func (fd FieldDef) Ops() []string { return fd.TypeDef().Ops }

// Chips is the field's options followed by its type's fixed chips.
func (fd FieldDef) Chips() []Option {
	return slices.Concat(fd.Options, fd.TypeDef().Chips)
}

func orDefault(p *bool, def bool) bool {
	if p != nil {
		return *p
	}
	return def
}

// Bool returns a pointer to b, for FieldDef's override properties.
func Bool(b bool) *bool { return &b }

// Fields indexes defs by name.
func Fields(defs []FieldDef) map[string]FieldDef {
	out := make(map[string]FieldDef, len(defs))
	for _, fd := range defs {
		out[fd.Name] = fd
	}
	return out
}

// FieldSet is a named list of FieldDefs: the fields one kind of item (or
// one component) offers a query. Field sets are instances, so they are
// data, registered from an app's schemas or loaded from JSON.
type FieldSet struct {
	Name   string     `json:"name"`
	Fields []FieldDef `json:"fields"`
}

// Field returns the named field.
func (fs FieldSet) Field(name string) (FieldDef, bool) {
	i := slices.IndexFunc(fs.Fields, func(fd FieldDef) bool { return fd.Name == name })
	if i < 0 {
		return FieldDef{}, false
	}
	return fs.Fields[i], true
}

// FieldSetRegistry holds field sets by name. Its zero value is ready.
type FieldSetRegistry struct {
	mu   sync.RWMutex
	sets map[string]FieldSet
}

// Register adds or replaces field sets.
func (r *FieldSetRegistry) Register(sets ...FieldSet) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.sets == nil {
		r.sets = map[string]FieldSet{}
	}
	for _, fs := range sets {
		r.sets[fs.Name] = fs
	}
}

// Lookup returns the named field set.
func (r *FieldSetRegistry) Lookup(name string) (FieldSet, bool) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	fs, ok := r.sets[name]
	return fs, ok
}

// All returns every field set, by name.
func (r *FieldSetRegistry) All() []FieldSet {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]FieldSet, 0, len(r.sets))
	for _, fs := range r.sets {
		out = append(out, fs)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out
}

// LoadJSON registers the field sets in data: one FieldSet object, or a
// list of them.
func (r *FieldSetRegistry) LoadJSON(data []byte) ([]FieldSet, error) {
	sets, err := ParseFieldSets(data)
	if err != nil {
		return nil, err
	}
	r.Register(sets...)
	return sets, nil
}

// ParseFieldSets reads one FieldSet object or a list of them.
func ParseFieldSets(data []byte) ([]FieldSet, error) {
	if strings.HasPrefix(strings.TrimSpace(string(data)), "[") {
		var sets []FieldSet
		err := json.Unmarshal(data, &sets)
		return sets, err
	}
	var fs FieldSet
	if err := json.Unmarshal(data, &fs); err != nil {
		return nil, err
	}
	return []FieldSet{fs}, nil
}

// DefaultFieldSets is the process-wide registry the package functions use.
var DefaultFieldSets = &FieldSetRegistry{}

// RegisterFieldSet adds or replaces field sets in DefaultFieldSets.
func RegisterFieldSet(sets ...FieldSet) { DefaultFieldSets.Register(sets...) }

// LookupFieldSet returns a field set from DefaultFieldSets.
func LookupFieldSet(name string) (FieldSet, bool) { return DefaultFieldSets.Lookup(name) }

// FieldSets returns every field set in DefaultFieldSets, by name.
func FieldSets() []FieldSet { return DefaultFieldSets.All() }
