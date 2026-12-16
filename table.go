// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

// Package tstable provides a simple interface for generating customizable ASCII tables.
// Initialize a table using New with a slice of header strings, and append data using AddRow.
// The visual output can be configured by modifying padding (SetPadding) and borders (SetGrid)
// using either built-in presets or a custom Grid configuration.
// Tables preserve insertion order unless SortBy selects a column for sorting.
// Specific columns can be configured for multi-line text wrapping
// using SetMultiline and the maximum width for wrapped lines can be set with SetMultilineWidth.
// The final text representation is generated using Print or String.
package tstable

// Import packages
import (
	"slices"       // Import the slices package to copy input slices.
	"strings"      // Import the strings package to build and split text.
	"unicode/utf8" // Import the utf8 package to count runes.

	"github.com/thorsphere/tserr" // Import the tserr package to construct errors.
	"github.com/thorsphere/tsfio" // Import the tsfio package to validate text.
)

// Table holds a header, data rows, and formatting and sorting settings.
// A table created with New has padding 2, a simple grid, and no sorting.
type Table struct {
	header     []string     // Header as a slice of strings
	rows       [][]string   // Rows as a slice of slices of strings
	width      []int        // Unwrapped content width of each column in runes.
	multiline  []bool       // Whether each column wraps its contents.
	separators map[int]bool // Map of row indices that should have a separator line after them
	key        int          // Column index for sorting, or -1 when sorting is disabled.
	padding    int          // Padding (default 2)
	mlwidth    int          // Maximum width of multiline columns
	grid       Grid         // The table's copy of its grid.
}

// New returns a pointer to a new Table. It expects the header of the table
// h as a slice of strings. It returns nil and an error, if h is nil, has
// zero length or contains non-printable runes. The table stores a copy of h.
// New uses the built-in SimpleGrid preset, independent of the exported SimpleGrid variable.
func New(h []string) (*Table, error) {
	// Return nil and an error if h is nil or h has zero length
	if len(h) == 0 {
		return nil, tserr.Empty("header")
	}
	// Retrieve whether h contains only printable runes with IsPrintable
	p, e := tsfio.IsPrintable(h)
	// Return nil and an error if IsPrintable fails
	if e != nil {
		return nil, tserr.Op(&tserr.OpArgs{Op: "IsPrintable", Fn: "header", Err: e})
	}
	// Return nil and an error if the header contains non-printable runes
	if !p {
		return nil, tserr.NonPrintable("header")
	}
	// Retrieve a new instance of struct Table
	t := &Table{
		padding:    2,                         // default padding
		mlwidth:    20,                        // default maximum width of multiline columns
		grid:       gridPresets["SimpleGrid"], // Copy the built-in simple grid.
		header:     slices.Clone(h),           // Store a copy of the header.
		rows:       make([][]string, 0),       // allocate and initialize rows
		width:      make([]int, len(h)),       // allocate and initialize width
		multiline:  make([]bool, len(h)),      // allocate and initialize multiline
		separators: make(map[int]bool),        // allocate and initialize separators
		key:        -1,                        // set sort key to -1 (no sorting)
	}
	// Iterate over elements of h
	for i, c := range h {
		// Set width of column to number of runes in element c of h
		t.width[i] = utf8.RuneCountInString(c)
	}
	// Return pointer to Table
	return t, nil
}

// AddRow appends a row r at the end of the rows of table t. The row r is provided by a slice of strings. Row r must
// contain the same number of elements as the table header. The order of elements must match
// the order of columns defined by the table header. The table stores a copy of r. It returns
// an error if t is nil, r is nil or empty or if the number of elements in r does not equal the
// number of elements in the table header or if r contains non-printable runes.
func (t *Table) AddRow(r []string) error {
	// Return an error if t is nil
	if t == nil {
		return tserr.NilPtr()
	}
	// Return an error if r is nil or r is empty
	if len(r) == 0 {
		return tserr.Empty("row")
	}
	// Return an error if the number of elements in r does not equal to the number of elements of the table header
	if len(r) != len(t.header) {
		return tserr.EqualInt(&tserr.EqualIntArgs{Var: "row", Actual: int64(len(r)), Want: int64(len(t.header))})
	}
	// Return an error if the number of elements in r does not equal to the number of elements of width
	if len(r) != len(t.width) {
		return tserr.EqualInt(&tserr.EqualIntArgs{Var: "row", Actual: int64(len(r)), Want: int64(len(t.width))})
	}
	// Retrieve in p whether r only contains printable runes
	p, e := tsfio.IsPrintable(r)
	// If IsPrintable returns an error, return that error
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "IsPrintable", Fn: "row", Err: e})
	}
	// Return an error if row r contains non-printable runes
	if !p {
		return tserr.NonPrintable("row")
	}
	// Append a copy so later edits cannot invalidate the stored row widths.
	t.rows = append(t.rows, slices.Clone(r))
	// Iterate all elements of row r
	for i, c := range r {
		// Set the width of column i to the maximum of current width of column i and number or runes in element i of row r
		// This adjusts the width of column i, if c contains more runes than previous elements of column i
		t.width[i] = max(t.width[i], utf8.RuneCountInString(c))
	}
	// Return nil
	return nil
}

