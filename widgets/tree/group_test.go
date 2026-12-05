package tree

import (
	"fmt"
	"slices"
	"strings"
	"testing"

	"ofam.dev/ochazuke/query"
)

// workForest is two projects with tasks; tasks carry status, prio and tags.
func workForest() []Node {
	task := func(id, status string, prio int, tags ...string) Node {
		f := map[string]any{"status": status, "prio": prio}
		if len(tags) > 0 {
			f["tags"] = tags
		}
		return Node{ID: id, Label: id, Fields: f}
	}
	return []Node{
		{ID: "pA", Label: "pA", Children: []Node{
			task("a1", "todo", 3, "x"),
			task("a2", "doing", 1),
			task("a3", "todo", 2, "x", "y"),
		}},
		{ID: "pB", Label: "pB", Children: []Node{
			task("b1", "done", 2),
			task("b2", "todo", 1),
		}},
	}
}

// outline draws the visible rows as "depth-indented id" lines.
func outline(m *Model) string {
	var b strings.Builder
	for _, r := range m.Flatten() {
		fmt.Fprintf(&b, "%s%s\n", strings.Repeat("  ", r.Depth), r.ID)
	}
	return b.String()
}

func TestTreeGroupPlacementParent(t *testing.T) {
	m := New(workForest())
	m.SetQuerySpec(query.Spec{Group: []query.Key{{Field: "status"}}}, nil)
	want := `pA
  group:status=todo@pA
    a1
    a3
  group:status=doing@pA
    a2
pB
  group:status=done@pB
    b1
  group:status=todo@pB
    b2
`
	if got := outline(m); got != want {
		t.Fatalf("outline:\n%s\nwant:\n%s", got, want)
	}
	m.SelectedID = "group:status=todo@pA"
	f := m.ContextFrame("", "").Facts
	if f["queryGroup"] != true || f["groupItemCount"] != 2 || f["groupPlacement"] != GroupPlaceParent {
		t.Fatalf("group facts = %v", f)
	}
	if !m.ToggleFold() || slices.Contains(strings.Fields(outline(m)), "a1") {
		t.Fatalf("fold on a group node did not hide its items:\n%s", outline(m))
	}
	m.SetNodes(workForest())
	if !m.Folded["group:status=todo@pA"] {
		t.Fatal("SetNodes pruned the group node's fold")
	}
}

func TestTreeGroupPlacementRoot(t *testing.T) {
	m := New(workForest())
	m.SetGroupPlacement(GroupPlaceRoot)
	m.SetQuerySpec(query.Spec{
		Tokens: []query.Token{{Kind: query.TokenClause, Field: "status", Values: []string{"todo", "doing"}}},
		Group:  []query.Key{{Field: "status", Dir: query.DirDesc}},
	}, nil)
	want := `group:status=todo@
  a1
  a3
  b2
group:status=doing@
  a2
`
	if got := outline(m); got != want {
		t.Fatalf("outline:\n%s\nwant:\n%s", got, want)
	}
	for _, r := range m.Flatten() {
		if r.ID == "b2" && (len(r.Node.Meta) == 0 || r.Node.Meta[len(r.Node.Meta)-1].Text != "pB") {
			t.Fatalf("b2 meta = %v, want its path pB", r.Node.Meta)
		}
	}
}

func TestTreeSiblingSort(t *testing.T) {
	m := New(workForest())
	m.SetQuerySpec(query.Spec{Sort: []query.Key{{Field: "prio", Dir: query.DirAsc}}}, nil)
	want := "pA\n  a2\n  a3\n  a1\npB\n  b2\n  b1\n"
	if got := outline(m); got != want {
		t.Fatalf("outline:\n%s\nwant:\n%s", got, want)
	}
}

func TestTreeGroupMultiLevel(t *testing.T) {
	m := New(workForest()[:1])
	m.SetQuerySpec(query.Spec{Group: []query.Key{{Field: "status"}, {Field: "tags"}}}, nil)
	want := `pA
  group:status=todo@pA
    group:tags=x@group:status=todo@pA
      a1
      a3
    group:tags=y@group:status=todo@pA
      a3@group:tags=y@group:status=todo@pA
  group:status=doing@pA
    a2
`
	if got := outline(m); got != want {
		t.Fatalf("outline:\n%s\nwant:\n%s", got, want)
	}
}

func TestTreeQueryFilterKeepsAncestors(t *testing.T) {
	m := New(workForest())
	m.SetQuerySpec(query.Spec{Tokens: []query.Token{{Kind: query.TokenClause, Field: "status", Values: []string{"done"}}}}, nil)
	if got, want := outline(m), "pB\n  b1\n"; got != want {
		t.Fatalf("outline:\n%s\nwant:\n%s", got, want)
	}
}

// TestTreeGroupLevelValues covers a group level that lists its values:
// listed groups in order, nodes with none of them under "other" last, and
// empty listed groups skipped or drawn by ShowEmptyGroups.
func TestTreeGroupLevelValues(t *testing.T) {
	m := New(workForest())
	m.SetGroupPlacement(GroupPlaceRoot)
	m.SetQuerySpec(query.ParseText("@group:tags=y|z|x", nil), nil)
	want := `group:tags=y@
  a3
group:tags=x@
  a1
  a3@group:tags=x@
group:tags=@
  pA
  a2
  pB
  b1
  b2
`
	if got := outline(m); got != want {
		t.Fatalf("outline:\n%s\nwant:\n%s", got, want)
	}
	for _, r := range m.Flatten() {
		if r.ID == "group:tags=@" && r.Node.Label != query.OtherGroupLabel {
			t.Fatalf("no-value group label = %q, want %q", r.Node.Label, query.OtherGroupLabel)
		}
	}
	m.SetShowEmptyGroups(true)
	if got := outline(m); !strings.Contains(got, "group:tags=y@\n  a3\ngroup:tags=z@\ngroup:tags=x@") {
		t.Fatalf("ShowEmptyGroups did not draw the empty listed group:\n%s", got)
	}
}
