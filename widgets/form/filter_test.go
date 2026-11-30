package form

import (
	"reflect"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
)

func TestFilterHidesNonMatchingFieldsAndKeepsValues(t *testing.T) {
	m := New("T", []core.ParamSpec{
		{Name: "ui.scrolloff", Type: core.ParamInt, Description: "rows kept around the cursor", Default: 5},
		{Name: "ui.theme", Type: core.ParamString, Default: "dark"},
		{Name: "panes.wrap", Type: core.ParamBool},
		{Name: "nav.mode", Type: core.ParamString, Enum: []string{"tree", "flat"}, Default: "tree"},
	}, nil)
	m.FilterSpec = &ui.FilterSpec{Prefix: "settings "}
	m.FocusField("ui.theme")
	before := cloneValueMap(m.Values)

	// Name, description and displayed value all match.
	for query, want := range map[string][]string{
		"theme":   {"ui.theme"},
		"cursor":  {"ui.scrolloff"},
		"tree":    {"nav.mode"},
		"false":   {"panes.wrap"},
		"ui dark": {"ui.theme"},
	} {
		if !m.Filter(query, "") {
			t.Fatalf("%q: no field shown", query)
		}
		var got []string
		for _, s := range m.View("f").Props["fields"].([]core.ParamSpec) {
			got = append(got, s.Name)
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("%q: fields %v, want %v", query, got, want)
		}
	}

	m.Filter("theme", "")
	if m.ActiveFieldName() != "ui.theme" {
		t.Errorf("active field %q, want ui.theme kept", m.ActiveFieldName())
	}
	n := m.View("f")
	if n.Filter == nil || n.Traits[len(n.Traits)-1] != traits.TraitFilter || n.Facts["visibleCount"] != 1 {
		t.Errorf("filtered node: filter %v traits %v facts %v", n.Filter, n.Traits, n.Facts)
	}
	if vals, ok := m.Submit(); !ok || len(vals) != 4 {
		t.Errorf("submit while filtered must keep every field: %v %v", vals, ok)
	}

	if m.Filter("", "") == false || len(m.View("f").Props["fields"].([]core.ParamSpec)) != 4 || m.IsFiltered() {
		t.Error("clearing the query must show every field")
	}
	if !reflect.DeepEqual(m.Values, before) {
		t.Errorf("filtering changed values: %v, want %v", m.Values, before)
	}
	if m.Filter("zzz", traits.MatchFuzzy) || m.FilterMode() != traits.MatchFuzzy || len(m.navRows()) != 0 {
		t.Errorf("no match: shown %d rows, mode %s", len(m.navRows()), m.FilterMode())
	}
}
