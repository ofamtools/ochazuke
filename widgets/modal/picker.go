package modal

import (
	"fmt"
	"slices"
	"strings"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/query"
	"ofam.dev/ochazuke/traits"
	"ofam.dev/ochazuke/ui"
	"ofam.dev/ochazuke/widgets/input"
	"ofam.dev/ochazuke/widgets/picker"
)

// PickerCreateItemID is the synthetic item ID used for the dynamic
// "+ Create new" row appended by PickerCreateHook.
const PickerCreateItemID = "__modal_create_new__"

// PickerCreateHook enables a dynamic "+ Create new" row whenever the picker's
// query is non-empty and does not exactly match any base item's title.
type PickerCreateHook struct {
	Kind     string                         // optional domain kind (keyword + fallback label)
	Label    string                         // display noun label, e.g. "Project"
	Subtitle string                         // optional row subtitle
	Item     func(query string) picker.Item // optional custom row builder
	OnCreate func(query string) Result      // invoked when the create row is confirmed
}

// PickerOptions configures a PickerModal.
type PickerOptions struct {
	ID            string
	Scope         string
	Mode          string
	FilterMode    string
	StartInFilter bool
	FocusID       string
	Title         string
	Tone          string
	WidthPct      int
	HeightPct     int
	PageSize      int
	Badges        func(pm *picker.Model) []ui.Badge
	Facts         func(pm *picker.Model) map[string]any
	Ref           *core.Ref
	Create        *PickerCreateHook
	Dismiss       *traits.DismissConfig
	OnCommand     func(pm *picker.Model, cmd core.Command) (Result, bool)
	OnConfirm     func(item picker.Item) Result
	OnCreate      func(query string) Result
	OnClose       func(reason CloseReason)
}

// PickerModal adapts picker.Model to the Modal interface.
type PickerModal struct {
	pm         *picker.Model
	opts       PickerOptions
	id         string
	scope      string
	normalMode string
	filterMode string
	focusID    string
	baseItems  []picker.Item
}

// NewPickerModal wraps pm in a PickerModal using opts.
func NewPickerModal(pm *picker.Model, opts PickerOptions) *PickerModal {
	if pm == nil {
		pm = picker.New(opts.Title, nil)
	}
	if opts.PageSize > 0 {
		pm.PageSize = opts.PageSize
	} else if pm.PageSize == 0 {
		pm.PageSize = picker.DefaultPageSize
	}
	pm.Filtering = opts.StartInFilter
	id, scope, focusID := resolveModalIdentity(opts.ID, opts.Scope, opts.FocusID, "picker", "", ".list")
	normalMode := opts.Mode
	if normalMode == "" {
		normalMode = ModePicker
	}
	filterMode := opts.FilterMode
	if filterMode == "" {
		filterMode = ModePickerFilter
	}
	m := &PickerModal{
		pm:         pm,
		opts:       opts,
		id:         id,
		scope:      scope,
		normalMode: normalMode,
		filterMode: filterMode,
		focusID:    focusID,
	}
	if opts.Create != nil {
		m.baseItems = slices.Clone(pm.Items)
		m.syncCreateItem()
	}
	return m
}

// Model returns the underlying picker model.
func (m *PickerModal) Model() *picker.Model { return m.pm }

// ID returns the modal identifier.
func (m *PickerModal) ID() string { return m.id }

// Mode returns the current modal input mode.
func (m *PickerModal) Mode() string {
	if m.pm != nil && m.pm.Filtering {
		return m.filterMode
	}
	return m.normalMode
}

// SetMode updates the modal's input mode.
func (m *PickerModal) SetMode(mode string) {
	if mode == "" {
		mode = ModePicker
	}
	if mode == m.filterMode {
		if m.pm != nil {
			m.pm.Filtering = true
		}
		return
	}
	if m.pm != nil {
		m.pm.Filtering = false
	}
	m.normalMode = mode
}

// Scope returns the modal overlay scope.
func (m *PickerModal) Scope() string { return m.scope }

