# Changelog

## Unreleased

- The focus always stays inside the topmost open overlay (stacked modals
  included). One rule, `ui.FocusTrap` (the last isolation boundary in
  drawing order that holds a focusable node or sets the new
  `ui.FactTrapFocus` fact, `"trapFocus"`), now drives `ui.Focusables`, the
  new `ui.KeepFocusInTrap` / `ui.InFocusTrap`, the Shell, and, through the
  new `layout.Solved.Trap` (`layout.FocusTrap`, filled by `ui.Render`), the
  engine: `focus.next/prev/left/right/up/down`, `focus.to` and mouse
  presses keep to the trap. Before this, the frame restriction looked up
  the frame ID (`<id>`) while a modal's node is `modal.<id>`, so a modal
  never restricted the focus. The Shell moves a focus left outside the
  trap back (to the trap's last focus, `Shell.TrapFocus`, else its first
  focusable node) before it builds the context chain and after each frame
  is drawn, so keys, facts and focus-resolved handlers act on the top
  modal whatever moved the focus. Every modal overlay
  (`modal.Overlay`, `ContentModal`) sets `trapFocus`.
- A mouse press behind the focus trap no longer moves the focus or reaches
  the widget behind: the engine runs the new built-in `pointer.outside`
  (`core.CmdPointerOutside`; args `trap`, `id`, `x`, `y`, `button`), which
  does nothing by default; an app replaces it (`Engine.Handle`) to close
  the top modal or anything else. Other mouse events behind the trap are
  dropped.
- `modal.Stack.Sync`: the stack is the one source of truth for modal
  frames. It rewrites every modal frame (order, `Mode`, `FocusID`) from
  the modals; `Push`, `Pop`, `Close`, `Detach` and `ApplyResult` call it,
  so the modal revealed by a pop is synced. `SyncFrame` is kept as its
  first name. Frames no stack modal owns (core `modal.open`) stay below
  the stack's frames.

## v1.45.0

- `ui.ExportMarkdown` can write a tree as sections: with the
  `ui.KindTree` prop `exportBranches: "headings"`
  (`ui.ExportBranchHeadings`) a row with children becomes a heading one
  level deeper per tree depth (from the node's own depth, capped at
  `######`) with its rows under it, and leaves are list items. The default
  (`details`, `ui.ExportBranchDetails`) is unchanged. A grouped tree then
  exports as a heading document.
- Heading look by depth, for trees and Markdown (one painter,
  `ui/outline_rail.go`). New `ui.KindTree` props: `guideStyle`
  (`branch` = today's `├─ └─`, `bar` = one rail `│ ` per enclosing branch
  in that branch's tone, `none`; unset follows `guides`), `branchTones`
  (a tone per depth for rows with children, replacing their tone and row
  token; the rails take the same tones), `branchGlyphs` (a glyph per depth
  replacing their icon) and `gapBranches` (a blank row before and after a
  section between siblings). The tree widget carries them as
  `Model.GuideStyle`, `BranchTones`, `BranchGlyphs` and `GapBranches`; its
  row math, motion spans and render cache count the new spacers through
  the shared `ui.TreeGapBefore`. New `ui.KindMarkdown` prop
  `headingLayout`: `flat` (default, today's look) or `outline` (each
  section's content indented on rails in the heading tones). Markdown
  headings 4 to 6 now draw in new tokens `heading.4`, `heading.5` and
  `heading.6` (defined in every preset, with token defaults for other
  themes) instead of `heading.3`; a theme can set them back. Every new
  prop defaults to today's look. Consumers: matomeru (Rich view); other
  apps change nothing.
- Group levels can list their values: `query.Key.Values` (JSON
  `values`), text form `@group:kind,tag=A|C|G`. The level makes one group
  per listed value in the listed order (matched ignoring case); an item
  with none of them goes to the no-value group, drawn last and labelled
  `other` (`query.OtherGroupLabel`), so nothing is hidden. `FormatText`
  writes the same form back. `query.Key` now holds a slice and is no
  longer comparable with `==` (compare with `reflect.DeepEqual`). Helpers:
  `Key.GroupKeys`, `Key.ValueIndex`, `Key.CompareGroups`,
  `Key.GroupLabel`. The tree shaper honours it, and
  `tree.Model.ShowEmptyGroups` (`SetShowEmptyGroups`) draws listed values
  no node has as empty groups (default off: skipped). Values quoted in the
  text form now also quote a `|`. Consumers: matomeru (Rich view).

## v1.44.0

- A tree selection can be read as roots: `tree.Model.SelectionRoots()`
  returns the top-most selected nodes, each with every node below it
  (`tree.Root{ID, Ref, Descendants}`, folded children included), so a
  parent selected with any of its descendants counts once. The selection
  it reads is `tree.Model.SelectedIDs()`: the visual range together with
  the marks (the focused row when neither is present). `tree.TopmostIDs`
  and `tree.RootsOf` do the same over any node slice, and
  `Model.SubtreeIDs(id)` lists one node's subtree. The flat reading
  (`SelectedOrMarkedIDs`) is unchanged. Consumers: matomeru (its work
  verbs read roots; indent and outdent move onto it).

||||||| 6a071df7
- View overrides (`ui/override.go`): `ui.OverrideRule` (`id`, `when`,
  `set`, `unset`, `parent`, `index`, `source`) changes any path of a
  built view tree's nodes, in their JSON form, so every ViewNode field is
  reachable (facts, props, box, kind, traits, children); `parent` and
  `index` move a node. `ui.CompileOverrides(rules)` compiles once
  (`Overrides.Apply(root, env)` per frame, `Len`, `Hash`);
  `ui.ApplyOverrides(root, rules, env)` does both. `when` is an `expr`
  predicate over the caller's env plus `node` (`id`, `kind`, `scope`,
  `ref`, `traits`, `facts`, `title`, `path`, `focusable`); `id` also
  matches synthetic path IDs (`~/0/2`). The input tree is not mutated
  (copy on write); the rule-set hash is mixed into the `CacheKey` of each
  changed node and keyed ancestor, so cached subtrees redraw.
  `ui.Provenance` names the rule source per node ID and path. Nothing
  changes for an app that does not call it. `ui` may now import `expr`.
- Overlay placement (`layout/placement.go`): `layout.Box.Placement` and the
  overlay prop `placement` take `center`, `left`, `right`, `top`,
  `bottom` or `opposite` (docked on the side away from the anchor, the
  side covering less of it); `""` places as before, byte for byte.
  `layout.Place` and `layout.Placements` expose the rule. Placement moves
  the box; its size stays `widthPct`/`heightPct`/box. A transparent
  overlay wrapper passes its placement down as it does its anchor.
  `modal.OverlaySpec`, `modal.Frame` and `modal.ContentSpec` gain
  `Placement` and `AnchorID`; `modal.SizeRule` gains `placement`, so a
  host row places any modal by data.
- Trait and component descriptors are library data: `traits/traits.json`
  with `traits.Specs()` (name, description, facts for every trait), and
  `ui.ComponentSpecs()` (kind, description, traits, facts, props for every
  `ui.Kind*`), plus `ParseSpecs` and `ParseComponentSpecs` for apps that
  load their own. Component descriptors live in the kind table: `KindSpec`
  gains `Description`, `Facts` and `Props`, `ui/kind_traits.json` has a row
  for every kind (container kinds with no default traits), and
  `ui.ComponentSpecsOf(table)` reads any kind table, such as an app's
  replaced `ui.KindTraits`. One table per kind; there is no
  `components.json`. A test fails when a `Trait*` or `Kind*` constant has
  no descriptor.

## v1.43.0

- Multi-line picker query line, for any picker whose host asks for it:
  `picker.Model.Multiline` draws the query on as many rows as it takes
  (the shared multiline input's wrapping: each line break starts a row, a
  long line wraps; at most half the picker's height, scrolled to the
  cursor), grows the picker's measured height, and states `multiline` as a
  fact and a prop. Every picker takes `input.newline` (`picker.EditsQuery`
  names the commands that edit the query line; the picker modal routes
  them alike) and keeps pasted line breaks; a single-line picker draws a
  line break as `↵`, so a pasted one shows instead of vanishing. The modal
  package ships the command (`modal.CommandSpecs`) and one row
  (`modal.BindingRows`): shift+enter in the `text-entry` base mode runs
  `input.newline` when the focused input states `facts.multiline`.

## v1.42.0

- `core.Interpolate(v, lookup)` is exported (moved from the keymap's
  private `interpolate` into `core/interpolate.go`; the keymap calls it):
  it deep-copies a value, replacing each `"$..."` string with what the
  lookup gives and leaving names the lookup does not know. Apps read their
  own argument references (composed verb steps, user actions) through the
  same function as binding args.
- `core.ChainFacts(chain)`: the facts at a context chain's innermost frame,
  inner facts over outer ones, the same facts a binding's `when` and
  `$facts.<k>` args read at the focused node.

## v1.41.0

- Breadcrumb trails for regions that swap their content as the user drills
  in. A region states where it stands as data, its `trail` prop
  (`ViewNode.SetTrail`, `TrailCrumbs`): `ui.Crumb{Label, Icon, Ref,
  Command, Args, Count}` from the root to the level it shows, each crumb
  naming the existing verb that brings its level back. One renderer draws
  every trail (`ui/draw_trail.go`): `Renderer.Trail` (`ui.TrailOptions`)
  places it as a line above the region (`header`, the default), in the
  title of the region's frame (`title`) or not at all (`off`, which adds no
  node), with a separator (default `›`) and the new tones
  `crumb.ancestor`, `crumb.current` and `crumb.sep` (in `tokens.json` and
  every preset). A narrow trail collapses from the middle to `…`, keeping
  the root and the current level. A region inside another region with a
  trail adds its crumbs to the outer ones: one line is drawn per outermost
  trail, above it, holding every crumb down to the innermost trail on the
  focus path (an overlay starts its own trail). A trail of one crumb is
  not drawn. Nodes with a trail get trait scope `trait.trail` and facts
  `trailDepth`, `trailPath`.
