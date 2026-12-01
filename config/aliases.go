package config

import (
	_ "embed"

	"ofam.dev/ochazuke/core"
)

//go:embed aliases.json
var defaultAliasRows []byte

// DefaultAliases returns the default key alias rows (aliases.json): ctrl+[
// as esc, the arrows as h/j/k/l, ctrl+h as backspace, ctrl+i as tab and
// ctrl+m as enter. Apps append them to their base rows so explicit rows win.
func DefaultAliases() []core.Binding {
	rows, err := LoadBindings(defaultAliasRows)
	if err != nil {
		panic("config: aliases.json: " + err.Error())
	}
	return rows
}
