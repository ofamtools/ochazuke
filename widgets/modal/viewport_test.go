package modal_test

import (
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/widgets/form"
	"ofam.dev/ochazuke/widgets/markdown"
	"ofam.dev/ochazuke/widgets/modal"
	"ofam.dev/ochazuke/widgets/palette"
	"ofam.dev/ochazuke/widgets/pathpicker"
	"ofam.dev/ochazuke/widgets/picker"
)

// Stack.SetScrollOff reaches the widgets of modals pushed before and after
// the call, and leaves modals without a scrolling widget alone.
func TestStackSetScrollOffReachesModalsPushedBeforeAndAfter(t *testing.T) {
	pp, err := pathpicker.New(memFS{home: "/w", dirs: map[string][]pathpicker.DirEntry{"/w": {{Name: "a", Path: "/w/a"}}}}, "/w", pathpicker.PickAny)
	if err != nil {
		t.Fatal(err)
	}
	before := modal.NewPickerModal(picker.New("p", nil), modal.PickerOptions{ID: "before"})
	pal := modal.NewPaletteModal(palette.New("pal", nil), modal.PaletteOptions{ID: "pal"})
	md := modal.NewMarkdownModal(markdown.New("m", "# x"), modal.MarkdownOptions{ID: "md"})
	fm := modal.NewFormModal(form.New("f", nil, nil), modal.FormOptions{ID: "form"})
	path := modal.NewPathPickerModal(pp, modal.PathPickerOptions{ID: "path"})

	st := modal.NewStack()
	s := st.Push(core.State{}, before)
	s = st.Push(s, &stubModal{id: "plain"})
	st.SetScrollOff(4)
	for _, m := range []modal.Modal{pal, md, fm, path} {
		s = st.Push(s, m)
	}
	_ = s
	for name, got := range map[string]int{
		"picker (before)": before.Model().ScrollOff,
		"palette":         pal.Model().Picker.ScrollOff,
		"markdown":        md.Model().ScrollOff,
		"form":            fm.Model().ScrollOff,
		"path picker":     path.Model().List().ScrollOff,
	} {
		if got != 4 {
			t.Errorf("%s: ScrollOff = %d, want 4", name, got)
		}
	}
	if n, ok := st.ScrollOff(); n != 4 || !ok {
		t.Errorf("Stack.ScrollOff() = %d, %v; want 4, true", n, ok)
	}
}
