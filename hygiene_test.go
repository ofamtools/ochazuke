package ochazuke_deps_test

import (
	"bytes"
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
	"testing"
)

var nonDomainFilenamePattern = regexp.MustCompile(`(?i)(^|_)(wave|sprint|phase|milestone)[a-z0-9]*(_|\.go$)`)

const (
	maxProductionFileLines  = 1000
	maxCyclomaticComplexity = 12

	ruleCoreStructBudget  = "library.core_struct_budget"
	ruleCustomModalChrome = "reuse.custom_modal_chrome"
	ruleHardcodedWidgetID = "identity.hardcoded_widget_id"
	ruleCyclomatic        = "complexity.cyclomatic"
)

// forbiddenLibraryDomainTokens are app-specific domain words that must never
// appear in ochazuke's exported struct field names (outside examples/).
var forbiddenLibraryDomainTokens = []string{
	"pane", "lane", "task", "harness", "zsh", "claude",
	"culprit", "scratch", "daemon", "mtm",
}

var widgetIDNames = map[string]bool{
	"FocusID": true,
	"focusID": true,
	"region":  true,
	"Region":  true,
	"pageID":  true,
	"PageID":  true,
	"modalID": true,
	"ModalID": true,
}

func walkGoFiles(t *testing.T, fn func(relPath, base string)) {
	t.Helper()
	err := filepath.WalkDir(".", func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		name := d.Name()
		if d.IsDir() {
			if name == ".git" || name == ".worktrees" || name == "vendor" {
				return filepath.SkipDir
			}
			return nil
		}
		if !strings.HasSuffix(name, ".go") {
			return nil
		}
		fn(filepath.ToSlash(path), name)
		return nil
	})
	if err != nil {
		t.Fatalf("walk Go files: %v", err)
	}
}

func walkNonTestProdGoFiles(t *testing.T, fn func(relPath string)) {
	t.Helper()
	walkGoFiles(t, func(relPath, base string) {
		if strings.HasSuffix(base, "_test.go") || strings.HasPrefix(relPath, "examples/") {
			return
		}
		fn(relPath)
	})
}

func parseFileWithLines(t *testing.T, fset *token.FileSet, relPath string) (*ast.File, []string) {
	t.Helper()
	src, err := os.ReadFile(relPath)
	if err != nil {
		t.Fatalf("read %s: %v", relPath, err)
	}
	file, err := parser.ParseFile(fset, relPath, src, 0)
	if err != nil {
		t.Fatalf("parse %s: %v", relPath, err)
	}
	return file, strings.Split(string(src), "\n")
}

func snippetAtLine(lines []string, line int) string {
	if line < 1 || line > len(lines) {
		return ""
	}
	s := strings.TrimSpace(lines[line-1])
	runes := []rune(s)
	if len(runes) > 120 {
		return string(runes[:117]) + "..."
	}
	return s
}

func formatFuncDeclName(fn *ast.FuncDecl) string {
	if fn.Recv == nil || len(fn.Recv.List) == 0 {
		return fn.Name.Name
	}
	recv := types.ExprString(fn.Recv.List[0].Type)
	return fmt.Sprintf("(%s).%s", recv, fn.Name.Name)
}

func TestDomainFilenames(t *testing.T) {
	walkGoFiles(t, func(relPath, base string) {
		if nonDomainFilenamePattern.MatchString(base) {
			t.Errorf("%s: filename contains sprint/wave/phase/milestone marker; use a domain-specific name", relPath)
		}
	})
}

func TestNoGodFiles(t *testing.T) {
	seen := map[string]int{}
	walkGoFiles(t, func(relPath, base string) {
		if strings.HasSuffix(base, "_test.go") {
			return
		}
		data, err := os.ReadFile(relPath)
		if err != nil {
			t.Fatalf("read %s: %v", relPath, err)
		}
		lines := bytes.Count(data, []byte{'\n'})
		if len(data) > 0 && data[len(data)-1] != '\n' {
			lines++
		}
		seen[relPath] = lines
		limit := maxProductionFileLines
		if ceiling, ok := legacyLineCeilings[relPath]; ok {
			limit = ceiling
		}
		if lines > limit {
			t.Errorf("%s has %d lines (limit %d); split by domain responsibility", relPath, lines, limit)
		}
	})
	for _, relPath := range sortedMapKeys(legacyLineCeilings) {
		ceiling := legacyLineCeilings[relPath]
		actual, ok := seen[relPath]
		if !ok || actual <= maxProductionFileLines {
			t.Errorf("stale legacyLineCeilings entry %s (%d <= %d); remove it from hygiene_ceilings_test.go", relPath, actual, maxProductionFileLines)
		} else if actual < ceiling {
			t.Errorf("%s shrank to %d lines (ceiling %d); tighten legacyLineCeilings in hygiene_ceilings_test.go", relPath, actual, ceiling)
		}
	}
}

