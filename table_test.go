// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstable_test

// Import packages
import (
	"fmt"     // Import the fmt package to exercise String via formatting.
	"testing" // Import the testing package to define tests.

	"github.com/thorsphere/tserr"   // Import the tserr package for test errors.
	"github.com/thorsphere/tsfio"   // Import the tsfio package to compare golden files.
	"github.com/thorsphere/tstable" // Import the tstable package under test.
)

// TestMinTable1 tests the string representation of a table with one column and one row with empty strings as contents. The test fails
// if the retrieved string does not equal to the testdata golden file.
func TestMinTable1(t *testing.T) {
	// Create a table with an empty header cell and data cell.
	tbl := testSingleCellTable(t, []string{""}, []string{""})
	// Check the rendered borders and empty cells.
	evalTable("MinTable1", tbl, t)
}

// TestMinTable2 tests the string representation of a table with two columns and one row with empty strings as contents. The test fails
// if the retrieved string does not equal to the testdata golden file.
func TestMinTable2(t *testing.T) {
	// Set name of test table
	name := "MinTable2"
	// Retrieve new test table with two columns and empty strings in the header
	tbl, e := tstable.New([]string{"", ""})
	// The test fails, if NewTable returns an error
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "NewTable", Fn: "table", Err: e}))
	}
	// Add one row with empty strings to the table
	if err := tbl.AddRow([]string{"", ""}); err != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: err}))
	}
	// Set padding to zero
	if err := tbl.SetPadding(0); err != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetPadding", Fn: "table", Err: err}))
	}
	// Evaluate test table
	evalTable(name, tbl, t)
}

// TestMinTable3 tests the string representation of a table with one columns, only an empty string as header and no rows. The test fails
// if the retrieved string does not equal to the testdata golden file.
func TestMinTable3(t *testing.T) {
	// Set name of test table
	name := "MinTable3"
	// Retrieve new test table with two columns and empty strings in the header
	tbl, e := tstable.New([]string{""})
	// The test fails, if NewTable returns an error
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "NewTable", Fn: "table", Err: e}))
	}
	// Set padding to zero
	if err := tbl.SetPadding(0); err != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetPadding", Fn: "table", Err: err}))
	}
	// Evaluate test table
	evalTable(name, tbl, t)
}

// TestMinTable4 tests the string representation of a table with two columns, only containing empty strings in the header and no rows. The test fails
// if the retrieved string does not equal to the testdata golden file.
func TestMinTable4(t *testing.T) {
	// Set name of test table
	name := "MinTable4"
	// Retrieve new test table with two columns and empty strings in the header
	tbl, e := tstable.New([]string{"", ""})
	// The test fails, if NewTable returns an error
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "NewTable", Fn: "table", Err: e}))
	}
	// Set padding to zero
	if err := tbl.SetPadding(0); err != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetPadding", Fn: "table", Err: err}))
	}
	// Evaluate test table
	evalTable(name, tbl, t)
}

// TestSortByErr tests sorting a table by a column which does not exist. The test fails
// if SortBy does not return an error.
func TestSortByErr(t *testing.T) {
	// Retrieve test table
	tbl := testTable(t)
	// Sort by a column which does not exist
	e := tbl.SortBy("Date of Birth")
	// The test fails if SortBy does not return an error
	if e == nil {
		t.Error(tserr.NilFailed("SortBy"))
	}
}

// TestNilHeader tests NewTable to return an error in case the provided header is nil. The test fails
// if NewTable returns a nil error.
func TestNilHeader(t *testing.T) {
	// Table header is nil
	var header []string = nil
	// Retrieve test table
	if _, e := tstable.New(header); e == nil {
		// The test fails if NewTable returns a nil error
		t.Error(tserr.NilFailed("NewTable"))
	}
}

// TestNilRow tests AddRow to return an error in case the provided row is nil. The test fails
// if AddRow returns a nil error.
func TestNilRow(t *testing.T) {
	// Table row is nil
	var row []string = nil
	// Retrieve test table
	tbl := testTable(t)
	// Add row to the table
	if e := tbl.AddRow(row); e == nil {
		// The test fails if AddRow returns a nil error
		t.Error(tserr.NilFailed("AddRow"))
	}
}

