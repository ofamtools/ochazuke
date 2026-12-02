package tree

import (
	"slices"

	"ofam.dev/ochazuke/core"
	"ofam.dev/ochazuke/traits"
)

// narrowingFolds holds the explicit folds of a single filtered view. A new
// query starts empty, so it reveals its matches without changing Model.Folded.
type narrowingFolds struct {
	signature narrowingSignature
	collapsed map[string]bool
}

type narrowingSignature struct {
	query     string
	mode      traits.MatchMode
	rowFilter traits.RowFilterSignature
	spec      uint64
}

func (m *Model) narrowingSignature() narrowingSignature {
	sig := narrowingSignature{rowFilter: m.RowFilter.Signature()}
	if m.IsFiltered() {
		sig.query, sig.mode = m.Query, m.FilterMode()
	}
	if m.Spec.HasFilter() {
		sig.spec = m.specFilterSignature()
	}
	return sig
}

// The filter's text, expression and field matching rules form its identity.
// Sort and group keys affect layout independently of the filtering query.
func (m *Model) specFilterSignature() uint64 {
	h := newTreeHasher()
	hasText := m.Spec.HasText()
	h.writeBool(hasText)
	if hasText {
		h.writeString(m.Spec.Text.Query)
		h.writeString(string(m.Spec.Text.Mode))
		h.writeString(m.Spec.Text.Field)
	}
	h.writeInt(len(m.Spec.Tokens))
	for _, tok := range m.Spec.Tokens {
		h.writeString(string(tok.Kind))
		h.writeString(tok.Field)
		h.writeString(tok.Op)
		h.writeBool(tok.All)
		h.writeBool(tok.Invert)
		h.writeInt(len(tok.Values))
		for _, value := range tok.Values {
			h.writeString(value)
		}
	}
	h.writeInt(len(m.QueryFields))
	for _, field := range m.QueryFields {
		h.writeString(field.Name)
		h.writeString(field.Type)
		h.writeBool(field.MatchesBySubstring())
	}
	return h.sum64()
}

func (m *Model) activeFolded() map[string]bool {
	if !m.narrowed() {
		return m.Folded
	}
	if len(m.narrowFolds.collapsed) > 0 && m.narrowFolds.signature == m.narrowingSignature() {
		return m.narrowFolds.collapsed
	}
	return nil
}

// Clamp commits filter transitions. Projections can also read a newly
// assigned filter before Clamp, using an empty overlay for a different key.
func (m *Model) resetNarrowFolds() {
	if len(m.narrowFolds.collapsed) == 0 {
		return
	}
	if !m.narrowed() || m.narrowFolds.signature != m.narrowingSignature() {
		m.narrowFolds = narrowingFolds{}
	}
}

func (m *Model) setActiveFolded(folds map[string]bool) {
	if m.narrowed() {
		m.narrowFolds = narrowingFolds{signature: m.narrowingSignature(), collapsed: folds}
	} else {
		m.narrowFolds = narrowingFolds{}
		m.Folded = folds
	}
}

func (m *Model) unfoldIDs(ids ...string) {
	folds := m.activeFolded()
	for _, id := range ids {
		delete(folds, id)
	}
}

func (m *Model) keepHoistOpen() {
	if id := m.HoistID(); id != "" {
		m.unfoldIDs(id)
	}
}

func (m *Model) pruneNarrowFolds(allIDs []string) {
	m.resetNarrowFolds()
	if len(m.narrowFolds.collapsed) == 0 {
		return
	}
	ids := allIDs
	if len(m.Spec.Group) > 0 {
		ids = append(ids, collectNodeIDs(m.filteredRoots(), true)...)
	}
	m.narrowFolds.collapsed = traits.FoldPrune(traits.FoldState{Collapsed: m.narrowFolds.collapsed}, ids).Collapsed
}

// foldRoots includes virtual groups and only matching branches while narrowed.
// The unfiltered tree keeps canonical branch folds across group layouts.
func (m *Model) foldRoots() []Node {
	if m.narrowed() {
		return m.filteredRoots()
	}
	return m.activeRoots()
}

func (m *Model) foldAllTargets(roots []Node) []string {
	ids := collectNodeIDs(roots, true)
	if !m.narrowed() {
		ids = append(ids, m.projectedGroupIDs(m.filteredRoots)...)
	}
	if hoistID := m.HoistID(); hoistID != "" {
		ids = slices.DeleteFunc(ids, func(id string) bool { return id == hoistID })
	}
	return ids
}

func foldTarget(row VisibleRow) traits.FoldTarget {
	return traits.FoldTarget{ID: row.ID, ParentID: row.ParentID, HasChildren: row.HasChildren}
}

func (m *Model) applyFold(cmdID string) bool {
	hoistID := m.HoistID()
	var target traits.FoldTarget
	if row, ok := m.Focused(); ok && !row.Draft {
		target = foldTarget(row)
	}
	if hoistID != "" && target.ID == hoistID && (cmdID == traits.FoldCmdToggle || cmdID == traits.FoldCmdClose) {
		return false
	}
	var roots []Node
	var all []string
	if cmdID == traits.FoldCmdCloseAll {
		roots = m.foldRoots()
		all = m.foldAllTargets(roots)
	}
	next, focusID, changed, _ := traits.FoldHandle(
		traits.FoldState{Collapsed: m.activeFolded()},
		traits.FoldConfig{LeafFoldsParent: hoistID == "" || target.ParentID != hoistID},
		target, all, core.Command{ID: cmdID},
	)
	m.setActiveFolded(next.Collapsed)
	m.keepHoistOpen()
	m.focusAfterFold(focusID, cmdID, roots)
	if changed || cmdID == traits.FoldCmdCloseAll || cmdID == traits.FoldCmdOpenAll {
		m.Clamp()
	}
	return changed
}

func (m *Model) focusAfterFold(focusID, cmdID string, roots []Node) {
	if focusID != "" {
		m.SelectedID = focusID
		return
	}
	if cmdID == traits.FoldCmdCloseAll {
		if path := pathIn(roots, m.SelectedID); len(path) > 0 {
			if path[0] == m.HoistID() && len(path) > 1 {
				m.SelectedID = path[1]
			} else {
				m.SelectedID = path[0]
			}
		}
	}
}

func (m *Model) nodeFolded(nd Node, folds map[string]bool, draftUnder bool, parentID string) bool {
	return len(nd.Children) > 0 && folds[nd.ID] && !draftUnder &&
		(parentID != "" || !m.Hoisted() || nd.ID != m.HoistID())
}

// projectedFolded keeps only collapsed branches in the narrowed projection, including
// folded descendants behind other folds. Draft and hoist roots stay open.
func (m *Model) projectedFolded(roots []Node, folds map[string]bool) map[string]bool {
	if len(folds) == 0 || !m.narrowed() {
		return nil
	}
	out := make(map[string]bool, len(folds))
	var visit func([]Node, string)
	visit = func(nodes []Node, parentID string) {
		for _, nd := range nodes {
			draftUnder := m.hasAddDraft() && m.edit.ParentID == nd.ID
			if m.nodeFolded(nd, folds, draftUnder, parentID) {
				out[nd.ID] = true
			}
			visit(nd.Children, nd.ID)
		}
	}
	visit(roots, "")
	return out
}

func (m *Model) foldFacts(cache *treeViewCache, row VisibleRow) map[string]any {
	folds := m.Folded
	if m.narrowed() {
		folds = cache.projectedFolded
	}
	facts := traits.FoldFacts(traits.FoldState{Collapsed: folds}, foldTarget(row))
	facts["folded"] = row.Folded
	return facts
}
