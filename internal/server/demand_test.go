// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// noDemand is the answer where no room calls.
const noDemand = `{"count":0,"rooms":[],"stale_count":0}`

// demandLines are the answer's rooms as "cube room actual setpoint", the
// room by its number in names (by uid), "-" for a value left out, and
// "stale" after a room so marked.
func demandLines(t *testing.T, v demandView, names map[string]string) []string {
	t.Helper()
	out := []string{}
	for _, r := range v.Rooms {
		actual, sn := "-", r.CubeSerial
		if r.ActualTemp != nil {
			actual = trimFloat(*r.ActualTemp)
		}
		if sn == "" {
			sn = "-"
		}
		name, ok := names[r.RoomUID]
		if !ok {
			t.Errorf("a room of an unknown uid %q", r.RoomUID)
		}
		line := strings.Join([]string{sn, name, actual, trimFloat(r.Setpoint)}, " ")
		if r.Stale {
			line += " stale"
		}
		out = append(out, line)
	}
	return out
}

// trimFloat is a temperature as JSON writes it.
func trimFloat(f float64) string {
	b, _ := json.Marshal(f)
	return string(b)
}

// The rooms that call are those with a valve open, or with an actual
// temperature below the setpoint; the range is of those alone. The fixture's
// room 1 has a wall thermostat at 21.4 and a valve at 15 % (0a0203), room 2
// three radiator thermostats with a median of 19.5 and closed valves, room 3
// a window contact alone; every setpoint is 20.
func TestDemand(t *testing.T) {
	t.Parallel()
	type change struct {
		rf []cube.RFAddress
		st fakecube.State
	}
	room1 := []cube.RFAddress{0x0a0201, 0x0a0202, 0x0a0203}
	room2 := []cube.RFAddress{0x0a0204, 0x0a0205, 0x0a0206}
	const old, fresh = time.Nanosecond, 1000 * time.Hour
	asRecorded := []string{"KEQ0000100 1 21.4 20", "KEQ0000100 2 19.5 20"}
	for _, c := range []struct {
		name            string
		changes         []change
		hidden          []cube.RFAddress
		down            bool          // the Cube goes away before the demand is asked
		radiator, wall  time.Duration // the stale thresholds, 0 for the defaults
		want            []string
		lowest, highest float64
	}{
		{name: "a valve open above the target, and below it with closed valves",
			want: asRecorded, lowest: 20, highest: 20},
		{name: "the targets' range",
			changes: []change{{room1, fakecube.State{Setpoint: new(22.5)}}},
			want:    []string{"KEQ0000100 1 21.4 22.5", "KEQ0000100 2 19.5 20"}, lowest: 20, highest: 22.5},
		{name: "a closed valve above the target, and at the target",
			changes: []change{
				{room1[2:], fakecube.State{ValvePct: new(0)}},
				{room2, fakecube.State{Setpoint: new(19.5)}},
			}, want: []string{}},
		{name: "no actual temperature and closed valves",
			changes: []change{
				{room1[2:], fakecube.State{ValvePct: new(0)}},
				{room2, fakecube.State{ActualTemp: new(0.0)}},
			}, want: []string{}},
		{name: "no actual temperature and a valve open",
			changes: []change{
				{room2, fakecube.State{ActualTemp: new(0.0)}},
				{room2[:1], fakecube.State{ValvePct: new(30)}},
			}, want: []string{"KEQ0000100 1 21.4 20", "KEQ0000100 2 - 20"}, lowest: 20, highest: 20},
		{name: "a hidden room", hidden: room2,
			want: []string{"KEQ0000100 1 21.4 20"}, lowest: 20, highest: 20},
		{name: "a Cube that is down: its last states count, as old", down: true,
			want: []string{"KEQ0000100 1 21.4 20 stale", "KEQ0000100 2 19.5 20 stale"}, lowest: 20, highest: 20},
		{name: "a radiator thermostat with a link error",
			changes: []change{{room2[:1], fakecube.State{LinkError: new(true)}}},
			want:    []string{"KEQ0000100 1 21.4 20", "KEQ0000100 2 19.5 20 stale"}, lowest: 20, highest: 20},
		{name: "a wall thermostat with a link error",
			changes: []change{{room1[:1], fakecube.State{LinkError: new(true)}}},
			want:    []string{"KEQ0000100 1 21.4 20 stale", "KEQ0000100 2 19.5 20"}, lowest: 20, highest: 20},
		{name: "a stale actual temperature, no fresh one", radiator: fresh, wall: old,
			want: []string{"KEQ0000100 1 21.4 20 stale", "KEQ0000100 2 19.5 20"}, lowest: 20, highest: 20},
		{name: "stale radiator thermostats", radiator: old, wall: fresh,
			want: []string{"KEQ0000100 1 21.4 20 stale", "KEQ0000100 2 19.5 20 stale"}, lowest: 20, highest: 20},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(),
				withOptions(Options{StaleAfter: c.radiator, StaleAfterWall: c.wall}), withCube(func(cfg *CubeConfig) { cfg.Hidden = c.hidden }), withFake(func(fc *fakecube.Server) {
					for _, ch := range c.changes {
						for _, rf := range ch.rf {
							if err := fc.SetState(rf, ch.st); err != nil {
								t.Fatal(err)
							}
						}
					}
				}))
			var cubeRooms []struct {
				ID  int    `json:"id"`
				UID string `json:"room_uid"`
			}
			getJSON(t, r.ts, "", "/api/v1/cubes/KEQ0000100/rooms", &cubeRooms)
			names := map[string]string{}
			for _, rm := range cubeRooms {
				names[rm.UID] = trimFloat(float64(rm.ID))
			}
			if c.down {
				r.fc.Pause()
				testkit.Eventually(t, "the Cube away", func() bool { return !r.rt.client.Connected() }, awayWait)
			}
			var v demandView
			getJSON(t, r.ts, "", "/api/v1/demand", &v)
			marked := 0
			for _, line := range c.want {
				if strings.HasSuffix(line, " stale") {
					marked++
				}
			}
			if got := demandLines(t, v, names); !slices.Equal(got, c.want) || v.Count != len(c.want) || v.StaleCount != marked {
				t.Errorf("count %d, stale %d, rooms %q, want %q", v.Count, v.StaleCount, got, c.want)
			}
			switch {
			case len(c.want) == 0:
				code, text := callAPI(t, r.ts, "GET", "/api/v1/demand", "", "")
				if code != 200 || compactJSON(t, json.RawMessage(text)) != noDemand {
					t.Errorf("no room calls: %d %s", code, text)
				}
			case v.LowestSetpoint == nil || v.HighestSetpoint == nil || *v.LowestSetpoint != c.lowest || *v.HighestSetpoint != c.highest:
				t.Errorf("the range: %v to %v, want %v to %v", v.LowestSetpoint, v.HighestSetpoint, c.lowest, c.highest)
			}
		})
	}
}

