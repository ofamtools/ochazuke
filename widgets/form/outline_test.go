package form

import (
	"reflect"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
)

// outlineForm is a GroupPrefixFull form over the given field names, each
// valued "v".
func outlineForm(names ...string) *Model {
	specs := make([]core.ParamSpec, len(names))
	values := map[string]any{}
	for i, n := range names {
		specs[i] = core.ParamSpec{Name: n, Type: core.ParamString}
		values[n] = "v"
	}
	m := New("T", specs, values)
	m.GroupBy = GroupPrefixFull
	return m
}

func viewGroups(t *testing.T, m *Model) []ui.FormGroup {
	t.Helper()
	g, _ := m.View("f").Props["groups"].([]ui.FormGroup)
	return g
}

// Every dotted prefix that holds fields, or more than one child group, is a
// header nested under the header above it; a chain with one child and no
// fields of its own collapses into that child.
func TestGroupByPrefixFullNestsDottedPrefixes(t *testing.T) {
	m := outlineForm("selfHosted.port", "selfHosted.featuresPage.enabled", "selfHosted.featuresPage.title",
		"db.path", "x.y.z.leaf", "plain")
	want := []ui.FormGroup{
		{Name: "selfHosted.", Count: 3, Fields: 1},
		{Name: "selfHosted.featuresPage.", Level: 1, Count: 2, Fields: 2},
		{Name: "db.", Count: 1, Fields: 1},
		{Name: "x.y.z.", Count: 1, Fields: 1},
		{Name: "plain", Count: 1, Fields: 1},
	}
	if got := viewGroups(t, m); !reflect.DeepEqual(got, want) {
		t.Errorf("groups\n got %+v\nwant %+v", got, want)
	}

	// A parent with no fields of its own still heads two child groups.
	m = outlineForm("a.b.one", "a.c.two")
	want = []ui.FormGroup{
		{Name: "a.", Count: 2},
		{Name: "a.b.", Level: 1, Count: 1, Fields: 1},
		{Name: "a.c.", Level: 1, Count: 1, Fields: 1},
	}
	if got := viewGroups(t, m); !reflect.DeepEqual(got, want) {
		t.Errorf("branching groups\n got %+v\nwant %+v", got, want)
	}
}

// Folding a parent header hides its child headers and every field under it.
func TestGroupByPrefixFullFoldParentHidesDescendants(t *testing.T) {
	m := outlineForm("a.x", "a.b.y", "a.b.c.z", "d.w")
	m.HandleCommand(core.Command{ID: CmdFoldClose})
	wantLines(t, "a folded", drawLines(m),
		"▸ ▸ a. (3)",
		"",
		"  ▾ d. (1)",
		"  d.w   v",
		"  ⏎ submit",
	)
	m.HandleCommand(core.Command{ID: CmdFoldOpen})
	if g := viewGroups(t, m); len(g) != 4 || g[2].Name != "a.b.c." || g[2].Level != 2 {
		t.Errorf("reopened groups %+v", g)
	}
}

// While filtering, a header stays when any field below it, at any depth,
// matches, and a group with no match hides.
func TestGroupByPrefixFullFilterKeepsAncestors(t *testing.T) {
	m := outlineForm("a.x", "a.b.y", "a.b.c.zed", "d.w")
	m.Filter("zed", "")
	want := []ui.FormGroup{
		{Name: "a.", Count: 1},
		{Name: "a.b.", Level: 1, Count: 1},
		{Name: "a.b.c.", Level: 2, Count: 1, Fields: 1},
	}
	if got := viewGroups(t, m); !reflect.DeepEqual(got, want) {
		t.Errorf("filtered groups\n got %+v\nwant %+v", got, want)
	}
}

// The outline draws from the groups prop: headers and their fields indent
// per level, only top-level groups get a blank line, and GroupShortLabels
// draws each field without its group's prefix.
func TestGroupByPrefixFullRenders(t *testing.T) {
	m := outlineForm("db.path", "db.wal", "modal.escapeGuard", "modal.form.width", "modal.form.height", "ui.theme")
	wantLines(t, "full keys", drawLines(m),
		"▸ ▾ db. (2)",
		"  db.path               v",
		"  db.wal                v",
		"",
		"  ▾ modal. (3)",
		"  modal.escapeGuard     v",
		"    ▾ modal.form. (2)",
		"    modal.form.width    v",
		"    modal.form.height   v",
		"",
		"  ▾ ui. (1)",
		"  ui.theme              v",
		"  ⏎ submit",
	)
	m.GroupShortLabels = true
	wantLines(t, "short labels", drawLines(m),
		"▸ ▾ db. (2)",
		"  path          v",
		"  wal           v",
		"",
		"  ▾ modal. (3)",
		"  escapeGuard   v",
		"    ▾ modal.form. (2)",
		"    width       v",
		"    height      v",
		"",
		"  ▾ ui. (1)",
		"  theme         v",
		"  ⏎ submit",
	)
}
