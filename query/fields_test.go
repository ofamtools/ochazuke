package query

import "testing"

func TestFieldSetsAndTypesAreData(t *testing.T) {
	var reg FieldSetRegistry
	sets, err := reg.LoadJSON([]byte(`[{"name":"noun:item","fields":[
		{"name":"status","type":"enum","options":["todo",{"value":"done","tone":"success"}]},
		{"name":"due","type":"time"},
		{"name":"id","groupable":false}]}]`))
	if err != nil || len(sets) != 1 {
		t.Fatalf("load: %v %v", sets, err)
	}
	fs, ok := reg.Lookup("noun:item")
	if !ok {
		t.Fatal("field set not registered")
	}
	due, _ := fs.Field("due")
	if !due.CanGroup() || due.TypeDef().DefaultOp != ClauseWithin || len(due.Chips()) != 3 {
		t.Errorf("time type from types.json: %+v", due.TypeDef())
	}
	id, _ := fs.Field("id")
	if id.CanGroup() || id.TypeDef().Name != TypeString {
		t.Errorf("id: groupable override or default type wrong: %+v", id)
	}
	label, tone, _ := OptionLabels(Fields(fs.Fields)).Value("status", "done")
	if label != "done" || tone != "success" {
		t.Errorf("option label = %q %q", label, tone)
	}
}
