// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstable_test

// Import packages
import (
	"testing" // Import the testing package for test helpers.

	"github.com/thorsphere/tserr"   // Import the tserr package to construct test errors.
	"github.com/thorsphere/tsfio"   // Import the tsfio package to compare golden files.
	"github.com/thorsphere/tstable" // Import the tstable package to construct test tables.
)

// Test table definition
var (
	header    = []string{"Fellowship member", "Title", "Weapon"}              // Test table header
	gandalf   = []string{"Gandalf", "The Grey", "Wizard staff"}               // Test table row
	aragorn   = []string{"Aragorn", "King of Gondor", "Sword"}                // Test table row
	legolas   = []string{"Legolas", "Prince of the Woodland Realm", "Bow"}    // Test table row
	gimli     = []string{"Gimli", "Lord of the Glittering Caves", "Axe"}      // Test table row
	boromir   = []string{"Boromir", "Captain of the White Tower", "Sword"}    // Test table row
	uuid_head = []string{"UUID", "Version 4"}                                 // Test table row
	uuid_val  = []string{"Example 1", "246e8179-8647-4d85-b5b8-a860603a1cbf"} // Test table row
)

// Test constants
const (
	sortby    = "Weapon"        // Test table sort by column
	padding   = 1               // Test table padding
	testStrP  = "Andúril"       // Test string with only printable runes
	testStrNp = testStrP + "\n" // Test string with a non-printable rune
)

// Test multiline tables
var (
	header_long  = append(header, "Quote")
	gandalf_long = append(gandalf, "You cannot pass, I am a servant of the Secret Fire, wielder of the flame of Anor. You cannot pass. The dark fire will not avail you, flame of Udûn. Go back to the Shadow! You cannot pass.")
	aragorn_long = append(aragorn, "But I am the real Strider, fortunately. I am Aragorn son of Arathorn; and if by life or death I can save you, I will.")
	legolas_long = append(legolas, "Yes, they are elves, and they say that you breathe so loud they could shoot you in the dark.")
	gimli_long   = append(gimli, "Far, far below the deepest delvings of the dwarves, the world is gnawed by nameless things.")
	boromir_long = append(boromir, "I_tried_to_take_the_ring_from_Frodo,_I_am_sorry._I_have_paid.")
)

// testTable creates the test table and returns a pointer to the test table.
func testTable(t *testing.T) *tstable.Table {
	// Attribute failures to the calling test.
	t.Helper()
	// Create test table with test header
	tbl, e := tstable.New(header)
	// The test fails, if NewTable returns an error
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "NewTable", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(gandalf); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(aragorn); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(legolas); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(gimli); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Set padding of the test table
	if e := tbl.SetPadding(padding); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetPadding", Fn: "table", Err: e}))
	}
	// Set sort by column
	if e := tbl.SortBy(sortby); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SortBy", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(boromir); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Return the test table
	return tbl
}

// testTableSeparator returns an unsorted table with an interior separator.
func testTableSeparator(t *testing.T) *tstable.Table {
	// Attribute failures to the calling test.
	t.Helper()
	// Create test table with test header
	tbl, e := tstable.New(header)
	// The test fails, if NewTable returns an error
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "NewTable", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(gandalf); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(aragorn); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Add a separator to the test table
	if e := tbl.AddSeparator(); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddSeparator", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(legolas); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(gimli); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Set padding of the test table
	if e := tbl.SetPadding(padding); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetPadding", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(boromir); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Return the test table
	return tbl
}

// testMultilineTable creates the test table with multiline columns and returns a pointer to the test table.
func testMultilineTable(t *testing.T) *tstable.Table {
	// Attribute failures to the calling test.
	t.Helper()
	// Create test table with test header
	tbl, e := tstable.New(header_long)
	// The test fails, if NewTable returns an error
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "NewTable", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(gandalf_long); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(aragorn_long); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(legolas_long); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(gimli_long); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Set padding of the test table
	if e := tbl.SetPadding(padding); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetPadding", Fn: "table", Err: e}))
	}
	// Set sort by column
	if e := tbl.SortBy(sortby); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SortBy", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(boromir_long); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Set multiline columns
	if e := tbl.SetMultiline("Quote"); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetMultiline", Fn: "table", Err: e}))
	}
	// Set multiline width of the test table
	if e := tbl.SetMultilineWidth(50); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetMultilineWidth", Fn: "table", Err: e}))
	}
	// Return the test table
	return tbl
}

// testUuidTable creates the test table with UUID columns and returns a pointer to the test table.
func testUuidTable(t *testing.T) *tstable.Table {
	// Attribute failures to the calling test.
	t.Helper()
	// Create test table with test header
	tbl, e := tstable.New(uuid_head)
	// The test fails, if NewTable returns an error
	if e != nil {
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "NewTable", Fn: "table", Err: e}))
	}
	// Add a row to the test table
	if e := tbl.AddRow(uuid_val); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: "table", Err: e}))
	}
	// Set multiline columns
	if e := tbl.SetMultiline("Version 4"); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetMultiline", Fn: "table", Err: e}))
	}
	// Set multiline width of the test table
	if e := tbl.SetMultilineWidth(20); e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "SetMultilineWidth", Fn: "table", Err: e}))
	}
	// Return the test table
	return tbl
}

// testSingleCellTable returns a one-column, one-row table with no padding.
func testSingleCellTable(t *testing.T, h, r []string) *tstable.Table {
	// Attribute setup failures to the calling test.
	t.Helper()
	// Create the table with the supplied header.
	tbl, e := tstable.New(h)
	// Stop if the header was rejected.
	if e != nil {
		// Report the setup error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "New", Err: e}))
	}
	// Add the supplied row.
	if e := tbl.AddRow(r); e != nil {
		// Report the setup error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "AddRow", Err: e}))
	}
	// Remove the default padding.
	if e := tbl.SetPadding(0); e != nil {
		// Report the setup error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetPadding", Err: e}))
	}
	// Return the table to the test.
	return tbl
}

// evalTable checks that tbl renders the contents of the golden file for name.
func evalTable(name string, tbl *tstable.Table, t *testing.T) {
	// Attribute failures to the calling test.
	t.Helper()
	// Retrieve the string representation of the test table
	s, e := tbl.Print()
	// Stop without comparing the fixture if rendering failed.
	if e != nil {
		// Report the rendering error.
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "Print", Fn: name, Err: e}))
	}
	// Retrieve the test data golden file contents for the grid
	e = tsfio.EvalGoldenFile(&tsfio.Testcase{Name: name, Data: s})
	// The test fails if the retrieved string representation of the test table does not equal to the contents of the test data golden file
	if e != nil {
		t.Error(tserr.Op(&tserr.OpArgs{Op: "EvalGoldenFile", Fn: name, Err: e}))
	}
}
