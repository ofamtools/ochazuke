package ui

import (
	"reflect"
	"strings"
	"testing"
)

func TestMarkdownInlineRuns(t *testing.T) {
	for _, tc := range []struct {
		in   string
		want []InlineRun
	}{
		{"plain snake_case_name", []InlineRun{{Text: "plain snake_case_name"}}},
		{"a **b** c", []InlineRun{{Text: "a "}, {Text: "b", Tone: ToneMdBold}, {Text: " c"}}},
		{"*em* and _em_", []InlineRun{{Text: "em", Tone: ToneMdEm}, {Text: " and "}, {Text: "em", Tone: ToneMdEm}}},
		{"run `go test`", []InlineRun{{Text: "run "}, {Text: "go test", Tone: ToneMdCode}}},
		{"see [docs](https://x.dev)", []InlineRun{{Text: "see "}, {Kind: "link", Text: "docs", Tone: ToneLink, Href: "https://x.dev"}}},
		{"**bold *em***", []InlineRun{{Text: "bold ", Tone: ToneMdBold}, {Text: "em", Tone: ToneMdEm}}},
		{"a * b * c and **open", []InlineRun{{Text: "a * b * c and **open"}}},
	} {
		if got := MarkdownInlineRuns(tc.in); !reflect.DeepEqual(got, tc.want) {
			t.Errorf("%q:\n got %+v\nwant %+v", tc.in, got, tc.want)
		}
	}
}

func TestTreeMarkdownLabels(t *testing.T) {
	th := DefaultDarkTheme()
	nodes := []TreeNode{
		{Label: "**bold** and [link](https://x.dev)"},
		{Label: "**raw edit**", Editing: true, EditValue: "**raw edit**"},
		{Label: "*cursor*"},
		{Label: "**done**x", Tone: "row.dim"},
	}
	root := ViewNode{Kind: KindTree, ID: "tr", Focusable: true, Props: map[string]any{
		"nodes": nodes, "selected": 2, "labelFormat": LabelFormatMarkdown, "labelFormatCursor": LabelCursorRaw, "activeLink": 0,
	}}
	rows, f, _ := drawTheme(root, th, "tr", 40, 5)
	want := []string{"· bold and link", "· **raw edit**", "· *cursor*", "· donex"}
	for i, w := range want {
		if rows[i] != w {
			t.Errorf("row %d = %q, want %q", i, rows[i], w)
		}
	}
	done := strings.Split(f.ANSI, "\n")[3]
	if strings.Contains(done, sgrFg(th, "text")) || !strings.Contains(done, sgrFg(th, "muted")) {
		t.Errorf("bold text in a dimmed row left the row's colour: %q", done)
	}
	if links := NodeLinks(&root, 0); len(links) != 1 || links[0].Href != "https://x.dev" {
		t.Errorf("markdown row links = %+v", links)
	}
	root.Props["labelFormat"] = LabelFormatPlain
	if rows, _, _ := drawTheme(root, th, "tr", 40, 5); rows[0] != "· **bold** and [link](https://x.dev)" {
		t.Errorf("plain row = %q", rows[0])
	}
}
