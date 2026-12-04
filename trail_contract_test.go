package ochazuke_deps_test

import (
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/pathpicker"
	"ofam.dev/ochazuke/widgets/picker"
	"ofam.dev/ochazuke/widgets/tree"
)

// trailSurface is one library region that swaps its content as the user
// drills in. open drills it at least two levels; view draws it; shows is
// the label of the level the region shows; run hands a command to it.
type trailSurface struct {
	verb  string // the drill verb
	open  func(t *testing.T) trailRegion
	label string
}

type trailRegion struct {
	view  func() ui.ViewNode
	id    string
	shows func() string
	run   func(core.Command)
}

// trailDrillExcused lists library verbs that look like drilling in (their
// last word is drill, into, in or open) but swap no region's content.
var trailDrillExcused = map[string]string{
	"fold.open":          "unfolds a node; the region keeps its content",
	"tree.fold.open":     "unfolds a node; the region keeps its content",
	"tree.fold.in":       "moves the cursor to the first child; the region keeps its content",
	"modal.open":         "pushes a new overlay; the region under it is unchanged",
	"page.open":          "switches pages (tabs); a page is not a level of another",
	"markdown.link.open": "emitted to the host, which opens the link elsewhere",
}

func trailSurfaces() []trailSurface {
	return []trailSurface{
		{verb: picker.CmdDrill, label: "nested picker", open: func(t *testing.T) trailRegion {
			level := func(title string, ids ...string) picker.Level {
				lv := picker.Level{Title: title}
				for _, id := range ids {
					lv.Items = append(lv.Items, picker.Item{ID: id, Title: id, HasChildren: true})
				}
				return lv
			}
			m := picker.New("Root", level("Root", "docs").Items)
			m.Children = func(it picker.Item) (picker.Level, bool) {
				switch it.ID {
				case "docs":
					return level("Docs", "plans"), true
				case "plans":
					return level("Plans", "a"), true
				}
				return picker.Level{}, false
			}
			m.DrillFocused()
			m.DrillFocused()
			return trailRegion{
				view: func() ui.ViewNode { return m.View("p") }, id: "p",
				shows: func() string { return m.Title },
				run:   func(c core.Command) { m.HandleCommand(c) },
			}
		}},
		{verb: tree.CmdHoistIn, label: "hoisted tree", open: func(t *testing.T) trailRegion {
			m := tree.New([]tree.Node{{ID: "a", Label: "Alpha", Children: []tree.Node{
				{ID: "b", Label: "Beta", Children: []tree.Node{{ID: "c", Label: "Gamma", Children: []tree.Node{{ID: "d", Label: "Delta"}}}}}}}})
			m.TrailRoot = "Tasks"
			m.Hoist("a")
			m.Hoist("b")
			m.Hoist("c")
			return trailRegion{
				view: func() ui.ViewNode { return m.View("t") }, id: "t",
				shows: func() string { return m.HoistPath()[len(m.HoistPath())-1].Label },
				run:   func(c core.Command) { m.HandleCommand(c) },
			}
		}},
		{verb: pathpicker.CmdOpen, label: "path picker", open: func(t *testing.T) trailRegion {
			dir := filepath.Join(t.TempDir(), "one", "two")
			if err := os.MkdirAll(dir, 0o755); err != nil {
				t.Fatal(err)
			}
			m, err := pathpicker.New(nil, dir, pathpicker.PickAny)
			if err != nil {
				t.Fatal(err)
			}
			return trailRegion{
				view: func() ui.ViewNode { return m.View("pp") }, id: "pp",
				shows: func() string { return filepath.Base(m.Dir) },
				run:   func(c core.Command) { m.HandleCommand(c) },
			}
		}},
	}
}

// Every library region that swaps its content states a trail once drilled:
// at least two crumbs, the last one naming what the region shows; trail.to
// on a middle crumb (its verb, through ui.TrailCommand) returns the region
// to that level. A verb that looks like drilling in is a listed surface or
// excused with a reason.
func TestTrailContract(t *testing.T) {
	listed := map[string]bool{}
	for _, s := range trailSurfaces() {
		listed[s.verb] = true
		t.Run(s.label, func(t *testing.T) {
			r := s.open(t)
			trail := ui.TrailAt(r.view(), r.id)
			if len(trail) < 2 {
				t.Fatalf("drilled region states no trail: %v", trail)
			}
			if last := trail[len(trail)-1].Label; last != r.shows() {
				t.Fatalf("last crumb %q, region shows %q", last, r.shows())
			}
			mid := len(trail) / 2
			if mid == len(trail)-1 {
				mid--
			}
			cmd, ok := ui.TrailCommand(trail, mid)
			if !ok {
				t.Fatalf("crumb %d (%q) names no verb", mid, trail[mid].Label)
			}
			r.run(cmd)
			after := ui.TrailAt(r.view(), r.id)
			if mid > 0 && (len(after) != mid+1 || after[mid].Label != trail[mid].Label) {
				t.Fatalf("trail.to %d: trail %q, want it to end at %q", mid, ui.TrailPath(after, ""), trail[mid].Label)
			}
		})
	}

	drill := regexp.MustCompile(`\.(drill|into|in|open)$`)
	var unlisted []string
	for _, id := range libraryCommandIDs(t) {
		if drill.MatchString(id) && !listed[id] && trailDrillExcused[id] == "" {
			unlisted = append(unlisted, id)
		}
	}
	if len(unlisted) > 0 {
		t.Fatalf("drill-like verbs with no trail surface and no listed reason (add a trailSurfaces row or a trailDrillExcused reason): %v", unlisted)
	}
}

// libraryCommandIDs reads every command ID constant (Cmd... = "...") the
// library declares outside tests and examples.
func libraryCommandIDs(t *testing.T) []string {
	re := regexp.MustCompile(`Cmd[A-Za-z]*\s*=\s*"([a-z][a-z0-9.]*)"`)
	var out []string
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() && (strings.HasPrefix(d.Name(), ".") && path != "." || d.Name() == "examples") {
			return filepath.SkipDir
		}
		if d.IsDir() || !strings.HasSuffix(path, ".go") || strings.HasSuffix(path, "_test.go") {
			return nil
		}
		src, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range re.FindAllStringSubmatch(string(src), -1) {
			if !slices.Contains(out, m[1]) {
				out = append(out, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return out
}
