// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstable_test

// Import packages
import (
	"testing" // Import the testing package for Go tests.

	"github.com/thorsphere/tserr"   // Import the tserr package for error assertions.
	"github.com/thorsphere/tstable" // Import the tstable package under test.
)

// TestSortOrder verifies the rendered order with and without a selected sort column.
func TestSortOrder(t *testing.T) {
	// Define the expected fixture and selected column for each case.
	cases := []struct {
		fixture string // The name of the expected rendering fixture.
		column  string // The sort column, or empty to leave sorting disabled.
	}{
		{fixture: "SortOrderDefault"},
		{fixture: "SortOrderByColumn", column: "Key"},
	}
	// Check each rendering independently.
	for _, tc := range cases {
		// Run a subtest for the expected fixture.
		t.Run(tc.fixture, func(t *testing.T) {
			// Create a table whose first column has a different sort order.
			tbl, err := tstable.New([]string{"ID", "Key"})
			// Fail if table creation fails.
			if err != nil {
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "New", Err: err}))
			}
			// Set zero padding to keep the fixtures compact.
			if err := tbl.SetPadding(0); err != nil {
				t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetPadding", Err: err}))
			}
			// Insert rows whose keys include mixed ASCII and Unicode case.
			for _, row := range [][]string{{"03", "Z"}, {"01", "ä"}, {"02", "a"}, {"04", "Ö"}} {
				// Fail if the row cannot be added.
				if err := tbl.AddRow(row); err != nil {
					t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "AddRow", Err: err}))
				}
			}
			// Select a sort column only when requested.
			if tc.column != "" {
				// Fail if the selected column cannot be used for sorting.
				if err := tbl.SortBy(tc.column); err != nil {
					t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SortBy", Err: err}))
				}
			}
			// Compare the rendered table with the expected order.
			evalTable(tc.fixture, tbl, t)
		})
	}
}

// TestSortRejectsMissingColumn verifies that invalid rows leave the row order unchanged.
func TestSortRejectsMissingColumn(t *testing.T) {
	// Include rows that would swap if sorting began before validation.
	rows := [][]string{{"first", "Z"}, {"second", "A"}, {"third"}}
	// Require an error for the row missing the selected column.
	if err := tstable.SortRowsForTest(rows, 1); err == nil {
		t.Fatal(tserr.NilFailed("sort"))
	}
	// Check that sorting did not start before validation completed.
	if rows[0][0] != "first" || rows[1][0] != "second" || rows[2][0] != "third" {
		t.Errorf("sort reordered invalid rows: %v", rows)
	}
}
