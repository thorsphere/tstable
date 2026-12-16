// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstable

// FindColumnForTest returns the result of looking up header h in t.
func FindColumnForTest(t *Table, h string) (int, error) {
	// Delegate to the internal lookup.
	return t.find(h)
}

// SortRowsForTest sorts rows by key without the validation performed by AddRow.
func SortRowsForTest(rows [][]string, key int) error {
	// Wrap the supplied rows in a table to exercise the internal sort checks.
	t := &Table{rows: rows, key: key}
	// Return the result of sorting the supplied rows.
	return t.sort()
}

// JunctionForTest returns the junction glyph at rule position r and boundary c.
func JunctionForTest(t *Table, r, c int) (string, error) {
	// Delegate to the internal junction lookup.
	return t.hv_rune(r, c)
}
