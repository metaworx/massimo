// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

import (
	"context"
	"encoding/json"
	"fmt"
	"slices"
	"strings"
	"testing"
)

// unitLog is a log with rows of a visible unit, a hidden one, a deleted
// one, a unit of a removed integration, a unit's line that lost its unit,
// and rows of no unit, each named by its source.
type unitLog struct {
	*Store
	t                     *testing.T
	shown, hidden, buried int64
	lost                  int64 // of an integration removed since
}

func newUnitLog(t *testing.T) unitLog {
	t.Helper()
	ctx := context.Background()
	s, i, u := unitBox(t)
	x := unitLog{Store: s, t: t, shown: u.ID}
	for _, c := range []struct {
		key string
		id  *int64
	}{{"hidden", &x.hidden}, {"buried", &x.buried}, {"lost", &x.lost}} {
		made, _, err := s.PutUnit(ctx, i.ID, c.key, []byte(boilerDescription), 0)
		if err != nil {
			t.Fatal(err)
		}
		*c.id = made.ID
	}
	// The unit of a removed integration: one of another integration's row,
	// marked removed.
	at := s.nowText()
	for _, q := range []string{
		`INSERT INTO integrations (uuid, kind, created_at, updated_at, deleted_at) VALUES ('removed', 'homeassistant', '` + at + `', '` + at + `', '` + at + `')`,
		fmt.Sprintf(`UPDATE units SET integration_id = (SELECT id FROM integrations WHERE uuid = 'removed') WHERE id = %d`, x.lost),
	} {
		if _, err := s.db.ExecContext(ctx, q); err != nil {
			t.Fatal(err)
		}
	}
	return x
}

// add writes one row: its name is its source.
func (x unitLog) add(name, kind string, level int, unit int64, visibility string) {
	x.t.Helper()
	if err := x.InsertEvent(context.Background(), Event{Kind: kind, Source: name, Level: level, UnitID: unit, Visibility: visibility, Data: json.RawMessage(`{}`)}); err != nil {
		x.t.Fatal(err)
	}
}

// rowsOfEach writes the rows of every sort, at the level, as unit_line.
func (x unitLog) rowsOfEach(level int) {
	x.t.Helper()
	for _, r := range []struct {
		name string
		unit int64
	}{{"shown", x.shown}, {"hidden", x.hidden}, {"buried", x.buried}, {"lost", x.lost}, {"cleared", 0}} {
		x.add(r.name, "unit_line", level, r.unit, VisibilityAudit)
	}
	x.add("plain", "change", level, 0, VisibilityRead)
	x.add("audited", "change", level, 0, VisibilityAudit)
	x.add("signin", "login_failed", level, 0, VisibilityAudit)
}

// sources are the names of a page's rows, sorted.
func (x unitLog) sources(q EventQuery) []string {
	x.t.Helper()
	q.Server = true
	page, err := x.Events(context.Background(), q)
	if err != nil {
		x.t.Fatal(err)
	}
	out := []string{}
	for _, e := range page {
		out = append(out, e.Source)
	}
	slices.Sort(out)
	return out
}

