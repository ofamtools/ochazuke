package modal_test

import (
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/form"
	"ofam.dev/ochazuke/widgets/modal"
)

func TestFormModalFilterAndPageSize(t *testing.T) {
	specs := []core.ParamSpec{{Name: "a", Type: core.ParamString}, {Name: "b", Type: core.ParamString}}
	plain := modal.NewFormModal(form.New("T", specs, nil), modal.FormOptions{ID: "plain"})
	if id, f := plain.Filterable(); id != "" || f != nil {
		t.Errorf("no FilterSpec: Filterable() = %q, %v", id, f)
	}

	fm := form.New("T", specs, nil)
	fm.FilterSpec = &ui.FilterSpec{Prefix: "settings "}
	m := modal.NewFormModal(fm, modal.FormOptions{ID: "settings"})
	id, f := m.Filterable()
	if id != m.FocusID() || f != traits.Filterable(fm) {
		t.Fatalf("Filterable() = %q, %v; want the form under %q", id, f, m.FocusID())
	}
	v := m.View(80, 30)
	if fm.PageSize != 24 {
		t.Errorf("PageSize %d, want 24 from a 30-row view", fm.PageSize)
	}
	n := v.Children[0]
	if n.Filter == nil || n.Filter.Prefix != "settings " {
		t.Errorf("form node filter %+v", n.Filter)
	}
}
