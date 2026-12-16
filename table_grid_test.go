// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstable_test

// Import packages
import (
	"testing" // Import the testing package for grid subtests.

	"github.com/thorsphere/tserr"   // Import the tserr package for test errors.
	"github.com/thorsphere/tstable" // Import the tstable package to render tables.
)

// TestGrids checks that each built-in grid renders its golden output.
func TestGrids(t *testing.T) {
	// Run a separate rendering check for each registered preset.
	for name, grid := range tstable.AllGrids() {
		// Use a fresh table for each grid so setup failures stay local to the preset.
		t.Run(name, func(t *testing.T) {
			// Build the shared fixture table.
			tbl := testTable(t)
			// Set the preset and stop if the registry entry is invalid.
			if err := tbl.SetGrid(grid); err != nil {
				// Report the failed setup operation.
				t.Fatal(tserr.Op(&tserr.OpArgs{Op: "SetGrid", Fn: name, Err: err}))
			}
			// Compare the rendered table with the preset's fixture.
			evalTable(name, tbl, t)
		})
	}
}

// TestJunctionBounds checks that invalid rule positions and boundaries draw no glyph.
func TestJunctionBounds(t *testing.T) {
	// Use a one-column table with no data rows, so both valid ranges are 0 through 1.
	tbl, err := tstable.New([]string{"A"})
	// Stop if the test table could not be created.
	if err != nil {
		// Report the failed setup operation.
		t.Fatal(tserr.Op(&tserr.OpArgs{Op: "New", Fn: "TestJunctionBounds", Err: err}))
	}
	// Cover invalid inputs on both sides of each range, plus uninitialized tables.
	cases := []struct {
		name  string         // The subtest name.
		table *tstable.Table // The table whose junction is requested.
		row   int            // The horizontal rule position.
		col   int            // The column boundary.
	}{
		{name: "nil table"},
		{name: "zero table", table: &tstable.Table{}},
		{name: "negative row", table: tbl, row: -1},
		{name: "negative column", table: tbl, col: -1},
		{name: "row past bottom", table: tbl, row: 2},
		{name: "column past right edge", table: tbl, col: 2},
	}
	// Verify the result of each invalid lookup.
	for _, tc := range cases {
		// Run each invalid lookup separately.
		t.Run(tc.name, func(t *testing.T) {
			// Request the junction using the supplied table and indices.
			glyph, err := tstable.JunctionForTest(tc.table, tc.row, tc.col)
			// Require an error for the invalid inputs.
			if err == nil {
				// Report that the lookup unexpectedly succeeded.
				t.Error(tserr.NilFailed("junction lookup"))
			}
			// Require that an invalid lookup does not return a glyph.
			if glyph != "" {
				// Report the unexpected glyph.
				t.Error(tserr.EqualStr(&tserr.EqualStrArgs{Var: "junction glyph", Actual: glyph, Want: ""}))
			}
		})
	}
}

// TestGridEdges checks the rendered output for a partial grid and a header-only table.
func TestGridEdges(t *testing.T) {
	// Describe the table and fixture for each rendering edge case.
	cases := []struct {
		name      string       // The subtest and golden fixture name.
		grid      tstable.Grid // The grid applied to the table.
		header    []string     // The table column labels.
		rows      [][]string   // The table data in insertion order.
		separator bool         // Whether to add a separator after the first row.
	}{
		{
			name: "GridOmittedGlyphs",
			grid: tstable.Grid{
				Hi: '\n', Hb: '=', Vb: '|', // Omit the non-printable rule and the zero-value column divider.
				Hvi: '*', Hvl: '[', Hvr: ']', Hvt: '+', Hvb: '+', // Keep junctions even where the rule glyph is omitted.
				Hvtl: '1', Hvbl: '2', Hvtr: '3', Hvbr: '4', // Use distinct corners to verify their positions.
			},
			header:    []string{"A", "B"},
			rows:      [][]string{{"x", "y"}, {"m", "n"}},
			separator: true,
		},
		{
			name:   "GridHeaderOnly",
			grid:   tstable.SimpleGrid,
			header: []string{"A"},
		},
	}
	// Check each table against its golden fixture.
	for _, tc := range cases {
		// Use the fixture name to identify failures.
		t.Run(tc.name, func(t *testing.T) {
			// Create the table from the supplied header.
			tbl, err := tstable.New(tc.header)
			// Stop if the table could not be created.
			if err != nil {
				// Report the failed setup operation.
				t.Fatal(tserr.Op(&tserr.OpArgs{Op: "New", Fn: tc.name, Err: err}))
			}
			// Remove padding so omitted glyphs are visible in the comparison.
			if err := tbl.SetPadding(0); err != nil {
				// Report the failed setup operation.
				t.Fatal(tserr.Op(&tserr.OpArgs{Op: "SetPadding", Fn: tc.name, Err: err}))
			}
			// Apply the selected grid.
			if err := tbl.SetGrid(tc.grid); err != nil {
				// Report the failed setup operation.
				t.Fatal(tserr.Op(&tserr.OpArgs{Op: "SetGrid", Fn: tc.name, Err: err}))
			}
			// Populate the table in fixture order.
			for i, row := range tc.rows {
				// Append the next row.
				if err := tbl.AddRow(row); err != nil {
					// Report the failed setup operation.
					t.Fatal(tserr.Op(&tserr.OpArgs{Op: "AddRow", Fn: tc.name, Err: err}))
				}
				// Add an explicit interior rule only when requested.
				if tc.separator && i == 0 {
					// Check that the table accepted the separator.
					if err := tbl.AddSeparator(); err != nil {
						// Report the failed setup operation.
						t.Fatal(tserr.Op(&tserr.OpArgs{Op: "AddSeparator", Fn: tc.name, Err: err}))
					}
				}
			}
			// Verify the full output, including line breaks and junctions.
			evalTable(tc.name, tbl, t)
		})
	}
}

