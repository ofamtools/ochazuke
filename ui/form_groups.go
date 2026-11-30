package ui

import (
	"fmt"
	"strings"
)

// FormGroup is one group header of a grouped KindForm, listed in order in the
// "groups" prop. Fields is how many entries of the "fields" prop follow the
// header (0 when Folded); Count is the number of fields the group holds,
// shown after its name. A form without a "groups" prop draws flat.
type FormGroup struct {
	Name   string `json:"name"`
	Count  int    `json:"count"`
	Fields int    `json:"fields"`
	Folded bool   `json:"folded,omitempty"`
}

func formGroups(n *ViewNode) []FormGroup {
	g, _ := propDecode[[]FormGroup](n, "groups")
	return g
}

// formGroupLines is the number of lines group headers add: one per header and
// one blank line before every group except the first.
func formGroupLines(groups []FormGroup) int {
	if len(groups) == 0 {
		return 0
	}
	return 2*len(groups) - 1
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
	name := truncate(strings.TrimSpace(fieldText(g.Name)), max(0, w-4-strW(count)))
	return mark + " " + c.st.paint(glyph+" "+name, c.formGroupTone()) + c.st.t("muted", count)
}
