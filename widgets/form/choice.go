package form

// EnumRequest asks the host to open a filterable picker over an enum field's
// choices (form.pick on an enum field). The host, or modal.FormModal by
// default, calls SetChoice with the picked value.
type EnumRequest struct {
	Field      string
	Choices    []string
	Current    string
	Required   bool
	Repeatable bool
	ItemIndex  int // the repeatable item being edited, or -1
}

// pickRequest answers form.pick for the active field: a path, ref or enum
// picker request, or nothing for other kinds.
func (m *Model) pickRequest() FormResult {
	row, ok := m.activeRow()
	if !ok || row.Kind == rowSubmit || row.SpecIdx < 0 || row.SpecIdx >= len(m.Specs) {
		return FormResult{}
	}
	s := m.spec(row.SpecIdx)
	switch KindFor(s) {
	case KindPath:
		return FormResult{PickPath: &PathRequest{Field: s.Name, Repeatable: s.Repeatable}}
	case KindRef:
		return FormResult{PickRef: &RefRequest{Field: s.Name, RefKinds: s.RefKinds, SourceQuery: s.SourceQuery, Repeatable: s.Repeatable}}
	case KindEnum:
		return FormResult{PickEnum: &EnumRequest{
			Field:      s.Name,
			Choices:    append([]string(nil), s.Enum...),
			Current:    m.rowText(s, row),
			Required:   s.Required,
			Repeatable: s.Repeatable,
			ItemIndex:  row.ItemIdx,
		}}
	}
	return FormResult{}
}

// SetChoice sets field to value: the whole field, or item itemIdx of a
// repeatable field (itemIdx < 0 on a repeatable field appends a new item).
// It reports whether the field exists.
func (m *Model) SetChoice(field string, itemIdx int, value string) bool {
	for i := range m.Specs {
		s := m.spec(i)
		if s.Name != field {
			continue
		}
		if !s.Repeatable {
			return m.SetValue(field, value)
		}
		if itemIdx < 0 {
			items := append(append([]string(nil), m.repeatableItems(field)...), value)
			return m.SetValue(field, items)
		}
		row := navRow{Kind: rowItem, SpecIdx: i, ItemIdx: itemIdx}
		m.setActiveLineValue(s, row, value)
		return true
	}
	return false
}
