package modal

import (
	_ "embed"
	"encoding/json"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/widgets/input"
	"ofam.dev/ochazuke/widgets/picker"
)

//go:embed bindings.json
var bindingsJSON []byte

// BindingRows returns the modal package's default binding rows (embedded
// bindings.json): the ref picker's remove (x) and clear (X) keys, scoped to
// RefPickerScope, and shift+enter for input.newline in every typing mode
// (text-entry) where the focused input states multiline. The result is a fresh copy.
func BindingRows() []core.Binding {
	var rows []core.Binding
	if err := json.Unmarshal(bindingsJSON, &rows); err != nil {
		panic("modal: embedded bindings.json: " + err.Error())
	}
	return rows
}

// CommandSpecs describes the commands the modal package's widgets handle
// that an app registers in its command catalog: the nested picker's drill
// and back, the ref picker's remove and clear, modal.tab (any modal into a
// page tab, Stack.HandleTop), modal.option.toggle (a named option the
// host's modal offers), and input.newline (a line break in the query line
// of a picker whose host asks for several lines, picker.Model.Multiline;
// its row guards on the multiline fact the picker states).
func CommandSpecs() []core.CommandSpec {
	tags := []string{"modal", "refpicker"}
	nested := []string{"picker", "nested"}
	return []core.CommandSpec{
		{ID: picker.CmdDrill, Description: "Drill into the focused item's children (nested picker)", Tags: nested},
		{ID: picker.CmdBack, Description: "Step out to the level above (nested picker)", Tags: nested},
		{ID: CmdRefRemove, Description: "Remove the focused record from the reference field", Tags: tags},
		{ID: CmdRefClear, Description: "Remove every record from the reference field", Tags: tags},
		{ID: CmdTab, Description: "Move this modal into a page tab that stays after the modal closes", Tags: []string{"modal", "page"}},
		{ID: CmdOptionToggle, Description: "Turn a named option of this modal on or off (such as including archived records in a search)", Tags: []string{"modal"},
			Params: []core.ParamSpec{{Name: "option", Type: "string", Required: true, Description: "the option's name, as the modal states it"}}},
		{ID: input.CmdNewline, Description: "Insert a line break into a text input that takes several lines (a picker's query line when its host asks for it)", Tags: []string{"input", "picker"}},
	}
}