// TestEmptyHeader tests NewTable to return an error in case the provided header has zero length. The test fails
// if NewTable returns a nil error.
func TestEmptyHeader(t *testing.T) {
	// Table header with zero length
	var header []string = make([]string, 0)
	// Retrieve test table
	if _, e := tstable.New(header); e == nil {
		// The test fails if NewTable returns a nil error
		t.Error(tserr.NilFailed("NewTable"))
	}
}

// TestEmptyRow tests AddRow to return an error in case the provided row has zero length. The test fails
// if AddRow returns a nil error.
func TestEmptyRow(t *testing.T) {
	// Table row with zero length
	var row []string = make([]string, 0)
	// Retrieve test table
	tbl := testTable(t)
	// Add row to the table
	if e := tbl.AddRow(row); e == nil {
		// The test fails if AddRow returns a nil error
		t.Error(tserr.NilFailed("AddRow"))
	}
}

// TestIncompleteRow tests AddRow to return an error in case the provided row has a different length to the table header.
// The test fails if AddRow returns a nil error.
func TestIncompleteRow(t *testing.T) {
	// Table row with length 2
	row := []string{"Frodo", "Bearer of the One Ring, Sting"}
	// Retrieve test table
	tbl := testTable(t)
	// Add row to the table
	if e := tbl.AddRow(row); e == nil {
		// The test fails if AddRow returns a nil error
		t.Error(tserr.NilFailed("AddRow"))
	}
}

// TestNonPrintableRow tests AddRow to return an error in case the provided row contains non-printable runes.
// The test fails if AddRow returns a nil error.
func TestNonPrintableRow(t *testing.T) {
	// Table row with a non-printable rune
	row := []string{"Frodo", "Bearer of the One Ring", "Sting\n"}
	// Retrieve test table
	tbl := testTable(t)
	// Add row to the table
	if e := tbl.AddRow(row); e == nil {
		// The test fails if AddRow returns a nil error
		t.Error(tserr.NilFailed("AddRow"))
	}
}

// TestTableStringer tests the implementation of String for a Table. The test fails if the string representation
// of the test table does not equal the contents of the test data golden file.
func TestTableStringer(t *testing.T) {
	name := "SimpleGrid"
	// Retrieve test table
	tbl := testTable(t)
	// Retrieve Grid for name
	grid, ok := tstable.LookupGrid(name)
	// The test fails if Grid is not found
	if !ok {
		t.Fatal(tserr.NotExistent(name))
	}
	// Set the Grid
	if e := tbl.SetGrid(grid); e != nil {
		// The test fails if SetGrid returns an error
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetGrid", Fn: "table", Err: e}))
	}
	// Sprintln table
	s := fmt.Sprint(tbl)
	// Retrieve the test data golden file contents for the grid
	e := tsfio.EvalGoldenFile(&tsfio.Testcase{Name: name, Data: s})
	// The test fails if the retrieved string representation of the test table does not equal to the contents of the test data golden file
	if e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "EvalGoldenFile", Fn: name, Err: e}))
	}
}

// TestSeparator checks interior separator rendering and rejects sorting a table with separators.
func TestSeparator(t *testing.T) {
	// Create a table with an interior separator and the default simple grid.
	tbl := testTableSeparator(t)
	// Check that the separator is drawn between the intended rows.
	evalTable("Separator", tbl, t)
	// Try to sort the table though it has a separator, which is not allowed.
	// The test fails if SortBy does not return an error.
	if e := tbl.SortBy(sortby); e == nil {
		t.Error(tserr.NilFailed("SortBy"))
	}
}

// TestSeparatorNil tests AddSeparator to return an error in case the provided table is nil. The test fails
// if AddSeparator returns a nil error.
func TestSeparatorNil(t *testing.T) {
	// Table is nil
	var tbl *tstable.Table = nil
	// Add separator to nil table
	if e := tbl.AddSeparator(); e == nil {
		// The test fails if AddSeparator returns a nil error
		t.Error(tserr.NilFailed("AddSeparator"))
	}
}

