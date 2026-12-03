package modal

import (
	"maps"
	"slices"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/ui"
)

// Motion command IDs the content modal turns into focus movement.
const (
	cmdMotionDown     = "motion.down"
	cmdMotionUp       = "motion.up"
	cmdMotionHalfDown = "motion.half.down"
	cmdMotionHalfUp   = "motion.half.up"
	cmdMotionPageDown = "motion.page.down"
	cmdMotionPageUp   = "motion.page.up"
	cmdMotionTop      = "motion.top"
	cmdMotionBottom   = "motion.bottom"
)

// ContentSpec describes a ContentModal: the one modal container for any
// content. The content is a list of view nodes, either fixed (Children) or
// built per frame (Render); a page, a form, a table or a whole record view
// goes in as it is.
//
// Every node ID the content uses is local to the modal. The container
// prefixes them (see ContentModal.NodeID), and InitialFocus, RegionRoots and
// the focusID passed to Render and OnCommand are all local IDs.
type ContentSpec struct {
	ID    string // modal ID; "modal" when empty
	Scope string // overlay scope; ID when empty

	// Mode is the modal's key mode, ModeReader when empty. ModeFunc, when
	// set, is asked each time instead.
	Mode     string
	ModeFunc func() string

	// Title is the overlay title. TitleFunc, when set, is asked each frame
	// with the built overlay (prefixed content included) instead.
	Title     string
	TitleFunc func(page ui.ViewNode) string

	Tone      string
	WidthPct  int
	HeightPct int
	Badges    []ui.Badge
	Ref       *core.Ref
	// Facts are the overlay's own facts. The content's facts stay on the
	// content's nodes.
	Facts map[string]any

	// Children is the fixed content. Render, when set, builds the content
	// for each frame instead; it may be called with a zero size before the
	// first View.
	Children []ui.ViewNode
	Render   func(w, h int, focusID string) []ui.ViewNode

	// InitialFocus is the node focused first; the first focusable node when
	// empty or absent from the content.
	InitialFocus string
	// RegionRoots are the nodes that start a focus region (see
	// ui.Focusables).
	RegionRoots []string

	// OnCommand sees every command before the container does. A result
	// with Handled set is returned as it is; its FocusID, when set, moves
	// the modal's focus.
	OnCommand func(cmd core.Command, focusID string) Result
	// OnClose is called when the modal leaves the stack.
	OnClose func(CloseReason)
}

// ContentModal is a Modal that hosts any []ui.ViewNode. It owns what every
// modal needs and no content should repeat: the overlay frame, node ID
// prefixing, a focus that never leaves the modal, focus movement and close.
type ContentModal struct {
	spec  ContentSpec
	id    string
	scope string
	focus string // local ID of the focused node; "" when nothing is focusable
	w, h  int
	ready bool
}

// NewContent returns a ContentModal for spec.
func NewContent(spec ContentSpec) *ContentModal {
	id, scope, _ := resolveModalIdentity(spec.ID, spec.Scope, "", "modal", "", "")
	return &ContentModal{spec: spec, id: id, scope: scope, focus: spec.InitialFocus}
}

// ID returns the modal ID.
func (m *ContentModal) ID() string { return m.id }

// Scope returns the overlay's scope.
func (m *ContentModal) Scope() string { return m.scope }

// Mode returns the modal's key mode.
func (m *ContentModal) Mode() string {
	if m.spec.ModeFunc != nil {
		if mode := m.spec.ModeFunc(); mode != "" {
			return mode
		}
	}
	if m.spec.Mode != "" {
		return m.spec.Mode
	}
	return ModeReader
}

// OverlayID returns the ID of the modal's overlay node.
func (m *ContentModal) OverlayID() string { return "modal." + m.id }

// NodeID returns the ID a content node with the given local ID has in the
// modal's view.
func (m *ContentModal) NodeID(local string) string { return m.prefix() + local }

// LocalID returns the content's own ID for a node ID of the modal's view.
func (m *ContentModal) LocalID(id string) string { return strings.TrimPrefix(id, m.prefix()) }

func (m *ContentModal) prefix() string { return m.OverlayID() + "/" }

// FocusID returns the focused node's ID in the modal's view, or the
// overlay's own ID when the content has nothing focusable, so the context
// chain always starts inside the modal.
func (m *ContentModal) FocusID() string {
	if !m.ready {
		m.SettleFocus()
	}
	if m.focus == "" {
		return m.OverlayID()
	}
	return m.NodeID(m.focus)
}

// Focusables returns the content's focusable nodes with their IDs in the
// modal's view.
func (m *ContentModal) Focusables() []ui.FocusNode {
	return m.focusables(m.overlay(m.w, m.h))
}

// SettleFocus keeps the focus on a focusable node of the content: when the
// focused node is gone it moves to InitialFocus, else to the first focusable
// node. It reports whether the focus changed.
func (m *ContentModal) SettleFocus() bool {
	return m.settle(m.overlay(m.w, m.h))
}

// View returns the modal's overlay with the content inside it.
func (m *ContentModal) View(w, h int) ui.ViewNode {
	m.w, m.h = w, h
	ov := m.overlay(w, h)
	if m.settle(ov) && m.spec.Render != nil {
		ov = m.overlay(w, h)
	}
	if m.spec.TitleFunc != nil {
		ov.Title = m.spec.TitleFunc(ov)
	}
	return ov
}

