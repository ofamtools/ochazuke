package modal_test

import (
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/form"
	"ofam.dev/ochazuke/widgets/modal"
	"ofam.dev/ochazuke/widgets/picker"
)

func items(ids ...string) []picker.Item {
	out := make([]picker.Item, len(ids))
	for i, id := range ids {
		out[i] = picker.Item{ID: id, Title: id}
	}
	return out
}

// TestNestedModalWalksOutOneLevelAtATime covers the nested stack: a level's
// Push opens inside it, a pick inside a level leaves the levels under it
// open, esc (Close) closes one level at a time with mode and focus moving
// to the level outside, and the last close closes the modal. Columns draw
// every level; stack draws only the innermost.
func TestNestedModalWalksOutOneLevelAtATime(t *testing.T) {
	var closed []string
	level := func(id string, push func() modal.Modal) *modal.PickerModal {
		return modal.NewPickerModal(picker.New(id, items("a", "b")), modal.PickerOptions{
			ID: id,
			OnConfirm: func(picker.Item) modal.Result {
				if push == nil {
					return modal.Result{Handled: true, Status: "picked", SetStatus: true}
				}
				return modal.Result{Handled: true, Push: push()}
			},
			OnClose: func(modal.CloseReason) { closed = append(closed, id) },
		})
	}
	inner := func() modal.Modal { return level("inner", nil) }
	n := modal.NewNested(level("outer", inner), modal.NestedOptions{ID: "nest", Title: "Pick"})

	res := n.Handle(core.Command{ID: picker.CmdConfirm})
	if res.Close || n.Depth() != 2 || res.FocusID != "inner.list" || res.Mode != modal.ModePicker {
		t.Fatalf("push: depth=%d res=%+v", n.Depth(), res)
	}
	res = n.Handle(core.Command{ID: picker.CmdConfirm})
	if res.Close || n.Depth() != 2 || res.Status != "picked" {
		t.Fatalf("pick inside a level closed something: depth=%d res=%+v", n.Depth(), res)
	}
	v := n.View(100, 30)
	if v.Kind != ui.KindOverlay || v.Title != "Pick › outer › inner" || len(v.Children[0].Children) != 2 {
		t.Fatalf("columns view: title=%q kids=%d", v.Title, len(v.Children[0].Children))
	}
	if lv := v.Children[0].Children[1]; lv.Kind != ui.KindPanel || lv.Box.Flex != 2 {
		t.Fatalf("innermost level panel = kind %q flex %d", lv.Kind, lv.Box.Flex)
	}

	res = n.Handle(core.Command{ID: modal.CmdCancel})
	if res.Close || n.Depth() != 1 || res.FocusID != "outer.list" || len(closed) != 1 || closed[0] != "inner" {
		t.Fatalf("esc: depth=%d res=%+v closed=%v", n.Depth(), res, closed)
	}
	res = n.Handle(core.Command{ID: modal.CmdCancel})
	if !res.Close || n.Depth() != 0 {
		t.Fatalf("last esc should close the modal: %+v", res)
	}

	stacked := modal.NewNested(level("outer", inner), modal.NestedOptions{ID: "s", Layout: modal.NestedLayoutStack})
	stacked.Handle(core.Command{ID: picker.CmdConfirm})
	if kids := stacked.View(100, 30).Children[0].Children; len(kids) != 1 || kids[0].Title != "inner" {
		t.Fatalf("stack layout draws %d levels", len(kids))
	}
}

// TestFormEnumPickOpensAutocomplete covers form.pick on an enum field of a
// FormModal: it pushes a filterable picker that starts in its filter line,
// and a pick sets the field, runs OnChange and closes the picker only.
func TestFormEnumPickOpensAutocomplete(t *testing.T) {
	fm := form.New("Edit", []core.ParamSpec{{Name: "status", Type: core.ParamString, Enum: []string{"todo", "doing", "done"}}}, map[string]any{"status": "todo"})
	var changed string
	fmod := modal.NewFormModal(fm, modal.FormOptions{ID: "edit", OnChange: func(m *form.Model, field string) modal.Result {
		changed = field
		return modal.Result{Status: "saved", SetStatus: true}
	}})
	n := modal.NewNested(fmod, modal.NestedOptions{ID: "rec"})
	res := n.Handle(core.Command{ID: form.CmdPick})
	if n.Depth() != 2 || res.Mode != modal.ModePickerFilter {
		t.Fatalf("enum pick: depth=%d res=%+v", n.Depth(), res)
	}
	n.Handle(core.Command{ID: modal.CmdPickerInsert, Args: map[string]any{"text": "doi"}})
	n.Handle(core.Command{ID: "motion.down"}) // the pinned unset row is first, then doing
	res = n.Handle(core.Command{ID: picker.CmdConfirm})
	if fm.Values["status"] != "doing" || changed != "status" || n.Depth() != 1 || res.Close || res.Status != "saved" {
		t.Fatalf("after pick: value=%v changed=%q depth=%d res=%+v", fm.Values["status"], changed, n.Depth(), res)
	}
}

// TestComponentBindingRows covers the library's rows: enter on an enum
// field picks unless form.enumAutocomplete is false (the app's own enter
// row runs), and x/X in the ref picker remove and clear.
func TestComponentBindingRows(t *testing.T) {
	app := core.Binding{Mode: modal.ModeForm, Keys: []string{"enter"}, Command: modal.CmdFormActivate}
	rows := append(append(form.BindingRows(), modal.BindingRows()...), app)
	km, err := core.NewKeymap([]core.Mode{{Name: modal.ModeForm}, {Name: modal.ModePicker}}, rows)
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
	refChain := []core.ContextFrame{{Scope: modal.RefPickerScope, Facts: map[string]any{"refLevel": "record", "refSelected": 1}}}
	for key, want := range map[string]string{"x": modal.CmdRefRemove, "X": modal.CmdRefClear} {
		res := km.Resolve(core.KeyQuery{Chain: refChain, Mode: modal.ModePicker, Key: key})
		if res.Command == nil || res.Command.ID != want {
			t.Errorf("ref picker %s -> %+v, want %s", key, res.Command, want)
		}
	}
	if len(modal.CommandSpecs()) != 2 {
		t.Fatalf("CommandSpecs = %+v", modal.CommandSpecs())
	}
}