// A scoped principal gets the calling rooms of its scope, over both Cubes,
// and no Cube; its count and range are of those alone. The rig parks 0a0205,
// which leaves the first Cube's room 2 at a median above its setpoint.
func TestScopedDemand(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	testkit.Ready(t, v.rt2.client)
	_, ginaKey := v.guest(t, "gina", store.RoleGuest, 0)
	v.stayNow(t, time.Now(), "casa", "gina")
	names := map[string]string{}
	for sn, byID := range v.room {
		for id, uid := range byID {
			names[uid] = sn + "/" + trimFloat(float64(id))
		}
	}
	ask := func(key string) (demandView, string) {
		t.Helper()
		code, text := callAPI(t, v.ts, "GET", "/api/v1/demand", key, "")
		if code != 200 {
			t.Fatalf("the demand: %d %s", code, text)
		}
		var out demandView
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			t.Fatal(err)
		}
		return out, text
	}
	all, _ := ask("secret")
	if got, want := demandLines(t, all, names), []string{
		"KEQ0000100 KEQ0000100/1 21.4 20", "KEQ0000300 KEQ0000300/1 21.4 20", "KEQ0000300 KEQ0000300/2 19.5 20",
	}; !slices.Equal(got, want) || all.Count != 3 {
		t.Errorf("the owner: count %d, %q, want %q", all.Count, got, want)
	}
	out, text := ask(ginaKey)
	if got, want := demandLines(t, out, names), []string{
		"- KEQ0000100/1 21.4 20", "- KEQ0000300/2 19.5 20",
	}; !slices.Equal(got, want) || out.Count != 2 {
		t.Errorf("a guest of casa: count %d, %q, want %q", out.Count, got, want)
	}
	if strings.Contains(text, "cube") || strings.Contains(text, "KEQ") {
		t.Errorf("a scoped answer names a Cube: %s", text)
	}
	// The second Cube goes away: the guest is told its room there is old.
	v.fc2.Pause()
	testkit.Eventually(t, "the second Cube away", func() bool { return !v.rt2.client.Connected() }, awayWait)
	out, _ = ask(ginaKey)
	if got, want := demandLines(t, out, names), []string{
		"- KEQ0000100/1 21.4 20", "- KEQ0000300/2 19.5 20 stale",
	}; !slices.Equal(got, want) || out.Count != 2 || out.StaleCount != 1 {
		t.Errorf("a guest, a Cube down: count %d, stale %d, %q, want %q", out.Count, out.StaleCount, got, want)
	}
	_, miaKey := v.guest(t, "mia", store.RoleGuest, 0)
	if _, text := ask(miaKey); compactJSON(t, json.RawMessage(text)) != noDemand {
		t.Errorf("a guest without a stay: %s", text)
	}
}
