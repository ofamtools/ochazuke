package markdown

import (
	"strings"

	"ofam.dev/ochazuke/query"
	"ofam.dev/ochazuke/traits"
)

// Filtering: Model implements traits.Filterable. A "/" line narrows the
// document to the lines that match, each under its heading (FilterLines),
// the way a markdown node of a page narrows, so a reader filters like every
// other content surface. Source then holds the narrowed text and FullSource
// the whole document; headings, links and code blocks are those of what is
// drawn. Clearing the line restores the document.

var _ traits.Filterable = (*Model)(nil)

// Filter narrows the document to the lines line matches under mode (the
// current mode when empty) and reports whether any line matches.
func (m *Model) Filter(line string, mode traits.MatchMode) bool {
	if mode != "" {
		m.MatchMode = mode
	}
	if !m.IsFiltered() {
		m.FullSource = m.Source
	}
	m.Query = line
	src, matched := m.FullSource, true
	if m.IsFiltered() {
		src, matched, m.FilterErr = FilterLines(m.FullSource, line, m.FilterMode())
		if !matched {
			src = "_No matches._"
		}
	} else {
		m.FilterErr, m.FullSource = "", ""
	}
	m.Source, m.Offset = src, 0
	m.Reparse()
	return matched
}

// FilterQuery returns the filter line.
func (m *Model) FilterQuery() string { return m.Query }

// FilterMode returns the match mode (substring when unset).
func (m *Model) FilterMode() traits.MatchMode {
	if m.MatchMode == "" {
		return traits.MatchSubstring
	}
	return m.MatchMode
}

// FilterError returns the line's compile error ("" when valid).
func (m *Model) FilterError() string { return m.FilterErr }

// IsFiltered reports whether a non-blank line narrows the document.
func (m *Model) IsFiltered() bool { return strings.TrimSpace(m.Query) != "" }

// Document returns the whole document: FullSource while a filter narrows
// Source, else Source.
func (m *Model) Document() string {
	if m.IsFiltered() {
		return m.FullSource
	}
	return m.Source
}

// FilterLines keeps the lines of md that line matches (through the row
// query every list shares, query.CompileRowQuery, over each line's text),
// each with the heading it sits under, and reports whether any matched and
// the line's compile error.
func FilterLines(md, line string, mode traits.MatchMode) (string, bool, string) {
	q := query.CompileRowQuery(line, mode, "", query.RowFieldDefs(line, nil, nil))
	keep := func(ln string) bool { return q.Match(traits.RowSubject{Texts: []string{ln}}) }
	var out []string
	lastHeading, headingEmitted, matched := "", false, false
	for _, ln := range strings.Split(strings.ReplaceAll(md, "\r\n", "\n"), "\n") {
		trimmed := strings.TrimSpace(ln)
		if strings.HasPrefix(trimmed, "#") {
			lastHeading, headingEmitted = ln, false
			if keep(ln) {
				out = append(out, ln)
				headingEmitted, matched = true, true
			}
			continue
		}
		if trimmed == "" || !keep(ln) {
			continue
		}
		if lastHeading != "" && !headingEmitted {
			out = append(out, lastHeading)
			headingEmitted = true
		}
		out = append(out, ln)
		matched = true
	}
	return strings.Join(out, "\n"), matched, q.Err()
}
