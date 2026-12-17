package core

import (
	"reflect"
	"testing"

	"ofam.dev/ochazuke/layout"
)

// TestPassThroughKeepsToFocusTrap checks that unbound keys and pastes reach
// the focused widget only when it is not behind an open overlay.
func TestPassThroughKeepsToFocusTrap(t *testing.T) {
	trap := layout.FocusTrap{Active: true, ID: "dialog", Inside: map[string]bool{"dialog": true, "field": true}}
	modal := func(focus string) []Frame {
		return []Frame{{ID: "dialog", Kind: FrameModal, Mode: "insert", FocusID: focus}}
	}
	cases := []struct {
		name   string
		page   string // focus of the page frame
		modals []Frame
		trap   layout.FocusTrap
		want   string // NodeID that takes the input
		passes bool
	}{
		{name: "no overlay", page: "list", want: "list", passes: true},
		{name: "no overlay and no focus", passes: true},
		{name: "page focus behind trap", page: "list", trap: trap},
		{name: "modal focus behind trap", page: "list", modals: modal("list"), trap: trap},
		{name: "modal without focus", page: "list", modals: modal("")},
		{name: "modal without focus in trap", page: "list", modals: modal(""), trap: trap},
		{name: "modal focus inside trap", page: "list", modals: modal("field"), trap: trap, want: "field", passes: true},
		{name: "page focus inside trap", page: "field", trap: trap, want: "field", passes: true},
	}
	events := []struct {
		name      string
		ev        Event
		key, text string
	}{
		{"key", KeyEvent{Key: "x", Text: "x"}, "x", "x"},
		{"paste", PasteEvent{Text: "hi"}, PasteKey, "hi"},
	}
	e := NewEngine(mustKeymap(t, []Mode{{Name: "insert", Passthrough: true}}, nil))
	for _, tc := range cases {
		for _, in := range events {
			t.Run(tc.name+"/"+in.name, func(t *testing.T) {
				s := NewState(Frame{ID: "main", Mode: "insert", FocusID: tc.page})
				s.Modals, s.Layout.Trap = tc.modals, tc.trap
				var want []Effect
				if tc.passes {
					want = []Effect{PassToWidgetEffect{NodeID: tc.want, Key: in.key, Text: in.text}}
				}
				if got := e.Step(s, nil, in.ev).Effects; !reflect.DeepEqual(got, want) {
					t.Fatalf("effects = %#v, want %#v", got, want)
				}
			})
		}
	}
}
