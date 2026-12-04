package traits

import "strings"

// Case-insensitive substring matching without allocation for ASCII needles:
// the substring mode of every Matcher (tables, trees, pickers, forms) runs
// through containsFold, so a 7k-row table filters without lower-casing each
// cell.

// containsFold reports whether strings.ToLower(haystack) contains lower,
// which must already be lower case.
func containsFold(haystack, lower string) bool {
	if !isASCII(lower) {
		return strings.Contains(strings.ToLower(haystack), lower)
	}
	n := len(lower)
	if n == 0 {
		return true
	}
	if n > len(haystack) {
		return false // lower-casing never makes a string longer in bytes than an ASCII needle needs
	}
	if scanFoldASCII(haystack, lower) {
		return true
	}
	if specialFoldTarget(lower) && hasSpecialLowerFold(haystack) {
		return strings.Contains(strings.ToLower(haystack), lower)
	}
	return false
}

func isASCII(s string) bool {
	for i := 0; i < len(s); i++ {
		if s[i] >= 0x80 {
			return false
		}
	}
	return true
}

// specialFoldTarget reports whether lower holds 'i' or 'k', the only ASCII
// letters a non-ASCII rune lower-cases to.
func specialFoldTarget(lower string) bool {
	return strings.IndexByte(lower, 'i') >= 0 || strings.IndexByte(lower, 'k') >= 0
}

func asciiLowerByte(b byte) byte {
	if b >= 'A' && b <= 'Z' {
		return b + ('a' - 'A')
	}
	return b
}

func matchASCIIAt(haystack, lowerNeedle string, off int) bool {
	for j := 0; j < len(lowerNeedle); j++ {
		if asciiLowerByte(haystack[off+j]) != lowerNeedle[j] {
			return false
		}
	}
	return true
}

func scanFoldASCII(haystack, lowerNeedle string) bool {
	first := lowerNeedle[0]
	firstUpper := first
	if first >= 'a' && first <= 'z' {
		firstUpper = first - ('a' - 'A')
	}
	limit := len(haystack) - len(lowerNeedle)
	for i := 0; i <= limit; i++ {
		b := haystack[i]
		if (b == first || b == firstUpper) && matchASCIIAt(haystack, lowerNeedle, i) {
			return true
		}
	}
	return false
}

// hasSpecialLowerFold reports whether s contains U+0130 ('İ' -> 'i') or
// U+212A ('K' -> 'k'), the only non-ASCII runes whose unicode.ToLower is ASCII.
func hasSpecialLowerFold(s string) bool {
	for i := 0; i < len(s); i++ {
		b := s[i]
		if b == 0xC4 && i+1 < len(s) && s[i+1] == 0xB0 {
			return true
		}
		if b == 0xE2 && i+2 < len(s) && s[i+1] == 0x84 && s[i+2] == 0xAA {
			return true
		}
	}
	return false
}
