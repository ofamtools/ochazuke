# Changelog

## v1.24.0 (2026-11-29)

- Add declarative `ViewNode.props.borderToken` and `props.rowToken` using the
  existing theme `tones` map, plus per-row `rowToken` / `RowToken` on tree,
  picker, and table rows. Semantic row styles cover the full width while
  focused selection, inactive selection, and editing retain their contrast.
- Add `props.semanticTokens` (default `true`) to disable semantic border and
  row styling per node. Undefined tokens preserve existing rendering.
