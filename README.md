# tstable

Render plain-text tables with configurable borders, padding, and column wrapping.

[![Go reference](https://pkg.go.dev/badge/github.com/thorsphere/tstable.svg)](https://pkg.go.dev/github.com/thorsphere/tstable)
![GitHub go.mod Go version](https://img.shields.io/github/go-mod/go-version/thorsphere/tstable)
![GitHub release (latest by date)](https://img.shields.io/github/v/release/thorsphere/tstable)
![GitHub Top Language](https://img.shields.io/github/languages/top/thorsphere/tstable)
[![CodeFactor](https://www.codefactor.io/repository/github/thorsphere/tstable/badge)](https://www.codefactor.io/repository/github/thorsphere/tstable)
![OSS Lifecycle](https://img.shields.io/osslifecycle/thorsphere/tstable)

`tstable` draws Unicode borders by default. Choose a built-in grid, define your
own ASCII or Unicode grid, or omit grid characters. Keep rows in insertion order,
group them with separators, or sort them by column.

## Installation

See [`go.mod`](go.mod) for the minimum Go version. To add `tstable` to your module:

```sh
go get github.com/thorsphere/tstable
```

## Quick start

```go
package main

import (
  "fmt"
  "log"

  "github.com/thorsphere/tstable"
)

func main() {
  tbl, err := tstable.New([]string{"Name", "Weapon"})
  if err != nil {
    log.Fatal(err)
  }
  for _, row := range [][]string{{"Gandalf", "Wizard staff"}, {"Aragorn", "Sword"}} {
    if err := tbl.AddRow(row); err != nil {
      log.Fatal(err)
    }
  }
  text, err := tbl.Print()
  if err != nil {
    log.Fatal(err)
  }
  fmt.Print(text)
}
```

```text
  ┌───────────┬────────────────┐
  │  Name     │  Weapon        │
  ├───────────┼────────────────┤
  │  Gandalf  │  Wizard staff  │
  │  Aragorn  │  Sword         │
  └───────────┴────────────────┘
```

`New` requires at least one column, and `AddRow` requires one value per column.
Both reject non-printable characters and copy their input slices, so you can
reuse those slices without changing the stored data.

`Print` returns the rendered string and an error; it does not write to stdout.
`String` returns the rendered table or, if rendering fails, the error message.

## Grids and padding

A table grid has an outside border, a horizontal rule below the header, and vertical dividers between columns. Data rows have no horizontal rule unless you add a separator. Pass a built-in or custom grid value to `SetGrid`:

```go
if err := tbl.SetGrid(tstable.DoubleBorderGrid); err != nil {
	log.Fatal(err)
}
```

The default grid is `SimpleGrid`, with two spaces of padding on each side of a
cell. Use `SetPadding` to change the padding; zero removes it.

`SetGrid` copies the value. To customize a preset, copy it into a local variable, edit it, and pass the result to `SetGrid`. Call `SetGrid` again to apply later edits.

Use `LookupGrid(name)` to look up a preset by its case-sensitive name. It
returns a grid and a boolean indicating whether the name was found. `AllGrids()`
returns a new map of presets; edits to the map do not affect future lookups or
tables.

Exported preset variables such as `SimpleGrid` remain available for direct use, but assigning to them no longer changes the built-in presets or the default used by `New`. Apply a custom default explicitly with `SetGrid` after creating each table.

**Migrating from pointer grids:** Change `SetGrid(&grid)` to `SetGrid(grid)`. If
you already hold a `*Grid`, check it for `nil` before dereferencing it. Use
`tstable.Grid{}` for a grid with no glyphs. Replace `AllGrids[name]` with
`LookupGrid(name)` and use `AllGrids()` to enumerate presets.

<details>
  <summary>See all included grids</summary>

```text
DoubleBorderGrid
  ╔═════════════════════╤════════════════════════════════╤════════════════╗
  ║  Fellowship member  │  Title                         │  Weapon        ║
  ╟─────────────────────┼────────────────────────────────┼────────────────╢
  ║  Aragorn            │  King of Gondor                │  Sword         ║
  ║  Boromir            │  Captain of the White Tower    │  Sword         ║
  ║  Gandalf            │  The Grey                      │  Wizard staff  ║
  ║  Gimli              │  Lord of the Glittering Caves  │  Axe           ║
  ║  Legolas            │  Prince of the Woodland Realm  │  Bow           ║
  ╚═════════════════════╧════════════════════════════════╧════════════════╝
DoubleHorizontalGrid
  ╒═════════════════════╤════════════════════════════════╤════════════════╕
  │  Fellowship member  │  Title                         │  Weapon        │
  ╞═════════════════════╪════════════════════════════════╪════════════════╡
  │  Aragorn            │  King of Gondor                │  Sword         │
  │  Boromir            │  Captain of the White Tower    │  Sword         │
  │  Gandalf            │  The Grey                      │  Wizard staff  │
  │  Gimli              │  Lord of the Glittering Caves  │  Axe           │
  │  Legolas            │  Prince of the Woodland Realm  │  Bow           │
  ╘═════════════════════╧════════════════════════════════╧════════════════╛
DoubleGrid
  ╔═════════════════════╦════════════════════════════════╦════════════════╗
  ║  Fellowship member  ║  Title                         ║  Weapon        ║
  ╠═════════════════════╬════════════════════════════════╬════════════════╣
  ║  Aragorn            ║  King of Gondor                ║  Sword         ║
  ║  Boromir            ║  Captain of the White Tower    ║  Sword         ║
  ║  Gandalf            ║  The Grey                      ║  Wizard staff  ║
  ║  Gimli              ║  Lord of the Glittering Caves  ║  Axe           ║
  ║  Legolas            ║  Prince of the Woodland Realm  ║  Bow           ║
  ╚═════════════════════╩════════════════════════════════╩════════════════╝
RoundGrid
  ╭─────────────────────┬────────────────────────────────┬────────────────╮
  │  Fellowship member  │  Title                         │  Weapon        │
  ├─────────────────────┼────────────────────────────────┼────────────────┤
  │  Aragorn            │  King of Gondor                │  Sword         │
  │  Boromir            │  Captain of the White Tower    │  Sword         │
  │  Gandalf            │  The Grey                      │  Wizard staff  │
  │  Gimli              │  Lord of the Glittering Caves  │  Axe           │
  │  Legolas            │  Prince of the Woodland Realm  │  Bow           │
  ╰─────────────────────┴────────────────────────────────┴────────────────╯
SimpleGrid
  ┌─────────────────────┬────────────────────────────────┬────────────────┐
  │  Fellowship member  │  Title                         │  Weapon        │
  ├─────────────────────┼────────────────────────────────┼────────────────┤
  │  Aragorn            │  King of Gondor                │  Sword         │
  │  Boromir            │  Captain of the White Tower    │  Sword         │
  │  Gandalf            │  The Grey                      │  Wizard staff  │
  │  Gimli              │  Lord of the Glittering Caves  │  Axe           │
  │  Legolas            │  Prince of the Woodland Realm  │  Bow           │
  └─────────────────────┴────────────────────────────────┴────────────────┘
BoldGrid
  ┏━━━━━━━━━━━━━━━━━━━━━┯━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┯━━━━━━━━━━━━━━━━┓
  ┃  Fellowship member  │  Title                         │  Weapon        ┃
  ┠─────────────────────┼────────────────────────────────┼────────────────┨
  ┃  Aragorn            │  King of Gondor                │  Sword         ┃
  ┃  Boromir            │  Captain of the White Tower    │  Sword         ┃
  ┃  Gandalf            │  The Grey                      │  Wizard staff  ┃
  ┃  Gimli              │  Lord of the Glittering Caves  │  Axe           ┃
  ┃  Legolas            │  Prince of the Woodland Realm  │  Bow           ┃
  ┗━━━━━━━━━━━━━━━━━━━━━┷━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━━┷━━━━━━━━━━━━━━━━┛
EmptyGrid

  Fellowship member    Title                           Weapon

  Aragorn              King of Gondor                  Sword
  Boromir              Captain of the White Tower      Sword
  Gandalf              The Grey                        Wizard staff
  Gimli                Lord of the Glittering Caves    Axe
  Legolas              Prince of the Woodland Realm    Bow

DoubleVerticalGrid
  ╓─────────────────────╥────────────────────────────────╥────────────────╖
  ║  Fellowship member  ║  Title                         ║  Weapon        ║
  ╟─────────────────────╫────────────────────────────────╫────────────────╢
  ║  Aragorn            ║  King of Gondor                ║  Sword         ║
  ║  Boromir            ║  Captain of the White Tower    ║  Sword         ║
  ║  Gandalf            ║  The Grey                      ║  Wizard staff  ║
  ║  Gimli              ║  Lord of the Glittering Caves  ║  Axe           ║
  ║  Legolas            ║  Prince of the Woodland Realm  ║  Bow           ║
  ╙─────────────────────╨────────────────────────────────╨────────────────╜
InterruptedGrid
  ┏╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍┯╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍┯╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍┓
  ╏  Fellowship member  ╎  Title                         ╎  Weapon        ╏
  ┠╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┼╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┼╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌╌┨
  ╏  Aragorn            ╎  King of Gondor                ╎  Sword         ╏
  ╏  Boromir            ╎  Captain of the White Tower    ╎  Sword         ╏
  ╏  Gandalf            ╎  The Grey                      ╎  Wizard staff  ╏
  ╏  Gimli              ╎  Lord of the Glittering Caves  ╎  Axe           ╏
  ╏  Legolas            ╎  Prince of the Woodland Realm  ╎  Bow           ╏
  ┗╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍┷╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍┷╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍╍┛
DashedGrid
  ┏┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┯┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┯┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┓
  ┇  Fellowship member  ┆  Title                         ┆  Weapon        ┇
  ┠┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┼┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┼┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┄┨
  ┇  Aragorn            ┆  King of Gondor                ┆  Sword         ┇
  ┇  Boromir            ┆  Captain of the White Tower    ┆  Sword         ┇
  ┇  Gandalf            ┆  The Grey                      ┆  Wizard staff  ┇
  ┇  Gimli              ┆  Lord of the Glittering Caves  ┆  Axe           ┇
  ┇  Legolas            ┆  Prince of the Woodland Realm  ┆  Bow           ┇
  ┗┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┷┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┷┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┅┛
DottedGrid
  ┏┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┯┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┯┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┓
  ┋  Fellowship member  ┊  Title                         ┊  Weapon        ┋
  ┠┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┼┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┈┨
  ┋  Aragorn            ┊  King of Gondor                ┊  Sword         ┋
  ┋  Boromir            ┊  Captain of the White Tower    ┊  Sword         ┋
  ┋  Gandalf            ┊  The Grey                      ┊  Wizard staff  ┋
  ┋  Gimli              ┊  Lord of the Glittering Caves  ┊  Axe           ┋
  ┋  Legolas            ┊  Prince of the Woodland Realm  ┊  Bow           ┋
  ┗┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┷┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┷┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┉┛
```
</details>

### Custom grids

`Grid` has 13 rune fields for borders, dividers, and junctions. A zero or
non-printable rune omits its glyph. A space is printable and takes up room.
`Grid{}` omits all glyphs but preserves padding and line breaks.

| `Hvtl` | `Hb`       | `Hvt` | `Hb`       | `Hvtr` |
|------|----------|-----|----------|------|
| `Vb`   | header_1 | `Vi`  | header_2 | `Vb`   |
| `Hvl`  | `Hi`       | `Hvi` | `Hi`       | `Hvr`  |
| `Vb`   | cell_11  | `Vi`  | cell_12  | `Vb`   |
| `Vb`   | cell_21  | `Vi` | cell_22  | `Vb` |
| `Hvbl` | `Hb`       | `Hvb` | `Hb`       | `Hvbr` |

See [`example/example.go`](example/example.go) for built-in and custom grid examples.

## Multiline Columns

Columns are single-line by default. `SetMultiline` enables wrapping on the first
column whose header matches exactly. `SetMultilineWidth` sets the maximum width
for all wrapped columns. It defaults to 20 runes and must be positive.

```go
if err := tbl.SetMultiline("Weapon"); err != nil {
  log.Fatal(err)
}
if err := tbl.SetMultilineWidth(10); err != nil {
  log.Fatal(err)
}
```

Wrapping applies to the header and data cells. It breaks at word boundaries
when possible, collapses whitespace between words, and preserves whitespace-only
content. Overlong words split at rune boundaries. Width counts runes, not bytes
or terminal display cells, so some Unicode text may not align visually.

## Sorting and separators

Rows stay in insertion order unless you call `SortBy`. For example,
`SortBy("Name")` selects the first column whose header exactly matches `Name`.
Rendering then sorts the stored rows in place in ascending, case-insensitive
lexicographic order. The order of ties is unspecified.

To group rows instead, call `AddSeparator` after adding the last row in a group.
You can add multiple separators. If a marked row is still last when rendered,
the bottom border serves as its separator. A table must have at least one data
row before you can add a separator, and sorting and separators cannot be combined.

## Documentation & Resources

- [Go Package Documentation](https://pkg.go.dev/github.com/thorsphere/tstable) — Complete API reference
- [Open Source Insights](https://deps.dev/go/github.com%2Fthorsphere%2Ftstable) — Dependency analysis

## ⚖️ License & Commercial Usage

Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)

This project is publicly available under the [PolyForm Noncommercial License 1.0.0](LICENSE.md) (`PolyForm-Noncommercial-1.0.0`). That license permits noncommercial purposes and certain uses by qualifying organizations. If your intended use is not permitted by the public license, contact thorsphere for a separate license.

### 💼 Commercial Licensing & Inquiries

To purchase a commercial license or discuss custom terms, please reach out directly:

- 📩 **Contact:** business at thorsphere dot com
- 💬 **Response Time:** Usually within a couple of business days.

*Please include your company name and a brief overview of your use case so I can provide the right licensing details.*
