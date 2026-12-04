package traits

import (
	"strconv"

	"ofam.dev/ochazuke/core"
)

// TraitTrail is the trait every node with a trail (the "trail" prop of ui.ViewNode) gains
// from its shape: its frame carries the trail facts (trailDepth, trailPath)
// and its default rows are bindings.json "trail".
const TraitTrail = "trail"

// CmdTrailTo runs the verb a crumb of the focused region's trail names, so
// the region returns to that level. Args: "level" (0 is the root; a negative
// level counts from the current one, -2 being its parent); without a level a
// count picks crumb count-1, and nothing picks the parent. Going up one level
// stays each region's own back verb (picker.back, tree.hoist.out,
// pathpicker.parent, history.back, ...): the crumbs name those verbs, and
// trail.to only reads which one.
const CmdTrailTo = "trail.to"

// TrailCommandSpecs returns the trail verbs.
func TrailCommandSpecs() []core.CommandSpec {
	return []core.CommandSpec{{
		ID:          CmdTrailTo,
		Description: "Go back to a level of the focused region's breadcrumb trail (0 is the root, -2 the level above)",
		Tags:        []string{"trail", "navigation"},
		Params: []core.ParamSpec{{Name: "level", Type: "int",
			Description: "the crumb to return to: 0 is the root, negative counts back from the current level"}},
	}}
}

// TrailLevel is the crumb index trail.to picks in a trail of n crumbs: the
// "level" arg (negative from the end), else count-1, else the parent. ok is
// false when the index falls outside the trail.
func TrailLevel(cmd core.Command, n int) (int, bool) {
	level := n - 2
	switch v := cmd.Args["level"].(type) {
	case int:
		level = v
	case float64:
		level = int(v)
	case string:
		i, err := strconv.Atoi(v)
		if err != nil {
			return 0, false
		}
		level = i
	default:
		if cmd.Count > 0 {
			level = cmd.Count - 1
		}
	}
	if level < 0 {
		level += n
	}
	return level, level >= 0 && level < n
}