// FocusID returns the focused ViewNode ID inside the picker modal.
func (m *PickerModal) FocusID() string { return m.focusID }

// SetItems replaces the base items and re-syncs any dynamic create row.
func (m *PickerModal) SetItems(items []picker.Item) {
	if m.opts.Create != nil {
		m.baseItems = slices.Clone(items)
		m.syncCreateItem()
		return
	}
	m.pm.SetItems(items)
}

// View renders the picker inside an Overlay.
func (m *PickerModal) View(w, h int) ui.ViewNode {
	fallbackTitle := m.pm.Crumbs()[0]
	if fallbackTitle == "" {
		fallbackTitle = m.id
	}
	var badges []ui.Badge
	if m.opts.Badges != nil {
		badges = m.opts.Badges(m.pm)
	}
	var facts map[string]any
	if m.opts.Facts != nil {
		facts = m.opts.Facts(m.pm)
	}
	frame := Frame{
		ID:        m.id,
		Scope:     m.scope,
		Title:     m.opts.Title,
		Tone:      m.opts.Tone,
		WidthPct:  m.opts.WidthPct,
		HeightPct: m.opts.HeightPct,
		Ref:       m.opts.Ref,
		Badges:    badges,
		Facts:     facts,
	}.WithDefaults(Frame{Title: fallbackTitle}).WithDefaults(kindFrame(KindPicker))
	return BuildOverlay(frame, nestedRootCrumb(m.pm.View(m.focusID), m.focusID, m.opts.Title, m.pm))
}

// insert types cmd's text into the query, or with toggle: true adds or
// removes it as a word (a common filter clause such as starStatus=starred).
func (m *PickerModal) insert(cmd core.Command) {
	if cmd.Args["toggle"] == true {
		m.pm.SetQuery(query.ToggleWord(m.pm.Query, cmd.Arg("text")))
		return
	}
	m.pm.AppendQuery(cmd.Arg("text"))
}

// Handle dispatches a command to the picker modal.
func (m *PickerModal) Handle(cmd core.Command) Result {
	if m.opts.OnCommand != nil {
		if res, ok := m.opts.OnCommand(m.pm, cmd); ok {
			return res
		}
	}
	if m.opts.Dismiss != nil && (cmd.ID == CmdCancel || cmd.ID == CmdPickerFilterStop) {
		facts := map[string]any{
			"filtering":  m.pm.Filtering,
			"queryEmpty": m.pm.Query == "",
			"hasFilter":  m.pm.Query != "",
		}
		resolved, ok := traits.ResolveDismiss(facts, *m.opts.Dismiss, traits.DismissVerbs{
			StopFilter: CmdPickerFilterStop,
			ClearQuery: CmdPickerFilterClear,
			Close:      CmdCancel,
		})
		if !ok {
			return Result{Handled: true, Mode: m.Mode()}
		}
		cmd.ID = resolved
	}
	switch cmd.ID {
	case CmdCancel:
		return Result{Handled: true, Close: true, CloseReason: CloseCancel}
	case CmdPickerFilterStart:
		m.pm.Filtering = true
		return Result{Handled: true, Mode: m.Mode()}
	case CmdPickerFilterStop:
		m.pm.Filtering = false
		return Result{Handled: true, Mode: m.Mode()}
	case CmdPickerFilterClear:
		m.pm.SetQuery("")
		m.syncCreateItem()
		m.pm.Filtering = false
		return Result{Handled: true, Mode: m.Mode()}
	case CmdPickerInsert, input.CmdInsert:
		m.insert(cmd)
		m.syncCreateItem()
		return Result{Handled: true, Mode: m.Mode()}
	case CmdPickerBackspace, input.CmdBackspace:
		m.pm.BackspaceQuery()
		m.syncCreateItem()
		return Result{Handled: true, Mode: m.Mode()}
	}

	picked, handled := m.pm.HandleCommand(cmd)
	if !handled {
		return Result{}
	}
	if picked == nil {
		if input.IsReadlineCommand(cmd.ID) {
			m.syncCreateItem()
		}
		return Result{Handled: true, Mode: m.Mode()}
	}
	if picked.ID == PickerCreateItemID {
		q := strings.TrimSpace(m.pm.Query)
		if s, ok := picked.Data.(string); ok && s != "" {
			q = s
		}
		switch {
		case m.opts.OnCreate != nil:
			res := m.opts.OnCreate(q)
			res.Handled = true
			if !res.Close && res.Push == nil && res.Mode == "" {
				res.Mode = m.Mode()
			}
			return res
		case m.opts.Create != nil && m.opts.Create.OnCreate != nil:
			res := m.opts.Create.OnCreate(q)
			res.Handled = true
			if !res.Close && res.Push == nil && res.Mode == "" {
				res.Mode = m.Mode()
			}
			return res
		default:
			return Result{Handled: true, Close: true, CloseReason: CloseSubmit}
		}
	}
	if m.opts.OnConfirm != nil {
		res := m.opts.OnConfirm(*picked)
		res.Handled = true
		if !res.Close && res.Push == nil && res.Mode == "" {
			res.Mode = m.Mode()
		}
		return res
	}
	return Result{Handled: true, Close: true, CloseReason: CloseSubmit}
}

