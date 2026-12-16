// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstable

// Import packages
import (
	"strings" // Import the strings package to build horizontal rules and padding.

	"github.com/thorsphere/tserr" // Import the tserr package to construct rendering errors.
	"github.com/thorsphere/tsfio" // Import the tsfio package to convert grid runes to printable strings.
)

// spaces returns the spaces as string for padding. It returns an empty string and an error, if any.
func (t *Table) spaces() (string, error) {
	// Return an empty string and an error if t is nil
	if t == nil {
		return "", tserr.NilPtr()
	}
	// Return an empty string and an error if padding is negative
	if t.padding < 0 {
		return "", tserr.Higher(&tserr.HigherArgs{Var: "padding", Actual: int64(t.padding), LowerBound: 0})
	}
	// Return spaces for padding
	return strings.Repeat(" ", t.padding), nil
}

// writeHLine writes the horizontal rule at position r to b, including its trailing newline.
// Position 0 is the top border and len(t.rows)+1 is the bottom border.
func (t *Table) writeHLine(b *strings.Builder, r int) error {
	// Return an error if t is nil
	if t == nil {
		return tserr.NilPtr()
	}
	// Return an error if b is nil
	if b == nil {
		return tserr.NilPtr()
	}
	// Return an error if width is nil
	if t.width == nil {
		return tserr.NilPtr()
	}
	// Return an error if rows is nil
	if t.rows == nil {
		return tserr.NilPtr()
	}
	// Get the padding that precedes the horizontal rule.
	spaces, e := t.spaces()
	// Return an error if spaces fails
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "spaces", Fn: "table", Err: e})
	}
	// Retrieve the horizontal line rune
	h, e := t.h_rune(r)
	// Return an error if h_rune fails
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "h_rune", Fn: "table", Err: e})
	}
	// Add initial padding to the horizontal line
	b.WriteString(spaces)
	// Iterate width column by column
	for i, w := range t.width {
		// Return an error if width is negative
		if w < 0 {
			return tserr.Higher(&tserr.HigherArgs{Var: "width", Actual: int64(w), LowerBound: 0})
		}
		// Retrieve the horizontal vertical rune
		hv, e := t.hv_rune(r, i)
		// Return an error if hv_rune fails
		if e != nil {
			return tserr.Op(&tserr.OpArgs{Op: "hv_rune", Fn: "table", Err: e})
		}
		// Set width of column i to multiline width if multiline
		if t.multiline[i] {
			// Set multiline width
			w = t.mlwidth
		}
		// Write the junction that precedes this column.
		b.WriteString(hv)
		// Fill the width of this column and its padding with the rule glyph.
		b.WriteString(strings.Repeat(h, t.padding+t.padding+w))
	}
	// Retrieve the horizontal vertical rune at the end of the horizontal line
	hv, e := t.hv_rune(r, len(t.header))
	// Return an error if hv_rune fails
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "hv_rune", Fn: "table", Err: e})
	}
	// Write the junction at the right edge of the rule.
	b.WriteString(hv)
	// End the rule even when it contains no glyphs.
	b.WriteByte('\n')
	// Return nil to indicate success
	return nil
}

// h_rune returns the printable horizontal glyph at rule position r, or an empty
// string if the glyph is omitted. It returns an error for an invalid position or table.
func (t *Table) h_rune(r int) (string, error) {
	// Return an empty string and an error if t is nil
	if t == nil {
		return "", tserr.NilPtr()
	}
	// Return an empty string and an error if r is negative
	if r < 0 {
		return "", tserr.Higher(&tserr.HigherArgs{Var: "row index", Actual: int64(r), LowerBound: 0})
	}
	// Return an empty string and an error if rows is nil
	if t.rows == nil {
		return "", tserr.NilPtr()
	}
	// Maximum number of horizontal grid lines
	rmax := len(t.rows) + 1
	// Return an empty string and an error if r is higher than rmax.
	if r > rmax {
		return "", tserr.Lower(&tserr.LowerArgs{Var: "row index", Actual: int64(r), HigherBound: int64(rmax)})
	}
	// Return the horizontal border grid line rune for the top line or the bottom line
	if (r == 0) || (r == rmax) {
		return tsfio.RuneToPrintable(t.grid.Hb), nil
	}
	// Return the horizontal grid line rune
	return tsfio.RuneToPrintable(t.grid.Hi), nil
}

