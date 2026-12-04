package picker

// QuerySource makes the host the one that matches the query: the picker
// shows Items as the host gives them, unfiltered by Query (RowFilter still
// applies), and calls Changed with the query and the match mode each time
// either changes, however the query was edited (typing, any text-entry
// command, SetQuery, clear) or the mode cycled. The host runs its own search
// and hands the rows back with SetItems (at once, or later from a background
// run). Err is the host's message about the current query (a parse or regex
// problem); it shows where an invalid regex does (FilterErr), and the rows
// stay as the host gave them.
//
// A nil Source is the built-in matcher.
type QuerySource struct {
	Changed func(query string, mode MatchMode)
	Err     string

	heard     bool
	heardText string
	heardMode MatchMode
}

// SetQueryErr sets the host's message about the current query.
func (m *Model) SetQueryErr(msg string) {
	if m.Source == nil {
		return
	}
	m.Source.Err = msg
	m.FilterErr = msg
}

// sourceMatch is match for a host-matched picker.
func (m *Model) sourceMatch() ([]Item, string) {
	return m.rowFiltered(), m.Source.Err
}

// notifySource tells the host the query or mode changed, once per change.
func (m *Model) notifySource() {
	src := m.Source
	if src == nil || src.Changed == nil {
		return
	}
	mode := m.mode()
	if src.heard && src.heardText == m.Query && src.heardMode == mode {
		return
	}
	src.heard, src.heardText, src.heardMode = true, m.Query, mode
	src.Changed(m.Query, mode)
}
