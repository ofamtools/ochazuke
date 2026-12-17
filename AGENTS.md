# ochazuke

## Constitutional Laws (Read First — Zero Exceptions)

1. **Complete Transparency:** Zero hidden concepts, zero hidden fields, zero hidden behavior. Every concept in the system — including `noun` itself, `page`, `verb`, `binding`, `trait`, `component`, `setting`, `mode`, `route`, and `field` — is a first-class inspectable noun. Never add hiding/omission props (`FormHidden`, `Hidden`, `OmitFrom*`, `HideIn*`, `SkipIn*`, `InternalOnly`).
2. **The Enabling Principle:** *"the goal of these libraries....is to enable and expose possibilities. not impose rules and limtations."* (owner, 2026-11-19). Expose and enable possibilities; never impose restrictions, gate read access, or hide capabilities.
3. **The Only Exception Is No Exceptions (Instances Are Data, Code Is Only the System):** Never write special cases. Go code defines *only* the system (engines, generic renderers, traits, and the atomic action catalog + I/O adapters). Every **instance** — every noun schema, standard page, view layout, binding, theme, setting, and composed verb — belongs in config/data files loaded through one universal schema and pipeline. Any difference in approach between built-in and user/MCP/extension instances is a violation.
4. **Strict Encapsulation & Method-Only Boundaries (Zero Direct State Access):** Every engine, service, handle, and component class/struct MUST keep 100% of its internal state private (Go: zero exported mutable fields; JS/TS: `#private` fields). Nothing may read or mutate another object's internal state directly — all cross-object and cross-package interaction happens exclusively through exposed functions and methods. Plain immutable value/transfer structs belong only at explicit data seams. Enforce structurally with static AST tests.

ochazuke is the o-family's TUI library: a modal key engine, the ViewNode schema and renderer, traits, and generic widgets. Apps (matomeru/mtm, oden, nabe, the o-* tools) build on it. These rules apply to every change here; family-wide rules live in `~/hub/AGENTS.md`.

## Library boundary

- ochazuke is a system, never an app. It holds engines, generic renderers, traits, widgets and the atomic command catalog. It never holds a concrete page, view layout, noun or app instance; those are data (JSON or JSONC loaded through `config`) owned by the app. Only `examples/` may build instances in Go. `TestNoCodeDefinedPageInstances` fails on a file-scope `ViewNode` value, a parameterless function returning a fixed `ViewNode`, or a function named like a fixed page set (`DefaultPages`, `StandardPage`, ...).
- No app domain words in the library's exported names (`TestLibraryDomainPurity`). A widget takes generic inputs (rows, nodes, items, facts), never an app's types.
- Tiers import downward only, and each package imports only what `deps_test.go` lists (`TestDependencyBoundaries`). `core` does no I/O. `tea` is the only package that imports Bubble Tea.

## Transparency in code

- No struct field may hide or omit something: `FormHidden`, `Hidden`, `OmitFrom*`, `HideIn*`, `SkipIn*` and `InternalOnly` fail `TestNoHidingOrExclusionProps`. There is no allowlist or ceiling for it. Expose everything; let presentation tiers (density, ordering, grouping) be settings, not filters.
- Every collection node (`ui.KindTable`, `ui.KindTree`, `ui.KindPicker`) declares `traits.TraitNav`, `traits.TraitScroll`, `traits.TraitFilter` and `traits.TraitSelect` on its `ViewNode.Traits`, including empty placeholders and fallbacks, so every consumer inherits filter, motion and selection with no setup. `TestCollectionWidgetsDeclareTraits` scans every such literal. A new collection widget builds its node with those traits or reuses an existing widget's `View`.
- Behaviour lives in data: bindings with `when` guards over node `Facts`, theme tokens, schema properties. Do not branch on a widget ID, noun or modal in Go (`TestNoHardcodedWidgetIDs`, `TestViewLayerPurity`-style checks). A built-in instance and a user/MCP/extension instance go through the same schema and pipeline.

## Hygiene

- Name files after their domain (`TestDomainFilenames`); never `wave*`, `sprint*`, `phase*` or `milestone*`.
- Keep non-test files under 1,000 lines (`TestNoGodFiles`) and functions under the cyclomatic limit. The ceilings in `hygiene_ceilings_test.go` only move down; never add or raise one without the owner's approval.
- Every colour comes from the theme by name: colour values live only in a theme's `roles`, tones name roles, and code names tones from `ui/tokens.json`. `TestNoColourLiterals` (`theme_colours_test.go`, via `ui/themecheck`) fails on a hex or ANSI colour, a raw SGR escape or a Lip Gloss colour outside theme data, and on a tone name the token set lacks; justified exceptions go in `theme_colours_allow.json` with a reason. Text styled outside the renderer uses `Theme.SGR(tone)`.
- Build and test serially with `~/bin/heavy env GOWORK=off GOFLAGS=-trimpath go test ...`. Run `gofmt -l .` before committing. Never bypass hooks with `--no-verify`.