func splitCamelWords(s string) []string {
	var words []string
	var cur strings.Builder
	for i, r := range s {
		if r == '_' || r == '-' {
			if cur.Len() > 0 {
				words = append(words, strings.ToLower(cur.String()))
				cur.Reset()
			}
			continue
		}
		if i > 0 && r >= 'A' && r <= 'Z' && cur.Len() > 0 {
			prev := s[i-1]
			if prev >= 'a' && prev <= 'z' {
				words = append(words, strings.ToLower(cur.String()))
				cur.Reset()
			}
		}
		cur.WriteRune(r)
	}
	if cur.Len() > 0 {
		words = append(words, strings.ToLower(cur.String()))
	}
	return words
}

// TestLibraryDomainPurity guarantees ochazuke library packages stay domain-agnostic
// by forbidding app-specific vocabulary in exported struct fields (excluding examples/).
func TestLibraryDomainPurity(t *testing.T) {
	forbidden := make(map[string]bool, len(forbiddenLibraryDomainTokens))
	for _, tok := range forbiddenLibraryDomainTokens {
		forbidden[tok] = true
	}
	fset := token.NewFileSet()
	walkNonTestProdGoFiles(t, func(relPath string) {
		file, err := parser.ParseFile(fset, relPath, nil, 0)
		if err != nil {
			t.Fatalf("parse %s: %v", relPath, err)
		}
		ast.Inspect(file, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok || st.Fields == nil {
				return true
			}
			for _, f := range st.Fields.List {
				for _, name := range f.Names {
					if !name.IsExported() {
						continue
					}
					for _, w := range splitCamelWords(name.Name) {
						if forbidden[w] {
							t.Errorf("%s: exported field %s.%s contains app-domain token %q; keep ochazuke domain-agnostic", relPath, ts.Name.Name, name.Name, w)
						}
					}
				}
			}
			return true
		})
	})
}

func scanCoreStructSurfaceBudget(t *testing.T) ([]hygieneFinding, []string) {
	t.Helper()
	fset := token.NewFileSet()
	var findings []hygieneFinding
	var missing []string
	for _, key := range sortedMapKeys(coreStructFieldCeilings) {
		ceiling := coreStructFieldCeilings[key]
		parts := strings.SplitN(key, ":", 2)
		relPath, typeName := parts[0], parts[1]
		file, lines := parseFileWithLines(t, fset, relPath)
		found := false
		ast.Inspect(file, func(n ast.Node) bool {
			ts, ok := n.(*ast.TypeSpec)
			if !ok || ts.Name.Name != typeName {
				return true
			}
			st, ok := ts.Type.(*ast.StructType)
			if !ok || st.Fields == nil {
				return true
			}
			found = true
			count := 0
			for _, f := range st.Fields.List {
				if len(f.Names) == 0 {
					count++ // embedded field
				} else {
					count += len(f.Names)
				}
			}
			line := fset.Position(ts.Pos()).Line
			severity := "ratcheted"
			if count > ceiling {
				severity = "blocked"
			}
			findings = append(findings, hygieneFinding{
				Rule:     ruleCoreStructBudget,
				Category: "Core Surface Budget",
				File:     relPath,
				Line:     line,
				Func:     typeName,
				Detail:   fmt.Sprintf("struct %s has %d fields (ceiling %d)", typeName, count, ceiling),
				Snippet:  snippetAtLine(lines, line),
				Reusable: "compose smaller value structs or declarative metadata",
				Severity: severity,
				Value:    count,
				Cap:      ceiling,
			})
			return false
		})
		if !found {
			missing = append(missing, key)
		}
	}
	return findings, missing
}