- New verb `trail.to {level}` (`traits.CmdTrailTo`, `TrailCommandSpecs`):
  runs the verb of a crumb of the focused region's trail (0 is the root, a
  negative level counts back from the current one; without a level a count
  picks crumb count-1). `otea.New` registers its handler (`otea.TrailTo`),
  which reads the trail with `ui.TrailAt` and runs the crumb's verb through
  the engine. No default key: palette, CLI and user `bindings.json` rows.
- The nested picker, a hoisted tree and the path picker state their trails
  (`picker.Model.ViewTrail` and the new `Trail` field; `tree.Model.HoistTrail`
  with `TrailRoot`; the path picker's directories). The nested picker's
  node and modal frame titles no longer join the level titles (`A › B`):
  the trail shows them. `picker.back`, `tree.hoist.out` and
  `pathpicker.parent` honour a count (`tree.Model.UnhoistN`,
  `pathpicker.Model.Up`).

## v1.40.0

- One finite theme token set, as data: `ui/tokens.json` lists the 13
  colour names (roles) every theme gives a value and the 80 tone names
  every surface draws with, each with its meaning, plus tone aliases
  (`ok`→`success`, `warn`→`warning`, `err` and `danger`→`error`) and the
  default style of a tone a theme leaves out. `ui.Tokens()`,
  `ui.ColourNames()`, `ui.ToneNames()` and `ui.TokensJSON()` read it;
  `Theme.CheckTokens(appTones...)` reports a theme's missing or unknown
  colours and tones and tones that hold a colour value instead of naming a
  colour. Every preset now defines every name: `surface.input` in the four
  presets that lacked it (same as `surface`), `canvas` (empty in the dark
  presets), and the new tones `badge.info`, `hint.label` and `hint.prefix`.
- `Theme.Tone` resolves an alias to the tone it names and a tone the theme
  leaves out to its default from `tokens.json`; the focus chrome defaults
  moved there from Go. The zero `Theme` still draws nothing.
- `Theme.SGR(tone)` returns the escape sequence that starts a tone, for
  styled text written outside the renderer.
- Jump hint badges draw with the `hint.label` and `hint.prefix` tones
  (`hints.OverlayStyleFromTheme`); `hints.DefaultOverlayStyle` is the
  default theme's. The presets give them the look they had (`badge.accent`
  and `badge`).
- Copy mode (`input.CopyMode`, new `Theme` field) draws its visual
  selection with the theme's `selected` tone instead of reverse video.
