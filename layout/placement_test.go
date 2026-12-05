package layout_test

import (
	"testing"

	"ofam.dev/ochazuke/layout"
)

// TestPlacement places a 30x10 box in an 80x24 container for every
// placement value, with anchors on each edge and in the centre.
func TestPlacement(t *testing.T) {
	c := layout.Rect{W: 80, H: 24}
	anchors := map[string]layout.Rect{
		"left":   {X: 0, Y: 10, W: 10, H: 2},
		"right":  {X: 70, Y: 10, W: 10, H: 2},
		"top":    {X: 0, Y: 0, W: 80, H: 8},
		"bottom": {X: 0, Y: 16, W: 80, H: 8},
		"centre": {X: 35, Y: 11, W: 10, H: 2},
	}
	type xy struct{ x, y int }
	want := map[string]map[string]xy{
		layout.PlacementCenter:   {"left": {25, 7}, "right": {25, 7}, "top": {25, 7}, "bottom": {25, 7}, "centre": {25, 7}, "none": {25, 7}},
		layout.PlacementLeft:     {"left": {0, 7}, "right": {0, 7}, "top": {0, 7}, "bottom": {0, 7}, "centre": {0, 7}, "none": {0, 7}},
		layout.PlacementRight:    {"left": {50, 7}, "right": {50, 7}, "top": {50, 7}, "bottom": {50, 7}, "centre": {50, 7}, "none": {50, 7}},
		layout.PlacementTop:      {"left": {25, 0}, "right": {25, 0}, "top": {25, 0}, "bottom": {25, 0}, "centre": {25, 0}, "none": {25, 0}},
		layout.PlacementBottom:   {"left": {25, 14}, "right": {25, 14}, "top": {25, 14}, "bottom": {25, 14}, "centre": {25, 14}, "none": {25, 14}},
		layout.PlacementOpposite: {"left": {50, 7}, "right": {0, 7}, "top": {25, 14}, "bottom": {25, 0}, "centre": {50, 7}, "none": {25, 7}},
		layout.PlacementAuto:     {"left": {0, 12}, "right": {50, 12}, "top": {0, 8}, "bottom": {0, 6}, "centre": {35, 13}, "none": {25, 7}},
	}
	for placement, byAnchor := range want {
		for name, w := range byAnchor {
			a, has := anchors[name]
			x, y := layout.Place(placement, c, 30, 10, a, has)
			if x != w.x || y != w.y {
				t.Errorf("Place(%q, anchor %s) = (%d,%d), want (%d,%d)", placement, name, x, y, w.x, w.y)
			}
		}
	}
	if x, y := layout.Place("sideways", c, 30, 10, anchors["left"], true); x != 0 || y != 12 {
		t.Errorf("unknown placement = (%d,%d), want the auto placement (0,12)", x, y)
	}
}

// originalOverlayXY is placeOverlay's anchor and centre code as it was
// before placements existed, kept to prove "" places byte-identically.
func originalOverlayXY(c layout.Rect, ow, oh int, anchor layout.Rect, has bool) (int, int) {
	availW, availH := max(0, c.W), max(0, c.H)
	if !has {
		return c.X + (availW-ow)/2, c.Y + (availH-oh)/2
	}
	clamp := func(v, lo, hi int64) int64 {
		if hi < lo || v < lo {
			return lo
		}
		return min(v, hi)
	}
	ox := int(clamp(int64(anchor.X), int64(c.X), int64(c.X)+int64(availW-ow)))
	belowY := int64(anchor.Y) + int64(anchor.H)
	aboveY := int64(anchor.Y) - int64(oh)
	cTop, cBot := int64(c.Y), int64(c.Y)+int64(availH)
	var oy64 int64
	switch {
	case belowY >= cTop && belowY <= cBot-int64(oh):
		oy64 = belowY
	case aboveY >= cTop && int64(anchor.Y) <= cBot:
		oy64 = aboveY
	default:
		if cBot-belowY >= int64(anchor.Y)-cTop {
			oy64 = belowY
		} else {
			oy64 = aboveY
		}
	}
	return ox, int(clamp(oy64, cTop, cBot-int64(oh)))
}

func TestPlacementAutoIsTheOriginalPlacement(t *testing.T) {
	c := layout.Rect{X: 2, Y: 1, W: 40, H: 15}
	for _, size := range [][2]int{{10, 4}, {40, 15}, {39, 14}, {1, 1}} {
		for ax := -3; ax <= 45; ax += 4 {
			for ay := -3; ay <= 18; ay += 2 {
				a := layout.Rect{X: ax, Y: ay, W: 5, H: 2}
				for _, has := range []bool{true, false} {
					gx, gy := layout.Place(layout.PlacementAuto, c, size[0], size[1], a, has)
					wx, wy := originalOverlayXY(c, size[0], size[1], a, has)
					if gx != wx || gy != wy {
						t.Fatalf("size %v anchor %+v has=%v: got (%d,%d), original (%d,%d)", size, a, has, gx, gy, wx, wy)
					}
				}
			}
		}
	}
}

// TestSolvePlacement checks Solve reads Box.Placement, and that a
// transparent wrapper passes its placement to its child as it does its
// anchor.
func TestSolvePlacement(t *testing.T) {
	page := layout.Box{
		ID: "page", Kind: layout.BoxStack, Axis: layout.Horizontal,
		Children: []layout.Box{{ID: "target", Constraints: layout.Constraints{FixedW: 10}}, {ID: "rest"}},
	}
	root := layout.Box{
		ID: "root", Kind: layout.BoxOverlay,
		Children: []layout.Box{
			page,
			{ID: "inspector", AnchorID: "target", Placement: layout.PlacementOpposite, Constraints: layout.Constraints{FixedW: 20, FixedH: 24}},
			{Kind: layout.BoxOverlay, Placement: layout.PlacementLeft, Children: []layout.Box{
				{ID: "wrapped", Constraints: layout.Constraints{FixedW: 8, FixedH: 4}},
			}},
		},
	}
	s := layout.Solve(root, 80, 24)
	if got := s.Rects["inspector"]; got != (layout.Rect{X: 60, Y: 0, W: 20, H: 24}) {
		t.Errorf("inspector = %+v, want docked right, away from the target", got)
	}
	if got := s.Rects["wrapped"]; got != (layout.Rect{X: 0, Y: 10, W: 8, H: 4}) {
		t.Errorf("wrapped = %+v, want the wrapper's left placement", got)
	}
}