// Handle offers cmd to OnCommand, then closes on CmdCancel and moves the
// focus among the content's focusable nodes on a focus or motion command.
func (m *ContentModal) Handle(cmd core.Command) Result {
	if m.spec.OnCommand != nil {
		if res := m.spec.OnCommand(cmd, m.focus); res.Handled {
			if res.FocusID != "" {
				m.focus = m.LocalID(res.FocusID)
				m.SettleFocus()
				res.FocusID = m.FocusID()
			}
			return res
		}
	}
	if cmd.ID == CmdCancel {
		return Result{Handled: true, Close: true, CloseReason: CloseCancel}
	}
	if !m.moveFocus(cmd) {
		return Result{}
	}
	return Result{Handled: true, FocusID: m.FocusID()}
}

// OnClose forwards reason to the spec's OnClose.
func (m *ContentModal) OnClose(reason CloseReason) {
	if m.spec.OnClose != nil {
		m.spec.OnClose(reason)
	}
}

// overlay builds the overlay around the prefixed content.
func (m *ContentModal) overlay(w, h int) ui.ViewNode {
	var kids []ui.ViewNode
	if m.spec.Render != nil {
		kids = slices.Clone(m.spec.Render(w, h, m.focus))
	} else {
		kids = slices.Clone(m.spec.Children)
	}
	prefix := m.prefix()
	for i := range kids {
		ui.PrefixNodeIDs(&kids[i], prefix)
	}
	ov := Frame{
		ID:        m.id,
		Scope:     m.scope,
		Title:     m.spec.Title,
		Tone:      m.spec.Tone,
		WidthPct:  m.spec.WidthPct,
		HeightPct: m.spec.HeightPct,
		Badges:    m.spec.Badges,
		Ref:       m.spec.Ref,
	}.Overlay(kids...)
	// The overlay carries only its own facts: each content node keeps its
	// facts on its own context frame.
	ov.Facts = maps.Clone(m.spec.Facts)
	return ov
}

func (m *ContentModal) focusables(ov ui.ViewNode) []ui.FocusNode {
	prefix := m.prefix()
	roots := make([]string, len(m.spec.RegionRoots))
	for i, id := range m.spec.RegionRoots {
		roots[i] = prefix + id
	}
	return ui.Focusables(ov, roots)
}

func (m *ContentModal) settle(ov ui.ViewNode) bool {
	m.ready = true
	nodes := m.focusables(ov)
	has := func(local string) bool {
		return local != "" && slices.ContainsFunc(nodes, func(n ui.FocusNode) bool { return n.ID == m.NodeID(local) })
	}
	next := ""
	switch {
	case has(m.focus):
		next = m.focus
	case has(m.spec.InitialFocus):
		next = m.spec.InitialFocus
	case len(nodes) > 0:
		next = m.LocalID(nodes[0].ID)
	}
	changed := next != m.focus
	m.focus = next
	return changed
}

// focusMove is how one command moves the focus: dir rows of span each,
// wrapping past the ends or stopping at them.
type focusMove struct {
	dir  int
	span focusSpan
	wrap bool
}

type focusSpan uint8

const (
	spanOne focusSpan = iota
	spanHalf
	spanPage
	spanAll
)

var focusMoves = map[string]focusMove{
	core.CmdFocusNext: {dir: 1, wrap: true},
	core.CmdFocusPrev: {dir: -1, wrap: true},
	cmdMotionDown:     {dir: 1},
	cmdMotionUp:       {dir: -1},
	cmdMotionHalfDown: {dir: 1, span: spanHalf},
	cmdMotionHalfUp:   {dir: -1, span: spanHalf},
	cmdMotionPageDown: {dir: 1, span: spanPage},
	cmdMotionPageUp:   {dir: -1, span: spanPage},
	cmdMotionTop:      {dir: -1, span: spanAll},
	cmdMotionBottom:   {dir: 1, span: spanAll},
}

// moveFocus applies a focus or motion command to the content's focusable
// nodes and reports whether cmd was one. focus.next and focus.prev wrap;
// motions stop at the ends. A half or full page is counted from the height
// of the last View.
func (m *ContentModal) moveFocus(cmd core.Command) bool {
	mv, ok := focusMoves[cmd.ID]
	if !ok {
		return false
	}
	nodes := m.Focusables()
	if len(nodes) == 0 {
		return true
	}
	step := max(cmd.Count, 1)
	switch mv.span {
	case spanHalf:
		step *= max(m.h/2, 1)
	case spanPage:
		step *= max(m.h, 1)
	case spanAll:
		step = len(nodes)
	}
	cur := slices.IndexFunc(nodes, func(n ui.FocusNode) bool { return n.ID == m.NodeID(m.focus) })
	last := len(nodes) - 1
	next := cur + mv.dir*step
	switch {
	case cur < 0 && mv.span != spanAll:
		// The focus is on no node: enter at the end the move starts from.
		next = 0
		if mv.dir < 0 {
			next = last
		}
	case mv.wrap:
		next = wrapIndex(next, len(nodes))
	}
	m.focus = m.LocalID(nodes[min(max(next, 0), last)].ID)
	return true
}

func wrapIndex(i, n int) int {
	return ((i % n) + n) % n
}
