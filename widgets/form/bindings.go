package form

import (
	_ "embed"
	"encoding/json"

	"ofam.dev/ochazuke/core"
)

//go:embed bindings.json
var bindingsJSON []byte

// BindingRows returns the form's default binding rows (embedded
// bindings.json). They carry their own scope ("form", the form node's
// scope) and mode, so they win over an app's unscoped form rows. Today:
// enter on an enum field opens the enum picker (form.pick) unless the
// setting form.enumAutocomplete is false or the field is drawn as a badge;
// form.cycle and form.toggle keep cycling it. With a section pane
// (sections.go), enter and l on the section list move the focus into the
// fields (focus.next) and esc on the fields moves it back (focus.prev). The
// result is a fresh copy.
func BindingRows() []core.Binding {
	var rows []core.Binding
	if err := json.Unmarshal(bindingsJSON, &rows); err != nil {
		panic("form: embedded bindings.json: " + err.Error())
	}
	return rows
}
