package core

import (
	"sort"
	"strings"
)

// SettingsSource returns the current settings as a flat map keyed by their
// dotted names ("keys.slash", "search.wrap"). A Keymap calls it once per key
// it resolves, so a guard always reads the live value.
type SettingsSource func() map[string]any

// settingsEnv returns the settings as the "settings" root of a when guard.
func (km *Keymap) settingsEnv() map[string]any {
	if km.Settings == nil {
		return nil
	}
	return NestSettings(km.Settings())
}

// NestSettings turns flat dotted keys into nested maps, so the guard path
// settings.keys.slash reads the setting "keys.slash". Every flat key also
// stays at the top level under its full name. When one key is a prefix of
// another ("a" and "a.b"), the shorter key's value wins at that segment.
func NestSettings(flat map[string]any) map[string]any {
	if len(flat) == 0 {
		return nil
	}
	keys := make([]string, 0, len(flat))
	for k := range flat {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	out := make(map[string]any, len(flat))
	for _, k := range keys {
		placeSetting(out, strings.Split(k, "."), flat[k])
	}
	for _, k := range keys {
		if _, taken := out[k]; !taken {
			out[k] = flat[k]
		}
	}
	return out
}

func placeSetting(root map[string]any, path []string, v any) {
	cur := root
	for _, seg := range path[:len(path)-1] {
		next, exists := cur[seg]
		if !exists {
			m := map[string]any{}
			cur[seg] = m
			cur = m
			continue
		}
		m, ok := next.(map[string]any)
		if !ok {
			return // a shorter key holds a value here
		}
		cur = m
	}
	last := path[len(path)-1]
	if _, exists := cur[last]; !exists {
		cur[last] = v
	}
}