// hv_rune returns the printable junction at rule position r and column boundary c,
// or an empty string if the glyph is omitted. It returns an error for invalid indices or table state.
func (t *Table) hv_rune(r, c int) (string, error) {
	// Return an empty string and an error if t is nil
	if t == nil {
		return "", tserr.NilPtr()
	}
	// Return an empty string and an error if r is negative
	if r < 0 {
		return "", tserr.Higher(&tserr.HigherArgs{Var: "row index", Actual: int64(r), LowerBound: 0})
	}
	// Return an empty string and an error if c is negative
	if c < 0 {
		return "", tserr.Higher(&tserr.HigherArgs{Var: "column index", Actual: int64(c), LowerBound: 0})
	}
	// Return an empty string and an error if rows is nil
	if t.rows == nil {
		return "", tserr.NilPtr()
	}
	// Return an empty string and an error if header is nil
	if t.header == nil {
		return "", tserr.NilPtr()
	}
	// Maximum number of horizontal grid lines
	rmax := len(t.rows) + 1
	// Maximum number of vertical grid lines
	cmax := len(t.header)
	// Return an empty string and an error if r is higher than rmax
	if r > rmax {
		return "", tserr.Lower(&tserr.LowerArgs{Var: "row index", Actual: int64(r), HigherBound: int64(rmax)})
	}
	// Return an empty string and an error if c is higher than cmax
	if c > cmax {
		return "", tserr.Lower(&tserr.LowerArgs{Var: "column index", Actual: int64(c), HigherBound: int64(cmax)})
	}
	// First horizontal grid line
	if r == 0 {
		// First column
		if c == 0 {
			return tsfio.RuneToPrintable(t.grid.Hvtl), nil
		}
		// Last column
		if c == cmax {
			return tsfio.RuneToPrintable(t.grid.Hvtr), nil
		}
		// Any other column
		return tsfio.RuneToPrintable(t.grid.Hvt), nil
	}
	// Last horizontal grid line
	if r == rmax {
		// First column
		if c == 0 {
			return tsfio.RuneToPrintable(t.grid.Hvbl), nil
		}
		// Last column
		if c == cmax {
			return tsfio.RuneToPrintable(t.grid.Hvbr), nil
		}
		// Any other column
		return tsfio.RuneToPrintable(t.grid.Hvb), nil
	}
	// First column of any other horizontal line
	if c == 0 {
		return tsfio.RuneToPrintable(t.grid.Hvl), nil
	}
	// Last grid line of any other horizontal line
	if c == cmax {
		return tsfio.RuneToPrintable(t.grid.Hvr), nil
	}
	// Any other horizontal vertical grid line
	return tsfio.RuneToPrintable(t.grid.Hvi), nil
}

// vline returns the padding followed by the printable vertical glyph at column
// boundary c. It returns an empty string and an error for an invalid boundary or table.
func (t *Table) vline(c int) (string, error) {
	// Return an empty string and an error if t is nil
	if t == nil {
		return "", tserr.NilPtr()
	}
	// Return an empty string and an error if c is negative
	if c < 0 {
		return "", tserr.Higher(&tserr.HigherArgs{Var: "column index", Actual: int64(c), LowerBound: 0})
	}
	// Return an empty string and an error if header is nil
	if t.header == nil {
		return "", tserr.NilPtr()
	}
	// Get the padding that precedes the vertical glyph.
	spaces, e := t.spaces()
	// Return an error if the padding is invalid.
	if e != nil {
		return "", tserr.Op(&tserr.OpArgs{Op: "spaces", Fn: "table", Err: e})
	}
	// Maximum number of vertical grid lines
	cmax := len(t.header)
	// Return an empty string and an error if c is higher than cmax
	if c > cmax {
		return "", tserr.Lower(&tserr.LowerArgs{Var: "column index", Actual: int64(c), HigherBound: int64(cmax)})
	}
	// Set vertical grid line
	glyph := t.grid.Vi
	// Update vertical grid line for the first or last column
	if (c == 0) || (c == cmax) {
		glyph = t.grid.Vb
	}
	// Prefix the printable glyph with padding, even if the glyph is omitted.
	return spaces + tsfio.RuneToPrintable(glyph), nil
}
