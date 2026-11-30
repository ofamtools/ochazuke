package ui

import (
	"crypto/sha256"
	"fmt"
	"strings"
	"testing"
)

// listWalkDigest renders node(sel) for every formWalkSteps step at balanced
// and compact density and hashes every frame and cursor.
func listWalkDigest(setup func(*Renderer), node func(sel int) ViewNode) string {
	r := NewRenderer(0)
	setup(r)
	h := sha256.New()
	for _, sel := range formWalkSteps() {
		for _, th := range []Theme{DefaultDarkTheme(), withDensity(DensityCompact)} {
			f, _ := r.Render(node(sel), th, "x", 30, 12)
			h.Write([]byte(f.ANSI))
			fmt.Fprintf(h, "%+v", f.Cursor)
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// withProps returns node with extra props merged in.
func withProps(node func(sel int) ViewNode, extra map[string]any) func(sel int) ViewNode {
	return func(sel int) ViewNode {
		n := node(sel)
		for k, v := range extra {
			n.Props[k] = v
		}
		return n
	}
}

// lineWalk is a single-line input (or, with form, a one-field form) whose
// cursor is at sel in a 60-rune value, so the walk scrolls horizontally.
func lineWalk(form bool) func(sel int) ViewNode {
	return lineNode(form, strings.Repeat("abcdefghij", 6))
}

func lineNode(form bool, value string) func(sel int) ViewNode {
	return func(sel int) ViewNode {
		if form {
			return ViewNode{ID: "x", Kind: KindForm, Focusable: true, Props: map[string]any{
				"fields": []any{map[string]any{"name": "name", "type": "string"}},
				"values": map[string]any{"name": value}, "active": 0, "editing": true, "cursor": sel}}
		}
		return ViewNode{ID: "x", Kind: KindInput, Focusable: true, Props: map[string]any{"value": value, "cursor": sel}}
	}
}

// Digests of the walks before pickers and multiline inputs moved to the
// stateful follow (the stateless window, captured at a84a2b5c).
const (
	originalPickerWalk    = "244e951e405b2b36cc792021373a0f99cf3a587e5bd9cc6cfb956d21e2965ba9"
	originalInputWalk     = "887020c8580754d09599bfecacf5a9daee6eb0eeedc0a00c11cb4074d8057231"
	originalWrapInputWalk = "887020c8580754d09599bfecacf5a9daee6eb0eeedc0a00c11cb4074d8057231" // short lines: wrapping changes nothing
	originalLineInputWalk = "08d92dd3fbddb195d22ba4b7827871c388b8ec1bea4bb1e64873d95243a460d0"
	originalLineFormWalk  = "756aff782978fd17a6227623254f864e78ffae5905fd5b5aa41944c8419c68d2"
)

func TestPickerAndInputStatelessFollowMatchOriginalWindow(t *testing.T) {
	fx := padFixtures()
	stateless := func(r *Renderer) { r.ScrollOff = 3; r.StatelessScrollFollow = true }
	cases := []struct {
		name, want string
		node       func(sel int) ViewNode
	}{
		{"picker", originalPickerWalk, fx[KindPicker].node},
		{"multiline input", originalInputWalk, fx[KindInput].node},
		{"wrapped multiline input", originalWrapInputWalk, withProps(fx[KindInput].node, map[string]any{"wrap": true})},
	}
	for _, tc := range cases {
		if got := listWalkDigest(stateless, tc.node); got != tc.want {
			t.Errorf("%s, Renderer.StatelessScrollFollow: frames differ from the original window (%s)", tc.name, got)
		}
		if got := listWalkDigest(func(r *Renderer) { r.ScrollOff = 3 }, withProps(tc.node, map[string]any{"followStateless": true})); got != tc.want {
			t.Errorf("%s, followStateless prop: frames differ from the original window (%s)", tc.name, got)
		}
	}
}

func TestSideScrollOffZeroMatchesOriginalLines(t *testing.T) {
	for _, tc := range []struct {
		name, want string
		form       bool
	}{{"input", originalLineInputWalk, false}, {"form text field", originalLineFormWalk, true}} {
		if got := listWalkDigest(func(r *Renderer) { r.ScrollOff = 3 }, lineWalk(tc.form)); got != tc.want {
			t.Errorf("%s, SideScrollOff 0: frames differ from the original line (%s)", tc.name, got)
		}
	}
}

// sideMargins returns how many value runes are drawn left and right of the
// rune under the cursor, read from the frame (value has distinct runes).
func sideMargins(f Frame, value []rune, ci int) (left, right int, ok bool) {
	lines := strings.Split(stripANSI(f.ANSI), "\n")
	if f.Cursor.Y < 0 || f.Cursor.Y >= len(lines) {
		return 0, 0, false
	}
	line := []rune(lines[f.Cursor.Y])
	if f.Cursor.X < 0 || f.Cursor.X >= len(line) || line[f.Cursor.X] != value[ci] {
		return 0, 0, false
	}
	for x, i := f.Cursor.X-1, ci-1; x >= 0 && i >= 0 && line[x] == value[i]; x, i = x-1, i-1 {
		left++
	}
	for x, i := f.Cursor.X+1, ci+1; x < len(line) && i < len(value) && line[x] == value[i]; x, i = x+1, i+1 {
		right++
	}
	return left, right, true
}

// A text field and an input keep SideScrollOff columns of text left and
// right of the cursor while it moves right to the end and back to the start.
func TestSideScrollOffKeepsColumnsAroundTheCursor(t *testing.T) {
	const pad = 3
	value := []rune("ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz01234567")
	var walk []int
	for ci := 0; ci < len(value); ci++ {
		walk = append(walk, ci)
	}
	for ci := len(value) - 2; ci >= 0; ci-- {
		walk = append(walk, ci)
	}
	for _, form := range []bool{false, true} {
		r := NewRenderer(0)
		r.SideScrollOff = pad
		node := lineNode(form, string(value))
		for step, ci := range walk {
			f, _ := r.Render(node(ci), DefaultDarkTheme(), "x", 30, 3)
			left, right, ok := sideMargins(f, value, ci)
			switch {
			case !ok:
				t.Fatalf("form=%v step %d: cursor not on rune %d:\n%s", form, step, ci, stripANSI(f.ANSI))
			case left < pad && ci >= pad:
				t.Fatalf("form=%v step %d: %d runes left of rune %d, want >= %d:\n%s", form, step, left, ci, pad, stripANSI(f.ANSI))
			case right < pad && len(value)-1-ci >= pad:
				t.Fatalf("form=%v step %d: %d runes right of rune %d, want >= %d:\n%s", form, step, right, ci, pad, stripANSI(f.ANSI))
			}
		}
	}
}

// A picker node whose CacheKey changes only with the selection still moves
// its window from renderer memory: revisiting a row on the way up must not
// blit the frame cached on the way down.
func TestPickerScrollFollowSurvivesCacheHits(t *testing.T) {
	node := padFixtures()[KindPicker].node
	cached, plain := NewRenderer(0), NewRenderer(0)
	cached.ScrollOff, plain.ScrollOff = 3, 3
	hits := 0
	for _, sel := range formWalkSteps() {
		want, _ := plain.Render(node(sel), DefaultDarkTheme(), "x", 30, 12)
		n := node(sel)
		n.CacheKey = uint64(sel + 1)
		for range 2 { // the second render of a step is a cache hit
			got, _ := cached.Render(n, DefaultDarkTheme(), "x", 30, 12)
			hits += cached.Stats.CacheHits
			if got.ANSI != want.ANSI {
				t.Fatalf("sel %d: cached frame differs from the uncached one:\n%s\nwant:\n%s", sel, stripANSI(got.ANSI), stripANSI(want.ANSI))
			}
		}
	}
	if hits == 0 {
		t.Error("no cache hits: the walk did not exercise the subtree cache")
	}
}
