package ui

import (
	"strings"
	"testing"
)

// outlineTree is a section A holding a section A1 (with a leaf x) and a
// leaf A2, then a top-level leaf B.
func outlineTree(props map[string]any) ViewNode {
	p := map[string]any{
		"nodes": []map[string]any{
			{"label": "A", "children": []map[string]any{
				{"label": "A1", "children": []map[string]any{{"label": "x"}}},
				{"label": "A2"},
			}},
			{"label": "B"},
		},
		"selected": 4,
	}
	for k, v := range props {
		p[k] = v
	}
	return ViewNode{ID: "tree", Kind: KindTree, Focusable: true, Props: p}
}

// TestTreeOutlineLook covers the tree's outline props, one value each:
// guideStyle (bar, branch, none, and unset following guides), gapBranches,
// branchTones (branch rows and bar rails) and branchGlyphs.
func TestTreeOutlineLook(t *testing.T) {
	cases := []struct {
		name  string
		props map[string]any
		want  []string
	}{
		{"unset follows guides", nil, []string{"▾ A", "├─ ▾ A1", "│  └─ · x", "└─ · A2", "· B"}},
		{"branch", map[string]any{"guideStyle": GuideBranch, "guides": false}, []string{"▾ A", "├─ ▾ A1", "│  └─ · x", "└─ · A2", "· B"}},
		{"none", map[string]any{"guideStyle": GuideNone}, []string{"▾ A", "  ▾ A1", "    · x", "  · A2", "· B"}},
		{"bar", map[string]any{"guideStyle": GuideBar}, []string{"▾ A", "│ ▾ A1", "│ │ · x", "│ · A2", "· B"}},
		{"bar with gaps and glyphs", map[string]any{
			"guideStyle": GuideBar, "gapBranches": true, "branchGlyphs": []string{"#", "##"},
		}, []string{"▾ # A", "│ ▾ ## A1", "│ │ · x", "│", "│ · A2", "", "· B"}},
	}
	for _, tc := range cases {
		got := renderPlainRows(NewRenderer(0), outlineTree(tc.props), "tree", 30, 12)
		for len(got) > 0 && got[len(got)-1] == "" {
			got = got[:len(got)-1]
		}
		if strings.Join(got, "\n") != strings.Join(tc.want, "\n") {
			t.Errorf("%s:\n%s\nwant:\n%s", tc.name, strings.Join(got, "\n"), strings.Join(tc.want, "\n"))
		}
	}

	th := DefaultDarkTheme()
	fr, _ := Render(outlineTree(map[string]any{
		"guideStyle": GuideBar, "branchTones": []string{"heading.1", "heading.2"},
	}), th, "tree", 30, 12)
	lines := strings.Split(fr.ANSI, "\n")
	if h2 := th.SGR("heading.2"); !strings.Contains(lines[1], h2+"A1") {
		t.Errorf("branch row A1 is not drawn in heading.2: %q", lines[1])
	}
	if !strings.Contains(lines[2], th.SGR("heading.1")+railGlyph) || !strings.Contains(lines[2], th.SGR("heading.2")+railGlyph) {
		t.Errorf("rails of x are not in their sections' tones: %q", lines[2])
	}
}
