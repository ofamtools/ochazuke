package modal_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/widgets/commandline"
	"ofam.dev/ochazuke/widgets/form"
	"ofam.dev/ochazuke/widgets/input"
	"ofam.dev/ochazuke/widgets/picker"
)

// textInput is one text input component driven only by commands: the same
// command IDs a binding row emits.
type textInput struct {
	name  string
	apply func(core.Command)
	state func() (value string, cursor int)
}

// textInputs builds the library's text input components, each holding text
// with the cursor at the end. (tree.Model's inline editor is checked against
// input.Line in widgets/tree, which this package may not import.)
func textInputs(t *testing.T, text string) []textInput {
	t.Helper()
	line := input.NewLine(text)
	ed := input.New(text, false)
	ed.HandleKey("A")
	cl := commandline.New(commandline.PrefixCommand)
	cl.Insert(text)
	pm := picker.New("pick", nil)
	pm.SetQuery(text)
	fm := form.New("form", []core.ParamSpec{{Name: "title", Type: "string"}}, map[string]any{"title": text})
	fm.HandleCommand(core.Command{ID: form.CmdEdit})
	formValue := func() string { v, _ := fm.Values["title"].(string); return v }
	return []textInput{
		{"input.Line", func(c core.Command) { line.HandleCommand(c) }, func() (string, int) { return line.Value(), line.Cursor }},
		{"input.Model (insert)", func(c core.Command) { ed.HandleCommand(c) }, func() (string, int) { return ed.Value(), ed.Cursor() }},
		{"commandline.Model", func(c core.Command) { cl.HandleCommand(c) }, func() (string, int) { return cl.Value(), cl.CursorX }},
		{"picker.Model query", func(c core.Command) { pm.HandleCommand(c) }, func() (string, int) { return pm.Query, pm.QueryCursor() }},
		{"form.Model text field", func(c core.Command) { fm.HandleCommand(c) }, func() (string, int) { return formValue(), fm.Cursor() }},
	}
}

// TestTextInputsShareTheEditingCommands applies every Readline command to
// every text input component and requires the same text and cursor from each:
// one editing contract (the input.* command IDs) and one implementation
// (input.Line). A component that skips a command, or edits differently,
// fails here.
func TestTextInputsShareTheEditingCommands(t *testing.T) {
	const text = "foo bar baz"
	cases := []struct {
		cmds   []string
		value  string
		cursor int
	}{
		{[]string{input.CmdLineStart}, text, 0},
		{[]string{input.CmdLineEnd}, text, 11},
		{[]string{input.CmdCharLeft}, text, 4},
		{[]string{input.CmdCharRight}, text, 6},
		{[]string{input.CmdWordLeft}, text, 4},
		{[]string{input.CmdWordRight}, text, 7},
		{[]string{input.CmdBackspace}, "foo ar baz", 4},
		{[]string{input.CmdDeleteChar}, "foo br baz", 5},
		{[]string{input.CmdKillWordBack}, "foo ar baz", 4},
		{[]string{input.CmdKillWordForward}, "foo b baz", 5},
		{[]string{input.CmdKillLineBack}, "ar baz", 0},
		{[]string{input.CmdKillLineForward}, "foo b", 5},
		{[]string{input.CmdTranspose}, "foo abr baz", 6},
		{[]string{input.CmdKillWordForward, input.CmdYankKill}, text, 7},
		{[]string{input.CmdKillLineBack, input.CmdLineEnd, input.CmdYankKill}, "ar bazfoo b", 11},
	}
	covered := map[string]bool{}
	for _, tc := range cases {
		for _, ti := range textInputs(t, text) {
			// Put the cursor after "foo b" with the commands themselves.
			ti.apply(core.Command{ID: input.CmdLineStart})
			for range 5 {
				ti.apply(core.Command{ID: input.CmdCharRight})
			}
			for _, id := range tc.cmds {
				ti.apply(core.Command{ID: id})
				covered[id] = true
			}
			if v, c := ti.state(); v != tc.value || c != tc.cursor {
				t.Errorf("%s: %v = (%q, %d), want (%q, %d)", ti.name, tc.cmds, v, c, tc.value, tc.cursor)
			}
		}
	}
	for _, id := range input.ReadlineCommandIDs() {
		if !covered[id] {
			t.Errorf("editing command %s has no case: add one so every text input is checked against it", id)
		}
	}
}

// TestReadlineRowsBindToTheTypingBase fails when a Readline row is defined
// for one scope (a field, a modal, a component) instead of once for every
// typing mode: the shipped rows carry no scope or mode, ReadlineBindings is
// only ever called with an empty scope, and no shipped binding file binds an
// editing command itself.
func TestReadlineRowsBindToTheTypingBase(t *testing.T) {
	for _, b := range input.ReadlineBindings(input.TextEntryMode, "") {
		if b.Scope != "" || b.Mode != input.TextEntryMode || b.When != "" {
			t.Errorf("readline row %v: want mode %q, no scope, no guard", b.Keys, input.TextEntryMode)
		}
	}
	call := regexp.MustCompile(`ReadlineBindings\(([^,()\n]+),\s*([^()\n]*)\)`)
	const root = "../.." // the module root, from widgets/modal
	err := filepath.WalkDir(root, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && strings.HasPrefix(d.Name(), ".") && path != root {
			return filepath.SkipDir
		}
		switch {
		case strings.HasSuffix(path, ".go") && !strings.HasSuffix(path, "_test.go"):
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			for _, m := range call.FindAllStringSubmatch(string(src), -1) {
				if strings.TrimSpace(m[2]) != `""` && path != filepath.Join(root, "widgets", "input", "readline.go") {
					t.Errorf("%s: %s binds the editing rows to one scope; bind them once with scope \"\" on the text-entry base mode", path, m[0])
				}
			}
		case strings.HasSuffix(path, ".json") && !strings.Contains(path, "testdata") && filepath.Base(path) != "readline_bindings.json":
			src, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			var rows []core.Binding
			if json.Unmarshal(src, &rows) != nil {
				return nil // not a list of binding rows
			}
			for _, b := range rows {
				if input.IsReadlineCommand(b.Command) && (b.Scope != "" || b.Mode != input.TextEntryMode) {
					t.Errorf("%s: row %v -> %s is bound in mode %q scope %q; editing commands are bound once, in readline_bindings.json on the %q base", path, b.Keys, b.Command, b.Mode, b.Scope, input.TextEntryMode)
				}
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}
