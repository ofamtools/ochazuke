package core

import (
	"reflect"
	"testing"
)

// Interpolate resolves "$" names deeply through lookup and leaves the ones
// it does not know; ChainFacts lays inner facts over outer ones.
func TestInterpolateAndChainFacts(t *testing.T) {
	lookup := func(name string) (any, bool) {
		switch name {
		case "$args.prop":
			return "severity", true
		case "$subject":
			return map[string]any{"kind": "bug", "id": "b1"}, true
		}
		return nil, false
	}
	for _, tc := range []struct {
		name    string
		in, out any
	}{
		{"literal", "priority", "priority"},
		{"known", "$args.prop", "severity"},
		{"unknown stays", "$selection", "$selection"},
		{"deep", map[string]any{"a": []any{"$args.prop", 2}, "b": map[string]any{"c": "$subject"}},
			map[string]any{"a": []any{"severity", 2}, "b": map[string]any{"c": map[string]any{"kind": "bug", "id": "b1"}}}},
	} {
		if got := Interpolate(tc.in, lookup); !reflect.DeepEqual(got, tc.out) {
			t.Errorf("%s: Interpolate = %#v, want %#v", tc.name, got, tc.out)
		}
	}

	chain := []ContextFrame{
		{Scope: "show.field", Facts: map[string]any{"field": "priority"}},
		{Scope: "show", Facts: map[string]any{"field": "outer", "kind": "task"}},
		{Scope: "app", Facts: map[string]any{"pinnedPane": "pane:1"}},
	}
	want := map[string]any{"field": "priority", "kind": "task", "pinnedPane": "pane:1"}
	if got := ChainFacts(chain); !reflect.DeepEqual(got, want) {
		t.Fatalf("ChainFacts = %#v, want %#v", got, want)
	}
	if chain[2].Facts["field"] != nil {
		t.Fatal("ChainFacts wrote into a frame's facts")
	}
}
