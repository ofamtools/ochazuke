package query

import (
	"reflect"
	"testing"
)

// groupItems is a FieldProvider over field maps.
type groupItems []map[string]any

func (g groupItems) QueryFields() []FieldDef { return nil }
func (g groupItems) QueryLen() int           { return len(g) }
func (g groupItems) QueryItem(i int) Getter {
	return func(field string) Value { return Of(g[i][field]) }
}

// TestGroupLevelValues covers a level that lists its values: one group per
// listed value, in the listed order (matched ignoring case), every other
// item in the "" (other) group last, and nested levels under each.
func TestGroupLevelValues(t *testing.T) {
	items := groupItems{
		{"kind": "note", "tag": []string{"X"}},
		{"kind": "lane", "tag": []string{"g", "A"}},
		{"kind": "note", "tag": []string{"C", "A"}},
		{"kind": "lane"},
	}
	spec := ParseText("@group:kind,tag=A|C|G", nil)
	got := Compile(spec, nil).Run(items).Groups
	want := []Group{
		{Field: "kind", Key: "note", Count: 2, Children: []Group{
			{Field: "tag", Key: "A", Count: 1, Items: []int{2}},
			{Field: "tag", Key: "C", Count: 1, Items: []int{2}},
			{Field: "tag", Key: "", Count: 1, Items: []int{0}},
		}},
		{Field: "kind", Key: "lane", Count: 2, Children: []Group{
			{Field: "tag", Key: "A", Count: 1, Items: []int{1}},
			{Field: "tag", Key: "G", Count: 1, Items: []int{1}},
			{Field: "tag", Key: "", Count: 1, Items: []int{3}},
		}},
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("groups =\n%+v\nwant\n%+v", got, want)
	}
	if l := spec.Group[1].GroupLabel(); l != OtherGroupLabel {
		t.Fatalf("listed level's no-value label = %q", l)
	}
}
