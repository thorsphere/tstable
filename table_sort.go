// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstable

// Import packages
import (
	"sort"    // Import the sort package for ordering rows.
	"strings" // Import the strings package for lowercasing sort keys.

	"github.com/thorsphere/tserr" // Import the tserr package for structured errors.
)

// sort orders rows in place by the lowercased values of the column selected by SortBy.
// It skips sorting when disabled or when the table has separators, and returns an
// error if t is nil or any row to be sorted lacks the selected column.
func (t *Table) sort() error {
	// Return an error if t is nil.
	if t == nil {
		return tserr.NilPtr()
	}
	// Skip sorting if it is disabled, there are fewer than two rows, or separators are present.
	if t.key < 0 || len(t.rows) < 2 || len(t.separators) > 0 {
		return nil
	}
	// Check every row before sorting mutates the table.
	for _, row := range t.rows {
		// Return an error if the selected column is missing.
		if t.key >= len(row) {
			return tserr.Lower(&tserr.LowerArgs{Var: "sort column index", Actual: int64(t.key), HigherBound: int64(len(row))})
		}
	}
	// Sort rows using the selected column.
	sort.Slice(t.rows, func(i, j int) bool {
		// Compare lowercased values without modifying the cells.
		return strings.ToLower(t.rows[i][t.key]) < strings.ToLower(t.rows[j][t.key])
	})
	// Return no error to indicate success.
	return nil
}
