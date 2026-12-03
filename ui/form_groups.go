package ui

import (
	"fmt"
	"strings"

	"ofam.dev/ochazuke/core"
)

// FormGroup is one group header of a grouped KindForm, listed in drawing
// order in the "groups" prop. Fields is how many entries of the "fields" prop
// follow the header directly (0 when Folded, and 0 for a header whose fields
// all sit in child groups); Count is the number of fields the group holds,
// descendants included, shown after its name. Level is the header's nesting
// depth (0 at the top): the header and the fields under it are indented two
// columns per level, and only a level-0 header gets a blank line before it.
// A form without a "groups" prop draws flat.
type FormGroup struct {
	Name   string `json:"name"`
	Level  int    `json:"level,omitempty"`
	Count  int    `json:"count"`
	Fields int    `json:"fields"`
	Folded bool   `json:"folded,omitempty"`
}

func formGroups(n *ViewNode) []FormGroup {
	g, _ := propDecode[[]FormGroup](n, "groups")
	return g
}

// formGroupLines is the number of lines group headers add: one per header and
// one blank line before every top-level group except the first.
func formGroupLines(groups []FormGroup) int {
	if len(groups) == 0 {
		return 0
	}
	n := len(groups) - 1
	for _, g := range groups {
		if g.Level == 0 {
			n++
		}
	}
	return n
}

// formGroupIndent is the indent of a header at level and of its fields.
func formGroupIndent(level int) string { return strings.Repeat("  ", max(0, level)) }

// formLabels returns the "labels" prop: a drawn label per field name.
func formLabels(n *ViewNode) map[string]string {
	l, _ := propDecode[map[string]string](n, "labels")
	return l
}

// formFieldLabel is the drawn label of f: its "labels" entry, else its name.
func formFieldLabel(f core.ParamSpec, labels map[string]string) string {
	if l := labels[f.Name]; l != "" {
		return fieldText(l)
	}
	return fieldText(f.Name)
}

// formGroupTone is the header style: theme token "form.group", else
// "table.group", else bold accent.
func (c *ctx) formGroupTone() ToneStyle {
	if c.st != nil {
		for _, name := range []string{"form.group", "table.group"} {
			if _, ok := c.st.th.Tones[name]; ok {
				return c.st.tone(name)
			}
		}
	}
	return mergeTone(c.st.tone("accent"), ToneStyle{Bold: true})
}

// appendFormGroup appends header g to out, after a blank line when g is a
// top-level header below other lines, and returns out and the header's line.
func (c *ctx) appendFormGroup(out []string, g *FormGroup, on bool, w int) ([]string, int) {
	if g.Level == 0 && len(out) > 0 {
		out = append(out, "")
	}
	return append(out, c.formGroupLine(g, on, w)), len(out)
}

// formGroupLine draws a group header: the focus mark, the fold glyph, the
// group name and its field count.
func (c *ctx) formGroupLine(g *FormGroup, on bool, w int) string {
	mark := " "
	if on {
		mark = c.st.t("accent", "▸")
	}
	glyph := "▾"
	if g.Folded {
		glyph = "▸"
	}
	count := fmt.Sprintf(" (%d)", g.Count)
	indent := formGroupIndent(g.Level)
	name := truncate(strings.TrimSpace(fieldText(g.Name)), max(0, w-4-strW(indent)-strW(count)))
	return mark + " " + indent + c.st.paint(glyph+" "+name, c.formGroupTone()) + c.st.t("muted", count)
}
