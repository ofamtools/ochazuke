package ui

import (
	"strings"

	"ofam.dev/ochazuke/core"
)

func formPairValue(raw any) core.Pair {
	switch t := raw.(type) {
	case core.Pair:
		return t
	case *core.Pair:
		if t != nil {
			return *t
		}
	case map[string]any:
		k, _ := t["key"].(string)
		v, _ := t["value"].(string)
		return core.Pair{Key: k, Value: v}
	case string:
		k, v, ok := strings.Cut(t, "=")
		if ok {
			return core.Pair{Key: strings.TrimSpace(k), Value: strings.TrimSpace(v)}
		}
		return core.Pair{Key: t}
	}
	return core.Pair{}
}

func formPairItems(f core.ParamSpec, values map[string]any) []core.Pair {
	raw, has := values[f.Name]
	if !has {
		raw = f.Default
	}
	switch t := raw.(type) {
	case nil:
		return nil
	case []core.Pair:
		return t
	case []any:
		out := make([]core.Pair, len(t))
		for i, e := range t {
			out[i] = formPairValue(e)
		}
		return out
	case core.Pair:
		return []core.Pair{t}
	}
	return nil
}

// formPairControl draws a two-column key/value row as two side-by-side text
// input boxes on one line, highlighting whichever column (0 = key, 1 = value)
// matches the form's single active focus index.
func (c *ctx) formPairControl(rn *rnode, vr formVisualRow, on bool, activeCol int, editing, showCursor bool, aw int, inlineErr string, cursor int) ([]string, int, int) {
	iw, tail := formTextInputWidth(aw, inlineErr)
	if iw <= 0 {
		return []string{c.st.t("error", tail)}, -1, 0
	}
	pair := formPairValue(vr.value)
	sep := c.st.t("muted", "  ")
	sepW := 2
	keyW := max(4, (iw-sepW)*2/5)
	valW := max(4, iw-sepW-keyW)
	if keyW+sepW+valW > iw {
		valW = max(1, iw-sepW-keyW)
	}

	keyOn := on && activeCol == 0
	valOn := on && activeCol == 1
	keyCursor := -1
	valCursor := -1
	if keyOn {
		keyCursor = cursor
	} else if valOn {
		valCursor = cursor
	}

	keyText, keyCX := c.drawSingleInputBox(rn, vr.field.Name+".key", pair.Key, "key", keyOn, editing, showCursor, keyW, keyCursor)
	valText, valCX := c.drawSingleInputBox(rn, vr.field.Name+".val", pair.Value, "value", valOn, editing, showCursor, valW, valCursor)

	cx := -1
	if keyOn && keyCX >= 0 {
		cx = keyCX
	} else if valOn && valCX >= 0 {
		cx = keyW + sepW + valCX
	}
	line := keyText + sep + valText
	if tail != "" {
		line += c.st.t("error", tail)
	}
	return []string{line}, cx, 0
}

func (c *ctx) drawSingleInputBox(rn *rnode, fieldID, val, placeholder string, on, editing, showCursor bool, iw, cursor int) (string, int) {
	if iw <= 0 {
		return "", -1
	}
	style := c.st.tone("input")
	if on {
		if editing {
			style = c.st.tone("input.edit")
		} else {
			style = c.st.tone("input.focus")
		}
	}
	room := max(1, iw-1)
	fill := c.st.sgr(style)
	rs := []rune(fieldText(val))
	var shown string
	cx := 1
	switch {
	case len(rs) == 0 && placeholder != "":
		shown = c.st.t("placeholder", " "+truncate(placeholder, room))
	case on && cursor >= 0:
		ci := clampInt(cursor, 0, len(rs))
		startRune := c.lineStart(rn, fieldID, rs, ci, room, 1)
		vis := truncate(string(rs[startRune:]), room)
		shown, cx = c.st.paint(" "+vis, style), 1+runesW(rs[startRune:ci])
	case on && showCursor:
		vis := tailFit(rs, room-1)
		shown, cx = c.st.paint(" "+vis, style), 1+strW(vis)
	default:
		shown = c.st.paint(" "+truncate(string(rs), room), style)
	}
	if !on || !showCursor {
		cx = -1
	}
	return padLine(shown, iw, fill), min(cx, iw-1)
}

func activeFieldIndexForStop(vrows []formVisualRow, active int) int {
	for _, vr := range vrows {
		if vr.containsStop(active) {
			return vr.fieldIdx
		}
	}
	return -1
}

func (vr formVisualRow) containsStop(active int) bool {
	return active >= vr.focusStart && active < vr.focusStart+max(1, vr.focusCount)
}

func (vr formVisualRow) fillRowStarts(rowStarts []int, line int) {
	for k := 0; k < max(1, vr.focusCount); k++ {
		rowStarts[vr.focusStart+k] = line
	}
}

func (c *ctx) formControlDispatch(rn *rnode, vr formVisualRow, lab formLabeling, on bool, active int, editing, showCursor, wrap bool, aw int, placeholder, inline string, fieldCursor int, fs formStyle) ([]string, int, int) {
	if vr.field.Type == core.ParamPair {
		return c.formPairControl(rn, vr, on, active-vr.focusStart, editing, showCursor, aw, inline, fieldCursor)
	}
	return c.formRowControl(rn, vr, lab, on, editing, showCursor, wrap, aw, placeholder, inline, fieldCursor, fs)
}
