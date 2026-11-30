package traits

// ViewportConfigurable is implemented by widgets (and the modals that hold
// them) whose scroll margin and viewport height a host sets from outside, so
// one host value reaches every list it holds without a switch on widget type.
//
// SetScrollOff sets the rows kept between the cursor and the edge it
// approaches (clamped to half the view, as ViewportReveal does). Widgets
// apply it to their offset in HandleCommand, before View.
//
// SetViewportHeight passes the rows the widget's node is drawn in (its laid
// out rect height). Each widget subtracts its own chrome (a picker its query
// row, a table its header and rule) to get the rows its list scrolls in.
// h <= 0 means unknown and is ignored.
type ViewportConfigurable interface {
	SetScrollOff(n int)
	SetViewportHeight(h int)
}