// TestCoreStructSurfaceBudget enforces shrink-only field-count ceilings on core
// shared structs so single-caller options cannot bloat shared library surfaces.
func TestCoreStructSurfaceBudget(t *testing.T) {
	findings, missing := scanCoreStructSurfaceBudget(t)
	for _, key := range missing {
		t.Errorf("core struct %s not found; update coreStructFieldCeilings in hygiene_ceilings_test.go", key)
	}
	for _, f := range findings {
		key := f.File + ":" + f.Func
		if f.Value > f.Cap {
			t.Errorf("%s has %d fields (ceiling %d); consolidate or prove Rule-of-Two before expanding core surface", key, f.Value, f.Cap)
		} else if f.Value < f.Cap {
			t.Errorf("%s shrank to %d fields (ceiling %d); tighten coreStructFieldCeilings in hygiene_ceilings_test.go", key, f.Value, f.Cap)
		}
	}
}

func isKindOverlayExpr(e ast.Expr) bool {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			break
		}
		e = p.X
	}
	switch x := e.(type) {
	case *ast.SelectorExpr:
		return x.Sel.Name == "KindOverlay"
	case *ast.Ident:
		return x.Name == "KindOverlay"
	default:
		return false
	}
}

func isViewNodeExpr(e ast.Expr) bool {
	if e == nil {
		return false
	}
	switch x := e.(type) {
	case *ast.SelectorExpr:
		return x.Sel.Name == "ViewNode"
	case *ast.Ident:
		return x.Name == "ViewNode"
	default:
		return false
	}
}

func isStringLiteral(e ast.Expr, want string) bool {
	val, ok := nonEmptyStringLit(e)
	return ok && val == want
}

// scanCustomModalChrome finds constructions of ui.KindOverlay outside ui/ and
// widgets/modal/frame.go (plus widgets/modal/modal.go:Overlay, which Frame.Overlay
// delegates to).
func scanCustomModalChrome(t *testing.T) []hygieneFinding {
	t.Helper()
	fset := token.NewFileSet()
	var findings []hygieneFinding
	walkNonTestProdGoFiles(t, func(relPath string) {
		if strings.HasPrefix(relPath, "ui/") || relPath == "widgets/modal/frame.go" {
			return
		}
		file, lines := parseFileWithLines(t, fset, relPath)
		for _, decl := range file.Decls {
			funcName := ""
			if fn, ok := decl.(*ast.FuncDecl); ok {
				funcName = formatFuncDeclName(fn)
			}
			// widgets/modal/modal.go:Overlay is the canonical constructor called by Frame.Overlay.
			if relPath == "widgets/modal/modal.go" && funcName == "Overlay" {
				continue
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.CompositeLit:
					for _, elt := range node.Elts {
						kv, ok := elt.(*ast.KeyValueExpr)
						if !ok {
							continue
						}
						keyIdent, ok := kv.Key.(*ast.Ident)
						if !ok || keyIdent.Name != "Kind" {
							continue
						}
						if isKindOverlayExpr(kv.Value) || (isViewNodeExpr(node.Type) && isStringLiteral(kv.Value, "overlay")) {
							line := fset.Position(kv.Pos()).Line
							findings = append(findings, hygieneFinding{
								Rule:     ruleCustomModalChrome,
								Category: "Parallel Reimplementation",
								File:     relPath,
								Line:     line,
								Func:     funcName,
								Detail:   "constructs ui.KindOverlay directly instead of delegating to modal.Frame",
								Snippet:  snippetAtLine(lines, line),
								Reusable: "widgets/modal.Frame (BuildOverlay / FitHeightOverlay)",
							})
						}
					}
				case *ast.AssignStmt:
					for i, lhs := range node.Lhs {
						if i >= len(node.Rhs) {
							continue
						}
						sel, ok := lhs.(*ast.SelectorExpr)
						if !ok || sel.Sel.Name != "Kind" {
							continue
						}
						if isKindOverlayExpr(node.Rhs[i]) {
							line := fset.Position(node.Pos()).Line
							findings = append(findings, hygieneFinding{
								Rule:     ruleCustomModalChrome,
								Category: "Parallel Reimplementation",
								File:     relPath,
								Line:     line,
								Func:     funcName,
								Detail:   "assigns ui.KindOverlay directly instead of delegating to modal.Frame",
								Snippet:  snippetAtLine(lines, line),
								Reusable: "widgets/modal.Frame (BuildOverlay / FitHeightOverlay)",
							})
						}
					}
				}
				return true
			})
		}
	})
	annotatePerFileSeverity(findings, legacyCustomModalChromeCeilings)
	return findings
}

