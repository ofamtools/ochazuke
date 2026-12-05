package core

import "strings"

// Interpolate deep-copies v, replacing each string that starts with "$"
// by what lookup gives for it, inside maps and lists too. A name lookup
// does not know (ok false) stays as it is, so a later reader can resolve
// it. The keymap reads binding args through it ($count, $key, $text,
// $register, $subject.id, $subject.kind, $facts.<k>); an app reads its own
// argument references (a composed verb's step args, a user action's args)
// through the same function with its own lookup.
func Interpolate(v any, lookup func(string) (any, bool)) any {
	switch t := v.(type) {
	case string:
		if strings.HasPrefix(t, "$") {
			if r, ok := lookup(t); ok {
				return r
			}
		}
		return t
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, e := range t {
			out[k] = Interpolate(e, lookup)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, e := range t {
			out[i] = Interpolate(e, lookup)
		}
		return out
	}
	return v
}

// ChainFacts is the facts a context chain holds at its innermost frame:
// every frame's facts, an inner frame's fact laid over an outer one's of the
// same name. They are the facts a binding's when guard and "$facts.<k>"
// args read at the focused node, so an app reading "$facts.<k>" elsewhere
// (a composed verb's step) sees the same values.
func ChainFacts(chain []ContextFrame) map[string]any {
	var merged map[string]any
	for i := len(chain) - 1; i >= 0; i-- {
		merged = mergeFacts(merged, chain[i].Facts)
	}
	return merged
}
