package ui

import (
	"slices"
	"strings"
	"testing"

	"ofam.dev/ochazuke/layout"
)

func TestMarkdownHighlightInlineBlocks(t *testing.T) {
	th := DefaultDarkTheme()
	for _, tc := range []struct {
		name string
		text string
	}{
		{"prose", "**pre界**`+`[post](url) 界+界+"},
		{"h1", "# 界+"},
		{"h2", "## 界+"},
		{"h3", "### 界+"},
		{"h4", "#### 界+"},
		{"h5", "##### 界+"},
		{"h6", "###### 界+"},
		{"quote", "> 界+"},
		{"unordered", "- 界+"},
		{"ordered", "1. 界+"},
		{"unchecked", "- [ ] 界+"},
		{"checked", "- [x] 界+"},
		{"table header", "| 界+ | head |\n| --- | --- |\n| cell | cell |"},
		{"table body", "| head | head |\n| --- | --- |\n| cell | 界+ |"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			node := ViewNode{
				Kind: KindMarkdown,
				Props: map[string]any{
					"markdown":      tc.text,
					"highlightTone": "no.such.tone",
				},
			}
			_, before, _ := drawTheme(node, th, "", 40, 5)
			node.Props["highlight"] = ""
			_, empty, _ := drawTheme(node, th, "", 40, 5)
			if empty.ANSI != before.ANSI {
				t.Fatal("empty highlight changed ANSI")
			}

			node.Props["highlight"] = "界+"
			_, highlighted, _ := drawTheme(node, th, "", 40, 5)
			if stripANSI(highlighted.ANSI) != stripANSI(before.ANSI) {
				t.Fatalf("highlight changed the text: %q", highlighted.ANSI)
			}
			if !strings.Contains(highlighted.ANSI, th.SGR("search.current")+"界+") {
				t.Fatalf("match did not use the fallback tone: %q", highlighted.ANSI)
			}
		})
	}
}

func TestMarkdownHighlightOverridesSpans(t *testing.T) {
	st := newStyler(DefaultDarkTheme())
	opts := mdRenderOpts{activeLink: 0, activeCheck: -1, highlight: "cde", highlightTone: "search.match"}
	lines := mdLinesWith(st, "é **a`bc`d**[e](url) f", 40, opts)
	base := st.tone("text")
	bold := mergeTone(base, st.tone("md.bold"))
	code := mergeTone(bold, st.tone("md.code"))
	want := st.paint("é ", base) + st.paint("a", bold) + st.paint("b", code) +
		st.t("search.match", "cde") + st.paint(" f", base)
	if len(lines) != 1 || lines[0] != want {
		t.Fatalf("got %q, want %q", lines, want)
	}

	opts.highlight = "aa"
	lines = mdLinesWith(st, "a`aa`aa", 40, opts)
	want = st.t("search.match", "aaaa") + st.t("text", "a")
	if len(lines) != 1 || lines[0] != want {
		t.Fatalf("overlapping candidates: got %q, want %q", lines, want)
	}
}

func TestMarkdownHighlightToneFallbackWithRowOverlay(t *testing.T) {
	st := newStyler(DefaultDarkTheme())
	st.rowOverlay = ToneStyle{Dim: true}
	opts := mdRenderOpts{activeLink: -1, activeCheck: -1, highlight: "match", highlightTone: "no.such.tone"}
	lines := mdLinesWith(st, "match", 10, opts)
	if want := st.t("search.current", "match"); len(lines) != 1 || lines[0] != want {
		t.Fatalf("got %q, want %q", lines, want)
	}
}

func TestMarkdownHighlightCodeSnippet(t *testing.T) {
	st := newStyler(DefaultDarkTheme())
	const input = "before\n\n```go\r\nxx α  \r\n  énd zz\r\nα  \r\n  énd\r\n```\r\n"
	opts := mdRenderOpts{activeLink: -1, activeCheck: -1, highlight: "α  \r\n  énd"}
	const width = 16
	lines := mdLinesWith(st, input, width, opts)
	fill := st.sgr(st.tone("md.code"))
	want := []string{
		st.t("text", "before"),
		"",
		padLine(st.t("md.code", " xx ")+st.t("search.current", "α  "), width, fill),
		padLine(st.t("md.code", " ")+st.t("search.current", "  énd")+st.t("md.code", " zz"), width, fill),
		padLine(st.t("md.code", " ")+st.t("search.current", "α  "), width, fill),
		padLine(st.t("md.code", " ")+st.t("search.current", "  énd"), width, fill),
	}
	if !slices.Equal(lines, want) {
		t.Fatalf("code highlight: got %q, want %q", lines, want)
	}
	if line, ok := MarkdownHighlightLine(input, opts.highlight, width, false); !ok || line != 2 {
		t.Fatalf("first code match = (%d, %v), want (2, true)", line, ok)
	}
	opts.highlight = "α\n  énd"
	if _, ok := MarkdownHighlightLine(input, opts.highlight, width, false); ok {
		t.Fatal("code match discarded trailing spaces")
	}
	opts.highlight = ""
	lines = mdLinesWith(st, input, width, opts)
	if want := padLine(st.t("md.code", " xx α"), width, fill); lines[2] != want {
		t.Fatalf("without highlight: got %q, want %q", lines[2], want)
	}
}