// TestModalsUseModalFrame bans constructing ui.KindOverlay outside ui/ and
// widgets/modal/frame.go (and widgets/modal/modal.go:Overlay). Every modal widget
// must delegate framing to modal.Frame (BuildOverlay/FitHeightOverlay).
func TestModalsUseModalFrame(t *testing.T) {
	findings := scanCustomModalChrome(t)
	enforcePerFileRatchet(t, "legacyCustomModalChromeCeilings", findings, legacyCustomModalChromeCeilings)
}

func extractWidgetIDName(e ast.Expr) (string, bool) {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			break
		}
		e = p.X
	}
	switch x := e.(type) {
	case *ast.Ident:
		if widgetIDNames[x.Name] {
			return x.Name, true
		}
	case *ast.SelectorExpr:
		if widgetIDNames[x.Sel.Name] {
			return x.Sel.Name, true
		}
	case *ast.CallExpr:
		if len(x.Args) == 0 {
			return extractWidgetIDName(x.Fun)
		}
	}
	return "", false
}

func nonEmptyStringLit(e ast.Expr) (string, bool) {
	for {
		p, ok := e.(*ast.ParenExpr)
		if !ok {
			break
		}
		e = p.X
	}
	lit, ok := e.(*ast.BasicLit)
	if !ok || lit.Kind != token.STRING {
		return "", false
	}
	val, err := strconv.Unquote(lit.Value)
	if err != nil || val == "" {
		return "", false
	}
	return val, true
}

// scanHardcodedWidgetIDs detects identity comparisons (==, !=, switch case,
// strings.HasPrefix, strings.HasSuffix) against non-empty string literals on
// widget/focus/region/page/modal ID identifiers or selectors.
func scanHardcodedWidgetIDs(t *testing.T) []hygieneFinding {
	t.Helper()
	fset := token.NewFileSet()
	var findings []hygieneFinding
	walkNonTestProdGoFiles(t, func(relPath string) {
		file, lines := parseFileWithLines(t, fset, relPath)
		for _, decl := range file.Decls {
			funcName := ""
			if fn, ok := decl.(*ast.FuncDecl); ok {
				funcName = formatFuncDeclName(fn)
			}
			ast.Inspect(decl, func(n ast.Node) bool {
				switch node := n.(type) {
				case *ast.BinaryExpr:
					if node.Op != token.EQL && node.Op != token.NEQ {
						return true
					}
					if name, ok := extractWidgetIDName(node.X); ok {
						if lit, ok := nonEmptyStringLit(node.Y); ok {
							line := fset.Position(node.Pos()).Line
							findings = append(findings, hygieneFinding{
								Rule:     ruleHardcodedWidgetID,
								Category: "Identity Dispatch",
								File:     relPath,
								Line:     line,
								Func:     funcName,
								Detail:   fmt.Sprintf("compares %s %s %q", name, node.Op, lit),
								Snippet:  snippetAtLine(lines, line),
								Reusable: "ViewNode.Scope / ViewNode.Facts + core.Keymap when-guards",
							})
						}
					} else if name, ok := extractWidgetIDName(node.Y); ok {
						if lit, ok := nonEmptyStringLit(node.X); ok {
							line := fset.Position(node.Pos()).Line
							findings = append(findings, hygieneFinding{
								Rule:     ruleHardcodedWidgetID,
								Category: "Identity Dispatch",
								File:     relPath,
								Line:     line,
								Func:     funcName,
								Detail:   fmt.Sprintf("compares %q %s %s", lit, node.Op, name),
								Snippet:  snippetAtLine(lines, line),
								Reusable: "ViewNode.Scope / ViewNode.Facts + core.Keymap when-guards",
							})
						}
					}
				case *ast.SwitchStmt:
					if node.Tag == nil {
						return true
					}
					name, ok := extractWidgetIDName(node.Tag)
					if !ok || node.Body == nil {
						return true
					}
					for _, stmt := range node.Body.List {
						cc, ok := stmt.(*ast.CaseClause)
						if !ok {
							continue
						}
						for _, expr := range cc.List {
							if lit, ok := nonEmptyStringLit(expr); ok {
								line := fset.Position(expr.Pos()).Line
								findings = append(findings, hygieneFinding{
									Rule:     ruleHardcodedWidgetID,
									Category: "Identity Dispatch",
									File:     relPath,
									Line:     line,
									Func:     funcName,
									Detail:   fmt.Sprintf("switches on %s case %q", name, lit),
									Snippet:  snippetAtLine(lines, line),
									Reusable: "ViewNode.Scope / ViewNode.Facts + core.Keymap when-guards",
								})
							}
						}
					}
				case *ast.CallExpr:
					sel, ok := node.Fun.(*ast.SelectorExpr)
					if !ok || len(node.Args) != 2 {
						return true
					}
					if sel.Sel.Name != "HasPrefix" && sel.Sel.Name != "HasSuffix" {
						return true
					}
					pkgIdent, ok := sel.X.(*ast.Ident)
					if !ok || pkgIdent.Name != "strings" {
						return true
					}
					if name, ok := extractWidgetIDName(node.Args[0]); ok {
						if lit, ok := nonEmptyStringLit(node.Args[1]); ok {
							line := fset.Position(node.Pos()).Line
							findings = append(findings, hygieneFinding{
								Rule:     ruleHardcodedWidgetID,
								Category: "Identity Dispatch",
								File:     relPath,
								Line:     line,
								Func:     funcName,
								Detail:   fmt.Sprintf("calls strings.%s(%s, %q)", sel.Sel.Name, name, lit),
								Snippet:  snippetAtLine(lines, line),
								Reusable: "ViewNode.Scope / ViewNode.Facts + core.Keymap when-guards",
							})
						}
					}
				}
				return true
			})
		}
	})
	annotatePerFileSeverity(findings, legacyHardcodedWidgetIDCeilings)
	return findings
}

