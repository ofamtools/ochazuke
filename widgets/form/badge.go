package form

import "ofam.dev/ochazuke/ui"

// Bool and enum display styles. They are data: the form passes them to the
// renderer as the "boolStyle" and "enumStyle" props, and an app picks them
// from its settings (for example "form.boolBadge" and
// "form.enumAutocomplete").
const (
	// BoolStyleCheckbox draws a bool field as "[x]" / "[ ]" (the default).
	BoolStyleCheckbox = "checkbox"
	// BoolStyleBadge draws a bool field as an on/off badge.
	BoolStyleBadge = "badge"

	// EnumStyleRadio draws every choice of an enum field in a row (the default).
	EnumStyleRadio = "radio"
	// EnumStyleValue draws only the chosen value, for fields edited through
	// the enum picker.
	EnumStyleValue = "value"

	// DisplayBadge is the FieldStyle.Display that draws a field as a
	// two-state badge: a bool field, or an enum field toggled between
	// FieldStyle.On and FieldStyle.Off.
	DisplayBadge = "badge"
)

// Badge tones. ui draws a ui.Badge with Tone "on" through the theme token
// "badge.on", and "off" through "badge.off".
const (
	ToneBadgeOn  = "on"
	ToneBadgeOff = "off"
)

// FieldStyle is per-field presentation data an app supplies (usually from
// its schema). Display names the presentation; for DisplayBadge on an enum
// field On and Off are the two values a toggle moves between (Off "" means
// unset). OnLabel and OffLabel replace the badge text ("on" / "off" for a
// bool, the value itself for an enum).
type FieldStyle struct {
	Display  string `json:"display,omitempty"`
	On       string `json:"on,omitempty"`
	Off      string `json:"off,omitempty"`
	OnLabel  string `json:"onLabel,omitempty"`
	OffLabel string `json:"offLabel,omitempty"`
}

// ToggleBadge returns the badge for a two-state value: tone "on" (theme
// token badge.on) when on, else "off" (badge.off). Use it wherever a bool or
// two-state field is shown outside a form (a record page row, a card). The
// form draws its badge fields the same way.
func ToggleBadge(label string, on bool) ui.Badge { return ui.ToggleBadge(label, on) }

// BadgeLabel returns the text a badge shows for value under style: the
// style's OnLabel/OffLabel when set, else "on"/"off" for a bool and the
// value (or "unset") for an enum.
func BadgeLabel(style FieldStyle, isBool, on bool, value string) string {
	return ui.ToggleLabel(style.OnLabel, style.OffLabel, isBool, on, value)
}

// fieldStyle returns the style the app set for field name.
func (m *Model) fieldStyle(name string) FieldStyle {
	return m.FieldStyles[name]
}

// toggleStyled flips an enum field drawn as a badge between its On and Off
// values. It reports false when the field is not such a field, so the
// caller falls back to cycling.
func (m *Model) toggleStyled() bool {
	s, row, ok := m.activeEditableRow()
	if !ok || KindFor(s) != KindEnum {
		return false
	}
	st := m.fieldStyle(s.Name)
	if st.Display != DisplayBadge {
		return false
	}
	next := st.On
	if m.rowText(s, row) == st.On {
		next = st.Off
	}
	m.setActiveLineValue(s, row, next)
	return true
}

// styleFacts are the presentation facts of the active field, so binding
// rows can guard on them ("facts.fieldStyle != \"badge\"").
func (m *Model) styleFacts(active string) map[string]any {
	return map[string]any{
		"fieldStyle": m.fieldStyle(active).Display,
		"boolStyle":  m.BoolStyle,
		"enumStyle":  m.EnumStyle,
	}
}

// fieldStylesProp copies FieldStyles for the "fieldStyles" node prop.
func (m *Model) fieldStylesProp() map[string]FieldStyle {
	if len(m.FieldStyles) == 0 {
		return nil
	}
	out := make(map[string]FieldStyle, len(m.FieldStyles))
	for k, v := range m.FieldStyles {
		out[k] = v
	}
	return out
}