// A unit's row is read by who sees its unit, in place of by audit; one of
// an unknown unit by holders of audit that the server says may; every other
// row as before. The open rows the same.
func TestUnitRows(t *testing.T) {
	t.Parallel()
	for _, open := range []bool{false, true} {
		x := newUnitLog(t)
		level := LevelInfo
		if open {
			level = LevelWarn
		}
		x.rowsOfEach(level)
		visible := []int64{x.shown, x.buried}
		kinds := []string{"unit_line"}
		rule := func(visible []int64, unknown bool) *UnitRows {
			return &UnitRows{Visible: visible, Unknown: unknown, Kinds: kinds}
		}
		for name, c := range map[string]struct {
			q    EventQuery
			want []string
		}{
			"no rule, no audit": {EventQuery{}, []string{"plain"}},
			"units without audit": {EventQuery{Units: rule(visible, false)},
				[]string{"buried", "plain", "shown"}},
			"unknown needs audit": {EventQuery{Units: rule(visible, true)},
				[]string{"buried", "plain", "shown"}},
			"audit": {EventQuery{Audit: true, Units: rule(visible, true)},
				[]string{"audited", "buried", "cleared", "lost", "plain", "shown", "signin"}},
			"audit through an integration": {EventQuery{Audit: true, Units: rule(visible, false)},
				[]string{"audited", "buried", "plain", "shown", "signin"}},
			"audit without units.read": {EventQuery{Audit: true, Units: rule(nil, true)},
				[]string{"audited", "cleared", "lost", "plain", "signin"}},
			"nothing of units": {EventQuery{Units: rule(nil, false)}, []string{"plain"}},
			"an audit kind": {EventQuery{AuditKinds: []string{"login_failed"}, Units: rule(visible, false)},
				[]string{"buried", "plain", "shown", "signin"}},
			"one kind": {EventQuery{Kind: "unit_line", Units: rule(visible, false)},
				[]string{"buried", "shown"}},
		} {
			c.q.Open = open
			if got := x.sources(c.q); !slices.Equal(got, c.want) {
				t.Errorf("open %v: %s: %v, want %v", open, name, got, c.want)
			}
		}
		if !open {
			continue
		}
		// The unit kinds left out of the level by visibility alone, and
		// read beside it.
		if got, err := x.OpenLevel(context.Background(), nil, false, kinds); err != nil || got != LevelWarn {
			t.Errorf("open level: %d %v", got, err)
		}
		x.add("alone", "unit_line", LevelError, x.shown, VisibilityAudit)
		if got, err := x.OpenLevel(context.Background(), nil, true, kinds); err != nil || got != LevelWarn {
			t.Errorf("open level with the unit kind left out: %d %v", got, err)
		}
		high := LevelError
		if got := x.sources(EventQuery{Open: true, Kind: "unit_line", MinLevel: &high, Units: rule(visible, false)}); !slices.Equal(got, []string{"alone"}) {
			t.Errorf("the unit's level read beside: %v", got)
		}
	}
}

// The rows left out leave no gap in a page: it is as long as asked while
// rows the caller reads remain, newest first and forward.
func TestUnitRowsFillAPage(t *testing.T) {
	t.Parallel()
	x := newUnitLog(t)
	for range 20 {
		x.add("shown", "unit_line", LevelWarn, x.shown, VisibilityAudit)
		for range 5 {
			x.add("hidden", "unit_line", LevelWarn, x.hidden, VisibilityAudit)
		}
	}
	rule := &UnitRows{Visible: []int64{x.shown}, Kinds: []string{"unit_line"}}
	warn := LevelWarn
	for name, q := range map[string]EventQuery{
		"newest":  {Units: rule},
		"forward": {Units: rule, Forward: true, AfterID: 1},
		"warn":    {Units: rule, MinLevel: &warn},
		"open":    {Units: rule, Open: true},
	} {
		q.Limit = 7
		if got := x.sources(q); len(got) != 7 || slices.Contains(got, "hidden") {
			t.Errorf("%s: %v", name, got)
		}
	}
}

// The rule is read off the rows of the walk a page makes without it: the
// same index, the same bounds.
func TestUnitRowsKeepTheIndex(t *testing.T) {
	t.Parallel()
	s := open(t, t.TempDir())
	warn := LevelWarn
	rule := &UnitRows{Visible: []int64{1, 2}, Unknown: true, Kinds: []string{"unit_line"}}
	group := []openGroup{{0, "unit_line", VisibilityAudit, LevelWarn}}
	for name, q := range map[string]EventQuery{
		"a page": {}, "before a line": {BeforeID: 100}, "of a kind": {Kind: "change"}, "warnings": {MinLevel: &warn},
		"of a user": {UserID: 1}, "of a source": {Source: "system"},
	} {
		for _, audit := range []bool{false, true} {
			q.Audit, q.Units = audit, nil
			query, args := eventsQuery(q, 0, 100)
			without := queryPlan(t, s, query, args...)
			q.Units = rule
			query, args = eventsQuery(q, 0, 100)
			with := queryPlan(t, s, query, args...)
			// the walk is the plan's first step; the rule's own lists follow
			walk, _, _ := strings.Cut(without, "; ")
			if first, _, _ := strings.Cut(with, "; "); first != walk || strings.Contains(with, "log_unit_time") || strings.Contains(with, "B-TREE") {
				t.Errorf("%s, audit %v: %s, without the rule %s", name, audit, with, without)
			}
			t.Logf("%s, audit %v: %s", name, audit, with)
		}
	}
	query, args := openQuery(EventQuery{Units: rule}, 0, group, 100)
	if plan := queryPlan(t, s, query, args...); !strings.HasPrefix(plan, "SEARCH log USING INDEX log_open (cube_id=? AND kind=? AND visibility=? AND level=?)") {
		t.Errorf("open: %s", plan)
	}
}
