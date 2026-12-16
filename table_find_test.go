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

// TestFindColumn verifies exact matching, duplicate precedence, and lookup failures.
func TestFindColumn(t *testing.T) {
	// Create a table with duplicate headers at distinct indices.
	tbl, err := tstable.New([]string{"ID", "Name", "Name"})
	// Stop if the fixture table cannot be created.
	if err != nil {
		// Report the constructor error.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "New", Err: err}))
	}
	// Define valid lookups and distinct failure cases.
	cases := []struct {
		name string         // The subtest name.
		tbl  *tstable.Table // The table to search.
		h    string         // The exact header to look for.
		want int            // The expected column index, or -1 on failure.
	}{
		{name: "first column", tbl: tbl, h: "ID", want: 0},
		{name: "first duplicate", tbl: tbl, h: "Name", want: 1},
		{name: "different case", tbl: tbl, h: "name", want: -1},
		{name: "extra whitespace", tbl: tbl, h: "Name ", want: -1},
		{name: "missing header", tbl: tbl, h: "Other", want: -1},
		{name: "no headers", tbl: &tstable.Table{}, h: "ID", want: -1},
		{name: "nil table", h: "ID", want: -1},
	}
	// Check each lookup independently.
	for _, tc := range cases {
		// Run the lookup as a named subtest.
		t.Run(tc.name, func(t *testing.T) {
			// Search for the supplied header.
			got, err := tstable.FindColumnForTest(tc.tbl, tc.h)
			// Compare the result with the expected column index.
			if got != tc.want {
				// Report the mismatched index.
				t.Errorf("find(%q) index = %d, want %d", tc.h, got, tc.want)
			}
			// Require an error when no match is expected, and no error otherwise.
			if tc.want < 0 && err == nil {
				// Report the missing error.
				t.Error(tserr.NilFailed("find"))
			} else if tc.want >= 0 && err != nil {
				// Report the unexpected error.
				t.Error(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "find", Err: err}))
			}
		})
	}
}