- The path picker's `hidden` badge uses `warning` (it named the undefined
  `warn`).
- `ui/themecheck`: a scanner for colour literals and undefined tone names
  (hex and ANSI colours, raw SGR escapes and Lip Gloss colours outside the
  roles table of theme data; tone names the token set lacks), with an allow
  list of justified exceptions. The root test `TestNoColourLiterals` runs it
  over the library with `theme_colours_allow.json` (the styler and the
  tutorial HTML export's ANSI palette); apps run it the same way.
  `themecheck.FrameColours(ansi)` lists the colours a rendered frame sets
  and `themecheck.ForeignColours(ansi, theme)` the ones the theme's roles do
  not resolve to, for render tests that prove a theme change restyles.

## v1.39.0

- Ref field labels in forms: `form.Model.RefLabel func(core.Ref) string`
  lets the host name the record a ref field's value points at (a `ref`
  field, or any field whose `RefKinds` name the nouns it points at; single or
  repeatable). The form sends the labels in the node's `valueLabels` prop and
  the renderer draws each label in place of the value's `kind:id` text, with
  that text muted after it while `form.Model.RefIDs` is set. The field being
  typed into still shows its text, so a pasted id is what is seen, and the
  value itself never changes (`TypedValues`, `Submit`, drafts). The form's
  `/` filter matches the label as well as the text. `form.ParseRef(spec,
  text)` reads a ref field's text (`kind:id`, or a bare id when the field
  allows one kind). Without a `RefLabel` nothing changes.

## v1.38.0

- Bindings help as an outline, ordered by the context chain. `Keymap.Listing(q)`
  returns every row that applies under a query in the order `Resolve` tries
  them (capture pass, then the chain from the focused frame out to the
  any-scope level), each with its chain level and the earlier row that takes
  its keys (`Listed.Over`). `bindings.NewHelp(km, sources, labels, options)`
  builds the help from it on the shared tree widget: one section per chain
  level (the any-scope level one per mode), most specific first, a dimmed
  `prefix.*` heading per verb id prefix, one row per verb with all its keys,
  and rows a more specific row overrides still listed, dimmed, with what
  overrides them. Folding, motions, `/` (fields `key verb mode scope when
  hint status as section group`) and cursor-on-match are the tree's.
  `HelpOptions` (`GroupByVerb`, `Order` specific-first or general-first,
  `ShowOverridden`; `DefaultHelpOptions` turns grouping and overridden rows on,
  most specific first) change grouping and order inside the one outline.
  `Model.HelpView` now returns this outline (it was a table that left
  overridden rows out).
- Section titles are data: `core.Mode.Label` (`"label"` in a modes file),
  `core.ContextFrame.Label` (set by `ui.ContextChain` from the node's Title),
  and `widgets/bindings/help_labels.json` (`DefaultHelpLabels`, scope rows with
  `prefix*` keys and `{title} {scope} {kind}` templates; a host adds rows with
  `HelpLabels.Merge`).

## v1.37.0

- Query text shorthands: `query.ParseTextWith(s, fields, query.TextOptions{Shorthands: ...})`
  takes a host's table of word prefixes, each standing for a field, so with
  `{"#": "tag"}` the word `#urgent` reads as `tag:urgent` and `!#urgent` as
  `!tag:urgent` (longest prefix wins; a shorthand whose clause would not parse
  stays text). `ParseText` is `ParseTextWith` with no options, so the language
  is unchanged for every other caller.
- Host-matched pickers: `picker.Model.Source` (`*picker.QuerySource`) makes
  the host the query's matcher. The picker shows `Items` as given, unfiltered
  by the query, and calls `Source.Changed(query, mode)` once per change of the
  query (typing, any text-entry command, `SetQuery`, clear) or match mode; the
  host searches (in the background if it likes) and calls `SetItems`.
  `SetQueryErr` shows the host's message about the query where an invalid
  regex shows. A nil `Source` keeps the built-in matcher.
- `modal.option.toggle {option}` (`modal.CmdOptionToggle`, in
  `modal.CommandSpecs`): turns a named option of the top modal on or off; the
  host's picker `OnCommand` answers it and states its options as facts so a
  binding row offers the key only where the option exists.

## v1.36.0

- One "/" line for every list. `query.CompileRowQuery` compiles a list's
  filter line with the query text syntax (`ParseText`) over the fields its
  rows carry, and the table, tree, picker, form and bindings widgets all run
  it: free text matches what a row draws in the list's match mode, and a
  `name:value` clause (any `query` operator: `~`, `=`, `<`, `..`, `!name:`,
  groups) matches any field or fact of the row, drawn or not, plus `id`,
  `kind` and `scope`. A row's `"*"` field, when it has one, is the text free
  words match (an app's every-property text). A sectioned form's fields
  answer `section:` too, and its section list keeps the sections the one
  query matches.
- The query text syntax takes the table's former shorthand: `!word` (text
  that must not match), `a|b` (either), `field!=v` and `field:!v` (not), and
  `|` between clause values. The table widget's private matcher (`foldTerm`,
  field expressions) and the bindings widget's own `field:value` parser are
  removed; the zero-allocation ASCII case folding now serves every substring
  `traits.Matcher`.
- `traits.RowSubject` gains `Texts` (the strings a row draws);
  `picker.Item` gains `Fields`, so picker rows of records can be matched by
  any property.
- After a filter, row filter or query spec narrows a tree, the cursor lands
  on the first match when it rested on a row kept only as context (an
  ancestor of matches or a group node); a matching selection stays.
- Behaviour change: picker free text is now space-separated terms that each
  must match (as in tables and trees), not one contiguous substring. With no
  `Rank`, items whose title holds the whole line as one phrase sort first, so
  `inspect actions` still puts that entry on top.
- Every collection filters by default: `ui/kind_traits.json` gives the
  `table`, `tree` and `picker` kinds the `filter` trait beside `nav` and
  `scroll`, so a focusable list node that declares no traits gets the
  `trait.filter` keys (`/`, `M`). A node that declares its own `Traits`
  keeps exactly those; `ui.KindDefaultTraits = false` turns kind defaults off.
