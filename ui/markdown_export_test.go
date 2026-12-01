package ui

import "testing"

func TestExportMarkdown(t *testing.T) {
	folded, open := false, true
	page := ViewNode{Kind: KindVStack, Title: "Action Log", Children: []ViewNode{
		{Kind: KindText, Props: map[string]any{"runs": []InlineRun{{Text: "pressed "}, {Text: "d d", Tone: ToneMdCode}, {Text: " in "}, {Kind: "link", Text: "docs", Href: "https://x.dev"}}}},
		{Kind: KindTree, Title: "Entries", Props: map[string]any{"nodes": []TreeNode{
			{Label: "`d d` task.delete", Expanded: &folded, Meta: []TreeMeta{{Text: "ok"}}, Children: []TreeNode{
				{Label: "Mode: normal"},
				{Label: "Context", Expanded: &open, Children: []TreeNode{{Label: "Tasks › t-1"}}},
			}},
			{Label: "leaf", Badge: "new"},
		}}},
		{Kind: KindPanel, Title: "Table", Children: []ViewNode{
			{Kind: KindTable, Props: map[string]any{"columns": []any{"key", map[string]any{"title": "n", "align": "right"}}, "rows": []any{[]any{"a|b", 2}}}},
			{Kind: KindMarkdown, Props: map[string]any{"markdown": "**as is**"}},
		}},
	}}
	want := "# Action Log\n\n" +
		"pressed `d d` in [docs](https://x.dev)\n\n" +
		"## Entries\n\n" +
		"<details><summary>`d d` task.delete · ok</summary>\n\n" +
		"- Mode: normal\n\n" +
		"<details open><summary>Context</summary>\n\n" +
		"- Tasks › t-1\n\n</details>\n\n</details>\n\n" +
		"- leaf · `new`\n\n" +
		"## Table\n\n" +
		"| key | n |\n|---|--:|\n| a\\|b | 2 |\n\n" +
		"**as is**\n"
	if got := ExportMarkdown(page); got != want {
		t.Errorf("got:\n%s\nwant:\n%s", got, want)
	}
}
