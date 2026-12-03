package ochazuke_deps_test

import (
	"encoding/json"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
)

// libraryBindingRows reads every binding row the library ships as data: each
// .json file in the module (testdata and hidden directories aside) shaped as
// a row list ([binding, ...], as widgets/*/bindings.json) or a row map
// ({"<trait>": [binding, ...]}, as traits/bindings.json), plus the standard
// motion rows (core.StandardBindings).
func libraryBindingRows(t *testing.T) map[string][]core.Binding {
	t.Helper()
	out := map[string][]core.Binding{"core.StandardBindings": core.StandardBindings("normal")}
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if path != "." && (strings.HasPrefix(d.Name(), ".") || d.Name() == "testdata") {
				return filepath.SkipDir
			}
			return nil
		}
		if filepath.Ext(path) != ".json" {
			return nil
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var list []core.Binding
		if json.Unmarshal(data, &list) == nil {
			out[path] = list
			return nil
		}
		var byTrait map[string][]core.Binding
		if json.Unmarshal(data, &byTrait) == nil {
			for name, rows := range byTrait {
				out[path+" "+name] = rows
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}

// TestBracketKeysOnlyChangePages: `[` and `]` are reserved for changing pages
// (hub family rule, 2026-12-03). No default row binds either key, bare or
// anywhere in a sequence, to anything but page.prev / page.next.
func TestBracketKeysOnlyChangePages(t *testing.T) {
	rows := libraryBindingRows(t)
	if len(rows["traits/bindings.json motion"]) == 0 {
		t.Fatal("traits/bindings.json was not read")
	}
	for src, list := range rows {
		for _, b := range list {
			if !slices.Contains(b.Keys, "[") && !slices.Contains(b.Keys, "]") {
				continue
			}
			if b.Command != core.CmdPagePrev && b.Command != core.CmdPageNext {
				t.Errorf("%s: %v runs %q; [ and ] only change pages", src, b.Keys, b.Command)
			}
		}
	}
}