- The Markdown reader filters: `markdown.Model` implements
  `traits.Filterable` (`Query`, `MatchMode`, `FilterErr`, `FullSource`,
  `Document()`), narrowing the document to the lines that match under their
  headings; its node declares the filter trait and filter facts.
  `markdown.FilterLines` is the one line filter for any Markdown text.
  `modal.MarkdownModal.Filterable()` mounts it; navigating clears it.
- `table.Row.Values` and `traits.RowSubject.Values` carry the properties of
  the thing a row shows (drawn or not); a clause reads them first.
  `table.Model.QueryFields` declares typed fields (an enum matches equal
  values) as `tree.Model.QueryFields` does.
- `query.ToggleWord(line, word)` adds or removes a word; `picker.insert`
  takes `toggle: true` to toggle its text in the query, so one key turns a
  clause such as `starStatus=starred` on and off.

## v1.35.0

- Forms can draw in sections: `form.Model.Sections` (`[]form.Section{ID,
  Title, Fields}`, data the host supplies) with `SectionWidth > 0` draws the
  form as a split, a list of the sections on the left (title, count of shown
  fields, a `•` on a section holding a value other than its default) and the
  selected section's fields on the right with the form's `GroupBy` outline
  inside. It is a geometry of the one form renderer: `SectionWidth` 0 draws
  every field as before. The list is its own focus node
  (`<form id>.sections`, scope `form.sections`, traits nav, scroll and filter
  on the form's filter); viewport motions move the selection and the right
  pane follows. `focus.next` / `focus.prev` move between the list and the
  fields; the form's `bindings.json` binds `enter` and `l` on the list and
  `esc` on the fields (`when: facts.sectioned`). `j` at the last row of a
  section and `k` at the first spill into the next or previous section. The
  filter stays one query over every field (the section title is part of each
  field's text); the list keeps the sections with a match and a selection
  without one moves to the first that has one. `FocusField` selects the
  field's section. Fields no section names go to a last section titled
  `SectionOther` ("Other"). `modal.FormModal.FocusID` follows the list, and
  field commands on the list change nothing and do not call `OnChange`.
  Consumer: matomeru's Settings (`settings.layout` `sections`).

||||||| parent of 67726da7 (feat(query, picker, modal): text shorthands, host-matched pickers, modal.option.toggle)
## v1.34.0

- Text editing is bound once and runs one implementation. `input.TextEntryMode`
  (`"text-entry"`) names the shared base mode every typing mode inherits
  (`core.Mode{Base: input.TextEntryMode}`); a host binds
  `input.ReadlineBindings(input.TextEntryMode, "")` once instead of once per
  mode or per scope, and a typing mode's own rows still win for the keys they
  claim. The `cli` picker now does this (its Readline rows were scoped to
  `"picker"`).
- `commandline.Model` and `input.Model` (insert mode) run every `input.*`
  Readline command through `input.Line.HandleCommand`, the same code as forms,
  pickers, path pickers and the tree's inline editor. Behaviour change in the
  command line: `alt+f` / `input.word.right` now stops at the end of the word
  (Readline), as everywhere else, instead of at the start of the next word;
  `motion.word.next` / `motion.word.prev` keep their Vim-style stops.
- New default Readline rows: `alt+left` / `alt+right` (word left / right),
  `ctrl+backspace` (delete word back) and `alt+delete` (delete word forward);
  `backspace` carries the `erase` hint and `shift+backspace` erases too, so a
  host no longer binds either per mode.
- `picker.Model` nodes carry a `queryAtEnd` fact (the query cursor is at the
  end), so a row can give `right` another action only where it cannot move the
  cursor.
- Tests: `widgets/modal` `TestTextInputsShareTheEditingCommands` applies every
  editing command to every text input and requires the same text and cursor;
  `TestReadlineRowsBindToTheTypingBase` fails when an editing command is bound
  to one scope, in Go or in a shipped binding file.
- Picker lists can wrap around. `picker.Model` gains `Wrap` (fed to
  `traits.ViewportConfig.Wrap`) and `SetWrap`; `traits.WrapConfigurable`
  (`SetWrap(bool)`) is implemented by the picker, the palette, the path
  picker and their modals. `modal.Stack.SetWrap(on)` applies it to every
  modal on the stack and every modal pushed later (the same way as
  `SetScrollOff`), so the pickers the library opens itself (a form's enum
  picker, the ref picker, nested pickers) wrap too. With it on,
  `motion.up` on the first row goes to the last and `motion.down` on the
  last row goes to the first, for every key bound to them (`j`/`k`,
  arrows, `ctrl+n`/`ctrl+p`). Nothing changes until a host calls
  `SetWrap`. Compared with Vim: Vim's insert-completion popup wraps
  `CTRL-N`/`CTRL-P` around its list (`:help popupmenu-keys`): same; Vim's
  `j`/`k` in a buffer stop at the ends: ours wrap only in pickers whose
  host turns it on.
- Where a picker's keyboard focus starts is decided by the stack for
  every picker pushed on it: `modal.Stack.SetPickerStart(global, rules)`
  with `global` one of `modal.PickerStartOwn` ("normal": each picker's own
  `StartInFilter`), `PickerStartList` ("all-normal") or
  `PickerStartFilter` ("filter"), and `[]modal.PickerStartRule`
  (`{match: modal ID glob, start: "list"|"filter"}`) whose first match
  wins over `global` for that picker. `modal.FilterStarter`
  (`SetStartInFilter`) is implemented by `PickerModal`, `PaletteModal` and
  `PathPickerModal`, so the library's own enum and ref pickers follow it
  too. Nothing changes until a host calls `SetPickerStart`.
- Modal sizes are data. `widgets/modal/sizes.json` holds one row per
  modal kind (`picker`, `palette`, `pathpicker`, `markdown`, `form`,
  `content`, `confirm`, `commandline`) with its width and height as
  percents of the terminal and a `sizing` (`fixed`, `content`, or empty:
  fixed while the host's policy is on). `modal.DefaultSizes`,
  `modal.SizeRule` (`match` by modal ID glob or `kind`), `modal.Kinded`
  (`ModalKind()`, implemented by every adapter). The adapters take their
  kind's row as frame defaults instead of literals (same sizes as before,
  except the enum picker, which now uses the picker row: 64x70 instead of
  50x60). `modal.Stack.SetSizes(rules, fixed)`: a host row matching a
  modal overrides its own size, and with `fixed` on every modal whose kind
  row has an empty `sizing` and no height of its own (forms, content
  modals) gets the row's height, so filtering or scrolling it never resizes
  it and a terminal resize scales it. `Stack.View(m, w, h)` draws one modal
  with the sizes applied; `Stack.Views` applies them to every modal.
  Confirmation dialogs and the command line keep their content height
  (row `sizing: "content"`): their content never changes while open.
  Nothing changes until a host calls `SetSizes`.
- Any modal can become a page: `modal.CmdTab` (`modal.tab`, in
  `modal.CommandSpecs`). `Stack.HandleTop(cmd)` offers a command to the top
  modal and answers `modal.tab` for every modal kind that does not handle
  it itself with `Result{Handled, Detach}` (new `Result.Detach`).
  `Stack.Detach(s)` takes the top modal and its frame off the stack without
  calling `OnClose`, and `modal.Docked(overlay)` turns the modal's overlay
  into a page body (the same node as a bordered, flexing panel without the
  overlay's size props), so a host shows the very same modal object, with
  its state, keys and actions, as a page after the overlay is gone.

## v1.33.0

- One motion contract for every content component. `traits.Navigable`
  (`HandleMotion(core.Command) bool`) is implemented by table, tree, picker,
  markdown, diff, form, bindings, palette, pathpicker and
  `modal.ContentModal`; each widget's `HandleCommand` now routes its motion
  commands through `HandleMotion` (one path), with the arithmetic in
  `traits.ViewportStep` / `traits.MotionStep`. `traits.TargetRegistry`
  (`Register`, `Get`, `Dispatch(ids, cmd)`, same shape as `FilterRegistry`)
  lets a host send a motion to the focused target by node ID;
  `ui.TargetPath(root, focusID)` gives the IDs to offer it to, innermost
  first. `traits.TraitCommands` / `traits.TraitsHandle` read the commands a
  trait's default rows run; `traits.MotionEdgeFacts` gives the block and
  section edge facts.
- Default traits per kind, as data: `ui/kind_traits.json` (loaded into
  `ui.KindTraits`, a `map[string]ui.KindSpec`; `ui.DefaultKindTraits`,
  `ui.ParseKindTraits`) gives table, tree, picker and form `nav` and
  `scroll`, and `scroll` containers `scroll`; text, markdown, input,
  terminal, progress and raw declare none, each with a note. A focusable
  node (any node, for `scroll`) that declares no `Traits` gets its kind's
  traits in its context frames (`ViewNode.EffectiveTraits`); an explicit
  empty `Traits` still means none. Visible change: such nodes now carry
  `trait.nav` / `trait.scroll` frames, so trait rows a consumer installs
  (and their hints) apply there. Opt out with `ui.KindDefaultTraits = false`
  (default true).
- Generic node adapter: `ui.NodeTargets` (`Bind`, `Observe`, `Get`) gives a
  node drawn without a widget model (a raw table, tree, picker or form in
  `ui.page` JSON, a `scroll` container) a `ui.NodeTarget` keyed by node ID
  that owns its cursor and viewport state, handles its traits' motions
  through `traits.ViewportStep`, writes the cursor prop, the `offset` prop
  (while a `motion.scroll.*` holds it) and the viewport facts into a copy
  of the node, and registers itself in a `traits.TargetRegistry`. Hosts opt
  in by calling `Bind`; nothing changes until they do.
- Table and tree declare `traits.TraitMotion` (they already handled `}`/`{`
  over groups and top-level subtrees); markdown and diff declare `nav` and
  `motion` beside `scroll` (they already handled `j`/`k`/`G` and `}`/`{`).
  Table, tree, markdown and diff nodes carry `atFirstBlock`, `atLastBlock`,
  `atFirstSection`, `atLastSection` facts.
- The picker (and the palette, through its list) implements
  `traits.Filterable` over its query, matching the `filter` trait its node
  already declared.
- `traits/bindings.json`: the `nav` trait gains `g g` -> `motion.top`
  (core's standard key), beside `T` and `home`.
- Form `j`/`k`/`g g`/`G` go through `traits.ViewportStep`, so a count
  (`5j`) now moves five fields. `modal.ContentModal` focus motions go through
  `traits.ViewportStep`; `motion.scroll.*` fall through to the content's own
  targets.
- Forms scroll by line: `ctrl+e` / `ctrl+y` (`motion.scroll.down` / `.up`,
  with counts) move a form's view one row while the active field stays,
  until it would leave the `ScrollOff` margin, then it moves with the view,
  as in every list. `form.Model` gains `Offset` (the first drawn nav row,
  kept through `traits.ViewportStep` by every viewport motion) and
  `OffsetHeld`: a scroll motion holds the offset and `View` emits it as the
  node's `offset` prop (and in the cache key); the next motion of any other
  kind releases it. A form that never gets a scroll motion emits no `offset`
  and draws exactly as before. `ui/draw_form.go` honours an explicit
  `offset` prop as trees and tables do: it names a visual row, the window
  starts at that row's first drawn line, moves only to keep the active
  control inside, and is remembered so the stateful follow carries on from
  it; this also lets `ui.NodeTarget` scroll a raw form node. The stateless
  opt-out is unchanged.
- Forms move by blocks: `}` / `{` (`motion.block.*`, `motion.object.next` /
  `.prev` with `object` `block` or `section`, with counts) go to the next and
  previous group header of a grouped form, at any nesting level in drawing
  order (`{` inside a group goes to its header first; a folded group is one
  row). In a flat form the blocks are the repeatable fields (their items
  and "+ Add" row); a flat form without any answers `}` / `{` with no move
  and `atFirstBlock` / `atLastBlock` true. `form.Model.MotionNodes` exposes
  the rows as `traits.MotionNode`s. The form node now declares
  `traits.TraitMotion` beside `nav` and `scroll`, and carries the
  `atFirstBlock`, `atLastBlock`, `atFirstSection`, `atLastSection` facts.
- `[` and `]` are reserved for changing pages (`page.prev` / `page.next`):
  the `motion` trait's default rows no longer bind `] ]`
  (`motion.object.next` with `object: section`), `[ [`
  (`motion.object.prev` with `object: section`), `] s` (`motion.same.next`)
  or `[ s` (`motion.same.prev`). The verbs stay registered
  (`traits.MotionCommandSpecs`) and keep working from a palette, a CLI or a
  consumer's own `bindings.json` row; rebind them there if you used these
  keys. `TestBracketKeysOnlyChangePages` (root) fails on any default row in
  the library's JSON binding files or `core.StandardBindings` that binds `[`
  or `]` to another command.
- Tests: `TestTraitContract` (root) and `TestEveryKindDeclaresTraits` /
  `TestKindTraitsHonoured` (ui) fail when a widget or kind declares a motion
  trait whose commands it does not honour, or a new leaf kind has no row in
  the kind table. Nothing is pending.

## v1.32.0

- Forms adopt the list traits: a tall form windows through the renderer's
  stateful scroll follow and keeps `Renderer.ScrollOff` (or the `scrollOff`
  prop) lines around the active control; `Renderer.StatelessScrollFollow` or
  the `followStateless` prop keep the old flush-to-bottom window byte for
  byte. `form.Model.PageSize` and `ScrollOff` drive `motion.half.*` and
  `motion.page.*`; `form.Model.FilterSpec` makes the form filterable
  (`traits.Filterable`, non-matching fields leave the drawn and nav rows,
  values and Submit untouched).
- Grouped forms: `form.Model.GroupBy` `"prefix"` groups fields by the text
  before the first dot; the new `"prefix-full"` (`form.GroupPrefixFull`)
  groups them by everything before the last dot and nests the groups as an
  outline by dotted prefix (`selfHosted.featuresPage.` under `selfHosted.`
  when the parent has fields of its own or more than one child group; a
  chain with one child collapses), at any depth. Headers show the prefix
  with its dot and the count of fields under them, descendants included,
  fold through the existing `tree.fold.*` / `fold.*` commands (folding a
  parent hides its child groups), and stay while filtering when any field
  below matches. `form.Model.GroupShortLabels` (default off) draws each
  field without its group's prefix. `ui.FormGroup` gains `Level`; the form
  node's new `labels` prop maps a field name to its drawn label; theme token
  `form.group` in every built-in theme.
- `traits.ViewportConfigurable` (`SetScrollOff`, `SetViewportHeight`) on
  every list widget (picker, table, tree, markdown, diff, palette, bindings,
  pathpicker, form); `modal.Stack.SetScrollOff` applies one margin to every
  modal now and on later pushes. Pickers and multiline inputs follow the
  cursor with the same padding; `Renderer.SideScrollOff` (default 0) keeps
  columns around the cursor in single-line inputs and form text fields.
  `traits.ScrollConfig.SideScrollOff`, `traits.ScrollRevealX`,
  `traits.FilterRegistry.Each`.
- Layout: a horizontal stack no longer fills the height it is given just
  because one of its children has `Box.Flex` (in a row, Flex weighs the
  width the children share). A stack of one-line rows of
  `[fixed cell, flexible cell]` now keeps its content height; before, two
  or more such stacks in one scroll split the leftover height evenly, so
  a long stack showed only its first rows and a short one got blank lines
  (matomeru's record page drew one field row, 2026-12-03). An HStack
  still fills when a child fills by kind (scroll, table, tree, split,
  terminal, picker) or when the HStack itself has `Box.Flex`.

## v1.30.0

- Boolean badge: `form.Model.BoolStyle` (`checkbox` default, `badge`)
  draws bool fields as an on/off badge; `form.Model.FieldStyles` gives a
  field per-field presentation data (`FieldStyle{Display: "badge", On, Off,
  OnLabel, OffLabel}`), so a two-state enum draws as a badge and
  `form.toggle` moves it between `On` and `Off`. `form.ToggleBadge` /
  `ui.ToggleBadge` build the same badge for rows outside a form. New theme
  tokens `badge.on`, `badge.off` and `badge.ref` in every built-in theme.
  Form facts `fieldStyle`, `boolStyle`, `enumStyle`; props `boolStyle`,
  `enumStyle`, `fieldStyles`.
- Enum autocomplete: `form.pick` on an enum field returns
  `FormResult.PickEnum` (`form.EnumRequest`); `modal.FormModal` answers it
  with `modal.EnumPicker`, a type-to-filter picker (pinned "unset" row when
  the field is optional) that sets the field through
  `form.Model.SetChoice` and runs `OnChange`. `form.BindingRows()`
  (embedded `widgets/form/bindings.json`) binds enter on an enum field to
  `form.pick`, guarded by `settings.form.enumAutocomplete != false`;
  `form.cycle`/`form.toggle` still cycle. `form.Model.EnumStyle = "value"`
  draws only the chosen value with a `▾`.
- Nested picker (a prop on the existing picker): `picker.Model.Children`
  (`func(Item) (picker.Level, bool)`) makes any picker nested; items with
  `Item.HasChildren` drill in place (`picker.drill`, or confirm when
  `DrillOnConfirm`), `picker.back` steps out one level and refocuses the
  item. `Depth`, `Crumbs`, `DrillInto`, `DrillFocused`, `StepOut`. The node
  title becomes a breadcrumb (`PickerModal` frame too), drillable rows end
  in `›`, and the node declares trait `nested` with facts `nestedPicker`,
  `pickerDepth`, `pickerPath`, `canDrillDown`, `canStepBack`, `queryEmpty`.
  Trait rows (`traits/bindings.json`, `nested`): `l`/`right` drill, `h`/
  `left`/`backspace`/`esc` step out (picker mode); `right` drill and
  `left`/`backspace` step out on an empty query (picker-filter mode). A
  flat picker is unchanged. A `PickerModal` create row applies at the root
  only.
- Modal stack display: `modal.Stack.Views(w, h, under)` returns every
  modal's overlay with the levels under the top drawn as `overlap` (default,
  as an app drawing each modal gets today), `hidden` (top only) or
  `visible` (each lower level a step larger, framed with the
  `unfocused.border` token, so levels nest outward around the focused
  top). Picker-in-picker and picker-from-form use the existing
  `Result.Push`; a pick inside the top level never closes the ones under
  it and esc closes one level.
- Ref picker: `modal.NewRefPicker(RefPickerOptions) *PickerModal`, a nested
  picker: the kinds (nouns) at the root drill into their records
  (`StartKind` opens drilled in); single fields are set, many-valued fields
  add/remove (enter or space); `refpicker.remove` (`x`) and
  `refpicker.clear` (`X`) from `modal.BindingRows()`; `modal.CommandSpecs()`
  describes them and `picker.drill`/`picker.back`. Data comes from the
  app's `modal.RefResolver` (`RefKindChoices`, `RefItems`; optional
  `RefTitler`); every change is a `modal.RefChange` to `OnChange`. Current
  refs show as chips (`modal.RefChips`, tone `ref`). `CloseOnPick` closes
  the picker on a pick (default: stay open until esc).

## v1.29.0

- Search trait (`traits/search.go`): `TraitSearch`, `SearchState` (query,
  mode, scope, direction, matches, index, wrapped), `SearchStep(state,
  steps, wrap)`, `SearchFrom(matches, cursor, dir)` (first match at or after
  the cursor) and `SearchFacts` (`searching`, `hasSearch`, `searchQuery`,
  `searchMode`, `searchScope`, `searchError`, `matchCount`, `matchIndex`,
  `searchWrapped`).
- `Matcher.MatchRanges` and `MultiMatcher.MatchRanges` return every
  occurrence as rune ranges, per match mode; `MatchRunes` is unchanged.
  `traits.MergeRanges` merges overlapping ranges.
- `traits.FilterForest`: one generic keep-ancestors walk over any node type,
  marking ancestors kept for context. The tree widget's filter uses it.
- Trait rows are data: `traits/bindings.json` (embedded). New
  `TraitBindingRows`, `ParseTraitBindingRows` and `AllTraitBindings`;
  `DefaultTraitBindings` reads the file. New rows: `/` and `\` choose filter
  or search by the setting `keys.slash` (`component` default when unset:
  collections filter on `/`, text searches; `search`; `filter`); `n`/`N`
  step search matches (`search.next/prev {steps: $count}`) or, with only a
  filter, the filtered rows; `ctrl+x` clears a kept filter; `ctrl+l` in the
  `search` line keeps the search as a filter (`filter.set`) and in the
  `filter` line also searches it (`search.set`).
- When guards read settings: `core.Keymap.Settings` (a `SettingsSource`)
  exposes `settings.<dotted.key>`; `core.NestSettings` nests dotted keys.
- `ui.IsCollectionKind`; trait frames carry the fact `collection` (from the
  node kind, unless the node sets it).
- Theme tokens `filter.match`, `filter.context`, `search.match`,
  `search.current`, `badge.filter`, `badge.search`.
- New package `query`: the field-addressable query model, moved from
  matomeru `data/query_expr.go`, `query_draft.go`, `query_labels.go` and
  `preset.go` with no app words. `query.Spec` (text clause, clause tokens,
  multi-key `Sort`, multi-level `Group`; old `groupBy`/`sortBy`/`sortDir`/
  `groupSortDir` JSON still reads), clause operators `in`, `all`, `eq`,
  `contains`, `prefix`, `regex`, `fuzzy`, `empty`, `notEmpty`, `gt`, `gte`,
  `lt`, `lte`, `between`, `within`; `Compile`/`CompileAt` give one
  `Compiled` with `Match`, `Less`, `Order`, `GroupKeys`, `Run` over a
  `Getter` or `FieldProvider`; `ParseText`/`FormatText` (one text form for
  the `/` line, CLI, MCP and chips); `Draft` (multi-key sort, nested
  groups, a clause operator for the next clause); `FieldDef`, `FieldSet`
  and its registry and JSON loader; field types as data in embedded
  `query/types.json` (`RegisterTypes` adds an app's own); `Labeler`,
  `ClauseLabel`, `Summary`; `Preset` and a file-backed `PresetStore`.
- Trees answer field queries (Q3, tree part): `tree.Node.Fields` and
  `ui.TreeNode.Fields` carry the values a query reads; `tree.NodeGetter`
  answers them (plus `label`, `id` and `query.AnyField`). `tree.Model`
  embeds `QueryState` (`Spec`, `QueryFields`, `GroupPlacement`;
  `SetQuerySpec`, `SetGroupPlacement`, `QueryFieldDefs`):
  - the spec's text and clauses narrow through `traits.FilterForest`,
    keeping the ancestors of matches, together with `Query` and `RowFilter`;
  - its sort keys order siblings within each parent (with none, the tree's
    own order);
  - its group keys add virtual group nodes, id
    `group:<field>=<value>@<parent>`, with a count badge, the `⊞` icon, the
    theme token `query.group` and the facts `queryGroup`, `groupField`,
    `groupKey`, `groupItemCount`. Placement is data: `parent` (default;
    each parent's children grouped under it) or `root` (groups at the top,
    matching nodes with their ancestor path as meta). Several group keys
    nest. A sibling list where no node has the field stays ungrouped; the
    no-value group is last; a node a multi-valued field puts in several
    groups keeps its ID in the first and gets `<id>@<group id>` in the
    others. Folds work on group nodes and survive `SetNodes`.
  - Tree facts `queried`, `hasQueryFilter`, `sortCount`, `groupCount`,
    `groupPlacement`, `queryGroup`. The zero `QueryState` changes nothing.
- `ui.FilterSpec` gains `fieldSet`, `fieldDefs` and `group {placement}`
  (`FilterSpec.QueryFields`, `FilterSpec.GroupPlacement(fallback)`); `ui`
  may import `query`. Theme token `query.group`.

## v1.28.0

- Drawn items: `layout.Solved.Items` (`map[string]layout.ItemSet`, each with
  `Cursor` and `[]layout.Item{Index, Rect, Text}`) lists the rows, entries and
  fields that `ui.Render` drew inside tables, trees, forms and pickers, at
  their screen cells and in each node's own cursor space. Kept through the
  subtree cache and scroll viewports.
- Focus hints over everything on screen: `hints.TargetsFromView(tree, solved,
  focusID)` walks the view tree once and returns a labelled target for every
  titled container holding focus stops (`KindContainer`), every focus stop
  (`KindFocus`) and every drawn row or field (`KindItem`), in reading order.
  `Target` gains `Owner`, `Index`, `Cursor`, `Place` and `Container`;
  `Target.Steps()` gives the commands that land on it (`focus.to` plus
  `motion.down`/`motion.up` with a count); `hints.Locate`, `PaintLocated` and
  `RenderLocated` paint labels where rows are drawn now. `ViewOverlay`
  prefixes an entry with its `Place` when set.
- `tea.Shell.Decorate(ui.Frame, layout.Solved) ui.Frame`: an optional hook that
  rewrites each rendered frame before it is shown and recorded.
- Row-filter hook: `traits.RowFilter` (`Key`, `Label`, `Match func(RowSubject) bool`)
  and `traits.RowFilterable`, implemented by `table.Model`, `tree.Model` and
  `picker.Model` (`RowFilter` field, `SetRowFilter`, `ActiveRowFilter`). An app
  narrows any of them by its own predicate (for example a compiled Zero-Field
  query) without rebuilding rows; it ANDs with the text query. `RowSubject`
  has one shape for every model (`ID`, `Ref`, `Scope`, `Fields`, `Facts`,
  `Data`, `Text`). A tree keeps the ancestors of matches. Facts:
  `rowFilterActive`, `rowFilterKey`, `rowFilterLabel`, and while active
  `rowFilterMatches` / `rowFilterTotal`. `FilterRegistry.SetRowFilter` /
  `RowFilterOf` reach a registered list; `FilterRegistry.Facts` adds
  `rowFilterable` / `rowFilterActive`. No change when no row filter is set.
- `tree.Model.FlatMatches` (fact `flatMatches`, default off) lists the nodes
  that pass the text query and the row filter as flat roots instead of the
  tree shape.

## v1.27.0 (2026-12-01)

- Key aliases: a binding row `{"keys": [K], "as": T}` makes K act as T
  (`core.Binding.As`, `Widget`; `core/keyalias.go`). An explicit row for K
  wins; T resolves from the start (cancel key, layers, prefixes); when T
  reaches no keyed row, K resolves unchanged; one hop. Traces carry
  `AliasOf` and `Alias`. `core.Resolution` gains `Key`/`Text`, the key a
  passthrough widget receives. `config.CheckBindings` and
  `bindings.AnalyzeBindings` report bad alias rows (errors) and
  `alias-chain` / `alias-shadowed` (warnings); `binding list`, the binding
  editor and the bindings help show alias rows as `= T`.
- `config.DefaultAliases()` (data in `config/aliases.json`): `ctrl+[` = esc,
  left/down/up/right = h/j/k/l, `ctrl+h` = backspace, `ctrl+i` = tab,
  `ctrl+m` = enter. The CLI picker and the widgets example append them; apps
  append them to their base rows.
- Tree labels as Markdown: `ui.KindTree` props `labelFormat` (`plain`
  default, `markdown`) and `labelFormatCursor` (`rendered` default, `raw`:
  the selected row shows its raw text, Vim 'concealcursor' without n). A
  row with no `LabelRuns` of its own renders its label's inline Markdown
  (bold, italics, code, links, with markers dropped); the row being edited
  always shows its raw `EditValue`; `NodeLinks` returns the row's Markdown
  links. `widgets/tree.Model.LabelFormat` / `LabelFormatCursor` set the
  props. New `ui.MarkdownInlineRuns`; Markdown pages and tree labels share
  one inline scanner (`ui/markdown_runs.go`).
- Theme: `md.em` is italic as well as `info` coloured; `md.bold` no longer
  sets a foreground, so bold text in a dimmed (done) row stays dim.
- `ui.ExportMarkdown(ViewNode)`: any page as Markdown. Titles become
  headings, tree rows with children become `<details>` blocks (open when
  expanded, closed when folded), tables become GFM tables, text runs and
  Markdown nodes keep their inline Markdown. `ui.InlineRunsMarkdown` writes
  runs back as inline Markdown.

## v1.26.0

- Fix: a `KindScroll` container anchors its window to an item's identity, not
  to a stored offset. Each frame remembers an anchor (the focus target, else
  the current item, else the first row at the window top) and the screen row
  it was drawn on; the next frame finds it by ID and keeps it there, so rows
  added or removed above it no longer push it out of view. While the focus is
  outside the container, the current item (the last descendant whose
  `anchorFact` fact is true, default `active`) is kept in view. New props:
  `scrollAnchor` (bool, default true; false keeps the plain remembered offset)
  and `anchorFact` (string; "" turns the current-item follow off). New pure
  helper `traits.ScrollAnchor`.
- Fix: when the focused node leaves the view tree (archived, deleted,
  filtered away), `tea.Shell` moves the focus to its nearest neighbour in the
  previous frame's focus order (the next surviving node, else the previous
  one) instead of keeping a focus that no longer exists. `Shell.KeepRemovedFocus`
  restores the old behaviour.
- Fix: a `KindTable` or single-line `KindTree` with an explicit `offset` prop
  still draws its selected row: the offset moves the least it takes to keep
  the selection inside the drawn window (a widget's page size can lag the
  drawn height).

- Breaking: remove `core.Binding.Hidden` (JSON `hidden`). Help and
  `binding list` now show every binding; `binding list --all` is gone. A
  footer shows a binding when its `Hint` is non-empty, so the secondary
  aliases in `traits.DefaultTraitBindings`, `input.ReadlineBindings` and the
  CLI picker now carry an empty `Hint` instead of `Hidden: true`. Callers drop
  `Hidden: true` and clear `Hint` on bindings a footer should not list.
- `widgets/picker` declares `traits.TraitSelect` and handles the standard
  `select.*` commands (marks and visual range) in `MultiSelect` mode.
- The palette's empty placeholder is a real empty picker, so it declares the
  same traits as a filled one.
- Add `AGENTS.md` with the Constitutional Laws and the library boundary, and
  hygiene tests `TestNoHidingOrExclusionProps`,
  `TestCollectionWidgetsDeclareTraits` and `TestNoCodeDefinedPageInstances`.

## v1.24.0 (2026-11-29)

- Add declarative `ViewNode.props.borderToken` and `props.rowToken` using the
  existing theme `tones` map, plus per-row `rowToken` / `RowToken` on tree,
  picker, and table rows. Semantic row styles cover the full width while
  focused selection, inactive selection, and editing retain their contrast.
- Add `props.semanticTokens` (default `true`) to disable semantic border and
  row styling per node. Undefined tokens preserve existing rendering.
