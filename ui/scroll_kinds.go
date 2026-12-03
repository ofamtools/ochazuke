package ui

// Scroll classification of the leaf kinds `isLeafKind` accepts. Every leaf
// kind is either followed (its drawn offset goes through revealScroll /
// c.windowStart and is remembered by the renderer), fixed (it never scrolls),
// or listed as pending in scroll_adoption_test.go. A new leaf kind that is in
// none of them fails TestEveryLeafKindIsClassified.

// scrollFollowKinds are the leaf kinds whose drawn offset is renderer memory,
// so their subtree-cache key must carry that offset.
var scrollFollowKinds = map[string]bool{
	KindTree:   true,
	KindTable:  true,
	KindForm:   true,
	KindPicker: true,
	KindInput:  true, // multiline rows, and the single-line text column (side_scroll.go)
}

// fixedKinds are the leaf kinds that never scroll, each with the reason.
var fixedKinds = map[string]string{
	KindText:     "wraps into its parent's scroll",
	KindMarkdown: "renders all lines; its parent KindScroll scrolls it",
	KindProgress: "one row",
	KindTerminal: "owns its own scrollback",
	KindRaw:      "caller-drawn lines",
}