// TestSetGridValue checks that a table retains its grid until a new value is applied.
func TestSetGridValue(t *testing.T) {
	// Start with the simple preset and prepare a detached copy for customization.
	grid := tstable.SimpleGrid
	// Use a fresh table for the snapshot test.
	tbl := testTable(t)
	// Apply the original value to the table.
	if err := tbl.SetGrid(grid); err != nil {
		// Report the failed setup operation.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetGrid", Err: err}))
	}
	// Move the source value to a glyph-free grid without reapplying it.
	grid = tstable.Grid{}
	// Verify that the previously applied grid is unchanged.
	evalTable("SimpleGrid", tbl, t)
	// Reapply the edited value to replace the table's grid.
	if err := tbl.SetGrid(grid); err != nil {
		// Report the failed setup operation.
		t.Fatal(tserr.NilExpected(&tserr.NilExpectedArgs{Op: "SetGrid", Err: err}))
	}
	// Verify that a zero value is accepted and renders without grid glyphs.
	evalTable("EmptyGrid", tbl, t)
}

// TestLookupGrid checks that lookup results are case-sensitive and match the built-in values.
func TestLookupGrid(t *testing.T) {
	// Define known and missing names, including the valid zero-valued preset.
	cases := []struct {
		name string       // The name passed to LookupGrid.
		want tstable.Grid // The expected grid value.
		ok   bool         // Whether the name should be found.
	}{
		{name: "SimpleGrid", want: tstable.SimpleGrid, ok: true},
		{name: "EmptyGrid", ok: true},
		{name: "simplegrid"},
	}
	// Check the value and presence for each name.
	for _, tc := range cases {
		// Look up the preset by name.
		got, ok := tstable.LookupGrid(tc.name)
		// Compare both results with the expected lookup outcome.
		if got != tc.want || ok != tc.ok {
			// Report the unexpected lookup outcome.
			t.Errorf("LookupGrid(%q) = (%+v, %t), want (%+v, %t)", tc.name, got, ok, tc.want, tc.ok)
		}
	}
}

// TestGridPresetIsolation checks that caller edits cannot change the built-in presets.
func TestGridPresetIsolation(t *testing.T) {
	// Save the exported convenience variable before temporarily editing it.
	original := tstable.SimpleGrid
	// Restore the variable after the test, even if it fails.
	t.Cleanup(func() {
		// Restore the original convenience value.
		tstable.SimpleGrid = original
	})
	// Replace the exported variable with a different grid.
	tstable.SimpleGrid = tstable.EmptyGrid
	// Obtain an independently editable registry snapshot.
	first := tstable.AllGrids()
	// Check that editing the exported variable did not change the snapshot.
	if got := first["SimpleGrid"]; got != original {
		// Report the unexpected change to the built-in preset.
		t.Errorf("AllGrids()[SimpleGrid] = %+v, want %+v", got, original)
	}
	// Replace one entry and delete another in the caller's snapshot.
	first["SimpleGrid"] = tstable.EmptyGrid
	// Delete a valid zero-valued entry to check that its presence is preserved.
	delete(first, "EmptyGrid")
	// Fetch a fresh registry to verify that neither change leaked.
	second := tstable.AllGrids()
	// Report if a caller can alter the registry indirectly.
	if _, ok := second["EmptyGrid"]; !ok || second["SimpleGrid"] != original {
		// Report that the fresh snapshot reflects the previous edit.
		t.Error("AllGrids exposed changes made to a previous snapshot")
	}
	// Verify that the named lookup still returns the original preset.
	if got, ok := tstable.LookupGrid("SimpleGrid"); !ok || got != original {
		// Report the unexpected lookup outcome.
		t.Errorf("LookupGrid(SimpleGrid) = (%+v, %t), want (%+v, true)", got, ok, original)
	}
	// Verify that a new table still renders with the original built-in default.
	evalTable("SimpleGrid", testTable(t), t)
}