// TestSeparatorNoRows tests AddSeparator to return an error in case the provided table has no rows.
// The test fails if AddSeparator returns a nil error.
func TestSeparatorNoRows(t *testing.T) {
	// Create test table with test header
	tbl, e := tstable.New(header)
	// The test fails, if NewTable returns an error
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "NewTable", Fn: "table", Err: e}))
	}
	// Add a separator to the table though it has no rows, which is not allowed.
	// The test fails if AddSeparator does not return an error.
	if e := tbl.AddSeparator(); e == nil {
		t.Error(tserr.NilFailed("AddSeparator"))
	}
}

// TestSeparatorSorted tests that adding a separator to a sorted table is not allowed. The test fails
// if AddSeparator does not return an error.
func TestSeparatorSorted(t *testing.T) {
	// Retrieve test table
	tbl := testTable(t)
	// Try to add a separator to the table though it is sorted, which is not allowed.
	// The test fails if AddSeparator does not return an error.
	if e := tbl.AddSeparator(); e == nil {
		t.Error(tserr.NilFailed("AddSeparator"))
	}
}

// TestNonPrintableHeader tests NewTable to return an error in case the provided header contains non-printable runes.
// The test fails if NewTable returns a nil error.
func TestNonPrintableHeader(t *testing.T) {
	// Table header with non-printable runes
	header := []string{testStrNp}
	// Retrieve test table
	if _, e := tstable.New(header); e == nil {
		// The test fails if NewTable returns a nil error
		t.Error(tserr.NilFailed("NewTable"))
	}
}

// TestNegativePadding tests SetPadding to return an error in case the provided padding is negative.
// The test fails if SetPadding returns a nil error.
func TestNegativePadding(t *testing.T) {
	// Padding with a negative value
	padding := -1
	// Retrieve test table
	tbl := testTable(t)
	// Set padding
	if e := tbl.SetPadding(padding); e == nil {
		// The test fails if SetPadding returns a nil error
		t.Error(tserr.NilFailed("SetPadding"))
	}
}

// TestAddRowNil tests AddRow to return an error in case the provided table is nil. The test fails
// if AddRow returns a nil error.
func TestAddRowNil(t *testing.T) {
	// Table is nil
	var tbl *tstable.Table = nil
	// Add nil row
	if e := tbl.AddRow(gandalf); e == nil {
		// The test fails if AddRow returns a nil error
		t.Error(tserr.NilFailed("AddRow"))
	}
}

// TestAddRowWidth tests AddRow to return an error in case the provided row has a different number of
// elements than the table header. The test fails if AddRow returns a nil error.
func TestAddRowWidth(t *testing.T) {
	// Retrieve test table
	tbl := testTable(t)
	// Add row to the table that has a different number of elements than the table header
	if e := tbl.AddRow(gandalf[:len(gandalf)-1]); e == nil {
		// The test fails if AddRow returns a nil error
		t.Error(tserr.NilFailed("AddRow"))
	}
}

// TestStringNil tests String to return an error in case the provided table is nil. The test fails
// if String returns a nil error.
func TestStringNil(t *testing.T) {
	// Table is nil
	var tbl *tstable.Table = nil
	// String nil table
	if e := fmt.Sprint(tbl); e != tserr.NilPtr().Error() {
		// The test fails if String returns a nil error
		t.Error(tserr.NilFailed("String"))
	}
}

// TestPrintNil tests Print to return an error in case the provided table is nil. The test fails
// if Print returns a nil error.
func TestPrintNil(t *testing.T) {
	// Table is nil
	var tbl *tstable.Table = nil
	// Print nil table
	if _, e := tbl.Print(); e == nil {
		// The test fails if Print returns a nil error
		t.Error(tserr.NilFailed("Print"))
	}
}

// TestPrintEmptyHeader tests Print to return an error in case the provided table has an empty header. The test fails
// if Print returns a nil error.
func TestPrintEmptyHeader(t *testing.T) {
	// Retrieve test table
	tbl := &tstable.Table{}
	// Print empty header table
	if _, e := tbl.Print(); e == nil {
		// The test fails if Print returns a nil error
		t.Error(tserr.NilFailed("Print"))
	}
}

// TestSortByNil tests SortBy to return an error in case the provided table is nil. The test fails
// if SortBy returns a nil error.
func TestSortByNil(t *testing.T) {
	// Table is nil
	var tbl *tstable.Table = nil
	// Sort by nil column
	if e := tbl.SortBy(""); e == nil {
		// The test fails if SortBy returns a nil error
		t.Error(tserr.NilFailed("SortBy"))
	}
}

