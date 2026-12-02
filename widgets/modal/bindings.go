package modal

import (
	_ "embed"
	"encoding/json"

	"ofam.dev/ochazuke/core"
)

//go:embed bindings.json
var bindingsJSON []byte

// BindingRows returns the modal package's default binding rows (embedded
// bindings.json): the ref picker's remove (x) and clear (X) keys, scoped to
// RefPickerScope. The result is a fresh copy.
func BindingRows() []core.Binding {
	var rows []core.Binding
	if err := json.Unmarshal(bindingsJSON, &rows); err != nil {
		panic("modal: embedded bindings.json: " + err.Error())
	}
	return rows
}

// CommandSpecs describes the commands the modal package's widgets handle
// that an app registers in its command catalog: the ref picker's remove and
// clear.
func CommandSpecs() []core.CommandSpec {
	tags := []string{"modal", "refpicker"}
	return []core.CommandSpec{
		{ID: CmdRefRemove, Description: "Remove the focused record from the reference field", Tags: tags},
		{ID: CmdRefClear, Description: "Remove every record from the reference field", Tags: tags},
	}
}
