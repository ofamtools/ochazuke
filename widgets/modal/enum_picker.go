package modal

import (
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/form"
	"ofam.dev/ochazuke/widgets/picker"
)

// EnumUnsetItemID is the ID of the pinned "unset" row an EnumPicker offers
// for a field that is not required.
const EnumUnsetItemID = "enum.unset"

// EnumPicker returns a type-to-filter picker over req.Choices: it opens in
// its filter line (ModePickerFilter), focuses req.Current, offers a pinned
// "unset" row when the field is not required, and calls onPick with the
// chosen value ("" for unset). onPick's Result decides whether the picker
// closes (Close) or stays open.
func EnumPicker(id string, req form.EnumRequest, onPick func(value string) Result) *PickerModal {
	items := make([]picker.Item, len(req.Choices))
	for i, c := range req.Choices {
		items[i] = picker.Item{ID: c, Title: c, Keywords: []string{c}}
		if c == req.Current {
			items[i].Badges = []ui.Badge{{Text: "current", Tone: "accent"}}
		}
	}
	pm := picker.New(req.Field, items)
	pm.Scope = "enum.picker"
	pm.Facts = map[string]any{"enumField": req.Field, "enumCurrent": req.Current}
	if !req.Required {
		pm.Pinned = &picker.Item{ID: EnumUnsetItemID, Title: "— unset —"}
	}
	for i, it := range pm.Filtered() {
		if it.ID == req.Current && it.ID != EnumUnsetItemID {
			pm.SelectedIdx = i
		}
	}
	return NewPickerModal(pm, PickerOptions{
		ID:            id,
		Title:         req.Field,
		StartInFilter: true,
		WidthPct:      50,
		HeightPct:     60,
		OnConfirm: func(it picker.Item) Result {
			value := it.ID
			if value == EnumUnsetItemID {
				value = ""
			}
			if onPick == nil {
				return Result{Handled: true, Close: true, CloseReason: CloseSubmit}
			}
			return onPick(value)
		},
	})
}

// pickEnum answers a form's enum pick request with an EnumPicker pushed on
// top of the form. A pick sets the field, runs OnChange like any other
// change, and closes the picker.
func (m *FormModal) pickEnum(req form.EnumRequest) Result {
	return Result{Handled: true, Push: EnumPicker(m.id+".enum", req, func(value string) Result {
		m.fm.SetChoice(req.Field, req.ItemIndex, value)
		res := Result{Handled: true}
		if m.opts.OnChange != nil {
			res = m.opts.OnChange(m.fm, req.Field)
			res.Handled = true
		}
		res.Close, res.CloseReason, res.Push, res.Mode, res.FocusID = true, CloseSubmit, nil, "", ""
		return res
	})}
}

// handlePick answers a form's path, ref or enum pick request. ok is false
// when fr carries none.
func (m *FormModal) handlePick(fr form.FormResult) (Result, bool) {
	var res Result
	switch {
	case fr.PickPath != nil && m.opts.OnPickPath != nil:
		res = m.opts.OnPickPath(*fr.PickPath, currentFieldValue(m.fm, fr.PickPath.Field))
	case fr.PickRef != nil && m.opts.OnPickRef != nil:
		res = m.opts.OnPickRef(*fr.PickRef)
	case fr.PickEnum != nil:
		return m.pickEnum(*fr.PickEnum), true
	case fr.PickPath != nil, fr.PickRef != nil:
		return Result{Handled: true, Mode: m.Mode()}, true
	default:
		return Result{}, false
	}
	res.Handled = true
	return res, true
}
