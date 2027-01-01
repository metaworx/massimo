// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Who reads the log's rows of heating units (AP HeatSource v1.3, Block 5,
// D31-A and D32-A): a unit's row is stored with its unit's id and the
// visibility audit, so that a server without this rule shows it to holders
// of audit alone, and a reader with the rule is judged by the unit instead.

import "encoding/json"

// UnitRows is how a page of the log judges the rows of heating units
// (EventQuery.Units). A unit's row is one with a unit id, and one of Kinds
// whether it has a unit id or not. It is read where:
//
//   - its unit id is one of Visible, whatever its visibility, and whether
//     or not the query has Audit; or
//   - Unknown and the query's Audit are both set and its unit is unknown:
//     it has no unit id, or that of no unit kept of an integration that is
//     not removed (HistoryUnits).
//
// A row of a unit that is kept and is not in Visible is read by nobody,
// Audit or not. Every other row is read as without UnitRows: by its
// visibility, Audit and AuditKinds.
type UnitRows struct {
	// Visible are the ids of the units the caller sees, the deleted ones
	// kept among them.
	Visible []int64
	// Unknown admits the rows of unknown units to a query with Audit: for
	// a caller that holds audit and does not come through an integration.
	Unknown bool
	// Kinds are the kinds of which every line is a unit's, so that one
	// whose unit's row is gone, and its unit id with it, is still judged
	// as a unit's: without them it is a row of its visibility alone, which
	// a holder of audit through an integration would read.
	Kinds []string
}

// knownUnits selects the ids of the units that are known: those
// HistoryUnits lists.
const knownUnits = `SELECT n.id FROM units n JOIN integrations g ON g.id = n.integration_id AND g.deleted_at IS NULL`

// unitTerm is the term of q.Units: a row that is no unit's passes other,
// with its args, "" for every such row, and a unit's row the rule of
// UnitRows. Each column has a +, so that SQLite walks the index it walks
// without the term, in the order of the ids, and reads the term off each
// row: a page is full where the rows are there.
func unitTerm(q EventQuery, other string, args []any) (string, []any) {
	u := q.Units
	kinds := marks(len(u.Kinds))
	none := "+unit_id IS NULL AND +kind NOT IN (" + kinds + ")"
	all := append([]any{}, texts(u.Kinds)...)
	if other != "" {
		none, all = none+" AND "+other, append(all, args...)
	}
	ids, _ := json.Marshal(append([]int64{}, u.Visible...))
	admit := "+unit_id IN (SELECT value FROM json_each(?))"
	all = append(append(all, texts(u.Kinds)...), string(ids))
	if u.Unknown && q.Audit {
		admit += " OR +unit_id IS NULL OR +unit_id NOT IN (" + knownUnits + ")"
	}
	return "((" + none + ") OR ((+unit_id IS NOT NULL OR +kind IN (" + kinds + ")) AND (" + admit + ")))", all
}
