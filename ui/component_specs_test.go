package ui

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"slices"
	"sort"
	"strconv"
	"strings"
	"testing"

	"ofam.dev/ochazuke/traits"
)

// kindConsts returns the values of the package's Kind* string constants.
func kindConsts(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), n, nil, 0)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range f.Decls {
			gd, ok := d.(*ast.GenDecl)
			if !ok || gd.Tok != token.CONST {
				continue
			}
			for _, sp := range gd.Specs {
				vs := sp.(*ast.ValueSpec)
				for i, name := range vs.Names {
					if !strings.HasPrefix(name.Name, "Kind") || i >= len(vs.Values) {
						continue
					}
					if lit, ok := vs.Values[i].(*ast.BasicLit); ok && lit.Kind == token.STRING {
						v, _ := strconv.Unquote(lit.Value)
						out = append(out, v)
					}
				}
			}
		}
	}
	sort.Strings(out)
	return out
}

// TestComponentSpecsCoverEveryKind fails when a Kind* constant has no
// descriptor (or a descriptor has no constant), or a descriptor is
// incomplete or names a trait that does not exist.
func TestComponentSpecsCoverEveryKind(t *testing.T) {
	var traitNames []string
	for _, s := range traits.Specs() {
		traitNames = append(traitNames, s.Name)
	}
	var have []string
	for _, s := range ComponentSpecs() {
		have = append(have, s.Kind)
		if s.Description == "" {
			t.Errorf("kind %q has no description", s.Kind)
		}
		for _, tr := range s.Traits {
			if !slices.Contains(traitNames, tr) {
				t.Errorf("kind %q names unknown trait %q", s.Kind, tr)
			}
		}
		for _, f := range s.Facts {
			if f.Name == "" || f.Type == "" || f.Description == "" {
				t.Errorf("kind %q has an incomplete fact %+v", s.Kind, f)
			}
		}
		for _, p := range s.Props {
			if p.Name == "" || p.Type == "" || p.Description == "" {
				t.Errorf("kind %q has an incomplete prop %+v", s.Kind, p)
			}
		}
	}
	if want := kindConsts(t); strings.Join(have, ",") != strings.Join(want, ",") {
		t.Fatalf("component descriptors %v do not match Kind* constants %v", have, want)
	}
}

// TestComponentSpecsAreTheKindTable fails when a component descriptor and
// its kind table row disagree: the kind table is the one table per kind.
func TestComponentSpecsAreTheKindTable(t *testing.T) {
	table := DefaultKindTraits()
	for _, s := range ComponentSpecs() {
		row, ok := table[s.Kind]
		if !ok {
			t.Fatalf("component %q has no kind table row", s.Kind)
		}
		if s.Description != row.Description || !slices.Equal(s.Traits, row.Traits) || len(s.Facts) != len(row.Facts) || len(s.Props) != len(row.Props) {
			t.Errorf("component %q differs from its kind table row", s.Kind)
		}
	}
}
