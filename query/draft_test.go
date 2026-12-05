package query

import (
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"
)

// Moved from matomeru data/query_draft_test.go; group order is now each
// group key's direction (no SortTarget), sort and group take several keys.

func TestDraftOffersOperatorsOnlyWhenTheyMeanSomething(t *testing.T) {
	d := NewDraft(ModeFilter, Spec{}, testFields())
	if d.CanCombine() || d.CanCloseParen() {
		t.Fatalf("an empty draft offers AND/OR (%v) or ) (%v)", d.CanCombine(), d.CanCloseParen())
	}
	d.SetOperator(OpOr)
	if len(d.Query.Tokens) != 0 || d.PendingOp != OpAnd {
		t.Fatalf("OR with nothing to combine changed the draft: %+v", d)
	}
	d.OpenParen()
	d.SelectField("priority")
	d.ToggleValue("P1")
	if !d.CanCombine() || !d.CanCloseParen() {
		t.Fatal("a clause in an open group offers no AND/OR or )")
	}
	d.CloseParen()
	d.CloseParen() // nothing open: no-op
	if got := d.Query.FilterSummary(); got != "( priority=P1 )" {
		t.Fatalf("summary = %q", got)
	}
}

func TestDraftQuantifiersInsideAndOutsideGroups(t *testing.T) {
	d := NewDraft(ModeFilter, Spec{}, testFields())
	d.SelectField("workStatus")
	d.ToggleValue("todo")
	d.ToggleValue("done")
	if got := d.Query.FilterSummary(); got != "workStatus=any(todo, done)" {
		t.Fatalf("clause-level any = %q", got)
	}
	d.SetQuantifier(true)
	if !strings.Contains(d.Query.FilterSummary(), "all(") {
		t.Fatalf("all on the trailing clause: %q", d.Query.FilterSummary())
	}
	d.ToggleValue("todo")
	d.ToggleValue("done")
	if len(d.Query.Tokens) != 0 {
		t.Fatalf("toggling every value off leaves %+v", d.Query.Tokens)
	}
	d.Reset()
	d.OpenParen()
	d.SetQuantifier(false)
	d.SelectField("workStatus")
	d.ToggleValue("blocked")
	d.SelectField("priority")
	d.ToggleValue("P1")
	d.CloseParen()
	if got := d.Query.FilterSummary(); got != "any( workStatus=blocked OR priority=P1 )" {
		t.Fatalf("group-level any = %q", got)
	}
	if got := ids(CompileAt(d.Query, testFields(), testNow), testItems()); got != "t1 t3 t4" {
		t.Fatalf("any(...) keeps %v", got)
	}
}

func TestDraftRemoveClauseLeavesNothingDangling(t *testing.T) {
	d := NewDraft(ModeFilter, Spec{}, testFields())
	d.SelectField("priority")
	d.ToggleValue("P1")
	d.SetOperator(OpOr)
	d.OpenParen()
	d.SelectField("workStatus")
	d.ToggleInvert()
	d.ToggleValue("done")
	d.CloseParen()
	d.SelectField("due")
	d.AddClause(ClauseEmpty)
	if got := d.Query.FilterSummary(); got != "priority=P1 OR ( NOT workStatus=done ) OR due is empty" {
		t.Fatalf("summary = %q", got)
	}
	d.RemoveClause(1)
	d.RemoveClause(1)
	if got := d.Query.FilterSummary(); got != "priority=P1" {
		t.Fatalf("after removing: %q", got)
	}
	d.RemoveClause(0)
	if len(d.Query.Tokens) != 0 {
		t.Fatalf("after removing every clause: %+v", d.Query.Tokens)
	}
}

