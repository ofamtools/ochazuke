package traits

import (
	"go/ast"
	"go/parser"
	"go/token"
	"os"
	"sort"
	"strconv"
	"strings"
	"testing"
)

// stringConsts returns the values of the package's string constants whose
// names start with prefix, read from the non-test sources in dir.
func stringConsts(t *testing.T, dir, prefix string) []string {
	t.Helper()
	entries, err := os.ReadDir(dir)
	if err != nil {
		t.Fatal(err)
	}
	var out []string
	for _, e := range entries {
		n := e.Name()
		if !strings.HasSuffix(n, ".go") || strings.HasSuffix(n, "_test.go") {
			continue
		}
		f, err := parser.ParseFile(token.NewFileSet(), dir+"/"+n, nil, 0)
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
					if !strings.HasPrefix(name.Name, prefix) || i >= len(vs.Values) {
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

// TestSpecsCoverEveryTrait fails when a Trait* constant has no descriptor
// (or a descriptor has no constant), or a descriptor is incomplete.
func TestSpecsCoverEveryTrait(t *testing.T) {
	var have []string
	for _, s := range Specs() {
		have = append(have, s.Name)
		if s.Description == "" {
			t.Errorf("trait %q has no description", s.Name)
		}
		for _, f := range s.Facts {
			if f.Name == "" || f.Type == "" || f.Description == "" {
				t.Errorf("trait %q has an incomplete fact %+v", s.Name, f)
			}
		}
	}
	want := stringConsts(t, ".", "Trait")
	if strings.Join(have, ",") != strings.Join(want, ",") {
		t.Fatalf("trait descriptors %v do not match Trait* constants %v", have, want)
	}
}
