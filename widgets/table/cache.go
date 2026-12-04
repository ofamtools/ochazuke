package table

import (
	"slices"
	"sort"
	"unsafe"

	"ofam.dev/ochazuke/traits"
)

type filterSignature struct {
	rowsPtr     uintptr
	rowsLen     int
	rowsCap     int
	firstID     string
	lastID      string
	query       string
	filterField string
	matchMode   MatchMode
	colKeysHash uint64
	sortHash    uint64
	rowFilter   traits.RowFilterSignature
	fieldsPtr   uintptr // QueryFields' backing array and length
	fieldsLen   int
}

type itemsSignature struct {
	filterVer      uint64
	groupField     string
	collapsedHash  uint64
	collapsedCount int
}

type viewSignature struct {
	itemsVer    uint64
	colsHash    uint64
	markedHash  uint64
	markedCount int
}

type tableCache struct {
	filterValid bool
	filterSig   filterSignature
	filterVer   uint64
	filtered    []Row
	filteredIdx []int // nil means identity (filtered[i] == m.Rows[i])
	filterErr   string
	rowMatches  int // rows passing RowFilter alone

	itemsValid bool
	itemsSig   itemsSignature
	itemsVer   uint64
	items      []Item
	itemRowIdx []int // nil means identity; -1 for group header

	viewValid bool
	viewSig   viewSignature
	cols      []any
	colKeys   []string
	colsHash  uint64
	rows      []any
	cellSlab  []any
}

func (m *Model) ensureCache() *tableCache {
	if m.cache == nil {
		m.cache = &tableCache{}
	}
	return m.cache
}

func sliceDataPtr(rows []Row) uintptr {
	if len(rows) == 0 {
		return 0
	}
	return uintptr(unsafe.Pointer(&rows[0]))
}

func hashColumnKeys(cols []Column) uint64 {
	h := newFNV64a()
	h.writeInt(len(cols))
	for _, c := range cols {
		h.writeString(c.Key)
	}
	return uint64(h)
}

func hashSortConfig(sortField string, sortDir SortDir, sortKeys []SortKey) uint64 {
	h := newFNV64a()
	h.writeString(sortField)
	h.writeInt(int(sortDir))
	h.writeInt(len(sortKeys))
	for _, k := range sortKeys {
		h.writeString(k.Field)
		h.writeInt(int(k.Dir))
	}
	return uint64(h)
}

func mixKey64(s string) uint64 {
	h := newFNV64a()
	h.writeString(s)
	x := uint64(h)
	x ^= x >> 30
	x *= 0xbf58476d1ce4e5b9
	x ^= x >> 27
	x *= 0x94d049bb133111eb
	return x ^ (x >> 31)
}

// hashBoolMapTrue returns an order-independent, zero-allocation fingerprint of
// the keys mapped to true in m, along with their count.
func hashBoolMapTrue(m map[string]bool) (uint64, int) {
	if len(m) == 0 {
		return 0, 0
	}
	var sum, xor uint64
	count := 0
	for k, v := range m {
		if !v {
			continue
		}
		mk := mixKey64(k)
		sum += mk
		xor ^= mk
		count++
	}
	h := newFNV64a()
	h.writeInt(count)
	h.writeInt(int(sum))
	h.writeInt(int(xor))
	return uint64(h), count
}

func (m *Model) currentFilterSig() filterSignature {
	sig := filterSignature{
		rowsPtr:     sliceDataPtr(m.Rows),
		rowsLen:     len(m.Rows),
		rowsCap:     cap(m.Rows),
		query:       m.Query,
		filterField: m.FilterField,
		matchMode:   m.MatchMode,
		colKeysHash: hashColumnKeys(m.Columns),
		sortHash:    hashSortConfig(m.SortField, m.SortDir, m.SortKeys),
		rowFilter:   m.RowFilter.Signature(),
		fieldsLen:   len(m.QueryFields),
	}
	if len(m.QueryFields) > 0 {
		sig.fieldsPtr = uintptr(unsafe.Pointer(&m.QueryFields[0]))
	}
	if n := len(m.Rows); n > 0 {
		sig.firstID = m.Rows[0].ID
		sig.lastID = m.Rows[n-1].ID
	}
	return sig
}

