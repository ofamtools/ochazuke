package modal_test

import (
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/widgets/form"
	"ofam.dev/ochazuke/widgets/input"
	"ofam.dev/ochazuke/widgets/modal"
	"ofam.dev/ochazuke/widgets/picker"
)

// TestStackPickerFromFormWalksOut covers picker-from-form on the existing
// stack: form.pick on an enum pushes the autocomplete picker over the form,
// a pick sets the field through OnChange and closes only the picker, and
// esc on a picker closes only it. Views draws the form under it per the
// stackUnder option.
func TestStackPickerFromFormWalksOut(t *testing.T) {
	fm := form.New("Edit", []core.ParamSpec{{Name: "status", Type: core.ParamString, Enum: []string{"todo", "doing", "done"}}}, map[string]any{"status": "todo"})
	var changed string
	fmod := modal.NewFormModal(fm, modal.FormOptions{ID: "edit", WidthPct: 60, HeightPct: 50, OnChange: func(m *form.Model, field string) modal.Result {
		changed = field
		return modal.Result{Status: "saved", SetStatus: true}
	}})
	st := modal.NewStack()
	s := st.Push(core.State{}, fmod)
	handle := func(id string, args map[string]any) modal.Result {
		res := st.Top().Handle(core.Command{ID: id, Args: args})
		s = st.ApplyResult(s, res)
		return res
	}
	handle(form.CmdPick, nil)
	if st.Len() != 2 || s.Modals[1].Mode != modal.ModePickerFilter {
		t.Fatalf("enum pick: len=%d frames=%+v", st.Len(), s.Modals)
	}
	views := st.Views(100, 30, modal.StackUnderVisible)
	if len(views) != 2 || views[0].Props["borderToken"] != "unfocused.border" || views[0].Props["heightPct"] != 74 || views[1].Props["borderToken"] != nil {
		t.Fatalf("visible under: %+v / %+v", views[0].Props, views[1].Props)
	}
	if got := st.Views(100, 30, modal.StackUnderHidden); len(got) != 1 {
		t.Fatalf("hidden under draws %d", len(got))
	}
	if got := st.Views(100, 30, ""); len(got) != 2 || got[0].Props["borderToken"] != nil {
		t.Fatalf("overlap (default) changed the under modal: %+v", got[0].Props)
	}
	handle(modal.CmdPickerInsert, map[string]any{"text": "doi"})
	handle("motion.down", nil) // the pinned unset row is first, then doing
	res := handle(picker.CmdConfirm, nil)
	if fm.Values["status"] != "doing" || changed != "status" || st.Len() != 1 || res.Status != "saved" {
		t.Fatalf("after pick: value=%v changed=%q len=%d res=%+v", fm.Values["status"], changed, st.Len(), res)
	}
	handle(form.CmdPick, nil)
	handle(modal.CmdCancel, nil)
	if st.Len() != 1 || st.Top().ID() != "edit" {
		t.Fatalf("esc closed more than the picker: %v", st.IDs())
	}
}

// TestComponentBindingRows covers the library's rows: enter on an enum
// field picks unless form.enumAutocomplete is false (the app's own enter
// row runs); x/X in the ref picker remove and clear; and the nested
// picker's trait rows drill and step out.
func TestComponentBindingRows(t *testing.T) {
	app := []core.Binding{
		{Mode: modal.ModeForm, Keys: []string{"enter"}, Command: modal.CmdFormActivate},
		{Mode: modal.ModePicker, Keys: []string{"esc"}, Command: modal.CmdCancel},
	}
	rows := append(append(append(form.BindingRows(), modal.BindingRows()...), traitRows()...), app...)
	km, err := core.NewKeymap([]core.Mode{{Name: modal.ModeForm}, {Name: modal.ModePicker}, {Name: input.TextEntryMode}}, rows)
	if err != nil {
		t.Fatal(err)
	}
	formChain := []core.ContextFrame{{Scope: "form", Facts: map[string]any{"fieldKind": "enum", "fieldStyle": "", "onAddRow": false}}}
	for _, tc := range []struct {
		setting any
		want    string
	}{{nil, form.CmdPick}, {true, form.CmdPick}, {false, modal.CmdFormActivate}} {
		km.Settings = func() map[string]any { return map[string]any{"form.enumAutocomplete": tc.setting} }
		res := km.Resolve(core.KeyQuery{Chain: formChain, Mode: modal.ModeForm, Key: "enter"})
		if res.Command == nil || res.Command.ID != tc.want {
			t.Errorf("enumAutocomplete=%v: enter -> %+v, want %s", tc.setting, res.Command, tc.want)
		}
	}
	refFacts := map[string]any{"refLevel": "record", "refSelected": 1, "canStepBack": true, "canDrillDown": false}
	refChain := []core.ContextFrame{{Scope: modal.RefPickerScope, Facts: refFacts}, {Scope: "trait.nested", Facts: refFacts}}
	for key, want := range map[string]string{"x": modal.CmdRefRemove, "X": modal.CmdRefClear, "esc": picker.CmdBack} {
		res := km.Resolve(core.KeyQuery{Chain: refChain, Mode: modal.ModePicker, Key: key})
		if res.Command == nil || res.Command.ID != want {
			t.Errorf("ref picker %s -> %+v, want %s", key, res.Command, want)
		}
	}
	refFacts["canStepBack"] = false
	if res := km.Resolve(core.KeyQuery{Chain: refChain, Mode: modal.ModePicker, Key: "esc"}); res.Command == nil || res.Command.ID != modal.CmdCancel {
		t.Errorf("esc at the root -> %+v, want modal.cancel", res.Command)
	}
	multiChain := []core.ContextFrame{{Scope: "picker", Facts: map[string]any{"multiline": true}}}
	if res := km.Resolve(core.KeyQuery{Chain: multiChain, Mode: input.TextEntryMode, Key: "shift+enter"}); res.Command == nil || res.Command.ID != input.CmdNewline {
		t.Errorf("shift+enter in a multiline input -> %+v, want %s", res.Command, input.CmdNewline)
	}
	if len(modal.CommandSpecs()) != 7 {
		t.Fatalf("CommandSpecs = %+v", modal.CommandSpecs())
	}
}

// traitRows are the nested picker's trait rows.
func traitRows() []core.Binding {
	var out []core.Binding
	for _, b := range traits.AllTraitBindings("") {
		if b.Scope == traits.TraitScope(traits.TraitNested) {
			out = append(out, b)
		}
	}
	return out
}