// TestNoHardcodedWidgetIDs blocks hardcoded string identity dispatch on widget/focus/
// region/page/modal IDs, with a two-way shrink-only per-file ratchet for legacy code.
func TestNoHardcodedWidgetIDs(t *testing.T) {
	findings := scanHardcodedWidgetIDs(t)
	enforcePerFileRatchet(t, "legacyHardcodedWidgetIDCeilings", findings, legacyHardcodedWidgetIDCeilings)
}

func cyclomaticComplexity(fn *ast.FuncDecl) int {
	if fn.Body == nil {
		return 1
	}
	complexity := 1
	ast.Inspect(fn.Body, func(n ast.Node) bool {
		switch x := n.(type) {
		case *ast.IfStmt, *ast.ForStmt, *ast.RangeStmt:
			complexity++
		case *ast.CaseClause:
			if len(x.List) > 0 {
				complexity++
			}
		case *ast.CommClause:
			if x.Comm != nil {
				complexity++
			}
		case *ast.BinaryExpr:
			if x.Op == token.LAND || x.Op == token.LOR {
				complexity++
			}
		}
		return true
	})
	return complexity
}

// scanCyclomaticComplexity returns findings for every non-test FuncDecl
// (excluding examples/) whose McCabe cyclomatic complexity exceeds maxCyclomaticComplexity.
func scanCyclomaticComplexity(t *testing.T) []hygieneFinding {
	t.Helper()
	fset := token.NewFileSet()
	var findings []hygieneFinding
	walkNonTestProdGoFiles(t, func(relPath string) {
		file, lines := parseFileWithLines(t, fset, relPath)
		for _, decl := range file.Decls {
			fn, ok := decl.(*ast.FuncDecl)
			if !ok {
				continue
			}
			c := cyclomaticComplexity(fn)
			if c <= maxCyclomaticComplexity {
				continue
			}
			funcName := formatFuncDeclName(fn)
			key := relPath + ":" + funcName
			line := fset.Position(fn.Pos()).Line
			severity := "blocked"
			if ceiling, ok := legacyCyclomaticCeilings[key]; ok && c <= ceiling {
				severity = "ratcheted"
			}
			findings = append(findings, hygieneFinding{
				Rule:     ruleCyclomatic,
				Category: "Cyclomatic Complexity",
				File:     relPath,
				Line:     line,
				Func:     funcName,
				Detail:   fmt.Sprintf("cyclomatic complexity %d exceeds cap %d", c, maxCyclomaticComplexity),
				Snippet:  snippetAtLine(lines, line),
				Reusable: "extract pure helpers / table-driven dispatch",
				Severity: severity,
				Value:    c,
				Cap:      maxCyclomaticComplexity,
			})
		}
	})
	return findings
}

