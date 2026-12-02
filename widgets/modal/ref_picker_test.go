package modal_test

import (
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/widgets/modal"
	"ofam.dev/ochazuke/widgets/picker"
)

var testResolver = modal.RefResolverFuncs{
	Kinds: func(allowed []string) []modal.RefKindChoice {
		if len(allowed) > 0 {
			out := make([]modal.RefKindChoice, len(allowed))
			for i, k := range allowed {
				out[i] = modal.RefKindChoice{Kind: k}
			}
			return out
		}
		return []modal.RefKindChoice{{Kind: "doc", Title: "Docs", Count: 2}, {Kind: "note", Count: 1}}
	},
	Items: func(kind string) []picker.Item {
		return []picker.Item{{ID: kind + "1", Title: kind + " one"}, {ID: kind + "2", Title: kind + " two"}}
	},
}

// TestRefPickerSingleAndMany covers the ref picker on the nested picker:
// kinds first, drilling into records; a single field is set and the picker
// stays open; a many-valued
// field adds and removes (enter and space); remove and clear; chips; and
// CloseOnPick plus StartKind.
func TestRefPickerSingleAndMany(t *testing.T) {
	var changes []modal.RefChange
	onChange := func(c modal.RefChange) modal.Result {
		changes = append(changes, c)
		return modal.Result{}
	}
	single := modal.NewRefPicker(modal.RefPickerOptions{Field: "parent", Resolver: testResolver, OnChange: onChange})
	single.Handle(core.Command{ID: picker.CmdConfirm}) // kind: doc
	if single.Model().Depth() != 1 {
		t.Fatalf("kind pick should drill into the records, depth=%d", single.Model().Depth())
	}
	res := single.Handle(core.Command{ID: picker.CmdConfirm}) // record: doc1
	if res.Close || single.Model().Depth() != 1 || len(changes) != 1 || changes[0].Op != modal.RefOpSet || changes[0].Ref != (core.Ref{Kind: "doc", ID: "doc1"}) {
		t.Fatalf("single pick: res=%+v changes=%+v", res, changes)
	}
	if v := single.View(100, 30); len(v.Badges) != 1 || v.Badges[0].Text != "doc one" || v.Badges[0].Tone != "ref" || v.Facts["refLevel"] != "record" {
		t.Fatalf("chips = %+v facts=%v", v.Badges, v.Facts)
	}
	single.Handle(core.Command{ID: modal.CmdRefRemove})
	if last := changes[len(changes)-1]; last.Op != modal.RefOpRemove || len(last.Refs) != 0 {
		t.Fatalf("remove: %+v", last)
	}

	changes = nil
	many := modal.NewRefPicker(modal.RefPickerOptions{Field: "links", Multi: true, StartKind: "note",
		Selected: []core.Ref{{Kind: "doc", ID: "doc2"}}, Resolver: testResolver, OnChange: onChange})
	if many.Model().Depth() != 1 || many.Model().Title != "note" {
		t.Fatalf("StartKind should open drilled into the records, depth=%d", many.Model().Depth())
	}
	many.Handle(core.Command{ID: picker.CmdConfirm})    // add note1
	many.Handle(core.Command{ID: picker.CmdMarkToggle}) // remove note1 again
	many.Handle(core.Command{ID: picker.CmdConfirm})    // add note1
	ops := []string{}
	for _, c := range changes {
		ops = append(ops, c.Op)
	}
	if len(ops) != 3 || ops[0] != modal.RefOpAdd || ops[1] != modal.RefOpRemove || len(changes[2].Refs) != 2 {
		t.Fatalf("many ops=%v last=%+v", ops, changes[len(changes)-1])
	}
	many.Handle(core.Command{ID: modal.CmdRefClear})
	if last := changes[len(changes)-1]; last.Op != modal.RefOpClear || len(last.Refs) != 0 {
		t.Fatalf("clear: %+v", last)
	}

	quick := modal.NewRefPicker(modal.RefPickerOptions{Kinds: []string{"doc"}, StartKind: "doc", CloseOnPick: true, Resolver: testResolver, OnChange: onChange})
	if res := quick.Handle(core.Command{ID: picker.CmdConfirm}); !res.Close {
		t.Fatalf("CloseOnPick: res=%+v", res)
	}
}
