package core

import "testing"

// Listing is the resolver's candidate order for every key at once: inner
// level first, the mode's own rows before its base's, the any-scope level
// last; a row on keys an earlier row holds points at that row.
func TestListingFollowsResolveOrder(t *testing.T) {
	modes := []Mode{{Name: "global"}, {Name: "normal", Base: "global"}}
	km, err := NewKeymap(modes, []Binding{
		{Mode: "global", Keys: []string{"x"}, Command: "general"},
		{Scope: "list", Mode: "normal", Keys: []string{"x"}, Command: "specific"},
		{Mode: "normal", Keys: []string{"y"}, Command: "own"},
		{Scope: "list", Keys: []string{"z"}, Command: "guarded", When: "facts.no"},
	})
	if err != nil {
		t.Fatal(err)
	}
	q := KeyQuery{Mode: "normal", Chain: []ContextFrame{{Scope: "list"}, {Scope: "app"}}}
	got := km.Listing(q)
	want := []struct {
		cmd         string
		level, over int
	}{{"specific", 0, -1}, {"own", 2, -1}, {"general", 2, 0}}
	if len(got) != len(want) {
		t.Fatalf("listing %+v", got)
	}
	for i, w := range want {
		if g := got[i]; g.Binding.Command != w.cmd || g.Level != w.level || g.Over != w.over {
			t.Errorf("row %d = %s level %d over %d, want %+v", i, g.Binding.Command, g.Level, g.Over, w)
		}
	}
	q.Key = "x"
	if res := km.Resolve(q); res.Trace.Winner == nil || res.Trace.Winner.Command != got[0].Binding.Command {
		t.Errorf("Resolve x = %+v, want the first listed row", res.Trace.Winner)
	}
}
