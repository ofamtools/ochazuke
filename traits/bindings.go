package traits

import (
	"strings"

	"ofam.dev/ochazuke/core"
)

// Canonical trait names declared on ui.ViewNode.Traits.
const (
	TraitScroll  = "scroll"
	TraitNav     = "nav"
	TraitMotion  = "motion"
	TraitFilter  = "filter"
	TraitFold    = "fold"
	TraitSelect  = "select"
	TraitSpill   = "spill"
	TraitDismiss = "dismiss"
)

// TraitScope returns the canonical scope name for a trait ("trait.<name>").
// It is idempotent if name already carries the "trait." prefix, and returns ""
// when name is empty.
func TraitScope(name string) string {
	if name == "" {
		return ""
	}
	if strings.HasPrefix(name, "trait.") {
		return name
	}
	return "trait." + name
}

// DefaultTraitBindings returns the default zero-g-prefix bindings for the
// named trait in mode, scoped to TraitScope(traitName). Unknown trait names
// return nil.
func DefaultTraitBindings(mode, traitName string) []core.Binding {
	name := strings.TrimPrefix(traitName, "trait.")
	scope := TraitScope(name)
	if scope == "" {
		return nil
	}
	bind := func(keys, cmd, hint string) core.Binding {
		return core.Binding{
			Scope:   scope,
			Mode:    mode,
			Keys:    strings.Fields(keys),
			Command: cmd,
			Hint:    hint,
		}
	}
	bindArgs := func(keys, cmd string, args map[string]any, hint string) core.Binding {
		b := bind(keys, cmd, hint)
		b.Args = args
		return b
	}
	switch name {
	case TraitScroll:
		return []core.Binding{
			bind("ctrl+e", "motion.scroll.down", "Scroll down"),
			bind("ctrl+y", "motion.scroll.up", "Scroll up"),
			bind("ctrl+d", "motion.half.down", "Half page down"),
			bind("ctrl+u", "motion.half.up", "Half page up"),
			bind("ctrl+f", "motion.page.down", "Page down"),
			bind("ctrl+b", "motion.page.up", "Page up"),
		}
	case TraitNav:
		return []core.Binding{
			bind("j", "motion.down", "Down"),
			bind("down", "motion.down", ""),
			bind("k", "motion.up", "Up"),
			bind("up", "motion.up", ""),
			bind("T", "motion.top", "Top"),
			bind("home", "motion.top", ""),
			bind("G", "motion.bottom", "Bottom"),
			bind("end", "motion.bottom", ""),
		}
	case TraitMotion:
		return []core.Binding{
			bindArgs("}", CmdMotionObjectNext, map[string]any{"object": ObjectBlock}, "Next block"),
			bindArgs("{", CmdMotionObjectPrev, map[string]any{"object": ObjectBlock}, "Prev block"),
			bindArgs("] ]", CmdMotionObjectNext, map[string]any{"object": ObjectSection}, "Next section"),
			bindArgs("[ [", CmdMotionObjectPrev, map[string]any{"object": ObjectSection}, "Prev section"),
			bind("] s", CmdMotionSameNext, "Next sibling/same"),
			bind("[ s", CmdMotionSamePrev, "Prev sibling/same"),
			bindArgs("v i p", CmdMotionObjectSelect, map[string]any{"object": ObjectBlock}, "Select block"),
			bindArgs("v i s", CmdMotionObjectSelect, map[string]any{"object": ObjectSection}, "Select section"),
		}
	case TraitFold:
		return []core.Binding{
			bind("space", "tree.fold.toggle", "Toggle fold"),
			bind("h", "tree.fold.out", "Fold or step to parent"),
			bind("l", "tree.fold.in", "Unfold or step into child"),
			bind("z a", "tree.fold.toggle", "Toggle fold"),
			bind("z o", "tree.fold.open", "Open fold"),
			bind("z c", "tree.fold.close", "Close fold"),
			bind("z M", "tree.fold.close.all", "Close all folds"),
			bind("z R", "tree.fold.open.all", "Open all folds"),
		}
	case TraitSelect:
		return []core.Binding{
			bind("space", SelectCmdMarkToggle, "Toggle mark"),
			bind("v", SelectCmdVisualToggle, "Toggle visual selection"),
			bind("V", SelectCmdVisualLine, "Toggle visual line selection"),
		}
	case TraitFilter:
		return []core.Binding{
			bind("/", "filter.start", "Filter"),
		}
	default:
		return nil
	}
}
