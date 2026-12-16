// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package main

// Import packages
import (
	"fmt" // Import the fmt package to print the example tables.
	"log" // Import the log package to report example failures.

	"github.com/thorsphere/tstable" // Import the tstable package to build tables.
)

// main prints a table with a built-in grid and a sorted table with a custom grid.
func main() {
	// Define the columns shared by both examples.
	header := []string{"Fellowship member", "Title", "Weapon"}
	// Define the rows in their original insertion order.
	rows := [][]string{
		{"Gandalf", "The Grey", "Wizard staff"},
		{"Aragorn", "King of Gondor", "Sword"},
		{"Legolas", "Prince of the Woodland Realm", "Bow"},
		{"Gimli", "Lord of the Glittering Caves", "Axe"},
		{"Boromir", "Captain of the White Tower", "Sword"},
	}
	// Define a custom grid with dashed lines and rounded corners.
	customGrid := tstable.Grid{
		Hi:   '\u2504',
		Hb:   '\u2504',
		Vi:   '\u2506',
		Vb:   '\u2506',
		Hvi:  '\u253C',
		Hvl:  '\u251C',
		Hvr:  '\u2524',
		Hvt:  '\u252C',
		Hvb:  '\u2534',
		Hvtl: '\u256D',
		Hvbl: '\u2570',
		Hvtr: '\u256E',
		Hvbr: '\u256F',
	}

	// Render each example with a fresh table so the settings stay independent.
	for _, example := range []struct {
		name       string       // Identifies the example in error messages.
		grid       tstable.Grid // Controls the table borders.
		sortColumn string       // Names the sort column; empty preserves insertion order.
	}{
		{name: "built-in grid", grid: tstable.DoubleBorderGrid},
		{name: "custom grid", grid: customGrid, sortColumn: "Weapon"},
	} {
		// Create a table with the shared header.
		tbl, err := tstable.New(header)
		// Stop if the header is invalid.
		if err != nil {
			// Report which example failed to create a table.
			log.Fatalf("%s: create table: %v", example.name, err)
		}
		// Add the shared rows in insertion order.
		for i, row := range rows {
			// Stop if the row cannot be added.
			if err := tbl.AddRow(row); err != nil {
				// Identify the rejected row by its one-based position.
				log.Fatalf("%s: add row %d: %v", example.name, i+1, err)
			}
		}
		// Apply the selected grid by value.
		if err := tbl.SetGrid(example.grid); err != nil {
			// Report a failed grid setup.
			log.Fatalf("%s: set grid: %v", example.name, err)
		}
		// Enable sorting only when the example names a sort column.
		if example.sortColumn != "" {
			// Select the sort column and check that it exists.
			if err := tbl.SortBy(example.sortColumn); err != nil {
				// Report which sort column could not be selected.
				log.Fatalf("%s: sort by %q: %v", example.name, example.sortColumn, err)
			}
		}
		// Render explicitly so rendering errors are not mistaken for table output.
		text, err := tbl.Print()
		// Stop if rendering fails.
		if err != nil {
			// Report the rendering failure on stderr.
			log.Fatalf("%s: render table: %v", example.name, err)
		}
		// Write the rendered table to stdout without adding a newline.
		if _, err := fmt.Print(text); err != nil {
			// Report a failed stdout write.
			log.Fatalf("%s: write table: %v", example.name, err)
		}
	}
}
