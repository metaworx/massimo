// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The audit's rows of heating units (AP HeatSource v1.3, Block 5, D38-A).

import (
	"encoding/json"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
)

// auditIDs are the ids of the rows the caller is listed that keep holds,
// newest first.
func auditIDs(t *testing.T, c cmdRig, rd unitReader, query string, keep func(auditView) bool) (ids []int64) {
	t.Helper()
	resp, text := callWith(t, c.r.ts, "GET", "/api/v1/audit"+query, rd.key, "", rd.headers)
	var rows []auditView
	if resp.StatusCode != 200 || json.Unmarshal([]byte(text), &rows) != nil {
		t.Fatalf("%s: the audit: %d %s", rd.who, resp.StatusCode, text)
	}
	for _, row := range rows {
		if keep == nil || keep(row) {
			ids = append(ids, row.ID)
		}
	}
	return ids
}

// A caller through an integration is listed a unit's audit row only where
// it sees the unit, so never a row of an unknown or a deleted unit; a user
// is listed every row; a page holds as many rows as asked for.
func TestUnitAuditRowsThroughAnIntegration(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	owner := unitReader{who: "the owner", key: c.owner}
	i, other := registerHAAt(t, c.r.st, strings.Repeat("9", 32), integrationCeiling)
	made := userToken(t, c.r.st, "made", store.RoleOwner)
	asAnIntegrations(t, c.r.st, "made", i)
	through := []unitReader{{who: "another integration", key: other}, {who: "a user it made", key: made}}
	source := unitReader{who: "the source's key", key: c.key}
	flag := func(on bool) {
		t.Helper()
		if code, text := callAPI(t, c.r.ts, "PUT", "/api/v1/integrations/"+c.i.UUID, "secret", `{"units_to_integrations":`+strconv.FormatBool(on)+`}`); code != 200 {
			t.Fatal(code, text)
		}
	}
	// otherRow writes a row of no unit, between the unit's.
	otherRow := func(key string) {
		t.Helper()
		if code, text := callAPI(t, c.r.ts, "POST", "/api/v1/roles", "secret", `{"key":"`+key+`"}`); code != 201 {
			t.Fatal(code, text)
		}
	}

	otherRow("one")
	c.confirm(t, c.setUnit(t, "eco", "true"), `{"ok":true}`)
	otherRow("two")
	c.post(t, "/set", c.owner, `{"field":"mode","value":7}`, nil) // refused
	resp, text := c.post(t, "/actions/quit", c.owner, `{}`, nil)
	c.confirm(t, accepted(t, resp, text), `{"ok":false,"error":"no"}`)
	c.post(t, "/actions/nothing", c.owner, `{}`, nil) // refused
	otherRow("three")
	callWith(t, c.r.ts, "POST", "/api/v1/units/nothing/set", c.owner, `{"field":"eco","value":true}`, nil)
	otherRow("four")

	const all = "?limit=1000"
	unitRow := func(a auditView) bool { return strings.HasPrefix(a.Target, "unit:") }
	ofUnit := func(a auditView) bool { return a.Target == "unit:"+c.unit }
	noUnit := func(a auditView) bool { return !unitRow(a) }
	seen := func(a auditView) bool { return ofUnit(a) || noUnit(a) }
	if n := len(auditIDs(t, c, owner, all, ofUnit)); n < 5 {
		t.Fatalf("%d rows of the unit", n)
	}

	check := func(when string, rd unitReader, keep func(auditView) bool) {
		t.Helper()
		want := auditIDs(t, c, owner, all, keep)
		if got := auditIDs(t, c, rd, all, nil); !slices.Equal(got, want) {
			t.Errorf("%s, %s: listed %v, want %v", when, rd.who, got, want)
		}
		// A page is as long as asked for and holds the newest of them.
		for _, limit := range []int{1, 2, 4} {
			query := "?limit=" + strconv.Itoa(limit)
			if got := auditIDs(t, c, rd, query, nil); !slices.Equal(got, want[:min(limit, len(want))]) {
				t.Errorf("%s, %s, limit %d: listed %v of %v", when, rd.who, limit, got, want)
			}
		}
	}
	for _, rd := range through {
		check("hidden", rd, noUnit)
		if got, want := auditIDs(t, c, rd, all+"&user=boss", nil), auditIDs(t, c, owner, all+"&user=boss", noUnit); !slices.Equal(got, want) {
			t.Errorf("%s, by user: listed %v, want %v", rd.who, got, want)
		}
	}
	flag(true)
	for _, rd := range through {
		check("shown", rd, seen)
		if got, want := auditIDs(t, c, rd, all+"&user=boss", nil), auditIDs(t, c, owner, all+"&user=boss", seen); !slices.Equal(got, want) {
			t.Errorf("%s, by user: listed %v, want %v", rd.who, got, want)
		}
	}
	check("shown", source, noUnit)
	if got := auditIDs(t, c, owner, all, unitRow); len(got) <= len(auditIDs(t, c, owner, all, ofUnit)) {
		t.Errorf("the owner is not listed the unknown unit's row: %v", got)
	}

	if code, text := callAPI(t, c.r.ts, "DELETE", unitPath, c.key, ""); code != 200 {
		t.Fatal(code, text)
	}
	for _, rd := range through {
		check("deleted", rd, noUnit)
	}
	if n := len(auditIDs(t, c, owner, all, ofUnit)); n < 6 {
		t.Errorf("the owner is listed %d rows of the deleted unit", n)
	}
}