func TestMarkdownHighlightLineUsesRenderedRows(t *testing.T) {
	th := DefaultDarkTheme()
	for _, tc := range []struct {
		name, text, term string
		width            int
		outline          bool
		want             int
	}{
		{"wrapped", "1234567890 needle", "needle", 10, false, 1},
		{"partial wrap", "abc def", "c d", 3, false, 0},
		{"quote", "before\n\n> lead needle", "needle", 11, false, 3},
		{"outlined", "# Heading\nintro needle", "needle", 12, true, 3},
		{"multiline fallback", "first\n\n- second", " \n first \r\n second \n", 10, false, 0},
		{"table order", "| Left | Right |\n| --- | --- |\n| long filler needle | needle |", "needle", 14, false, 2},
		{"hidden column", "| a | needle |\n| --- | --- |", "needle", 1, false, -1},
		{"empty term", "needle", "", 10, false, -1},
	} {
		t.Run(tc.name, func(t *testing.T) {
			opts := mdRenderOpts{activeLink: -1, activeCheck: -1, outline: tc.outline, highlight: tc.term}
			lines := mdLinesWith(newStyler(th), tc.text, tc.width, opts)
			row := slices.IndexFunc(lines, func(line string) bool {
				return strings.Contains(line, th.SGR("search.current"))
			})
			if row != tc.want {
				t.Fatalf("first styled row = %d, want %d in %q", row, tc.want, lines)
			}
			if got, ok := MarkdownHighlightLine(tc.text, tc.term, tc.width, tc.outline); ok != (row >= 0) || ok && got != row {
				t.Fatalf("helper = (%d, %v), first styled row = %d", got, ok, row)
			}
		})
	}
}

func TestScrollToMarkdownHighlight(t *testing.T) {
	th := DefaultDarkTheme()
	const text = "abcde needle\n\n- after\n- after\n- after\n- after\n- after\n- after"
	for _, stateless := range []bool{false, true} {
		for _, tc := range []struct {
			name  string
			props map[string]any
			term  string
			want  int
		}{
			{"defaults", map[string]any{"scrollToHighlight": true}, "needle", 2},
			{"context", map[string]any{"scrollToHighlight": true, "highlightContextLines": 1}, "needle", 4},
			{"clamp to start", map[string]any{"scrollToHighlight": true, "highlightContextLines": 100}, "needle", 0},
			{"clamp to end", map[string]any{"scrollToHighlight": true, "highlightContextLines": -100}, "needle", -1},
			{"explicit", map[string]any{"scrollToHighlight": true, "offset": 0}, "needle", 0},
			{"tail", map[string]any{"scrollToHighlight": true, "followTail": true}, "needle", -1},
			{"opt-in", nil, "needle", 0},
			{"first child has no match", map[string]any{"scrollToHighlight": true}, "absent", 0},
		} {
			t.Run(tc.name, func(t *testing.T) {
				root := ViewNode{ID: "col", Kind: KindScroll, Gap: 1, Props: tc.props, Children: []ViewNode{
					{Kind: KindText, Box: layout.Constraints{FixedH: 3}, Props: map[string]any{"text": "lead"}},
					{Kind: KindMarkdown, Props: map[string]any{"markdown": text, "highlight": tc.term}},
					{Kind: KindMarkdown, Props: map[string]any{"markdown": "needle", "highlight": "needle"}},
				}}
				r := NewRenderer(0)
				r.StatelessScrollFollow = stateless
				frame, solved := r.Render(root, th, "", 12, 5)
				info := solved.Scrolls["col"]
				want := tc.want
				if want < 0 {
					want = max(0, info.ContentH-info.ViewH)
				}
				if info.Offset != want {
					t.Fatalf("stateless %v: got offset %d, want %d", stateless, info.Offset, want)
				}
				if tc.want > 0 && !strings.Contains(strings.Split(frame.ANSI, "\n")[5-want], th.SGR("search.current")+"needle") {
					t.Fatalf("stateless %v: expected highlighted text on row %d in %q", stateless, 5-want, frame.ANSI)
				}
			})
		}
	}
}