func (m *Model) cachedFilteredWithIdx() ([]Row, []int) {
	c := m.ensureCache()
	sig := m.currentFilterSig()
	if c.filterValid && c.filterSig == sig {
		m.FilterErr = c.filterErr
		if len(m.SortKeys) > 0 {
			m.syncPrimarySort()
		}
		return c.filtered, c.filteredIdx
	}
	rows, idx, matches := m.computeFiltered()
	c.rowMatches = matches
	c.filterValid = true
	c.filterSig = sig
	c.filterVer++
	c.filtered = rows
	c.filteredIdx = idx
	c.filterErr = m.FilterErr
	c.itemsValid = false
	c.viewValid = false
	return rows, idx
}

func (m *Model) cachedFiltered() []Row {
	rows, _ := m.cachedFilteredWithIdx()
	return rows
}

func (m *Model) cachedItemsWithIdx() ([]Item, []int) {
	rows, rowIdx := m.cachedFilteredWithIdx()
	c := m.cache
	var colHash uint64
	var colCount int
	if m.GroupField != "" {
		colHash, colCount = hashBoolMapTrue(m.Collapsed)
	}
	sig := itemsSignature{
		filterVer:      c.filterVer,
		groupField:     m.GroupField,
		collapsedHash:  colHash,
		collapsedCount: colCount,
	}
	if c.itemsValid && c.itemsSig == sig {
		return c.items, c.itemRowIdx
	}
	items, itemIdx := m.buildItems(rows, rowIdx)
	c.itemsValid = true
	c.itemsSig = sig
	c.itemsVer++
	c.items = items
	c.itemRowIdx = itemIdx
	c.viewValid = false
	return items, itemIdx
}

func (m *Model) cachedItems() []Item {
	items, _ := m.cachedItemsWithIdx()
	return items
}

func (m *Model) buildItems(rows []Row, rowIdx []int) ([]Item, []int) {
	if m.GroupField == "" {
		out := make([]Item, len(rows))
		for i := range rows {
			out[i] = Item{Row: rows[i]}
		}
		return out, rowIdx
	}
	type grpEntry struct {
		row Row
		idx int
	}
	var order []string
	groups := map[string][]grpEntry{}
	for i, r := range rows {
		orig := i
		if rowIdx != nil {
			orig = rowIdx[i]
		}
		g := Text(r.Cells[m.GroupField])
		if _, ok := groups[g]; !ok {
			order = append(order, g)
		}
		groups[g] = append(groups[g], grpEntry{row: r, idx: orig})
	}
	out := make([]Item, 0, len(rows)+len(order))
	outIdx := make([]int, 0, len(rows)+len(order))
	for _, g := range order {
		col := m.Collapsed[g]
		entries := groups[g]
		out = append(out, Item{Header: true, Group: g, Count: len(entries), Collapsed: col})
		outIdx = append(outIdx, -1)
		if !col {
			for _, e := range entries {
				out = append(out, Item{Group: g, Row: e.row})
				outIdx = append(outIdx, e.idx)
			}
		}
	}
	return out, outIdx
}

func (m *Model) computeFiltered() ([]Row, []int, int) {
	var idx []int
	unfiltered := false
	if m.Query == "" {
		m.FilterErr = ""
		unfiltered = true
	} else {
		idx = m.queryIndices()
	}
	matches := len(m.Rows)
	if m.RowFilter.Active() {
		idx, matches = m.applyRowFilter(idx, unfiltered)
		unfiltered = false
	}
	if len(m.SortKeys) > 0 {
		m.syncPrimarySort()
	}
	keys := m.effectiveSortKeys()
	if len(keys) == 0 {
		if unfiltered {
			return m.Rows, nil, matches
		}
		return materializeRows(m.Rows, idx), idx, matches
	}
	if unfiltered {
		idx = make([]int, len(m.Rows))
		for i := range idx {
			idx[i] = i
		}
	}
	sortRowIndices(m.Rows, idx, keys)
	return materializeRows(m.Rows, idx), idx, matches
}

func materializeRows(src []Row, idx []int) []Row {
	if len(idx) == 0 {
		return nil
	}
	out := make([]Row, len(idx))
	for i, ri := range idx {
		out[i] = src[ri]
	}
	return out
}

func sortRowIndices(src []Row, idx []int, keys []SortKey) {
	sort.SliceStable(idx, func(i, j int) bool {
		ri, rj := &src[idx[i]], &src[idx[j]]
		for _, k := range keys {
			c := compare(ri.Cells[k.Field], rj.Cells[k.Field])
			if c != 0 {
				if k.Dir == SortDesc {
					return c > 0
				}
				return c < 0
			}
		}
		return ri.ID < rj.ID
	})
}

// cloneFilteredRows clones rows preserving nil vs empty semantics.
func cloneFilteredRows(rows []Row) []Row {
	return slices.Clone(rows)
}
