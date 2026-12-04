package modal

// CmdOptionToggle turns one named option of the top modal on or off; its
// "option" argument names it. Which options a modal has is the host's: a
// picker modal's OnCommand answers it (for example a search that can include
// archived records), and the modal states the options it has as facts, so a
// binding row offers the key only where the option exists. A modal with no
// such option leaves the command unhandled.
const CmdOptionToggle = "modal.option.toggle"
