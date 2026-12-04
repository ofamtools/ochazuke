package tree_test

import (
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/input"
	"ofam.dev/ochazuke/widgets/tree"
)

// TestTreeInlineEditRunsEveryEditingCommandLikeLine requires the inline
// editor to apply every Readline command exactly as input.Line does (the
// shared editing implementation; widgets/modal's text-entry test holds the
// expected results for the other text inputs).
func TestTreeInlineEditRunsEveryEditingCommandLikeLine(t *testing.T) {
	const text = "foo bar baz"
	for _, id := range input.ReadlineCommandIDs() {
		m := tree.New([]tree.Node{{ID: "a", Label: text}})
		if !m.StartRename("") {
			t.Fatal("StartRename failed")
		}
		ref := input.NewLine(text)
		for _, step := range []string{input.CmdLineStart, input.CmdCharRight, input.CmdCharRight, input.CmdKillWordForward, id} {
			if !m.HandleEditCommand(core.Command{ID: step}) {
				t.Fatalf("%s: inline edit did not handle %s", id, step)
			}
			ref.HandleCommand(core.Command{ID: step})
		}
		if got := m.Edit(); got.Value() != ref.Value() || got.Cursor() != ref.Cursor {
			t.Errorf("%s: inline edit (%q, %d), input.Line (%q, %d)", id, got.Value(), got.Cursor(), ref.Value(), ref.Cursor)
		}
	}
}

func TestTreeWidgetLabelRunsLabelSpansAndCacheKey(t *testing.T) {
	m := tree.New([]tree.Node{
		{
			ID: "n1",
			LabelRuns: []ui.InlineRun{
				{Text: "Open "},
				{Kind: "link", Label: "Doc", Ref: &core.Ref{Kind: "document", ID: "d-1"}},
			},
		},
		{
			ID:         "n2",
			Label:      "Fading",
			LabelSpans: []ui.ToneSpan{{From: 0, To: 6, Tone: "accent"}},
		},
	})

	v1 := m.View("tr")
	links := ui.NodeLinks(&v1, 0)
	if len(links) != 1 || links[0].Label != "Doc" || links[0].Ref == nil || links[0].Ref.ID != "d-1" {
		t.Fatalf("NodeLinks on tree.Model.View = %+v", links)
	}

	// Updating LabelSpans (e.g. next dissolve frame) must invalidate CacheKey.
	m.Nodes[1].LabelSpans = []ui.ToneSpan{{From: 0, To: 5, Tone: "row.dim"}, {From: 5, To: 6, Tone: "accent"}}
	v2 := m.View("tr")
	if v1.CacheKey == v2.CacheKey {
		t.Fatalf("CacheKey did not change after LabelSpans update: %d", v1.CacheKey)
	}
}
