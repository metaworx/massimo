// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// What main brought to the log stays off a scoped reader's (AP Apartments
// v1.6, Block 19): no row says what changed a setpoint (set_by), whoever
// did it, and a settings run's lines, which name rooms, are not listed.
func TestScopedLogHasNoSetByAndNoSettingsRun(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	now := clock.Now()
	room1 := v.roomRowID(t, "KEQ0000100", 1)
	hana, _ := v.guest(t, "hana", lodgerN, 0)
	line := func(kind, setBy string, user int64) int64 {
		ev := event{Kind: kind, Source: "device", Device: "0a0102", SetBy: setBy}
		ev.userID = user
		return v.roomLine(t, "KEQ0000100", now.Add(-time.Minute), room1, 0, ev)
	}
	own := line("state", setByUser, gina.ID)
	others := line("state", setByUser, hana.ID)
	proxy := line("state", setByProxy, 0)
	run := line("config_run_room", "", 0)
	whole := line("config_run", "", 0)
	lines := logLinesOf(t, v.ts, key, "?level=debug&limit=1000", nil)
	if got := lineIDs(lines); !slices.Equal(got, []int64{own, others, proxy}) {
		t.Errorf("the guest's log lists %v, want %v", got, []int64{own, others, proxy})
	}
	for _, l := range lines {
		if _, has := l["set_by"]; has {
			t.Errorf("a line says who changed it: %v", l)
		}
	}
	all := logLinesOf(t, v.ts, "secret", "?level=debug&limit=1000", nil)
	ids := lineIDs(all)
	if !slices.Contains(ids, run) || !slices.Contains(ids, whole) || lineByID(t, all, proxy)["set_by"] != setByProxy {
		t.Errorf("the owner's log: %v", all)
	}
}

// room_name makes a room, which is in no apartment: a scoped user, whatever
// its role holds, moves and adds into none (AP Apartments v1.6, Block 19).
func TestScopedUserMakesNoRoom(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "mover", Capabilities: []string{"read", "structure", "rename"}}, 0); err != nil {
		t.Fatal(err)
	}
	mo, key := v.guest(t, "mo", "mover", 0)
	v.stayBetween(t, clock, "casa", mo.Name, -1, 1)
	rooms := func() int { return len(v.rt.client.Snapshot().Metadata().Rooms) }
	before := rooms()
	code, body := callAPI(t, v.ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a0102", key, `{"room_name":"Attic"}`)
	if code != 404 || rooms() != before {
		t.Errorf("a scoped user's room_name: %d %s, %d rooms of %d", code, body, rooms(), before)
	}
}
