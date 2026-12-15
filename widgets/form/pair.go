package form

import (
	"fmt"
	"strings"

	"ofam.dev/ochazuke/core"
)

// Pair-field and flat tab-index focus commands.
const (
	KindPair     FieldKind = "pair"
	CmdFocusNext           = "form.focus.next"
	CmdFocusPrev           = "form.focus.prev"
)

// FocusStop is one entry in the form's flat focusable-element list (tab-index
// order), indexed by the single integer FocusIndex().
type FocusStop struct {
	Index int
	Kind  string // "field", "item", "add", "submit", "group"
	Field string
	Item  int
	Col   int // 0 = primary/left input, 1 = value/right input on pair rows
	Label string
}

// FocusStops returns the flat, ordered array of every focusable element in the
// form in tab-index order (left-to-right across multi-input rows, then down to
// buttons and Submit).
func (m *Model) FocusStops() []FocusStop {
	rows := m.navRows()
	out := make([]FocusStop, len(rows))
	for i, r := range rows {
		stop := FocusStop{Index: i, Item: r.ItemIdx, Col: r.Col}
		switch r.Kind {
		case rowField:
			stop.Kind = "field"
			stop.Field = m.Specs[r.SpecIdx].Name
			stop.Label = stop.Field
		case rowItem:
			stop.Kind = "item"
			stop.Field = m.Specs[r.SpecIdx].Name
			stop.Label = fmt.Sprintf("%s[%d]", stop.Field, r.ItemIdx)
		case rowAdd:
			stop.Kind = "add"
			stop.Field = m.Specs[r.SpecIdx].Name
			stop.Label = "+ Add " + AddLabelFor(m.Specs[r.SpecIdx])
		case rowSubmit:
			stop.Kind = "submit"
			stop.Label = m.SubmitLabel
		case rowGroup:
			stop.Kind = "group"
			stop.Label = r.Group
		}
		out[i] = stop
	}
	return out
}

// FocusIndex returns the single integer index of the currently focused element
// inside FocusStops().
func (m *Model) FocusIndex() int {
	rows := m.navRows()
	if len(rows) == 0 {
		return 0
	}
	return max(0, min(m.ActiveIdx, len(rows)-1))
}

// stepFocus moves FocusIndex() forward (+1) or backward (-1) through the flat
// focusable-element array, wrapping cleanly around the ends. When called while
// editing a text input, it commits the current input and keeps editing active
// if the newly focused stop is also an editable input (e.g. Key -> Value), or
// exits editing if it lands on a button (e.g. "+ Add" or "Apply").
func (m *Model) stepFocus(dir int) {
	rows := m.navRows()
	if len(rows) == 0 {
		return
	}
	wasEditing := m.Editing
	m.finishEditing()
	next := (m.ActiveIdx + dir + len(rows)) % len(rows)
	m.move(next)
	if wasEditing && m.Editable() {
		m.Editing = true
		m.lineField = ""
		m.lineItem = -1
		m.lineCol = -1
		m.syncLine()
	}
}

func normalizePair(v any) core.Pair {
	switch t := v.(type) {
	case core.Pair:
		return t
	case *core.Pair:
		if t != nil {
			return *t
		}
	case map[string]any:
		k, _ := t["key"].(string)
		val, _ := t["value"].(string)
		return core.Pair{Key: k, Value: val}
	case string:
		k, val, ok := strings.Cut(t, "=")
		if ok {
			return core.Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(val)}
		}
		return core.Pair{Key: t}
	}
	return core.Pair{}
}

func normalizePairs(v any) []core.Pair {
	switch t := v.(type) {
	case nil:
		return []core.Pair{}
	case []core.Pair:
		cp := make([]core.Pair, len(t))
		copy(cp, t)
		return cp
	case []any:
		out := make([]core.Pair, len(t))
		for i, e := range t {
			out[i] = normalizePair(e)
		}
		return out
	case core.Pair:
		return []core.Pair{t}
	case map[string]any:
		if _, hasKey := t["key"]; hasKey {
			return []core.Pair{normalizePair(t)}
		}
	}
	return []core.Pair{}
}

func (m *Model) pairItems(name string) []core.Pair {
	if xs, ok := m.Values[name].([]core.Pair); ok {
		return xs
	}
	if raw, ok := m.Values[name]; ok {
		return normalizePairs(raw)
	}
	return nil
}

func (m *Model) pairValue(name string) core.Pair {
	if p, ok := m.Values[name].(core.Pair); ok {
		return p
	}
	if raw, ok := m.Values[name]; ok {
		return normalizePair(raw)
	}
	return core.Pair{}
}

func (m *Model) pairCellText(s core.ParamSpec, row navRow) string {
	var p core.Pair
	if row.Kind == rowItem {
		items := m.pairItems(s.Name)
		if row.ItemIdx < 0 || row.ItemIdx >= len(items) {
			return ""
		}
		p = items[row.ItemIdx]
	} else {
		p = m.pairValue(s.Name)
	}
	if row.Col == 1 {
		return p.Value
	}
	return p.Key
}

