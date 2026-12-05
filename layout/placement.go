package layout

// Overlay placements: where Solve puts an overlay box inside its container.
// Placement only moves the box; its size comes from its constraints.
const (
	// PlacementAuto ("") is the original placement: below the anchor, or
	// above it when it does not fit below, or centred with no anchor.
	PlacementAuto = ""
	// PlacementCenter centres the box in its container, anchor or not.
	PlacementCenter = "center"
	// PlacementLeft, PlacementRight, PlacementTop and PlacementBottom dock
	// the box against that edge of the container, centred on the other axis.
	PlacementLeft   = "left"
	PlacementRight  = "right"
	PlacementTop    = "top"
	PlacementBottom = "bottom"
	// PlacementOpposite docks the box against the container edge away from
	// the anchor: the left or right edge, or the top or bottom edge when that
	// covers less of the anchor. With no anchor it centres the box.
	PlacementOpposite = "opposite"
)

// Placements lists every placement value Solve understands, in the order a
// picker would offer them. Any other value places the box as PlacementAuto.
var Placements = []string{PlacementAuto, PlacementCenter, PlacementLeft, PlacementRight, PlacementTop, PlacementBottom, PlacementOpposite}

// Place returns the top-left corner of a w×h overlay inside container for
// the given placement. anchor is the solved rect of the overlay's anchor
// node; hasAnchor is false when the overlay names none or it was not drawn.
// The box is kept inside the container wherever it fits.
func Place(placement string, container Rect, w, h int, anchor Rect, hasAnchor bool) (x, y int) {
	switch placement {
	case PlacementCenter:
		return centre(container, w, h)
	case PlacementLeft, PlacementRight, PlacementTop, PlacementBottom:
		return dock(placement, container, w, h)
	case PlacementOpposite:
		if !hasAnchor {
			return centre(container, w, h)
		}
		return opposite(container, w, h, anchor)
	}
	if !hasAnchor {
		return centre(container, w, h)
	}
	return belowOrAbove(container, w, h, anchor)
}

func centre(c Rect, w, h int) (int, int) {
	return c.X + (max(0, c.W)-w)/2, c.Y + (max(0, c.H)-h)/2
}

// dock places the box against one edge of c, centred on the other axis.
func dock(side string, c Rect, w, h int) (int, int) {
	x, y := centre(c, w, h)
	switch side {
	case PlacementLeft:
		x = c.X
	case PlacementRight:
		x = c.X + max(0, c.W) - w
	case PlacementTop:
		y = c.Y
	case PlacementBottom:
		y = c.Y + max(0, c.H) - h
	}
	return x, y
}

// opposite docks the box on the horizontal side away from the anchor's
// centre, unless the vertical side away from it covers less of the anchor.
func opposite(c Rect, w, h int, a Rect) (int, int) {
	hSide := PlacementRight
	if 2*a.X+a.W > 2*c.X+c.W {
		hSide = PlacementLeft
	}
	vSide := PlacementBottom
	if 2*a.Y+a.H > 2*c.Y+c.H {
		vSide = PlacementTop
	}
	hx, hy := dock(hSide, c, w, h)
	vx, vy := dock(vSide, c, w, h)
	if overlap(Rect{X: vx, Y: vy, W: w, H: h}, a) < overlap(Rect{X: hx, Y: hy, W: w, H: h}, a) {
		return vx, vy
	}
	return hx, hy
}

// overlap returns the area two rects share.
func overlap(a, b Rect) int {
	w := min(a.X+a.W, b.X+b.W) - max(a.X, b.X)
	h := min(a.Y+a.H, b.Y+b.H) - max(a.Y, b.Y)
	if w <= 0 || h <= 0 {
		return 0
	}
	return w * h
}

// belowOrAbove is the original anchored placement: aligned to the anchor's
// left edge, below it when the box fits there, else above it, else on the
// side with more room, clamped into the container.
func belowOrAbove(c Rect, w, h int, anchor Rect) (int, int) {
	availW, availH := max(0, c.W), max(0, c.H)
	cLeft := int64(c.X)
	cRightMax := int64(c.X) + int64(availW-w)
	ox := int(clampInt64(int64(anchor.X), cLeft, cRightMax))

	belowY := int64(anchor.Y) + int64(anchor.H)
	aboveY := int64(anchor.Y) - int64(h)
	cTop := int64(c.Y)
	cBot := int64(c.Y) + int64(availH)
	var oy64 int64
	switch {
	case belowY >= cTop && belowY <= cBot-int64(h):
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
	return ox, int(clampInt64(oy64, cTop, cBot-int64(h)))
}
