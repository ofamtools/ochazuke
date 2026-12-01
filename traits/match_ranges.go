package traits

import (
	"slices"
	"unicode/utf8"
)

// MatchRanges returns every occurrence of m in text as rune ranges, in
// order. Substring mode returns each non-overlapping occurrence; regex mode
// each non-empty match; fuzzy mode the runs of runes the greedy subsequence
// match uses (one occurrence, split where it skips runes). An empty query,
// non-matching text or an invalid regex returns nil. MatchRunes (the first
// occurrence only) is unchanged.
func (m Matcher) MatchRanges(text string) []RuneRange {
	if m.query == "" || text == "" {
		return nil
	}
	switch m.mode {
	case MatchRegex:
		return m.regexRanges(text)
	case MatchFuzzy:
		return runsOf(m.MatchRunes(text))
	default:
		return m.substringRanges(text)
	}
}

func (m Matcher) regexRanges(text string) []RuneRange {
	if m.invalid || m.re == nil {
		return nil
	}
	var out []RuneRange
	for _, loc := range m.re.FindAllStringIndex(text, -1) {
		if loc[0] == loc[1] {
			continue
		}
		from := utf8.RuneCountInString(text[:loc[0]])
		out = append(out, RuneRange{Start: from, End: from + utf8.RuneCountInString(text[loc[0]:loc[1]])})
	}
	return out
}

func (m Matcher) substringRanges(text string) []RuneRange {
	hay := m.normRunes(text, []rune(text))
	need := len(m.queryRunes)
	var out []RuneRange
	for from := 0; from+need <= len(hay); {
		idx := indexRuneSlice(hay[from:], m.queryRunes)
		if idx < 0 {
			break
		}
		start := from + idx
		out = append(out, RuneRange{Start: start, End: start + need})
		from = start + need
	}
	return out
}

// runsOf turns a per-rune hit mask into contiguous ranges.
func runsOf(hit []bool) []RuneRange {
	var out []RuneRange
	start := -1
	for i, h := range hit {
		switch {
		case h && start < 0:
			start = i
		case !h && start >= 0:
			out = append(out, RuneRange{Start: start, End: i})
			start = -1
		}
	}
	if start >= 0 {
		out = append(out, RuneRange{Start: start, End: len(hit)})
	}
	return out
}

// MatchRanges returns the union of every clause's ranges in text, sorted
// and merged where they touch or overlap. It returns nil unless every
// clause matches text, so a highlight never marks a row the filter drops.
func (mm MultiMatcher) MatchRanges(text string) []RuneRange {
	if len(mm.terms) == 0 || !mm.Match(text) {
		return nil
	}
	var all []RuneRange
	for _, t := range mm.terms {
		all = append(all, t.MatchRanges(text)...)
	}
	return MergeRanges(all)
}

// MergeRanges sorts ranges and merges those that overlap or touch.
func MergeRanges(rs []RuneRange) []RuneRange {
	if len(rs) == 0 {
		return nil
	}
	out := slices.Clone(rs)
	slices.SortFunc(out, func(a, b RuneRange) int { return a.Start - b.Start })
	merged := out[:1]
	for _, r := range out[1:] {
		last := &merged[len(merged)-1]
		if r.Start <= last.End {
			last.End = max(last.End, r.End)
			continue
		}
		merged = append(merged, r)
	}
	return merged
}
