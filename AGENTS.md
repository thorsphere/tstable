# Engineering & AI Collaboration Guidelines

## Architecture and scope

`tstable` is a Go library for rendering plain-text tables from string data. It
supports built-in and custom Unicode grids, configurable padding, multiline
columns, optional sorting, and explicit row separators. See the
[package comment](table.go#L7) and [README](README.md) for the public API and
usage examples.

| Path | Responsibility |
| --- | --- |
| [`table.go`](table.go) | Public `Table` API, input validation, row and separator storage, multiline wrapping, and rendering. |
| [`table_grid.go`](table_grid.go) | Draws horizontal rules and selects border, junction, and vertical glyphs. |
| [`table_grid_definition.go`](table_grid_definition.go) | Defines `Grid` and exposes copies of built-in presets through `LookupGrid` and `AllGrids`. |
| [`table_find.go`](table_find.go), [`table_sort.go`](table_sort.go) | Look up columns by exact header and sort rows by case-insensitive cell value. |
| `table*_test.go` | Cover the public API, lookup, sorting, edge cases, and grid rendering. |
| [`table_util_test.go`](table_util_test.go), [`export_test.go`](export_test.go), [`testdata/`](testdata/) | Provide shared test helpers, test-only access to internals, and golden output. |
| [`example/example.go`](example/example.go) | Runnable examples of built-in and custom grids. |

## Rendering contract

- `Print` returns the rendered text and an error; it does not write to stdout.
  `String` returns the rendered text or the error message.
- Rows stay in insertion order unless sorting is enabled with `SortBy`.
  Rendering sorts stored rows in place by the selected column's value in
  ascending, case-insensitive lexicographic order. Tie order is unspecified.
- `AddSeparator` marks the most recently added row and cannot be combined with
  sorting. A marked final row gets no extra rule before the bottom border.
- Treat spaces, newlines, and grid characters as observable output. Multiline
  wrapping applies to the selected column's header and data. It measures width
  in runes, not bytes or terminal display cells, and collapses whitespace
  between words but preserves whitespace-only cell content.

## Quality and coding style

- **Errors:** Check every returned error and do not panic. Use the appropriate
  `tserr` constructor and wrap errors with context where appropriate.
- **Formatting:** Format Go code with `gofmt`.
- **File header:** Start every `.go` file with the thorsphere copyright notice
  and `SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0`. Follow the
  header in [`table.go`](table.go#L1), including its reference to
  [`LICENSE.md`](LICENSE.md).
- **Imports:** Precede the import block with `// Import packages` and annotate
  every import inline, e.g. `"strings" // Import the strings package for string manipulation.`
- **Declaration comments:** Document all functions (exported or unexported),
  types, and package-level variables and constants. Start each doc comment
  with a complete sentence naming the symbol.
- **Atomic lines:** Comment every call, assignment, branch, and return,
  including defensive steps. Scaffolding such as braces needs no comment.
- **Structs:** Doc comment above every struct declaration, and a purpose
  comment appended to every field line, e.g.
  `ReadTimeout time.Duration // The maximum duration for reading the entire request body.`
- **Types:** State what each instance represents or provides. Explain the zero
  value when its meaning is not obvious.
- **Constants and variables:** For a group, use one doc comment plus an inline
  comment per member. A typed constant group may rely on the type's doc comment.
- **Function doc comments:** Begin with the function name and state the
  contract, not the implementation: what the function returns, or — for
  functions called for side effects — what it does. Refer to named
  parameters and results directly by name, without backquotes. Name
  results in the signature only when the comment must distinguish
  multiple results; otherwise omit them. Use idiomatic openers:
  "returns" for value-plus-error functions, "reports whether" for
  booleans. A comment that merely restates the function name or narrates
  implementation steps does not satisfy this rule — narration belongs on
  the atomic lines inside the body.

## Tests

- Add table-driven unit tests for every new feature or package function in
  the external test package `tstable_test`. Use `tserr.NilFailed`,
  `tserr.NilExpected`, and `tserr.Empty` as appropriate for error assertions;
  use `tserr.EqualStr` for string mismatches and `t.Errorf` for composite values.
  Access unexported behavior through `export_test.go` rather than expanding
  the public API for tests.
- Unit tests must not require installed editors or other external binaries,
  open real network sockets, or call remote services.
- For `Print` rendering tests, use `evalTable` to compare against a fixture in
  [`testdata/`](testdata/). Test `String` directly or through `fmt.Sprint`.
  Avoid relying on tie order in sort fixtures. Review fixture diffs for
  unintended whitespace or grid changes; update them only when the expected
  output changes.

## Validation

Use a Go toolchain that meets the minimum in [`go.mod`](go.mod). For Go changes,
run the relevant checks:

- Build: `go build ./...`
- Test and check that `tstable` package coverage exceeds 85%: `go test -cover ./...`
- Vet: `go vet ./...`
- Format: `gofmt -l .` (must produce no output)

Report which checks ran and note any failures or environment blockers.

## Changes, commits, and review

- Preserve exported signatures and observable behavior by default. In reviews,
  recommend a breaking change only when the benefit justifies the migration
  cost. Label it clearly, explain why, and give consumers migration steps.
- When changing a format or contract, update the affected code, tests,
  fixtures, Go documentation, and [README examples](README.md) together.
- Commits in this repository follow strict Conventional Commits:
  `<type>(<scope>)[!]: <imperative description>` with a header ≤72 characters,
  a mandatory parenthesized scope, a description of at least 3 characters,
  a body wrapped at 72 characters explaining what changed and why, and a
  `BREAKING CHANGE:` footer when consumers must adapt.
- AI-generated code requires human review, hardening, and an optimization pass
  before submission. This is an internal requirement.
- Follow [`CONTRIBUTING.md`](CONTRIBUTING.md) for external feedback. Use Issues
  for bug reports and feature ideas, and Discussions for questions. Direct
  code contributions via pull requests are not accepted.
