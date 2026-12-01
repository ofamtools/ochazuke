package otea

import (
	"testing"

	tea "charm.land/bubbletea/v2"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
)

func TestRemovedFocusMovesToNearestNeighbor(t *testing.T) {
	for _, keep := range []bool{false, true} {
		ids := []string{"a", "b", "c", "d"}
		sh := newShell(t, func(core.State) ui.ViewNode {
			n := ui.ViewNode{Kind: ui.KindVStack}
			for _, id := range ids {
				n.Children = append(n.Children, card(id))
			}
			return n
		})
		sh.KeepRemovedFocus = keep
		f := sh.State.ActiveFrame()
		f.FocusID = "c"
		sh.State = sh.State.WithActiveFrame(f)
		sh.Update(tea.WindowSizeMsg{Width: 40, Height: 20})

		// c leaves: the row that took its place (d) gets the focus.
		ids = []string{"a", "b", "d"}
		sh.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
		want := "d"
		if keep {
			want = "c"
		}
		if got := sh.State.ActiveFrame().FocusID; got != want {
			t.Fatalf("keep=%v: focus after removing c = %q, want %q", keep, got, want)
		}
		if keep {
			continue
		}
		// The last row leaves: the previous one gets the focus.
		ids = []string{"a", "b"}
		sh.Update(tea.WindowSizeMsg{Width: 40, Height: 20})
		if got := sh.State.ActiveFrame().FocusID; got != "b" {
			t.Fatalf("focus after removing the last row d = %q, want b", got)
		}
	}
}
