package core

import "testing"

func TestKeyAliasResolve(t *testing.T) {
	bindings := []Binding{
		{Mode: "normal", Keys: []string{"l"}, Command: "move.right"},
		{Mode: "normal", Keys: []string{"k"}, Command: "move.up"},
		{Mode: "normal", Keys: []string{"up"}, Command: "own.up"},
		{Mode: "normal", Keys: []string{"g", "g"}, Command: "move.top"},
		{Mode: "normal", Keys: []string{"g", "l"}, Command: "move.last"},
		{Mode: "normal", Keys: []string{"c"}, Command: "hop.c"},
		{Mode: "normal", Keys: []string{"left"}, Unbind: true},
		{Mode: "insert", Class: ClassPrintable, Command: "type"},
		{Keys: []string{"right"}, As: "l"},
		{Keys: []string{"up"}, As: "k"},
		{Keys: []string{"left"}, As: "h"},
		{Keys: []string{"ctrl+["}, As: "esc", Widget: true},
		{Keys: []string{"ctrl+m"}, As: "enter", Widget: true},
		{Keys: []string{"a"}, As: "b"},
		{Keys: []string{"b"}, As: "c"},
	}
	km := mustKeymap(t, []Mode{{Name: "normal"}, {Name: "insert", Passthrough: true}}, bindings)
	e := NewEngine(km)
	normal := NewState(Frame{ID: "main", Mode: "normal"})
	runReplay(t, e, normal, nil, []replayCase{
		{"alias fires the target's row", []string{"right"}, []string{"move.right"}},
		{"explicit row overrides the alias", []string{"up"}, []string{"own.up"}},
		{"alias continues a prefix", []string{"g", "right"}, []string{"move.last"}},
		{"alias of esc cancels a prefix", []string{"g", "ctrl+[", "l"}, []string{"move.right"}},
		{"unbind row removes the alias", []string{"left"}, nil},
		{"one hop only", []string{"a"}, nil},
		{"target of a chain still fires", []string{"b"}, []string{"hop.c"}},
	})
	insert := NewState(Frame{ID: "main", Mode: "insert", FocusID: "input"})
	runReplay(t, e, insert, nil, []replayCase{
		{"class row on the target does not take the alias", []string{"right"}, []string{"pass:right"}},
		{"widget alias forwards the target", []string{"ctrl+m"}, []string{"pass:enter"}},
	})

	s, _ := play(e, normal, nil, "g")
	res := e.Step(s, nil, KeyEvent{Key: "ctrl+["})
	if kt := res.Trace.Keys[0]; kt.Outcome != Cancelled || kt.AliasOf != "ctrl+[" || kt.Key != "esc" || kt.Alias == nil {
		t.Fatalf("trace = %+v", kt)
	}
}
