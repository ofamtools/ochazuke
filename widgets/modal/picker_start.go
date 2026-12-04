package modal

import "path"

// Where a picker's keyboard focus starts when it opens: its list (normal
// mode, keys move the cursor) or its filter line (typing filters). The
// stack decides it for every picker pushed on it, whatever built the
// picker, from one global value and per-picker rules (SetPickerStart).
const (
	// PickerStartOwn keeps each picker's own start: the StartInFilter its
	// builder passed (the palette and the library's enum and ref pickers
	// ask for the filter line, most pickers for the list).
	PickerStartOwn = "normal"
	// PickerStartList starts every picker in its list.
	PickerStartList = "all-normal"
	// PickerStartFilter starts every picker in its filter line.
	PickerStartFilter = "filter"
)

// Per-picker start values of a PickerStartRule.
const (
	StartList   = "list"
	StartFilter = "filter"
)

// PickerStartRule is one per-picker start: the pickers whose modal ID
// matches Match (a path.Match glob, so "palette", "tags*" or "*") start in
// Start (StartList or StartFilter). A matching rule wins over the global
// value; the first matching rule applies.
type PickerStartRule struct {
	Match string `json:"match"`
	Start string `json:"start"`
}

// FilterStarter is implemented by the modals whose list has a filter line
// (pickers, the palette, the path picker): SetStartInFilter(true) puts the
// keyboard focus in the filter line, false in the list. The stack calls it
// as it pushes the modal, before it reads the modal's mode.
type FilterStarter interface {
	SetStartInFilter(on bool)
}

// SetPickerStart sets where every picker pushed from now on starts: global
// is PickerStartOwn ("" too), PickerStartList or PickerStartFilter, and a
// rule matching a picker's modal ID overrides it for that picker. Modals
// already open keep their focus.
func (st *Stack) SetPickerStart(global string, rules []PickerStartRule) {
	if st == nil {
		return
	}
	st.pickerStart, st.pickerStartRules = global, rules
}

// PickerStart resolves where the picker with modal ID id starts: StartList,
// StartFilter, or "" for its own start.
func (st *Stack) PickerStart(id string) string {
	if st == nil {
		return ""
	}
	for _, r := range st.pickerStartRules {
		if ok, _ := path.Match(r.Match, id); ok && (r.Start == StartList || r.Start == StartFilter) {
			return r.Start
		}
	}
	switch st.pickerStart {
	case PickerStartList:
		return StartList
	case PickerStartFilter:
		return StartFilter
	}
	return ""
}

func (st *Stack) applyPickerStart(m Modal) {
	fs, ok := m.(FilterStarter)
	if !ok {
		return
	}
	switch st.PickerStart(m.ID()) {
	case StartList:
		fs.SetStartInFilter(false)
	case StartFilter:
		fs.SetStartInFilter(true)
	}
}

// SetStartInFilter puts the picker's focus in its filter line (on) or its
// list (off).
func (m *PickerModal) SetStartInFilter(on bool) { m.pm.Filtering = on }

// SetStartInFilter puts the palette's focus in its command filter line (on)
// or its command list (off).
func (m *PaletteModal) SetStartInFilter(on bool) {
	if m.pal.Picker != nil {
		m.pal.Picker.Filtering = on
	}
}

// SetStartInFilter puts the path picker's focus in its filter line (on) or
// its entry list (off).
func (m *PathPickerModal) SetStartInFilter(on bool) {
	if m.pp != nil {
		m.pp.SetFiltering(on)
	}
}
