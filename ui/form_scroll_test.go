package ui

import (
	"crypto/sha256"
	"fmt"
	"testing"
)

// formWalkSteps moves the active field down 40 rows and back up 20.
func formWalkSteps() []int {
	var steps []int
	for s := 0; s <= 40; s++ {
		steps = append(steps, s)
	}
	for s := 39; s >= 20; s-- {
		steps = append(steps, s)
	}
	return steps
}

// walkForm is a 60-field form with a submit row and the active field sel.
func walkForm(sel int, extra map[string]any) ViewNode {
	var fields []any
	values := map[string]any{}
	for i := range 60 {
		fields = append(fields, map[string]any{"name": rowLabel(i), "type": "string", "description": "d"})
		values[rowLabel(i)] = "v"
	}
	props := map[string]any{"fields": fields, "values": values, "active": sel, "submitRow": true}
	for k, v := range extra {
		props[k] = v
	}
	return ViewNode{ID: "f", Kind: KindForm, Focusable: true, Props: props}
}

// formWalkDigest renders the walk at balanced and compact density and hashes
// every frame and cursor.
func formWalkDigest(setup func(*Renderer), extra map[string]any) string {
	r := NewRenderer(0)
	setup(r)
	h := sha256.New()
	for _, sel := range formWalkSteps() {
		for _, th := range []Theme{DefaultDarkTheme(), withDensity(DensityCompact)} {
			f, _ := r.Render(walkForm(sel, extra), th, "f", 40, 12)
			h.Write([]byte(f.ANSI))
			fmt.Fprintf(h, "%+v", f.Cursor)
		}
	}
	return fmt.Sprintf("%x", h.Sum(nil))
}

// originalFormWalk is formWalkDigest of the form window before forms moved
// to revealScroll (the stateless flush-to-bottom window, captured at 593ae76a).
const originalFormWalk = "39d68e977a719ba0d117e1cb550cb25734e6cd590f24ca58204a83b15b6a5f84"

func TestFormStatelessFollowMatchesOriginalWindow(t *testing.T) {
	if got := formWalkDigest(func(r *Renderer) { r.ScrollOff = 3; r.StatelessScrollFollow = true }, nil); got != originalFormWalk {
		t.Errorf("Renderer.StatelessScrollFollow: frames differ from the original window (%s)", got)
	}
	if got := formWalkDigest(func(r *Renderer) { r.ScrollOff = 3 }, map[string]any{"followStateless": true}); got != originalFormWalk {
		t.Errorf("followStateless prop: frames differ from the original window (%s)", got)
	}
}

// A form node whose CacheKey changes only with the active field still moves
// its window from renderer memory: revisiting a field on the way up must not
// blit the frame cached on the way down.
func TestFormScrollFollowSurvivesCacheHits(t *testing.T) {
	cached, plain := NewRenderer(0), NewRenderer(0)
	cached.ScrollOff, plain.ScrollOff = 3, 3
	hits := 0
	for _, sel := range formWalkSteps() {
		want, _ := plain.Render(walkForm(sel, nil), DefaultDarkTheme(), "f", 40, 12)
		n := walkForm(sel, nil)
		n.CacheKey = uint64(sel + 1)
		for range 2 { // the second render of a step is a cache hit
			got, _ := cached.Render(n, DefaultDarkTheme(), "f", 40, 12)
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