func TestDraftMultiKeySortAndNestedGroups(t *testing.T) {
	fields := testFields()
	d := NewDraft(ModeGroup, Spec{}, fields)
	for _, fd := range fields {
		if d.ShowsField(fd) != fd.CanGroup() {
			t.Fatalf("Group mode ShowsField(%s) = %v", fd.Name, d.ShowsField(fd))
		}
	}
	d.SelectField("kind")
	d.SelectField("workStatus")
	if !reflect.DeepEqual(d.Query.Group, []Key{{Field: "kind"}, {Field: "workStatus"}}) {
		t.Fatalf("nested groups = %+v", d.Query.Group)
	}
	d.SetMode(ModeSort)
	d.SelectField("priority")
	d.SelectField("due")
	d.SelectField("due")
	d.SelectField("workStatus") // a group field: orders the groups
	want := []Key{{Field: "workStatus", Dir: DirAsc}, {Field: "priority", Dir: DirAsc}, {Field: "due", Dir: DirDesc}}
	if got := d.Query.SortKeys(); !reflect.DeepEqual(got, want) {
		t.Fatalf("sort keys = %+v, want %+v", got, want)
	}
	d.SelectField("priority")
	d.SelectField("priority") // asc -> desc -> off
	if d.Query.SortIndex("priority") != 0 || d.Query.SortIndex("due") != 1 {
		t.Fatalf("a third press drops the key: %+v", d.Query.Sort)
	}
	d.SetMode(ModeGroup)
	d.SelectField("kind")
	if !reflect.DeepEqual(d.Query.Group, []Key{{Field: "workStatus", Dir: DirAsc}}) {
		t.Fatalf("removing a level: %+v", d.Query.Group)
	}
}

func TestDraftNeverEditsTheQueryItStartedFrom(t *testing.T) {
	applied := Spec{Tokens: []Token{{Kind: TokenClause, Field: "priority", Values: []string{"P1"}}}, Sort: []Key{{Field: "title"}}}
	d := NewDraft(ModeFilter, applied, testFields())
	d.SelectField("priority")
	d.ToggleValue("P2")
	d.ToggleValue("P1")
	d.SetMode(ModeSort)
	d.SelectField("title")
	if got := applied.FilterSummary(); got != "priority=P1" || applied.Sort[0].Dir != "" {
		t.Fatalf("editing the draft changed the applied query: %q %+v", got, applied.Sort)
	}
}

func TestPresetStorePersistence(t *testing.T) {
	path := filepath.Join(t.TempDir(), "presets.json")
	st, err := NewPresetStore(path)
	if err != nil {
		t.Fatal(err)
	}
	now := time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC)
	saved, err := st.Save(Preset{Name: "Hot", Scope: "noun:item", Default: true, Spec: Spec{Sort: []Key{{Field: "priority"}}}}, now)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Save(Preset{Name: "Everywhere"}, now); err != nil {
		t.Fatal(err)
	}
	dup, err := st.Duplicate(saved.ID, "Hot copy", now)
	if err != nil || dup.Default || dup.ID == saved.ID {
		t.Fatalf("duplicate = %+v, %v", dup, err)
	}
	if err := st.Rename(dup.ID, "Warm"); err != nil {
		t.Fatal(err)
	}
	reloaded, err := NewPresetStore(path)
	if err != nil {
		t.Fatal(err)
	}
	if got := reloaded.List("noun:item"); len(got) != 3 {
		t.Fatalf("scope list = %+v", got)
	}
	if def, ok := reloaded.Default("noun:item"); !ok || def.ID != saved.ID || def.Spec.Sort[0].Field != "priority" {
		t.Fatalf("default = %+v (%v)", def, ok)
	}
	if err := reloaded.SetDefault(dup.ID, true); err != nil {
		t.Fatal(err)
	}
	if def, _ := reloaded.Default("noun:item"); def.Name != "Warm" {
		t.Fatalf("default moved to %q", def.Name)
	}
	if err := reloaded.Delete(saved.ID); err != nil || reloaded.Delete(saved.ID) != ErrPresetNotFound {
		t.Fatalf("delete: %v", err)
	}
}
