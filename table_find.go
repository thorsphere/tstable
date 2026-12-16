// Required Notice: Copyright (c) 2023-2026 thorsphere (https://thorsphere.com)
//
// SPDX-License-Identifier: PolyForm-Noncommercial-1.0.0
// Use is governed by the PolyForm Noncommercial License 1.0.0 that can be
// found in the LICENSE.md file. Any use not permitted by the license requires a separate license.

package tstable

// Import packages
import (
	"github.com/thorsphere/tserr" // Import the tserr package for lookup errors.
)

// find returns the zero-based index of the first column whose header exactly
// matches h. It returns -1 and an error if t is nil, has no headers, or has
// no matching header.
func (t *Table) find(h string) (int, error) {
	// Reject a nil table before accessing its headers.
	if t == nil {
		// Report the nil receiver.
		return -1, tserr.NilPtr()
	}
	// Reject a table without headers.
	if len(t.header) == 0 {
		// Report the empty header slice.
		return -1, tserr.Empty("header")
	}
	// Visit headers in column order.
	for i, header := range t.header {
		// Compare the header exactly, including case and whitespace.
		if header == h {
			// Return the first matching index.
			return i, nil
		}
	}
	// Report that no header matched.
	return -1, tserr.NotExistent(h)
}
