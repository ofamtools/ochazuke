package ui

import (
	"embed"
	"encoding/json"
	"maps"
)

//go:embed themes/*.json
var themePresetFiles embed.FS

var embeddedThemePresets = loadThemePresets()

func loadThemePresets() []Theme {
	// The filename prefixes give ReadDir the preset display order.
	entries, err := themePresetFiles.ReadDir("themes")
	if err != nil {
		panic("ui: read themes: " + err.Error())
	}
	presets := make([]Theme, 0, len(entries))
	for _, entry := range entries {
		path := "themes/" + entry.Name()
		data, err := themePresetFiles.ReadFile(path)
		if err != nil {
			panic("ui: " + err.Error())
		}
		var theme Theme
		if err := json.Unmarshal(data, &theme); err != nil {
			panic("ui: " + path + ": " + err.Error())
		}
		presets = append(presets, theme)
	}
	return presets
}

func copyTheme(t Theme) Theme {
	t.Roles = maps.Clone(t.Roles)
	t.Tones = maps.Clone(t.Tones)
	return t
}

func themePreset(name string) Theme {
	for _, theme := range embeddedThemePresets {
		if theme.Name == name {
			return copyTheme(theme)
		}
	}
	panic("ui: missing theme preset " + name)
}

// DefaultDarkTheme returns the built-in dark theme with balanced density and
// rounded borders.
func DefaultDarkTheme() Theme { return themePreset("ochazuke-dark") }

// CompactDarkTheme returns the dark palette with compact density and minimal
// borders, for dense dashboards and small terminals.
func CompactDarkTheme() Theme { return themePreset("ochazuke-dark-compact") }

// SpaciousDarkTheme returns the dark palette with spacious density and rounded
// borders.
func SpaciousDarkTheme() Theme { return themePreset("ochazuke-dark-spacious") }

// DefaultLightTheme returns a high-contrast light theme with dark text on a
// white canvas, balanced density and rounded borders.
func DefaultLightTheme() Theme { return themePreset("ochazuke-light") }

// HighContrastDarkTheme returns white text on black with bright accents,
// balanced density and sharp borders.
func HighContrastDarkTheme() Theme { return themePreset("ochazuke-high-contrast-dark") }

// ThemePresets returns the built-in themes in display order. Each result owns
// its maps so callers may edit them freely.
func ThemePresets() []Theme {
	presets := make([]Theme, len(embeddedThemePresets))
	for i, theme := range embeddedThemePresets {
		presets[i] = copyTheme(theme)
	}
	return presets
}