// TestSortByEmptyHeader tests SortBy to return an error in case the provided column header is empty. The test fails
// if SortBy returns a nil error.
func TestSortByEmptyHeader(t *testing.T) {
	// Retrieve test table
	var tbl *tstable.Table = new(tstable.Table)
	// Sort by empty column
	if e := tbl.SortBy(""); e == nil {
		// The test fails if SortBy returns a nil error
		t.Error(tserr.NilFailed("SortBy"))
	}
}

// TestSetMultilineNil tests SetMultiline to return an error in case the provided table is nil. The test fails
// if SetMultiline returns a nil error.
func TestSetMultilineNil(t *testing.T) {
	// Table is nil
	var tbl *tstable.Table = nil
	// Set multiline nil table
	if e := tbl.SetMultiline(""); e == nil {
		// The test fails if SetMultiline returns a nil error
		t.Error(tserr.NilFailed("SetMultiline"))
	}
}

// TestSetMultilineEmptyHeader tests SetMultiline to return an error in case the provided column header is empty.
// The test fails if SetMultiline returns a nil error.
func TestSetMultilineEmptyHeader(t *testing.T) {
	// Retrieve test table
	var tbl *tstable.Table = new(tstable.Table)
	// Set multiline empty header table
	if e := tbl.SetMultiline(""); e == nil {
		// The test fails if SetMultiline returns a nil error
		t.Error(tserr.NilFailed("SetMultiline"))
	}
}

// TestSetPaddingNil tests SetPadding to return an error in case the provided table is nil. The test fails
// if SetPadding returns a nil error.
func TestSetPaddingNil(t *testing.T) {
	// Table is nil
	var tbl *tstable.Table = nil
	// Set padding nil table
	if e := tbl.SetPadding(1); e == nil {
		// The test fails if SetPadding returns a nil error
		t.Error(tserr.NilFailed("SetPadding"))
	}
}

// TestSetGridNil tests SetGrid to return an error in case the provided table is nil. The test fails
// if SetGrid returns a nil error.
func TestSetGridNil(t *testing.T) {
	// Table is nil
	var tbl *tstable.Table = nil
	// Set grid nil table
	if e := tbl.SetGrid(tstable.DoubleBorderGrid); e == nil {
		// The test fails if SetGrid returns a nil error
		t.Error(tserr.NilFailed("SetGrid"))
	}
}

// TestSetMultilineWidthNil checks that SetMultilineWidth rejects a nil table.
func TestSetMultilineWidthNil(t *testing.T) {
	// Table is nil
	var tbl *tstable.Table = nil
	// Set multiline width nil table
	if e := tbl.SetMultilineWidth(15); e == nil {
		// The test fails if SetMultilineWidth returns a nil error
		t.Error(tserr.NilFailed("SetMultilineWidth"))
	}
}

// TestSetMultilineWidthNonpositive checks that SetMultilineWidth rejects zero and negative widths.
func TestSetMultilineWidthNonpositive(t *testing.T) {
	// Cover both kinds of nonpositive width.
	for _, tc := range []struct {
		name  string // The subtest name.
		width int    // The width to reject.
	}{{"zero", 0}, {"negative", -1}} {
		// Report failures for each width independently.
		t.Run(tc.name, func(t *testing.T) {
			// Create the table whose width will be set.
			tbl := testTable(t)
			// Reject the nonpositive width.
			if e := tbl.SetMultilineWidth(tc.width); e == nil {
				// Report unexpected success.
				t.Error(tserr.NilFailed("SetMultilineWidth"))
			}
		})
	}
}

// TestSetMultilineWidth tests SetMultilineWidth to return nil to indicate success. The test fails
// if SetMultilineWidth returns an error.
func TestSetMultilineWidth(t *testing.T) {
	// Retrieve test table
	tbl := testTable(t)
	// Set multiline width
	if e := tbl.SetMultilineWidth(15); e != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetMultilineWidth", Err: e}))
	}
}

