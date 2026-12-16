// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstable

// Import packages
import "maps" // Import the maps package to copy the preset registry.

// Grid defines the border, divider, and junction glyphs for a table.
// The zero value draws no glyphs but retains the usual padding and line breaks.
// A zero or non-printable rune omits its glyph; a space is printable and takes up room.
type Grid struct {
	Hi   rune // The horizontal rule below the header or at an explicit row separator.
	Hb   rune // The horizontal rule at the top and bottom borders.
	Vi   rune // The vertical divider between columns.
	Vb   rune // The vertical rule at the left and right borders.
	Hvi  rune // The junction of an interior horizontal rule and a column divider.
	Hvl  rune // The junction of an interior horizontal rule and the left border.
	Hvr  rune // The junction of an interior horizontal rule and the right border.
	Hvt  rune // The junction of the top border and a column divider.
	Hvb  rune // The junction of the bottom border and a column divider.
	Hvtl rune // The top-left corner.
	Hvbl rune // The bottom-left corner.
	Hvtr rune // The top-right corner.
	Hvbr rune // The bottom-right corner.
}

// These variables provide convenient copies of the built-in grid presets.
// Changing them does not change the presets returned by LookupGrid or AllGrids.
var (
	// EmptyGrid omits all grid glyphs.
	EmptyGrid = Grid{}

	// The DoubleBorderGrid has a double-lined border.
	DoubleBorderGrid = Grid{
		Hi:   '\u2500', // horizontal inside				─
		Hb:   '\u2550', // horizontal border				═
		Vi:   '\u2502', // vertical inside					│
		Vb:   '\u2551', // vertical border					║
		Hvi:  '\u253C', // horizontal vertical inside		┼
		Hvl:  '\u255F', // horizontal vertical left			╟
		Hvr:  '\u2562', // horizontal vertical right		╢
		Hvt:  '\u2564', // horizontal vertical top			╤
		Hvb:  '\u2567', // horizontal vertical bottom		╧
		Hvtl: '\u2554', // horizontal vertical top left		╔
		Hvbl: '\u255A', // horizontal vertical bottom left	╚
		Hvtr: '\u2557', // horizontal vertical top right	╗
		Hvbr: '\u255D', // horizontal vertical bottom right	╝
	}

	// DoubleHorizontalGrid draws double horizontal and single vertical lines.
	DoubleHorizontalGrid = Grid{
		Hi:   '\u2550', // horizontal inside				═
		Hb:   '\u2550', // horizontal border				═
		Vi:   '\u2502', // vertical inside					│
		Vb:   '\u2502', // vertical border					│
		Hvi:  '\u256A', // horizontal vertical inside		╪
		Hvl:  '\u255E', // horizontal vertical left			╞
		Hvr:  '\u2561', // horizontal vertical right		╡
		Hvt:  '\u2564', // horizontal vertical top			╤
		Hvb:  '\u2567', // horizontal vertical bottom		╧
		Hvtl: '\u2552', // horizontal vertical top left		╒
		Hvbl: '\u2558', // horizontal vertical bottom left	╘
		Hvtr: '\u2555', // horizontal vertical top right	╕
		Hvbr: '\u255B', // horizontal vertical bottom right	╛
	}

	// The DoubleVerticalGrid has double-lined vertical lines.
	DoubleVerticalGrid = Grid{
		Hi:   '\u2500', // horizontal inside				─
		Hb:   '\u2500', // horizontal border				─
		Vi:   '\u2551', // vertical inside					║
		Vb:   '\u2551', // vertical border					║
		Hvi:  '\u256B', // horizontal vertical inside		╫
		Hvl:  '\u255F', // horizontal vertical left			╟
		Hvr:  '\u2562', // horizontal vertical right		╢
		Hvt:  '\u2565', // horizontal vertical top			╥
		Hvb:  '\u2568', // horizontal vertical bottom		╨
		Hvtl: '\u2553', // horizontal vertical top left		╓
		Hvbl: '\u2559', // horizontal vertical bottom left	╙
		Hvtr: '\u2556', // horizontal vertical top right	╖
		Hvbr: '\u255C', // horizontal vertical bottom right	╜
	}

	// The DoubleGrid has a double-lined grid.
	DoubleGrid = Grid{
		Hi:   '\u2550', // horizontal inside				═
		Hb:   '\u2550', // horizontal border				═
		Vi:   '\u2551', // vertical inside					║
		Vb:   '\u2551', // vertical border					║
		Hvi:  '\u256C', // horizontal vertical inside		╬
		Hvl:  '\u2560', // horizontal vertical left			╠
		Hvr:  '\u2563', // horizontal vertical right		╣
		Hvt:  '\u2566', // horizontal vertical top			╦
		Hvb:  '\u2569', // horizontal vertical bottom		╩
		Hvtl: '\u2554', // horizontal vertical top left		╔
		Hvbl: '\u255A', // horizontal vertical bottom left	╚
		Hvtr: '\u2557', // horizontal vertical top right	╗
		Hvbr: '\u255D', // horizontal vertical bottom right	╝
	}

	// The RoundGrid has rounded corners.
	RoundGrid = Grid{
		Hi:   '\u2500', // horizontal inside				─
		Hb:   '\u2500', // horizontal border				─
		Vi:   '\u2502', // vertical inside					│
		Vb:   '\u2502', // vertical border					│
		Hvi:  '\u253C', // horizontal vertical inside		┼
		Hvl:  '\u251C', // horizontal vertical left			├
		Hvr:  '\u2524', // horizontal vertical right		┤
		Hvt:  '\u252C', // horizontal vertical top			┬
		Hvb:  '\u2534', // horizontal vertical bottom		┴
		Hvtl: '\u256D', // horizontal vertical top left		╭
		Hvbl: '\u2570', // horizontal vertical bottom left	╰
		Hvtr: '\u256E', // horizontal vertical top right	╮
		Hvbr: '\u256F', // horizontal vertical bottom right	╯
	}

	// The SimpleGrid has single grid lines
	SimpleGrid = Grid{
		Hi:   '\u2500', // horizontal inside				─
		Hb:   '\u2500', // horizontal border				─
		Vi:   '\u2502', // vertical inside					│
		Vb:   '\u2502', // vertical border					│
		Hvi:  '\u253C', // horizontal vertical inside		┼
		Hvl:  '\u251C', // horizontal vertical left			├
		Hvr:  '\u2524', // horizontal vertical right		┤
		Hvt:  '\u252C', // horizontal vertical top			┬
		Hvb:  '\u2534', // horizontal vertical bottom		┴
		Hvtl: '\u250C', // horizontal vertical top left		┌
		Hvbl: '\u2514', // horizontal vertical bottom left	└
		Hvtr: '\u2510', // horizontal vertical top right	┐
		Hvbr: '\u2518', // horizontal vertical bottom right	┘
	}

	// The BoldGrid has bold border lines.
	BoldGrid = Grid{
		Hi:   '\u2500', // horizontal inside				─
		Hb:   '\u2501', // horizontal border				━
		Vi:   '\u2502', // vertical inside					│
		Vb:   '\u2503', // vertical border					┃
		Hvi:  '\u253C', // horizontal vertical inside		┼
		Hvl:  '\u2520', // horizontal vertical left			┠
		Hvr:  '\u2528', // horizontal vertical right		┨
		Hvt:  '\u252F', // horizontal vertical top			┯
		Hvb:  '\u2537', // horizontal vertical bottom		┷
		Hvtl: '\u250F', // horizontal vertical top left		┏
		Hvbl: '\u2517', // horizontal vertical bottom left	┗
		Hvtr: '\u2513', // horizontal vertical top right	┓
		Hvbr: '\u251B', // horizontal vertical bottom right	┛
	}

	// The InterruptedGrid has interrupted grid lines.
	InterruptedGrid = Grid{
		Hi:   '\u254C', // horizontal inside				╌
		Hb:   '\u254D', // horizontal border				╍
		Vi:   '\u254E', // vertical inside					╎
		Vb:   '\u254F', // vertical border					╏
		Hvi:  '\u253C', // horizontal vertical inside		┼
		Hvl:  '\u2520', // horizontal vertical left			┠
		Hvr:  '\u2528', // horizontal vertical right		┨
		Hvt:  '\u252F', // horizontal vertical top			┯
		Hvb:  '\u2537', // horizontal vertical bottom		┷
		Hvtl: '\u250F', // horizontal vertical top left		┏
		Hvbl: '\u2517', // horizontal vertical bottom left	┗
		Hvtr: '\u2513', // horizontal vertical top right	┓
		Hvbr: '\u251B', // horizontal vertical bottom right	┛
	}

	// The DashedGrid has dashed grid lines.
	DashedGrid = Grid{
		Hi:   '\u2504', // horizontal inside				┄
		Hb:   '\u2505', // horizontal border				┅
		Vi:   '\u2506', // vertical inside					┆
		Vb:   '\u2507', // vertical border					┇
		Hvi:  '\u253C', // horizontal vertical inside		┼
		Hvl:  '\u2520', // horizontal vertical left			┠
		Hvr:  '\u2528', // horizontal vertical right		┨
		Hvt:  '\u252F', // horizontal vertical top			┯
		Hvb:  '\u2537', // horizontal vertical bottom		┷
		Hvtl: '\u250F', // horizontal vertical top left		┏
		Hvbl: '\u2517', // horizontal vertical bottom left	┗
		Hvtr: '\u2513', // horizontal vertical top right	┓
		Hvbr: '\u251B', // horizontal vertical bottom right	┛
	}

	// The DottedGrid has dotted grid lines.
	DottedGrid = Grid{
		Hi:   '\u2508', // horizontal inside				┈
		Hb:   '\u2509', // horizontal border				┉
		Vi:   '\u250A', // vertical inside					┊
		Vb:   '\u250B', // vertical border					┋
		Hvi:  '\u253C', // horizontal vertical inside		┼
		Hvl:  '\u2520', // horizontal vertical left			┠
		Hvr:  '\u2528', // horizontal vertical right		┨
		Hvt:  '\u252F', // horizontal vertical top			┯
		Hvb:  '\u2537', // horizontal vertical bottom		┷
		Hvtl: '\u250F', // horizontal vertical top left		┏
		Hvbl: '\u2517', // horizontal vertical bottom left	┗
		Hvtr: '\u2513', // horizontal vertical top right	┓
		Hvbr: '\u251B', // horizontal vertical bottom right	┛
	}
)

