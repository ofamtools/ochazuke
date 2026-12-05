package modal

import (
	_ "embed"
	"encoding/json"
	"maps"
	"path"

	"ofam.dev/ochazuke/ui"
)

// Modal sizes are data: sizes.json holds one row per modal kind with its
// width and height as percents of the terminal, so a modal's size is a
// function of the terminal size, never of how much it holds. Each adapter
// takes its kind's row as its frame defaults; a host adds its own rows
// (per modal ID or per kind) and a fixed-size policy through
// Stack.SetSizes, and the stack applies them to every modal it draws.

//go:embed sizes.json
var sizesJSON []byte

// Modal kinds, the Kind of the rows in sizes.json (Kinded.ModalKind).
const (
	KindPicker      = "picker"
	KindPalette     = "palette"
	KindPathPicker  = "pathpicker"
	KindMarkdown    = "markdown"
	KindForm        = "form"
	KindContent     = "content"
	KindConfirm     = "confirm"
	KindCommandLine = "commandline"
)

// Sizing values of a SizeRule.
const (
	// SizingPolicy (the empty value) is HeightPct while the stack's
	// fixed-size policy is on, the content's height while it is off.
	SizingPolicy = ""
	// SizingFixed is always HeightPct.
	SizingFixed = "fixed"
	// SizingContent is always the content's height.
	SizingContent = "content"
)

// SizeRule sizes the modals it matches: those whose modal ID matches Match
// (a path.Match glob) or, when Match is empty, those of kind Kind. WidthPct
// and HeightPct are percents of the terminal; 0 leaves that dimension to
// the next rule. Sizing says when HeightPct applies (SizingPolicy,
// SizingFixed, SizingContent). Note documents the row.
type SizeRule struct {
	Match     string `json:"match,omitempty"`
	Kind      string `json:"kind,omitempty"`
	WidthPct  int    `json:"widthPct,omitempty"`
	HeightPct int    `json:"heightPct,omitempty"`
	Sizing    string `json:"sizing,omitempty"`
	// Placement, when set, places the matched modals (see
	// OverlaySpec.Placement).
	Placement string `json:"placement,omitempty"`
	Note      string `json:"note,omitempty"`
}

func (r SizeRule) matches(id, kind string) bool {
	if r.Match != "" {
		ok, _ := path.Match(r.Match, id)
		return ok
	}
	return r.Kind != "" && r.Kind == kind
}

// Kinded is implemented by modals that name their kind, the key of their
// row in the size table. Every adapter of this package does; a host's own
// modal may.
type Kinded interface {
	ModalKind() string
}

// DefaultSizes returns the package's size table (embedded sizes.json), one
// row per modal kind. The result is a fresh copy.
func DefaultSizes() []SizeRule {
	var rows []SizeRule
	if err := json.Unmarshal(sizesJSON, &rows); err != nil {
		panic("modal: embedded sizes.json: " + err.Error())
	}
	return rows
}

var defaultSizes = DefaultSizes()

func kindRule(kind string) SizeRule {
	for _, r := range defaultSizes {
		if r.Match == "" && r.Kind == kind {
			return r
		}
	}
	return SizeRule{}
}

// kindFrame is kind's row as frame defaults: its width, and its height when
// the row is SizingFixed. Adapters fill their zero sizes from it.
func kindFrame(kind string) Frame {
	r := kindRule(kind)
	f := Frame{WidthPct: r.WidthPct}
	if r.Sizing == SizingFixed {
		f.HeightPct = r.HeightPct
	}
	return f
}

func modalKind(m Modal) string {
	if k, ok := m.(Kinded); ok {
		return k.ModalKind()
	}
	return ""
}

// SetSizes sets the host's size rows and the fixed-size policy for every
// modal the stack draws. A row matching a modal (the first one, by modal ID
// or kind) overrides the modal's own size. With fixed on, a modal left
// without a height whose kind row is SizingPolicy gets that row's height,
// so filtering or scrolling it never resizes it; with fixed off it keeps
// its content height.
func (st *Stack) SetSizes(rules []SizeRule, fixed bool) {
	if st == nil {
		return
	}
	st.sizeRules, st.fixedSize = rules, fixed
}

// View returns m's overlay drawn at w x h with the stack's sizes applied,
// as Views draws it.
func (st *Stack) View(m Modal, w, h int) ui.ViewNode {
	if m == nil {
		return ui.ViewNode{}
	}
	return st.sized(m, m.View(w, h))
}

// hostRule is the first host row matching the modal with ID id of kind.
func (st *Stack) hostRule(id, kind string) (SizeRule, bool) {
	for _, r := range st.sizeRules {
		if r.matches(id, kind) {
			return r, true
		}
	}
	return SizeRule{}, false
}

// applyHostRule writes r's sizes into props (v's props) and returns the
// sizing in effect: r's when it sets one, else sizing.
func applyHostRule(r SizeRule, sizing string, props map[string]any, v *ui.ViewNode) string {
	if r.WidthPct > 0 {
		props["widthPct"] = r.WidthPct
	}
	if r.Placement != "" {
		props["placement"] = r.Placement
	}
	if r.Sizing != "" {
		sizing = r.Sizing
	}
	switch {
	case sizing == SizingContent:
		delete(props, "heightPct")
	case r.HeightPct > 0:
		props["heightPct"] = r.HeightPct
		v.Box.FixedH = 0
	}
	return sizing
}

// sized applies the host's size rows and the fixed-size policy to v, m's
// overlay.
func (st *Stack) sized(m Modal, v ui.ViewNode) ui.ViewNode {
	if st == nil {
		return v
	}
	id, kind := m.ID(), modalKind(m)
	def := kindRule(kind)
	props := maps.Clone(v.Props)
	if props == nil {
		props = map[string]any{}
	}
	sizing := def.Sizing
	if r, ok := st.hostRule(id, kind); ok {
		sizing = applyHostRule(r, sizing, props, &v)
	}
	if _, ok := props["heightPct"]; !ok && st.fixedSize && sizing == SizingPolicy && def.HeightPct > 0 {
		props["heightPct"] = def.HeightPct
		v.Box.FixedH = 0
	}
	if len(props) > 0 {
		v.Props = props
	}
	return v
}

// ModalKind is KindPicker (pickers, nested pickers, the ref and enum
// pickers).
func (m *PickerModal) ModalKind() string { return KindPicker }

// ModalKind is KindPalette.
func (m *PaletteModal) ModalKind() string { return KindPalette }

// ModalKind is KindPathPicker.
func (m *PathPickerModal) ModalKind() string { return KindPathPicker }

// ModalKind is KindMarkdown.
func (m *MarkdownModal) ModalKind() string { return KindMarkdown }

// ModalKind is KindForm.
func (m *FormModal) ModalKind() string { return KindForm }

// ModalKind is KindContent.
func (m *ContentModal) ModalKind() string { return KindContent }

// ModalKind is KindConfirm.
func (m *ConfirmModal) ModalKind() string { return KindConfirm }

// ModalKind is KindCommandLine.
func (m *CommandLineModal) ModalKind() string { return KindCommandLine }