// String implements the Stringer interface. It returns the string representation of
// table t. It returns an error text in case of an error.
func (t *Table) String() string {
	// Return an error if t is nil
	if t == nil {
		return tserr.NilPtr().Error()
	}
	// Retrieve the string representation of t
	s, e := t.Print()
	// Return the error text, if Print fails.
	if e != nil {
		return e.Error()
	}
	// Return the string representation of t
	return s
}

// Print returns the contents of table t in a string representation. The formatting
// of the table can be altered by changing the padding with SetPadding or setting a different grid with SetGrid.
// Rows are printed in insertion order unless SortBy selects a column for sorting.
func (t *Table) Print() (string, error) {
	// Return an empty string and an error, if t is nil
	if t == nil {
		return "", tserr.NilPtr()
	}
	// Return an empty string and an error, if header or rows are nil
	if (t.header == nil) || (t.rows == nil) {
		return "", tserr.NilPtr()
	}
	// Return an empty string and an error, if the number of elements in header does not equal the number of elements in width
	if len(t.header) != len(t.width) {
		return "", tserr.EqualInt(&tserr.EqualIntArgs{Var: "table width slice", Actual: int64(len(t.width)), Want: int64(len(t.header))})
	}
	// Sort rows by the selected column if sorting is enabled.
	if err := t.sort(); err != nil {
		// Return an empty string and an error, if sorting fails
		return "", tserr.Op(&tserr.OpArgs{Op: "sort", Fn: "table", Err: err})
	}
	// Use strings.Builder to build the return value as a string
	var b strings.Builder
	// Add top horizontal grid line to string builder
	e := t.writeHLine(&b, 0)
	// Return an empty string and an error, if hline fails
	if e != nil {
		return "", tserr.Op(&tserr.OpArgs{Op: "writeHLine", Fn: "table", Err: e})
	}
	// Write the header row to the string builder
	e = t.writeMultiRow(&b, t.header)
	// Return an empty string and an error if writing the header fails.
	if e != nil {
		return "", tserr.Op(&tserr.OpArgs{Op: "writeMultiRow", Fn: "header", Err: e})
	}
	// Write the rule below the header.
	e = t.writeHLine(&b, 1)
	// Return an empty string and an error, if hline fails
	if e != nil {
		return "", tserr.Op(&tserr.OpArgs{Op: "writeHLine", Fn: "table", Err: e})
	}
	// Return string representation if the table does not have rows
	if len(t.rows) == 0 {
		return b.String(), nil
	}
	// Print rows
	for i, r := range t.rows {
		// Write row r to the string builder
		e := t.writeMultiRow(&b, r)
		// Return an empty string and an error if writing the row fails.
		if e != nil {
			return "", tserr.Op(&tserr.OpArgs{Op: "writeMultiRow", Fn: "row", Err: e})
		}
		// Write interior separators only; the bottom border already closes the final row.
		if t.separators[i] && i < len(t.rows)-1 {
			// Add horizontal grid line to return string
			e = t.writeHLine(&b, i+2) // +2 because row 0 of data is at position 2 (after top border and header section)
			// Return an empty string and an error, if hline fails
			if e != nil {
				return "", tserr.Op(&tserr.OpArgs{Op: "writeHLine", Fn: "table", Err: e})
			}
		}
	}
	// Add horizontal grid line to return string
	e = t.writeHLine(&b, len(t.rows)+1)
	// Return an empty string and an error, if hline fails
	if e != nil {
		return "", tserr.Op(&tserr.OpArgs{Op: "writeHLine", Fn: "table", Err: e})
	}
	// Return the complete rendered table.
	return b.String(), nil
}

