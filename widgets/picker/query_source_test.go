package picker

import (
	"reflect"
	"testing"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/widgets/input"
)

// A host-matched picker shows the host's rows whatever the query says, and
// hears every distinct query once, however the query was edited.
func TestQuerySourceHostMatches(t *testing.T) {
	m := New("search", nil)
	var heard []string
	m.Source = &QuerySource{Changed: func(q string, mode MatchMode) {
		heard = append(heard, q+"|"+string(mode))
		m.SetItems([]Item{{ID: "a", Title: "Alpha"}, {ID: "b", Title: "Beta"}})
	}}
	m.SetQuery("kind:task")
	m.SetItems([]Item{{ID: "b", Title: "Beta"}, {ID: "a", Title: "kind:task"}})
	if got := m.Filtered(); len(got) != 2 || got[0].ID != "b" {
		t.Fatalf("host rows = %+v, want both in the host's order (the query must not filter or rank them)", got)
	}
	m.HandleCommand(core.Command{ID: input.CmdInsert, Args: map[string]any{"text": " #x"}})
	m.BackspaceQuery()
	m.HandleCommand(core.Command{ID: input.CmdBackspace})
	m.SetItems(nil) // the host's own SetItems does not re-notify
	m.CycleMatchMode()
	want := []string{"kind:task|substring", "kind:task #x|substring", "kind:task #|substring", "kind:task |substring", "kind:task |fuzzy"}
	if !reflect.DeepEqual(heard, want) {
		t.Errorf("heard = %q, want %q", heard, want)
	}
	m.SetItems([]Item{{ID: "a", Title: "Alpha"}})
	m.SetQueryErr("bad regex")
	if m.FilterError() != "bad regex" || len(m.Filtered()) != 1 {
		t.Errorf("err = %q rows = %d", m.FilterError(), len(m.Filtered()))
	}
}