// TestMaxCyclomaticComplexity enforces a strict McCabe complexity cap of <= 12 on
// all new non-test functions, with a two-way shrink-only ratchet for legacy functions.
func TestMaxCyclomaticComplexity(t *testing.T) {
	findings := scanCyclomaticComplexity(t)
	byKey := make(map[string]hygieneFinding, len(findings))
	for _, f := range findings {
		key := f.File + ":" + f.Func
		byKey[key] = f
	}
	keys := make([]string, 0, len(byKey))
	for k := range byKey {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, key := range keys {
		f := byKey[key]
		ceiling, ratcheted := legacyCyclomaticCeilings[key]
		if !ratcheted {
			t.Errorf("%s (line %d): cyclomatic complexity %d exceeds cap %d; decompose into smaller pure helpers", key, f.Line, f.Value, maxCyclomaticComplexity)
			continue
		}
		if f.Value > ceiling {
			t.Errorf("%s (line %d): cyclomatic complexity %d exceeds legacy ceiling %d; do not increase complexity", key, f.Line, f.Value, ceiling)
		} else if f.Value < ceiling {
			t.Errorf("%s (line %d): cyclomatic complexity shrank to %d (ceiling %d); tighten legacyCyclomaticCeilings in hygiene_ceilings_test.go", key, f.Line, f.Value, ceiling)
		}
	}
	for _, key := range sortedMapKeys(legacyCyclomaticCeilings) {
		if _, ok := byKey[key]; !ok {
			t.Errorf("stale legacyCyclomaticCeilings entry %s (deleted or now <= %d); remove it from hygiene_ceilings_test.go", key, maxCyclomaticComplexity)
		}
	}
}

func annotatePerFileSeverity(findings []hygieneFinding, ceilings map[string]int) {
	counts := map[string]int{}
	for _, f := range findings {
		counts[f.File]++
	}
	for i := range findings {
		file := findings[i].File
		if ceiling, ok := ceilings[file]; ok && counts[file] <= ceiling {
			findings[i].Severity = "ratcheted"
		} else {
			findings[i].Severity = "blocked"
		}
	}
}

func enforcePerFileRatchet(t *testing.T, mapName string, findings []hygieneFinding, ceilings map[string]int) {
	t.Helper()
	byFile := map[string][]hygieneFinding{}
	for _, f := range findings {
		byFile[f.File] = append(byFile[f.File], f)
	}
	files := make([]string, 0, len(byFile))
	for file := range byFile {
		files = append(files, file)
	}
	sort.Strings(files)
	for _, file := range files {
		list := byFile[file]
		actual := len(list)
		ceiling, ratcheted := ceilings[file]
		if !ratcheted {
			for _, f := range list {
				t.Errorf("%s:%d (%s): %s; use %s", f.File, f.Line, f.Func, f.Detail, f.Reusable)
			}
			continue
		}
		if actual > ceiling {
			t.Errorf("%s has %d findings for %s (ceiling %d); do not add new violations", file, actual, list[0].Rule, ceiling)
			for _, f := range list {
				t.Errorf("  %s:%d (%s): %s", f.File, f.Line, f.Func, f.Detail)
			}
		} else if actual < ceiling {
			t.Errorf("%s shrank to %d findings (ceiling %d); tighten %s in hygiene_ceilings_test.go", file, actual, ceiling, mapName)
		}
	}
	for _, file := range sortedMapKeys(ceilings) {
		if len(byFile[file]) == 0 {
			t.Errorf("stale %s entry %s (now 0 findings); remove it from hygiene_ceilings_test.go", mapName, file)
		}
	}
}

func sortedMapKeys(m map[string]int) []string {
	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	return keys
}

// hidingPropPattern names the struct fields that hide or omit a concept from
// some surface. Constitutional Law 1 (Complete Transparency) bans them.
var hidingPropPattern = regexp.MustCompile(`^(FormHidden|Hidden|OmitFrom\w*|HideIn\w*|SkipIn\w*|InternalOnly)$`)

// TestNoHidingOrExclusionProps fails on any struct field, in any non-test Go
// file, whose name hides or omits something (Law 1). Zero tolerance: there is
// no allowlist and no ceiling.
func TestNoHidingOrExclusionProps(t *testing.T) {
	fset := token.NewFileSet()
	var bad []string
	walkGoFiles(t, func(relPath, base string) {
		if strings.HasSuffix(base, "_test.go") {
			return
		}
		file, lines := parseFileWithLines(t, fset, relPath)
		ast.Inspect(file, func(n ast.Node) bool {
			st, ok := n.(*ast.StructType)
			if !ok {
				return true
			}
			for _, f := range st.Fields.List {
				for _, name := range f.Names {
					if hidingPropPattern.MatchString(name.Name) {
						line := fset.Position(name.Pos()).Line
						bad = append(bad, fmt.Sprintf("%s:%d: field %s hides a concept: %s", relPath, line, name.Name, snippetAtLine(lines, line)))
					}
				}
			}
			return true
		})
	})
	if len(bad) > 0 {
		t.Fatalf("Law 1 (Complete Transparency): remove hiding/omission props, expose everything:\n  %s", strings.Join(bad, "\n  "))
	}
}

// collectionKinds are the ui kinds of collection widgets (table, tree, and
// picker, the list widget), and collectionTraits the trait constants every
// node of those kinds declares, so every consumer inherits filter, motion and
// selection with zero boilerplate.
var (
	collectionKinds  = map[string]bool{"KindTable": true, "KindTree": true, "KindPicker": true}
	collectionTraits = []string{"TraitNav", "TraitScroll", "TraitFilter", "TraitSelect"}
)

// TestCollectionWidgetsDeclareTraits scans every non-test ViewNode literal of
// a collection kind, anywhere in the library, and fails unless its Traits
// field lists every collectionTraits constant. No widget, placeholder or
// fallback node may opt out. Zero tolerance.
func TestCollectionWidgetsDeclareTraits(t *testing.T) {
	fset := token.NewFileSet()
	var bad []string
	seenKinds := map[string]bool{}
	walkNonTestProdGoFiles(t, func(relPath string) {
		file, lines := parseFileWithLines(t, fset, relPath)
		ast.Inspect(file, func(n ast.Node) bool {
			cl, ok := n.(*ast.CompositeLit)
			if !ok || cl.Type == nil || !isViewNodeType(cl.Type) {
				return true
			}
			kind, traitsExpr := viewNodeKindAndTraits(cl)
			if !collectionKinds[kind] {
				return true
			}
			seenKinds[kind] = true
			have := selectorNames(traitsExpr)
			var missing []string
			for _, want := range collectionTraits {
				if !have[want] {
					missing = append(missing, want)
				}
			}
			if len(missing) > 0 {
				line := fset.Position(cl.Pos()).Line
				bad = append(bad, fmt.Sprintf("%s:%d: %s node missing traits %v: %s", relPath, line, kind, missing, snippetAtLine(lines, line)))
			}
			return true
		})
	})
	for kind := range collectionKinds {
		if !seenKinds[kind] {
			bad = append(bad, fmt.Sprintf("no ViewNode literal of %s found; the scan no longer sees that widget", kind))
		}
	}
	sort.Strings(bad)
	if len(bad) > 0 {
		t.Fatalf("collection widgets must declare %v on their rendered node:\n  %s", collectionTraits, strings.Join(bad, "\n  "))
	}
}

// viewNodeKindAndTraits returns the Kind selector name (e.g. "KindTable") and
// the Traits value expression of a keyed ViewNode literal.
func viewNodeKindAndTraits(cl *ast.CompositeLit) (kind string, traitsExpr ast.Expr) {
	for _, elt := range cl.Elts {
		kv, ok := elt.(*ast.KeyValueExpr)
		if !ok {
			continue
		}
		key, ok := kv.Key.(*ast.Ident)
		if !ok {
			continue
		}
		switch key.Name {
		case "Kind":
			switch v := kv.Value.(type) {
			case *ast.SelectorExpr:
				kind = v.Sel.Name
			case *ast.Ident:
				kind = v.Name
			}
		case "Traits":
			traitsExpr = kv.Value
		}
	}
	return kind, traitsExpr
}

func selectorNames(expr ast.Expr) map[string]bool {
	names := map[string]bool{}
	if expr == nil {
		return names
	}
	ast.Inspect(expr, func(n ast.Node) bool {
		switch v := n.(type) {
		case *ast.SelectorExpr:
			names[v.Sel.Name] = true
		case *ast.Ident:
			names[v.Name] = true
		}
		return true
	})
	return names
}

// pageInstanceFuncPattern names functions that would hand back fixed page
// sets ("DefaultPages", "StandardPage", "BuiltinPages", ...).
var pageInstanceFuncPattern = regexp.MustCompile(`^(Default|Standard|Builtin|BuiltIn|Core|App)\w*Pages?$`)

// TestNoCodeDefinedPageInstances keeps ochazuke a system (Law 3): outside
// examples/ and tests it never defines a concrete page or view instance. It
// fails on a file-scope value built from a ui.ViewNode literal, on a
// parameterless function returning ui.ViewNode values (a fixed layout), and on
// a function named like a fixed page set. Zero tolerance.
func TestNoCodeDefinedPageInstances(t *testing.T) {
	fset := token.NewFileSet()
	var bad []string
	walkNonTestProdGoFiles(t, func(relPath string) {
		file, lines := parseFileWithLines(t, fset, relPath)
		report := func(pos token.Pos, what string) {
			line := fset.Position(pos).Line
			bad = append(bad, fmt.Sprintf("%s:%d: %s: %s", relPath, line, what, snippetAtLine(lines, line)))
		}
		for _, decl := range file.Decls {
			switch d := decl.(type) {
			case *ast.GenDecl:
				if d.Tok != token.VAR && d.Tok != token.CONST {
					continue
				}
				for _, spec := range d.Specs {
					vs := spec.(*ast.ValueSpec)
					if isViewNodeType(vs.Type) {
						report(vs.Pos(), "file-scope view instance")
						continue
					}
					for _, v := range vs.Values {
						if containsViewNodeLiteral(v) {
							report(v.Pos(), "file-scope view instance")
						}
					}
				}
			case *ast.FuncDecl:
				if pageInstanceFuncPattern.MatchString(d.Name.Name) {
					report(d.Pos(), "fixed page-set function "+d.Name.Name)
					continue
				}
				if d.Recv == nil && d.Type.Params.NumFields() == 0 && d.Type.Results != nil {
					for _, r := range d.Type.Results.List {
						if isViewNodeType(r.Type) {
							report(d.Pos(), "parameterless function returning a fixed view "+d.Name.Name)
							break
						}
					}
				}
			}
		}
	})
	if len(bad) > 0 {
		t.Fatalf("Law 3 (Instances Are Data): page/view instances belong in data, not ochazuke Go code:\n  %s", strings.Join(bad, "\n  "))
	}
}

// isViewNodeType reports whether expr is ViewNode, ui.ViewNode, or a pointer,
// slice, array or map of one.
func isViewNodeType(expr ast.Expr) bool {
	switch e := expr.(type) {
	case *ast.Ident:
		return e.Name == "ViewNode"
	case *ast.SelectorExpr:
		return e.Sel.Name == "ViewNode"
	case *ast.StarExpr:
		return isViewNodeType(e.X)
	case *ast.ArrayType:
		return isViewNodeType(e.Elt)
	case *ast.MapType:
		return isViewNodeType(e.Value)
	}
	return false
}

func containsViewNodeLiteral(expr ast.Expr) bool {
	found := false
	ast.Inspect(expr, func(n ast.Node) bool {
		if found {
			return false
		}
		if _, ok := n.(*ast.FuncLit); ok {
			return false // a function body builds views at runtime from inputs
		}
		if cl, ok := n.(*ast.CompositeLit); ok && cl.Type != nil && isViewNodeType(cl.Type) {
			found = true
		}
		return !found
	})
	return found
}
