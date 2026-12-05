package ui

import (
	"encoding/json"
	"maps"
	"slices"
	"strconv"
	"strings"
)

// Path editing for override rules. A node is edited in its JSON form, but
// only the node's own scalar fields round-trip through JSON: props and facts
// stay the Go values they are, and an edit copies just the maps and slices
// along its path, so one cell of a large table costs a shallow copy of the
// rows, not a JSON round trip of them. A typed Go value met on a path (a
// struct or typed slice in props) is converted to its JSON form there.

// nodeDoc returns n's JSON form for editing, with props and facts as n's
// own maps (copied on write by setIn and unsetIn) and children only when a
// rule edits them.
func nodeDoc(n ViewNode, withKids bool) (map[string]any, bool) {
	shell := n
	shell.Props, shell.Facts = nil, nil
	if !withKids {
		shell.Children = nil
	}
	b, err := json.Marshal(shell)
	if err != nil {
		return nil, false
	}
	var doc map[string]any
	if json.Unmarshal(b, &doc) != nil {
		return nil, false
	}
	if n.Props != nil {
		doc["props"] = n.Props
	}
	if n.Facts != nil {
		doc["facts"] = n.Facts
	}
	return doc, true
}

// docNode turns an edited doc back into a node; n gives the children when
// no rule edited them.
func docNode(doc map[string]any, n ViewNode, withKids bool) (ViewNode, bool) {
	rest := maps.Clone(doc)
	props, facts := rest["props"], rest["facts"]
	delete(rest, "props")
	delete(rest, "facts")
	var out ViewNode
	b, err := json.Marshal(rest)
	if err != nil || json.Unmarshal(b, &out) != nil {
		return n, false
	}
	var ok bool
	if out.Props, ok = asObject(props); !ok {
		return n, false
	}
	if out.Facts, ok = asObject(facts); !ok {
		return n, false
	}
	if !withKids {
		out.Children = n.Children
	}
	return out, true
}

// asObject returns v as a map (nil stays nil), converting a typed value
// through JSON; ok is false when v is not an object.
func asObject(v any) (map[string]any, bool) {
	switch x := v.(type) {
	case nil:
		return nil, true
	case map[string]any:
		return x, true
	}
	m, ok := jsonForm(v).(map[string]any)
	return m, ok
}

// splitPath splits a dotted path; "\." is a literal dot.
func splitPath(p string) []string {
	var out []string
	var cur strings.Builder
	for i := 0; i < len(p); i++ {
		switch {
		case p[i] == '\\' && i+1 < len(p) && p[i+1] == '.':
			cur.WriteByte('.')
			i++
		case p[i] == '.':
			out = append(out, cur.String())
			cur.Reset()
		default:
			cur.WriteByte(p[i])
		}
	}
	return append(out, cur.String())
}

// jsonForm returns v's generic JSON form (map, slice or scalar), or nil.
func jsonForm(v any) any {
	b, err := json.Marshal(v)
	if err != nil {
		return nil
	}
	var out any
	if json.Unmarshal(b, &out) != nil {
		return nil
	}
	return out
}

// copyContainer returns a copy of v to edit: a map or slice is copied
// shallowly, nil becomes a new object when create is set, and a typed value
// becomes its JSON form. ok is false when v holds nothing to descend into.
func copyContainer(v any, create bool) (any, bool) {
	switch x := v.(type) {
	case nil:
		return map[string]any{}, create
	case map[string]any:
		return maps.Clone(x), true
	case []any:
		return slices.Clone(x), true
	}
	switch x := jsonForm(v).(type) {
	case map[string]any:
		return x, true
	case []any:
		return x, true
	}
	return nil, false
}

// setIn returns v with path set to val, creating objects along the way;
// only the containers on the path are copied. ok is false when the path
// cannot be reached (an array index more than one past the end, or a
// scalar in the way).
func setIn(v any, path []string, val any) (any, bool) {
	if len(path) == 0 {
		return val, true
	}
	c, ok := copyContainer(v, true)
	if !ok {
		return v, false
	}
	var out any
	switch x := c.(type) {
	case map[string]any:
		out, ok = setInMap(x, path, val)
	case []any:
		out, ok = setInSlice(x, path, val)
	}
	if !ok {
		return v, false
	}
	return out, true
}

func setInMap(x map[string]any, path []string, val any) (any, bool) {
	nv, ok := setIn(x[path[0]], path[1:], val)
	if !ok {
		return nil, false
	}
	x[path[0]] = nv
	return x, true
}

func setInSlice(x []any, path []string, val any) (any, bool) {
	i, err := strconv.Atoi(path[0])
	switch {
	case err != nil || i < 0 || i > len(x):
		return nil, false
	case i == len(x) && len(path) == 1:
		return append(x, val), true
	case i == len(x):
		return nil, false
	}
	nv, ok := setIn(x[i], path[1:], val)
	if !ok {
		return nil, false
	}
	x[i] = nv
	return x, true
}

// unsetIn returns v with path removed (an array element is deleted); ok is
// false when there was nothing to remove.
func unsetIn(v any, path []string) (any, bool) {
	if v == nil || len(path) == 0 {
		return v, false
	}
	c, ok := copyContainer(v, false)
	if !ok {
		return v, false
	}
	var out any
	switch x := c.(type) {
	case map[string]any:
		out, ok = unsetInMap(x, path)
	case []any:
		out, ok = unsetInSlice(x, path)
	}
	if !ok {
		return v, false
	}
	return out, true
}

func unsetInMap(x map[string]any, path []string) (any, bool) {
	cur, has := x[path[0]]
	if !has {
		return nil, false
	}
	if len(path) == 1 {
		delete(x, path[0])
		return x, true
	}
	nv, ok := unsetIn(cur, path[1:])
	if !ok {
		return nil, false
	}
	x[path[0]] = nv
	return x, true
}

func unsetInSlice(x []any, path []string) (any, bool) {
	i, err := strconv.Atoi(path[0])
	if err != nil || i < 0 || i >= len(x) {
		return nil, false
	}
	if len(path) == 1 {
		return slices.Delete(x, i, i+1), true
	}
	nv, ok := unsetIn(x[i], path[1:])
	if !ok {
		return nil, false
	}
	x[i] = nv
	return x, true
}
