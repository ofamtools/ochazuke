package ui

import (
	"strings"

	"ofam.dev/ochazuke/core"
)

// Form choice display styles (the form node's "boolStyle", "enumStyle" and
// per-field "fieldStyles" props). Empty values keep the defaults: a
// "[x]" checkbox and every enum choice in a row.
const (
	formStyleBadge = "badge"
	formStyleValue = "value"
)

// formFieldStyle is one entry of the "fieldStyles" prop.
type formFieldStyle struct {
	Display  string `json:"display,omitempty"`
	On       string `json:"on,omitempty"`
	Off      string `json:"off,omitempty"`
	OnLabel  string `json:"onLabel,omitempty"`
	OffLabel string `json:"offLabel,omitempty"`
}

// formStyle is the presentation data of one form node.
type formStyle struct {
	boolStyle string
	enumStyle string
	fields    map[string]formFieldStyle
}

func formStyleOf(n *ViewNode) formStyle {
	fields, _ := propDecode[map[string]formFieldStyle](n, "fieldStyles")
	return formStyle{boolStyle: n.propString("boolStyle"), enumStyle: n.propString("enumStyle"), fields: fields}
}

// ToggleBadge returns the badge for a two-state value: tone "on" (theme
// token badge.on) when on, else "off" (badge.off).
func ToggleBadge(label string, on bool) Badge {
	if on {
		return Badge{Text: "● " + label, Tone: "on"}
	}
	return Badge{Text: "○ " + label, Tone: "off"}
}

// ToggleLabel is the text of a two-state badge: onLabel or offLabel when
// set, else "on"/"off" for a bool and the value (or "unset") for an enum.
func ToggleLabel(onLabel, offLabel string, isBool, on bool, value string) string {
	switch {
	case on && onLabel != "":
		return onLabel
	case !on && offLabel != "":
		return offLabel
	case isBool && on:
		return "on"
	case isBool:
		return "off"
	case value == "":
		return "unset"
	}
	return value
}

// formChoiceControl draws a bool or enum field's value as one line. ok is
// false for other fields, which formControl draws as text.
func (c *ctx) formChoiceControl(f core.ParamSpec, val any, on bool, tail string, fs formStyle) (string, bool) {
	isBool := f.Type == core.ParamBool
	if !isBool && len(f.Enum) == 0 {
		return "", false
	}
	// The active enum or toggle sits on the input.focus background and keeps
	// its selected (accent) versus unselected (muted) foreground.
	var hl ToneStyle
	if on {
		hl = ToneStyle{Bg: c.st.tone("input.focus").Bg}
	}
	errTail := c.st.t("error", tail)
	st := fs.fields[f.Name]
	switch {
	case (isBool && fs.boolStyle == formStyleBadge) || st.Display == formStyleBadge:
		return c.formBadgeControl(isBool, val, st) + errTail, true
	case isBool:
		box := c.st.paint("[ ]", mergeTone(c.st.tone("muted"), hl))
		if formBoolValue(val) {
			box = c.st.paint("[x]", mergeTone(c.st.tone("accent"), hl))
		}
		return box + errTail, true
	case fs.enumStyle == formStyleValue:
		return c.formEnumValueControl(anyString(val), hl) + errTail, true
	}
	return c.formEnumRadioControl(f.Enum, anyString(val), hl) + errTail, true
}

func formBoolValue(val any) bool {
	if b, ok := val.(bool); ok {
		return b
	}
	return anyString(val) == "true"
}

// formBadgeControl draws a two-state field as a badge: a bool by its value,
// an enum as on when its value is the style's On value.
func (c *ctx) formBadgeControl(isBool bool, val any, st formFieldStyle) string {
	value := anyString(val)
	state := formBoolValue(val)
	if !isBool {
		state = value != "" && value == st.On
	}
	return c.st.badgeText(ToggleBadge(ToggleLabel(st.OnLabel, st.OffLabel, isBool, state, value), state))
}

// formEnumValueControl draws only the chosen value and a ▾ marking that the
// field opens a picker.
func (c *ctx) formEnumValueControl(value string, hl ToneStyle) string {
	shown := c.st.paint(" "+fieldText(value)+" ", mergeTone(mergeTone(c.st.tone("accent"), ToneStyle{Bold: true}), hl))
	if value == "" {
		shown = c.st.paint(" — ", mergeTone(c.st.tone("muted"), hl))
	}
	return shown + c.st.paint("▾", mergeTone(c.st.tone("muted"), hl))
}

// formEnumRadioControl draws every choice in a row, the chosen one marked.
func (c *ctx) formEnumRadioControl(choices []string, value string, hl ToneStyle) string {
	parts := make([]string, len(choices))
	for k, opt := range choices {
		if value == opt {
			parts[k] = c.st.paint("(•) "+fieldText(opt), mergeTone(mergeTone(c.st.tone("accent"), ToneStyle{Bold: true}), hl))
		} else {
			parts[k] = c.st.paint("( ) "+fieldText(opt), mergeTone(c.st.tone("muted"), hl))
		}
	}
	return strings.Join(parts, c.st.paint("  ", hl))
}