// writeMultiRow writes r to b, including continuation lines for wrapped cells.
func (t *Table) writeMultiRow(b *strings.Builder, r []string) error {
	// Return an error, if t is nil
	if t == nil {
		return tserr.NilPtr()
	}
	// Return an error, if r is nil
	if r == nil {
		return tserr.NilPtr()
	}
	// Return an error, if b is nil
	if b == nil {
		return tserr.NilPtr()
	}
	// Return an error, if the number of elements in r does not equal the number of elements in the table header
	if len(r) != len(t.header) {
		return tserr.EqualInt(&tserr.EqualIntArgs{Var: "row", Actual: int64(len(r)), Want: int64(len(t.header))})
	}
	// Return an error, if the number of elements in r does not equal the number of elements in width
	if len(r) != len(t.width) {
		return tserr.EqualInt(&tserr.EqualIntArgs{Var: "row", Actual: int64(len(r)), Want: int64(len(t.width))})
	}
	// Define type colLines to hold a slice of strings
	type colLines []string
	// Create a slice of colLines to hold the wrapped lines of each column
	columns := make([]colLines, len(r))
	// Maximum number of lines in any column
	maxLines := 0
	// Iterate over columns
	for i, cell := range r {
		// Wrap cell in columns[i] if multiline
		if t.multiline[i] {
			// Wrap cell in columns[i]
			columns[i] = wrapText(cell, t.mlwidth)
		} else { // Otherwise, add cell to columns[i]
			// Add cell to columns[i]
			columns[i] = []string{cell}
		}
		// Update maxLines if column i has more lines than maxLines
		if len(columns[i]) > maxLines {
			// Update maxLines
			maxLines = len(columns[i])
		}
	}
	// Retrieve spaces for padding
	spaces, e := t.spaces()
	// Return an error, if spaces returns an error
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "spaces", Fn: "table", Err: e})
	}
	// Retrieve vertical grid line
	vrline, e := t.vline(len(r))
	// Return an error, if vline fails
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "vline", Fn: "table", Err: e})
	}
	// Iterate all lines of row r
	for l := 0; l < maxLines; l++ {
		// Iterate all elements of row r
		for i := range r {
			// Retrieve top vertical grid line
			vline, e := t.vline(i)
			// Return an error, if vline fails
			if e != nil {
				return tserr.Op(&tserr.OpArgs{Op: "vline", Fn: "table", Err: e})
			}
			// Add vertical grid line to return string and start new line
			b.WriteString(vline)
			// Add padding to return string
			b.WriteString(spaces)
			// Retrieve text of line l
			lineText := ""
			// If line l is within bounds of columns[i]
			if l < len(columns[i]) {
				// Retrieve text of line l
				lineText = columns[i][l]
			}
			// Add line text to return string
			b.WriteString(lineText)
			// Calculate cell width
			cellWidth := 0
			// If column i is multiline
			if t.multiline[i] {
				// Set cell width to multiline width
				cellWidth = t.mlwidth
			} else { // Otherwise, set cell width to width of column i
				// Set cell width to width of column i
				cellWidth = t.width[i]
			}
			// Count the runes in the rendered cell line.
			lineWidth := utf8.RuneCountInString(lineText)
			// Calculate the remaining padding.
			padRunes := cellWidth - lineWidth
			// Return an error, if padding is negative
			if padRunes < 0 {
				return tserr.Higher(&tserr.HigherArgs{Var: "width", Actual: int64(cellWidth), LowerBound: int64(lineWidth)})
			}
			// Add padding to return string
			b.WriteString(strings.Repeat(" ", padRunes))
		}
		// Add vertical grid line to return string and start new row
		b.WriteString(vrline)
		// Add newline to return string
		b.WriteByte('\n')
	}
	// Return nil to indicate success
	return nil
}

// SortBy selects the first column whose header exactly matches h for
// case-insensitive sorting of its values when printing. It returns an error if
// t is nil, h is not found, or t has separators.
func (t *Table) SortBy(h string) error {
	// Return an error, if t is bil
	if t == nil {
		return tserr.NilPtr()
	}
	if len(t.header) == 0 {
		return tserr.Empty("header")
	}
	// Return error in case t has separator(s), because sorting is not allowed for tables with separator(s)
	if len(t.separators) > 0 {
		return tserr.MethodNotAllowed(&tserr.MethodNotAllowedArgs{Method: "SortBy", Resource: "table with separator(s)"})
	}
	// Retrieve index i of column header h
	i, e := t.find(h)
	// Return an error, if find returns an error
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "find", Fn: h, Err: e})
	}
	// Set sort key to index i
	t.key = i
	// Return nil
	return nil
}

// SetMultiline enables wrapping for the first column whose header exactly
// matches h, leaving other columns unchanged. It returns an error if t is nil
// or h is not found.
func (t *Table) SetMultiline(h string) error {
	// Return an error, if t is bil
	if t == nil {
		return tserr.NilPtr()
	}
	if len(t.header) == 0 {
		return tserr.Empty("header")
	}
	// Retrieve index i of column header h
	i, e := t.find(h)
	// Return an error, if find returns an error
	if e != nil {
		return tserr.Op(&tserr.OpArgs{Op: "find", Fn: h, Err: e})
	}
	// Set multiline to true for column i
	t.multiline[i] = true
	// Return nil to indicate success
	return nil
}