func (m *Model) setPairCellText(s core.ParamSpec, row navRow, val string) {
	if row.Kind == rowItem {
		items := m.pairItems(s.Name)
		if row.ItemIdx < 0 || row.ItemIdx >= len(items) {
			return
		}
		cp := make([]core.Pair, len(items))
		copy(cp, items)
		if row.Col == 1 {
			cp[row.ItemIdx].Value = val
		} else {
			cp[row.ItemIdx].Key = val
		}
		m.Values[s.Name] = cp
	} else {
		p := m.pairValue(s.Name)
		if row.Col == 1 {
			p.Value = val
		} else {
			p.Key = val
		}
		m.Values[s.Name] = p
	}
	m.touchWithAnchor(s.Name, row, true)
}

func (m *Model) addPairItem(row navRow) bool {
	s := m.spec(row.SpecIdx)
	m.finishEditing()
	items := m.pairItems(s.Name)
	next := make([]core.Pair, len(items)+1)
	copy(next, items)
	newIdx := len(items)
	next[newIdx] = core.Pair{}
	m.Values[s.Name] = next

	target := navRow{Kind: rowItem, SpecIdx: row.SpecIdx, ItemIdx: newIdx, Col: 0}
	m.touchWithAnchor(s.Name, target, true)
	m.lineField = ""
	m.lineItem = -1
	m.lineCol = -1
	m.line.Set("")
	m.Editing = true
	m.syncLine()
	return true
}

func (m *Model) removePairItem(row navRow) bool {
	s := m.spec(row.SpecIdx)
	items := m.pairItems(s.Name)
	if row.ItemIdx < 0 || row.ItemIdx >= len(items) {
		return false
	}
	next := make([]core.Pair, 0, len(items)-1)
	next = append(next, items[:row.ItemIdx]...)
	next = append(next, items[row.ItemIdx+1:]...)
	m.Values[s.Name] = next

	var target navRow
	if len(next) == 0 {
		target = navRow{Kind: rowAdd, SpecIdx: row.SpecIdx, ItemIdx: -1}
	} else {
		target = navRow{Kind: rowItem, SpecIdx: row.SpecIdx, ItemIdx: min(row.ItemIdx, len(next)-1), Col: 0}
	}
	m.Editing = false
	m.lineField = ""
	m.lineItem = -1
	m.lineCol = -1
	m.touchWithAnchor(s.Name, target, true)
	return true
}

func (m *Model) typedPair(s core.ParamSpec) (any, error) {
	if s.Repeatable {
		items := m.pairItems(s.Name)
		out := make([]core.Pair, 0, len(items))
		for _, item := range items {
			k := strings.TrimSpace(item.Key)
			v := strings.TrimSpace(item.Value)
			if k == "" && v == "" {
				continue
			}
			if k == "" {
				return nil, fmt.Errorf("property name is required")
			}
			out = append(out, core.Pair{Key: k, Value: v})
		}
		if len(out) == 0 {
			if s.Required {
				return nil, fmt.Errorf("required")
			}
			return nil, nil
		}
		return out, nil
	}
	p := m.pairValue(s.Name)
	k := strings.TrimSpace(p.Key)
	v := strings.TrimSpace(p.Value)
	if k == "" && v == "" {
		if s.Required {
			return nil, fmt.Errorf("required")
		}
		return nil, nil
	}
	if k == "" {
		return nil, fmt.Errorf("property name is required")
	}
	return core.Pair{Key: k, Value: v}, nil
}

func clonePairSlice(xs []core.Pair) []core.Pair {
	cp := make([]core.Pair, len(xs))
	copy(cp, xs)
	return cp
}

func (m *Model) focusFacts(facts map[string]any) {
	rows := m.navRows()
	facts["focusCount"] = len(rows)
	facts["focusIndex"] = m.FocusIndex()
	if row, ok := m.activeRow(); ok {
		facts["activeCol"] = row.Col
	}
}

func (m *Model) handlePreCommand(cmd core.Command) bool {
	return m.handleFocusCommand(cmd) || m.handleView(cmd)
}

func (m *Model) handleFocusCommand(cmd core.Command) bool {
	switch cmd.ID {
	case CmdFocusNext:
		m.stepFocus(1)
		return true
	case CmdFocusPrev:
		m.stepFocus(-1)
		return true
	}
	return false
}

func (m *Model) typedSpecial(s core.ParamSpec, k FieldKind) (any, error, bool) {
	switch k {
	case KindPair:
		v, err := m.typedPair(s)
		return v, err, true
	case KindBool:
		b, _ := m.Values[s.Name].(bool)
		return b, nil, true
	}
	return nil, nil, false
}
