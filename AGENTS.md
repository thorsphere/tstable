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
| [`table_grid_definition.go`](table_grid_definition.go) | Defines `Grid`, built-in presets, and `AllGrids`. |
| [`table_find.go`](table_find.go), [`table_sort.go`](table_sort.go) | Look up columns by exact header and sort rows by case-insensitive cell value. |
| [`table_test.go`](table_test.go), [`table_grid_test.go`](table_grid_test.go) | Cover the public API, edge cases, and rendering of grid presets. |
| [`table_util_test.go`](table_util_test.go), [`testdata/`](testdata/) | Provide shared test helpers and expected rendered output. |
| [`example/example.go`](example/example.go) | Runnable examples of built-in and custom grids. |

## Rendering contract

- `Print` returns the rendered text and an error; it does not write to stdout.
  `String` returns the rendered text or the error message.
- Rows stay in insertion order unless `SortBy` is called. Sorting happens at
  render time. `AddSeparator` requires an existing row and cannot be combined
  with sorting.
- Treat spaces, newlines, and grid characters as observable output. Multiline
  wrapping applies to the selected column's header and data, and measures width
  in runes, not bytes or terminal display cells.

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
- **Comments:** Doc comment on every declaration, functions (exported
  and unexported), types, and package-level vars/consts. Narrate defensive
  steps inline: `// If the token is blank, return an error.`,
  `// Return no error to indicate success.`
- **Atomic lines:** Comment every code line that carries behavior of its
  own (a call, assignment, branch, or return). Scaffolding lines (braces,
  bare closures) may go without; const-block members each carry their own
  trailing comment.
- **Structs:** Doc comment above every struct declaration, and a purpose
  comment appended to every field line, e.g.
  `ReadTimeout time.Duration // The maximum duration for reading the entire request body.`
- **Consts, vars, and types:** Doc comments open with a complete sentence
  naming the symbol. A type's doc comment states what each instance
  represents or provides; document the zero value's meaning when it is
  not obvious. Grouped consts or vars carry one doc comment for the
  group plus a short end-of-line comment per member; ungrouped
  declarations carry a full doc comment. Typed constants may lean on the
  type's doc comment instead of a group comment. Vars follow the const
  conventions.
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
- For rendering changes, use `evalTable` to compare output with a fixture in
  [`testdata/`](testdata/). Review fixture diffs for unintended whitespace or
  grid changes; update fixtures only when the expected output changes.

## Validation

Use a Go toolchain that meets the minimum in [`go.mod`](go.mod). For Go changes,
run the relevant checks:

- Build: `go build ./...`
- Test and measure coverage against the >85% target: `go test -cover ./...`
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
  before submission. This is an internal requirement. Follow
  [`CONTRIBUTING.md`](CONTRIBUTING.md) for external feedback; unsolicited code
  pull requests are not reviewed.