// wrapText returns lines of at most maxRunes runes, breaking at word boundaries
// when possible. It collapses whitespace between words but preserves a string
// made up entirely of whitespace. A nonpositive maxRunes leaves s unchanged.
func wrapText(s string, maxRunes int) []string {
	// Return one unchanged line for empty text or when wrapping is disabled.
	if s == "" || maxRunes <= 0 {
		return []string{s}
	}
	// Split the text into words at whitespace boundaries.
	words := strings.Fields(s)
	// Keep whitespace-only cells intact, splitting them only to fit the width.
	if len(words) == 0 {
		words = []string{s}
	}
	// Collect finished lines separately from the current line.
	var lines []string
	// Build the current line from words that fit together.
	var current strings.Builder
	// Track the current line's rune count, including any inserted spaces.
	currentLen := 0
	// Process words in their original order.
	for _, w := range words {
		// Count the runes in the word.
		wLen := utf8.RuneCountInString(w)
		// Finish the current line if the next word and separator do not fit.
		if currentLen > 0 && wLen >= maxRunes-currentLen {
			// Save the finished line.
			lines = append(lines, current.String())
			// Start a new line without a leading space.
			current.Reset()
			// Reset the count for the new line.
			currentLen = 0
		}
		// Split overlong words using the byte offsets of rune boundaries.
		if wLen > maxRunes {
			// Track the byte start and rune count of the unfinished chunk.
			start, chunkLen := 0, 0
			// Visit each rune boundary once.
			for end := range w {
				// Finish the chunk before consuming another rune.
				if chunkLen == maxRunes {
					// Save the full-width chunk.
					lines = append(lines, w[start:end])
					// Start the next chunk at this rune boundary.
					start, chunkLen = end, 0
				}
				// Count the rune at the current offset.
				chunkLen++
			}
			// Let the final chunk share a line with the next word if it fits.
			w, wLen = w[start:], chunkLen
		}
		// Insert a separator only between words on the same line.
		if currentLen > 0 {
			// Write the separator.
			current.WriteByte(' ')
			// Count the separator in the current line's width.
			currentLen++
		}
		// Write the word or its final chunk.
		current.WriteString(w)
		// Count the newly added runes.
		currentLen += wLen
	}
	// Return all lines, including the unfinished last line.
	return append(lines, current.String())
}

// SetPadding sets the table padding to p. The default padding of a new table is 2. Padding p defines the number
// of spaces between the cell grid edges and the cell content. It returns an error if p is negative.
func (t *Table) SetPadding(p int) error {
	// Return an error, if t is nil
	if t == nil {
		return tserr.NilPtr()
	}
	// Return an error, if padding p is negative
	if p < 0 {
		return tserr.Higher(&tserr.HigherArgs{Var: "padding", Actual: int64(p), LowerBound: 0})
	}
	// Set table padding to p
	t.padding = p
	// Return nil
	return nil
}

// SetMultilineWidth sets the width of wrapped columns in runes. The default
// is 20. It returns an error if t is nil or w is not positive.
func (t *Table) SetMultilineWidth(w int) error {
	// Return an error, if t is nil
	if t == nil {
		return tserr.NilPtr()
	}
	// Return an error if w is not positive.
	if w <= 0 {
		return tserr.Higher(&tserr.HigherArgs{Var: "width", Actual: int64(w), LowerBound: 0})
	}
	// Set table multiline width to w
	t.mlwidth = w
	// Return nil
	return nil
}

// SetGrid sets the grid for table t. Later changes to g do not affect t;
// call SetGrid again to apply them. The zero Grid omits all grid glyphs.
// SetGrid returns an error if t is nil.
func (t *Table) SetGrid(g Grid) error {
	// Return an error if t is nil
	if t == nil {
		return tserr.NilPtr()
	}
	// Store a copy of the supplied grid.
	t.grid = g
	// Return nil
	return nil
}

// AddSeparator adds a horizontal separator line after the most recently added row.
// If that row is still last when printed, the bottom border serves as its
// separator. It returns an error if t is nil, empty, or configured for sorting.
func (t *Table) AddSeparator() error {
	// Return an error if t is nil
	if t == nil {
		return tserr.NilPtr()
	}
	// Return an error if sorting is enabled, because adding separators is not allowed for sorted tables
	if t.key >= 0 {
		// Return an error if sorting is enabled, because adding separators is not allowed for sorted tables
		return tserr.MethodNotAllowed(&tserr.MethodNotAllowedArgs{Method: "AddSeparator", Resource: "sorted table"})
	}
	// Return an error if no rows have been added yet
	if len(t.rows) == 0 {
		return tserr.Empty("rows")
	}
	// Add a separator after the last row
	t.separators[len(t.rows)-1] = true
	// Return nil to indicate success
	return nil
}
