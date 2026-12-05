package ui

import "strings"

// ExportMarkdown writes a ViewNode tree as Markdown, generically over node
// kinds, so any page can be read outside the terminal (a web view, a file):
//
//   - a node with a Title becomes a heading at its depth (# to ######), and
//     its children sit one level deeper;
//   - KindTree: a row with children becomes a <details> block whose
//     <summary> is the row label (open when the row is expanded, closed when
//     folded) and whose child rows are inside it (folded rows keep their children); a leaf
//     row is a list item. With the node prop exportBranches "headings" a
//     row with children becomes a heading one level deeper per tree depth
//     (# to ######, from the node's own depth) with its rows under it, so
//     a grouped tree reads as a document of sections;
//   - KindTable: a GFM table of its columns and rows;
//   - KindMarkdown: its Markdown as it is; KindText: its text, with inline
//     runs written as Markdown (code tones as backticks, links as [l](href));
//   - every other kind: its "text" prop, then its children.
func ExportMarkdown(n ViewNode) string {
	var b strings.Builder
	exportNode(&b, n, 1)
	out := strings.TrimSpace(b.String())
	if out == "" {
		return ""
	}
	return out + "\n"
}

func exportNode(b *strings.Builder, n ViewNode, depth int) {
	if n.Title != "" {
		exportBlock(b, strings.Repeat("#", min(depth, 6))+" "+n.Title)
		depth++
	}
	switch n.Kind {
	case KindTree:
		nodes, _ := propDecode[[]TreeNode](&n, "nodes")
		var tb strings.Builder
		if n.propString("exportBranches") == ExportBranchHeadings {
			exportTreeSections(&tb, nodes, depth)
		} else {
			exportTreeNodes(&tb, nodes)
		}
		exportBlock(b, tb.String())
	case KindTable:
		exportBlock(b, exportTable(&n))
	case KindMarkdown:
		exportBlock(b, n.propString("markdown"))
	case KindText:
		text := n.propString("text")
		if rawRuns, ok := n.prop("runs"); ok {
			if runs, ok := DecodeInlineRuns(rawRuns); ok {
				text = InlineRunsMarkdown(runs)
			}
		}
		exportBlock(b, text)
	default:
		exportBlock(b, n.propString("text"))
	}
	for _, c := range n.Children {
		exportNode(b, c, depth)
	}
}

func exportBlock(b *strings.Builder, s string) {
	if s = strings.TrimRight(s, "\n "); strings.TrimSpace(s) == "" {
		return
	}
	if b.Len() > 0 {
		b.WriteString("\n\n")
	}
	b.WriteString(s)
}

// exportTreeNodes writes rows at one level: leaves as list items, rows with
// children as <details> blocks holding their children.
func exportTreeNodes(b *strings.Builder, nodes []TreeNode) {
	for _, nd := range nodes {
		label := treeNodeMarkdown(nd)
		if len(nd.Children) == 0 {
			b.WriteString("- " + label + "\n")
			continue
		}
		open := ""
		if nd.Expanded == nil || *nd.Expanded {
			open = " open"
		}
		blankLine(b)
		b.WriteString("<details" + open + "><summary>" + label + "</summary>\n\n")
		exportTreeNodes(b, nd.Children)
		blankLine(b)
		b.WriteString("</details>\n\n")
	}
}

// Tree export forms: the "exportBranches" prop of a ui.KindTree node.
const (
	// ExportBranchDetails writes a row with children as a <details> block
	// (the default).
	ExportBranchDetails = "details"
	// ExportBranchHeadings writes a row with children as a heading at its
	// depth.
	ExportBranchHeadings = "headings"
)

// exportTreeSections writes rows at one level: leaves as list items, rows
// with children as headings at depth (capped at ######) with their rows
// below them, one level deeper.
func exportTreeSections(b *strings.Builder, nodes []TreeNode, depth int) {
	for _, nd := range nodes {
		label := treeNodeMarkdown(nd)
		if len(nd.Children) == 0 {
			b.WriteString("- " + label + "\n")
			continue
		}
		blankLine(b)
		b.WriteString(strings.Repeat("#", min(depth, 6)) + " " + label + "\n\n")
		exportTreeSections(b, nd.Children, depth+1)
		blankLine(b)
	}
}

// blankLine ends b with an empty line (HTML blocks need one around them).
func blankLine(b *strings.Builder) {
	s := b.String()
	switch {
	case s == "" || strings.HasSuffix(s, "\n\n"):
	case strings.HasSuffix(s, "\n"):
		b.WriteString("\n")
	default:
		b.WriteString("\n\n")
	}
}

func treeNodeMarkdown(nd TreeNode) string {
	label := nd.Label
	if len(nd.LabelRuns) > 0 {
		label = InlineRunsMarkdown(nd.LabelRuns)
	}
	parts := []string{strings.ReplaceAll(label, "\n", " ")}
	if nd.Icon != "" {
		parts[0] = nd.Icon + " " + parts[0]
	}
	if nd.Badge != "" {
		parts = append(parts, "`"+nd.Badge+"`")
	}
	for _, bd := range nd.Badges {
		parts = append(parts, "`"+bd.Text+"`")
	}
	for _, m := range nd.Meta {
		if m.Text != "" {
			parts = append(parts, m.Text)
		}
	}
	return strings.Join(parts, " · ")
}

func exportTable(n *ViewNode) string {
	cols := tableCols(n)
	if len(cols) == 0 {
		return ""
	}
	cell := func(s string) string {
		return strings.ReplaceAll(strings.ReplaceAll(s, "|", `\|`), "\n", " ")
	}
	var b strings.Builder
	sep := make([]string, len(cols))
	b.WriteString("|")
	for i, c := range cols {
		b.WriteString(" " + cell(c.title) + " |")
		sep[i] = "---"
		if c.right {
			sep[i] = "--:"
		}
	}
	b.WriteString("\n|" + strings.Join(sep, "|") + "|\n")
	for _, row := range toSlice(n.Props["rows"]) {
		pr := parseTableRow(row, cols)
		b.WriteString("|")
		for i := range cols {
			b.WriteString(" " + cell(sliceAt(pr.cells, i)) + " |")
		}
		b.WriteString("\n")
	}
	return b.String()
}

// InlineRunsMarkdown writes runs as inline Markdown: md.code tones as
// `code`, md.bold as **bold**, md.em as *em*, links as [label](href) (a Ref
// as kind:id), badges as `label`, and other runs as their text. It is the
// inverse of MarkdownInlineRuns for the runs that function makes.
func InlineRunsMarkdown(runs []InlineRun) string {
	var b strings.Builder
	for _, r := range runs {
		isLink := isActionableRun(r)
		text := inlineRunDisplay(r, isLink)
		if text == "" {
			continue
		}
		switch {
		case isLink && (r.Href != "" || r.Ref != nil):
			href := r.Href
			if href == "" {
				href = r.Ref.Kind + ":" + r.Ref.ID
			}
			b.WriteString("[" + text + "](" + href + ")")
		case strings.EqualFold(strings.TrimSpace(r.Kind), "badge"), r.Tone == ToneMdCode:
			b.WriteString("`" + text + "`")
		case r.Tone == ToneMdBold:
			b.WriteString("**" + text + "**")
		case r.Tone == ToneMdEm:
			b.WriteString("*" + text + "*")
		default:
			b.WriteString(text)
		}
	}
	return b.String()
}