// nestedRootCrumb names the root crumb of a nested picker's trail after
// the modal's title (the frame shows title; the levels drilled into are the
// picker node's trail, drawn by the renderer).
func nestedRootCrumb(view ui.ViewNode, id, title string, pm *picker.Model) ui.ViewNode {
	if title == "" || pm.Trail != nil || pm.Depth() == 0 {
		return view
	}
	if n := view.ByID(id); n != nil {
		if trail := n.TrailCrumbs(); len(trail) > 0 {
			trail[0].Label = title
			n.SetTrail(trail)
		}
	}
	return view
}

// OnClose notifies the configured close hook.
func (m *PickerModal) OnClose(reason CloseReason) {
	if m.opts.OnClose != nil {
		m.opts.OnClose(reason)
	}
}

func (m *PickerModal) syncCreateItem() {
	if !m.createActive() {
		return
	}
	hook := m.opts.Create
	q := strings.TrimSpace(m.pm.Query)
	items := slices.Clone(m.baseItems)
	if q != "" && !hasExactTitle(m.baseItems, q) {
		var row picker.Item
		if hook.Item != nil {
			row = hook.Item(q)
			if row.ID == "" {
				row.ID = PickerCreateItemID
			}
		} else {
			label := hook.Label
			if label == "" {
				label = hook.Kind
			}
			title := fmt.Sprintf("+ Create new: %q", q)
			sub := hook.Subtitle
			if label != "" {
				title = fmt.Sprintf("+ Create new %s: %q", label, q)
				if sub == "" {
					sub = "create " + strings.ToLower(label) + " and select it"
				}
			} else if sub == "" {
				sub = "create and select it"
			}
			keywords := []string{q, "create", "new"}
			if label != "" {
				keywords = append(keywords, label)
			}
			if hook.Kind != "" && hook.Kind != label {
				keywords = append(keywords, hook.Kind)
			}
			row = picker.Item{
				ID:       PickerCreateItemID,
				Title:    title,
				Subtitle: sub,
				Badges:   []ui.Badge{{Text: "new", Tone: "accent"}},
				Keywords: keywords,
				Data:     q,
			}
		}
		items = append(items, row)
	}
	m.pm.SetItems(items)
}

// createActive reports whether the create row applies: a Create hook is
// set and a nested picker is at its root level (the row belongs to the
// root's items).
func (m *PickerModal) createActive() bool {
	return m.opts.Create != nil && m.pm != nil && m.pm.Depth() == 0
}

func hasExactTitle(items []picker.Item, q string) bool {
	for _, it := range items {
		if strings.EqualFold(strings.TrimSpace(it.Title), q) {
			return true
		}
	}
	return false
}
