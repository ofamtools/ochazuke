# Changelog

## Unreleased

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
