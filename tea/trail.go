package otea

import (
	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

// TrailTo is the handler of trail.to (traits.CmdTrailTo) over a view: it
// reads the effective trail of the focus (ui.TrailAt over view(s)), picks
// the crumb the command names (traits.TrailLevel) and runs that crumb's
// verb through the engine's one trigger (Step with a CommandEvent), so the
// region's own back verb does the work. facts, when set, gives the app
// frame's facts. New registers it on the Shell's engine; an app that builds
// its own engine registers it the same way.
func TrailTo(e *core.Engine, view func(core.State) ui.ViewNode, facts func(core.State) map[string]any) core.Handler {
	return func(s core.State, c core.Command) core.StepResult {
		if view == nil {
			return core.Next(s)
		}
		root := view(s)
		focus := s.ActiveFrame().FocusID
		trail := ui.TrailAt(root, focus)
		level, ok := traits.TrailLevel(c, len(trail))
		if !ok {
			return core.Next(s)
		}
		cmd, ok := ui.TrailCommand(trail, level)
		if !ok {
			return core.Next(s)
		}
		cmd.Source, cmd.Actor = c.Source, c.Actor
		var appFacts map[string]any
		if facts != nil {
			appFacts = facts(s)
		}
		return e.Step(s, ui.ContextChain(root, focus, appFacts), core.CommandEvent{Command: cmd})
	}
}