// TestSetMultilineWrongColumn tests SetMultiline to return an error in case the provided column header is wrong.
// The test fails if SetMultiline returns a nil error.
func TestSetMultilineWrongColumn(t *testing.T) {
	// Retrieve test table
	tbl := testTable(t)
	// Set multiline to a column which does not exist
	if e := tbl.SetMultiline("Wrong"); e == nil {
		// The test fails if SetMultiline returns a nil error
		t.Error(tserr.NilFailed("SetMultiline"))
	}
}

// TestSetMultiline tests SetMultiline to return nil to indicate success. The test fails
// if SetMultiline returns an error.
func TestSetMultiline(t *testing.T) {
	// Retrieve test table
	tbl := testTable(t)
	// Enable multiline rendering for the Title column.
	if e := tbl.SetMultiline("Title"); e != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetMultiline", Err: e}))
	}
	// Evaluate test table
	evalTable("SimpleGridMultiline", tbl, t)
}

// TestSetUuid checks that UUIDs wrap at the configured width.
func TestSetUuid(t *testing.T) {
	// Retrieve test table
	tbl := testUuidTable(t)
	// Evaluate test table
	evalTable("SimpleGridUuid", tbl, t)
}

// TestSetMultilineLong checks wrapping of long phrases and words.
func TestSetMultilineLong(t *testing.T) {
	// Retrieve test table
	tbl := testMultilineTable(t)
	// Enable multiline rendering for the Quote column.
	if e := tbl.SetMultiline("Quote"); e != nil {
		t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetMultiline", Err: e}))
	}
	// Evaluate test table
	evalTable("SimpleGridMultilineLong", tbl, t)
}

// TestMultilineRuneBoundaries checks wrapping of headers, Unicode, and whitespace.
func TestMultilineRuneBoundaries(t *testing.T) {
	// Create a table with a header that must wrap.
	tbl, e := tstable.New([]string{"é猫 ab"})
	// Stop if the table could not be created.
	if e != nil {
		// Report the setup error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "New", Err: e}))
	}
	// Use zero padding so wrapping boundaries are visible in the fixture.
	if e := tbl.SetPadding(0); e != nil {
		// Report the setup error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetPadding", Err: e}))
	}
	// Select the column by its full header.
	if e := tbl.SetMultiline("é猫 ab"); e != nil {
		// Report the setup error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetMultiline", Err: e}))
	}
	// Limit lines to three runes, regardless of UTF-8 byte length.
	if e := tbl.SetMultilineWidth(3); e != nil {
		// Report the setup error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetMultilineWidth", Err: e}))
	}
	// Cover an exact fit, a split Unicode word, collapsed spaces, and blank cells.
	for _, cell := range []string{"a b", "é猫🙂z", "ab   c", "    ", ""} {
		// Add the next example to the wrapped column.
		if e := tbl.AddRow([]string{cell}); e != nil {
			// Report the setup error.
			t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "AddRow", Err: e}))
		}
	}
	// Compare every line and space against the expected rendering.
	evalTable("SimpleGridMultilineRuneBoundaries", tbl, t)
}

// TestTableCopiesInput checks that editing input slices cannot change a table.
func TestTableCopiesInput(t *testing.T) {
	// Cover mutations to the header and row independently.
	for _, target := range []string{"header", "row"} {
		// Isolate the mutation in a fresh table.
		t.Run(target, func(t *testing.T) {
			// Prepare caller-owned slices for the header and row.
			h, r := []string{""}, []string{""}
			// Create a minimal table with a row.
			tbl := testSingleCellTable(t, h, r)
			// Change the selected slice to content that would exceed the cached width.
			if target == "header" {
				// Change the original header.
				h[0] = "longer header"
			} else {
				// Change the original row to text AddRow would also reject.
				r[0] = "longer row\n"
			}
			// Verify the original header and row are still rendered.
			evalTable("MinTable1", tbl, t)
		})
	}
}

// TestTrailingSeparator checks that a final separator renders only one bottom border.
func TestTrailingSeparator(t *testing.T) {
	// Create a minimal one-row table.
	tbl := testSingleCellTable(t, []string{""}, []string{""})
	// Add a separator after the only data row.
	if e := tbl.AddSeparator(); e != nil {
		// Report the setup error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "AddSeparator", Err: e}))
	}
	// Verify that the bottom border also serves as the separator.
	evalTable("MinTable1", tbl, t)
}