// gridPresets holds the original built-in styles by name and is never modified after initialization.
var gridPresets = map[string]Grid{
	"EmptyGrid":            EmptyGrid,            // No grid glyphs.
	"DoubleBorderGrid":     DoubleBorderGrid,     // Double outer border.
	"DoubleHorizontalGrid": DoubleHorizontalGrid, // Double horizontal lines.
	"DoubleVerticalGrid":   DoubleVerticalGrid,   // Double vertical lines.
	"DoubleGrid":           DoubleGrid,           // Double lines throughout.
	"RoundGrid":            RoundGrid,            // Rounded corners.
	"SimpleGrid":           SimpleGrid,           // Single lines throughout.
	"BoldGrid":             BoldGrid,             // Bold outer border.
	"InterruptedGrid":      InterruptedGrid,      // Interrupted lines.
	"DashedGrid":           DashedGrid,           // Dashed lines.
	"DottedGrid":           DottedGrid,           // Dotted lines.
}

// LookupGrid returns a copy of the built-in grid for name, which is case-sensitive.
// It returns the zero Grid and false if the name is not recognized.
func LookupGrid(name string) (Grid, bool) {
	// Look up the preset without exposing the registry.
	grid, ok := gridPresets[name]
	// Return the preset value and whether it was found.
	return grid, ok
}

// AllGrids returns a new map of built-in preset names to grid values.
// Editing the map or its values does not change the built-in presets.
func AllGrids() map[string]Grid {
	// Copy the registry so callers can modify their own map.
	return maps.Clone(gridPresets)
}
