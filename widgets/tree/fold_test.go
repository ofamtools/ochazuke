package tree

import (
	"maps"
	"slices"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/query"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

func TestFilteredTreeFoldCommands(t *testing.T) {
	for name, apply := range map[string]func(*Model, string){
		"text": func(m *Model, term string) { m.SetQuery(term) },
		"row": func(m *Model, term string) {
			filter := traits.RowFilter{}
			if term != "" {
				filter = traits.RowFilter{Key: term, Match: func(s traits.RowSubject) bool { return s.ID == "leaf" }}
			}
			m.SetRowFilter(filter)
		},
		"spec": func(m *Model, term string) {
			var spec query.Spec
			if term != "" {
				spec.Tokens = []query.Token{{Kind: query.TokenClause, Field: "tag", Values: []string{term}}}
			}
			m.SetQuerySpec(spec, nil)
		},
	} {
		t.Run(name, func(t *testing.T) {
			m := New([]Node{
				{ID: "root", Children: []Node{
					{ID: "branch", Children: []Node{
						{ID: "leaf", Label: "first second", Fields: map[string]any{"tag": []string{"first", "second"}}},
						{ID: "filtered-out"},
					}},
				}},
				{ID: "other", Children: []Node{{ID: "unmatched"}}},
			})
			base := map[string]bool{"root": true}
			m.Folded = maps.Clone(base)
			expanded := []string{"root", "branch", "leaf"}

			apply(m, "first")
			open := assertTreeFoldProjection(t, m, expanded, false, 0)

			m.FoldAll()
			closed := assertTreeFoldProjection(t, m, []string{"root"}, true, 2)
			root := closed.Props["nodes"].([]ui.TreeNode)[0]
			if open.CacheKey == closed.CacheKey || root.Expanded == nil || *root.Expanded {
				t.Fatalf("FoldAll did not invalidate and collapse the rendered tree (expanded=%v)", root.Expanded)
			}
			if got := root.Meta; !slices.Contains(got, ui.TreeMeta{Text: "(+2)", Tone: "muted"}) {
				t.Fatalf("folded root meta = %v, want hidden match count", got)
			}

			if !m.Unfold() {
				t.Fatal("Unfold did not open the filtered root")
			}
			assertTreeFoldProjection(t, m, []string{"root", "branch"}, false, 1)
			if !m.Select("branch") || !m.ToggleFold() {
				t.Fatal("ToggleFold did not open the filtered branch")
			}
			assertTreeFoldProjection(t, m, expanded, false, 0)
			if !m.Select("leaf") || !m.Fold() || m.SelectedID != "branch" {
				t.Fatalf("Fold on a filtered leaf selected %q, want its parent", m.SelectedID)
			}
			assertTreeFoldProjection(t, m, []string{"root", "branch"}, true, 1)

			if !m.HandleCommand(core.Command{ID: CmdFoldOrStepIn}) {
				t.Fatal("StepIn did not open the filtered branch")
			}
			assertTreeFoldProjection(t, m, expanded, false, 0)
			if !m.HandleCommand(core.Command{ID: CmdFoldOrParent}) {
				t.Fatal("StepOut did not collapse the filtered branch")
			}
			assertTreeFoldProjection(t, m, []string{"root", "branch"}, true, 1)

			apply(m, "first")
			spec := m.QuerySpec()
			spec.Sort = []query.Key{{Field: "label", Dir: query.DirAsc}}
			m.SetQuerySpec(spec, nil)
			assertTreeFoldProjection(t, m, []string{"root", "branch"}, true, 1)
			// The result stays the same, but a changed query reveals it again.
			apply(m, "second")
			assertTreeFoldProjection(t, m, expanded, false, 0)

			m.FoldAll()
			m.UnfoldAll()
			assertTreeFoldProjection(t, m, expanded, false, 0)
			m.FoldAll()
			copy := m.Copy()
			if !copy.Reveal("leaf") {
				t.Fatal("Reveal could not open the filtered path in a model copy")
			}
			assertTreeFoldProjection(t, &copy, expanded, false, 0)
			assertTreeFoldProjection(t, m, []string{"root"}, true, 2)

			apply(m, "")
			if !maps.Equal(m.Folded, base) {
				t.Fatalf("clearing filter restored folds %v, want %v", m.Folded, base)
			}
			assertTreeFoldProjection(t, m, []string{"root", "other", "unmatched"}, true, 1)
			apply(m, "second")
			assertTreeFoldProjection(t, m, expanded, false, 0)
		})
	}
}

func assertTreeFoldProjection(t *testing.T, m *Model, wantIDs []string, folded bool, foldCount int) ui.ViewNode {
	t.Helper()
	var ids []string
	for _, row := range m.Flatten() {
		ids = append(ids, row.ID)
	}
	if !slices.Equal(ids, wantIDs) {
		t.Fatalf("visible rows = %v, want %v", ids, wantIDs)
	}
	view := m.View("tree")
	for _, facts := range []map[string]any{view.Facts, m.ContextFrame("", "tree").Facts} {
		if facts["folded"] != folded || facts["foldCount"] != foldCount {
			t.Fatalf("folded=%v foldCount=%v, want %v/%d", facts["folded"], facts["foldCount"], folded, foldCount)
		}
	}
	return view
}

func TestFilteredTreeFoldAllUsesProjectedGroups(t *testing.T) {
	m := New(workForest())
	m.SetGroupPlacement(GroupPlaceRoot)
	m.SetQuerySpec(query.Spec{
		Tokens: []query.Token{{Kind: query.TokenClause, Field: "status", Values: []string{"todo"}}},
		Group:  []query.Key{{Field: "status"}},
	}, nil)

	group := GroupNodeID("status", "todo", "")
	assertTreeFoldProjection(t, m, []string{group, "a1", "a3", "b2"}, false, 0)
	m.FoldAll()
	assertTreeFoldProjection(t, m, []string{group}, true, 1)

	// A layout change can move a group outside the projection without
	// changing the active filter or counting the old group as collapsed.
	m.SetGroupPlacement(GroupPlaceParent)
	assertTreeFoldProjection(t, m, []string{
		"pA", GroupNodeID("status", "todo", "pA"), "a1", "a3",
		"pB", GroupNodeID("status", "todo", "pB"), "b2",
	}, false, 0)
}
