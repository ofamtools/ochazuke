package ui

import (
	_ "embed"
	"encoding/json"
	"slices"
	"strings"
)

// FocusPreset is a named focus color with variants for light and dark themes.
// An empty variant uses the current theme's focus role.
type FocusPreset struct {
	Name        string `json:"name"`
	Label       string `json:"label"`
	DarkHex     string `json:"darkHex"`
	LightHex    string `json:"lightHex"`
	Description string `json:"description"`
}

//go:embed focus_presets.json
var focusPresetJSON []byte

var embeddedFocusPresets = loadFocusPresets()

func loadFocusPresets() []FocusPreset {
	var entries []struct {
		FocusPreset
		Dark  Theme `json:"dark"`
		Light Theme `json:"light"`
	}
	if err := json.Unmarshal(focusPresetJSON, &entries); err != nil {
		panic("ui: focus_presets.json: " + err.Error())
	}
	presets := make([]FocusPreset, 0, len(entries))
	for _, entry := range entries {
		preset := entry.FocusPreset
		preset.DarkHex = entry.Dark.Color("focus")
		preset.LightHex = entry.Light.Color("focus")
		presets = append(presets, preset)
	}
	return presets
}

// FocusColorPresets returns the focus color options in display order.
// Callers may safely edit the returned slice.
func FocusColorPresets() []FocusPreset {
	return slices.Clone(embeddedFocusPresets)
}

// WithFocusColor clones t and changes its focus role to a named variant or an
// explicit #RRGGBB value. Empty, "theme", and unrecognized choices preserve t's
// focus role. Use the base theme as the receiver for each preview.
func (t Theme) WithFocusColor(nameOrHex string) Theme {
	out := copyTheme(t)
	if value := focusColor(nameOrHex, t.Dark); value != "" {
		if out.Roles == nil {
			out.Roles = make(map[string]string)
		}
		out.Roles["focus"] = value
	}
	return out
}

func focusColor(nameOrHex string, dark bool) string {
	nameOrHex = strings.TrimSpace(nameOrHex)
	if strings.HasPrefix(nameOrHex, "#") && colorOf(nameOrHex) != nil {
		return nameOrHex
	}
	for _, preset := range embeddedFocusPresets {
		if strings.EqualFold(preset.Name, nameOrHex) {
			if dark {
				return preset.DarkHex
			}
			return preset.LightHex
		}
	}
	return ""
}
