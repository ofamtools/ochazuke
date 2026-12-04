package ui

import (
	"maps"
	"strings"

	"ofam.dev/ochazuke/core"
)

// Trails (breadcrumbs). A region whose whole content is swapped as the user
// drills in (a nested picker level, a hoisted tree, a directory, a record
// reached through links) states where it is as data: its "trail" prop
// (SetTrail, TrailCrumbs), the crumbs from the root (first) to the level it
// shows (last). Each crumb
// names the existing verb that brings its level back. The renderer draws
// the trail in one place for every region (trail_draw.go); trail.to runs a
// crumb's verb (TrailCommand). A region inside another region with a trail
// adds its crumbs to the outer ones: the effective trail of a focus is the
// crumbs of every trail-bearing ancestor, outermost first, inside the
// focus's isolation boundary (TrailAt).

// Crumb is one level of a region's trail: its label (from the same label
// path the region uses for its title: a record's title, a node's label, a
// level's title), an optional icon and ref, and the existing verb, with its
// args and count, that returns the region to this level. The last crumb is
// the level the region shows; its command may be empty.
type Crumb struct {
	Label   string         `json:"label"`
	Icon    string         `json:"icon,omitempty"`
	Ref     *core.Ref      `json:"ref,omitempty"`
	Command string         `json:"command,omitempty"`
	Args    map[string]any `json:"args,omitempty"`
	Count   int            `json:"count,omitempty"`
}

// Text is the crumb as drawn: its icon, a space, and its label.
func (c Crumb) Text() string {
	if c.Icon == "" {
		return c.Label
	}
	if c.Label == "" {
		return c.Icon
	}
	return c.Icon + " " + c.Label
}

// Trail placements (Renderer.Trail.Placement): a line at the top of the
// region (the default), the title of the region's frame, or nothing.
const (
	TrailHeader = "header"
	TrailTitle  = "title"
	TrailOff    = "off"
)

// DefaultTrailSeparator separates crumbs when TrailOptions.Separator is "".
const DefaultTrailSeparator = "›"

// trailEllipsis stands for the crumbs a narrow trail leaves out.
const trailEllipsis = "…"

// TrailOptions is how a Renderer draws trails. The zero value draws a header
// line with DefaultTrailSeparator.
type TrailOptions struct {
	// Placement is TrailHeader (""), TrailTitle or TrailOff. Off draws no
	// trail node; the trail stays data (facts, trail.to).
	Placement string
	// Separator goes between crumbs, with a space on each side.
	Separator string
}

func (o TrailOptions) placement() string {
	switch o.Placement {
	case TrailTitle, TrailOff:
		return o.Placement
	}
	return TrailHeader
}

func (o TrailOptions) separator() string {
	if o.Separator == "" {
		return DefaultTrailSeparator
	}
	return o.Separator
}

// TrailLabels returns the crumbs' drawn texts, root first.
func TrailLabels(trail []Crumb) []string {
	out := make([]string, len(trail))
	for i, c := range trail {
		out[i] = c.Text()
	}
	return out
}

// TrailPath joins the crumbs' texts with sep (DefaultTrailSeparator when "").
func TrailPath(trail []Crumb, sep string) string {
	return strings.Join(TrailLabels(trail), " "+TrailOptions{Separator: sep}.separator()+" ")
}

// Trail facts every node with a trail adds to its trait frames, and the
// trait scope it gains (see traitScopes).
const (
	FactTrailDepth  = "trailDepth" // levels below the root: len(Trail)-1
	FactTrailPath   = "trailPath"  // the crumbs joined with " › "
	traitScopeTrail = "trait.trail"
)

func (n *ViewNode) trailFacts(into map[string]any) {
	trail := n.TrailCrumbs()
	if len(trail) == 0 {
		return
	}
	into[FactTrailDepth] = len(trail) - 1
	into[FactTrailPath] = TrailPath(trail, "")
}

// TrailProp is the node prop that holds a region's trail ([]Crumb, or the
// same shape in JSON).
const TrailProp = "trail"

// TrailCrumbs returns the trail the node states (its "trail" prop), or nil.
func (n *ViewNode) TrailCrumbs() []Crumb {
	if n == nil || n.Props == nil {
		return nil
	}
	t, _ := propDecode[[]Crumb](n, TrailProp)
	return t
}

// SetTrail states the node's trail (nil removes it). Props are copied first,
// so a props map shared with another node is left alone.
func (n *ViewNode) SetTrail(trail []Crumb) {
	if len(trail) == 0 && n.Props[TrailProp] == nil {
		return
	}
	n.Props = maps.Clone(n.Props)
	if len(trail) == 0 {
		delete(n.Props, TrailProp)
		return
	}
	if n.Props == nil {
		n.Props = map[string]any{}
	}
	n.Props[TrailProp] = trail
}

// TrailAt returns the effective trail of focusID in root: the crumbs of
// every ancestor with a trail, outermost first, from the focus's isolation
// boundary inward (an overlay's trail never inherits the page's). Nil when
// no ancestor states a trail.
func TrailAt(root ViewNode, focusID string) []Crumb {
	var owners []*ViewNode
	for _, n := range root.Ancestors(focusID) { // innermost first
		if len(n.TrailCrumbs()) > 0 {
			owners = append(owners, n)
		}
		if n.Isolates() {
			break
		}
	}
	var out []Crumb
	for i := len(owners) - 1; i >= 0; i-- {
		out = append(out, owners[i].TrailCrumbs()...)
	}
	return out
}

// TrailCommand returns the command that brings the region back to level of
// trail: 0 is the root; a negative level counts from the end (-1 is the
// current level, -2 its parent). It reports false when level is out of
// range or the crumb names no command (the current level usually does not).
func TrailCommand(trail []Crumb, level int) (core.Command, bool) {
	if level < 0 {
		level += len(trail)
	}
	if level < 0 || level >= len(trail) || trail[level].Command == "" {
		return core.Command{}, false
	}
	c := trail[level]
	return core.Command{ID: c.Command, Args: maps.Clone(c.Args), Count: c.Count}, true
}
