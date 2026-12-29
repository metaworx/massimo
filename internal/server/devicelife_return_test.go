// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// The replacement of a hidden or a parked predecessor, and the return of
// a replaced device (AP Apartments v1.2, Block 2a, D24.5, T8), on the
// rooms fixture (devicelife_replace_test.go).

// alertOpen reports whether the alert of log row id is open.
func alertOpen(t *testing.T, r *rig, id int64) bool {
	t.Helper()
	var v logAlertsView
	getJSON(t, r.ts, "", "/api/v1/log/alerts", &v)
	return slices.ContainsFunc(v.Alerts, func(a logAlert) bool { return a.ID == id })
}

// parked replaces 0a0204 by 0a0205, in its room already, taking 0a0204
// out of room 2 into room 0, where it stays paired under its parked name.
func parked(t *testing.T, r *rig) store.Device {
	t.Helper()
	pred := lifeRow(t, r, "0a0204")
	path := replacePath("0a0205", pred.UUID, "room0")
	code, p, body := previewOf(t, r.ts, path)
	if code != 200 || p.Details["parked_name"] != "MEQ0000204 thermostat" {
		t.Fatalf("preview: %d %s", code, body)
	}
	if rcode, rout := do(t, r.ts, "POST", path+"&plan="+p.Plan, ""); rcode != 200 || rout["ok"] != true {
		t.Fatalf("run: %d %v", rcode, rout)
	}
	r.rt.pumpSync(t) // the metadata's sync
	return pred
}

// A parked predecessor, still paired in room 0, has no life and raises
// no alert while it stays there. Moved out of room 0 it returns: a new
// life with device_returned, which names room 2, the room of the life the
// replacement ended, and how it was replaced. Its move into room 2 itself
// leaves the alert open; into room 1, another room, the move's own
// change of the list settles it at once.
func TestParkedReturns(t *testing.T) {
	t.Parallel()
	t.Run("room 0", func(t *testing.T) {
		t.Parallel()
		r := startServer(t, rooms(), stored())
		parked(t, r)
		if _, ok, err := r.st.DeviceByRF(context.Background(), r.rt.storeID.Load(), "0a0204"); err != nil || ok {
			t.Fatalf("a live life of the parked device: %v %v", ok, err)
		}
		if rows := linesOf(t, r, "device_returned"); len(rows) != 0 {
			t.Fatalf("device_returned for a device still parked: %+v", rows)
		}
	})
	for _, room := range []int{2, 1} {
		t.Run(fmt.Sprintf("room %d", room), func(t *testing.T) {
			t.Parallel()
			r := startServer(t, rooms(), stored())
			pred := parked(t, r)
			m := logMark(t, r.ts)
			if code, out := do(t, r.ts, "PUT", confirmBase+"/devices/0a0204", fmt.Sprintf(`{"room_id": %d, "copy": false}`, room)); code != 200 {
				t.Fatalf("move: %d %v", code, out)
			}
			back, _ := logAfter(t, m, "device_returned", logLine("device_returned", "0a0204"))
			life := lifeRow(t, r, "0a0204")
			if back.Level != "warn" || summaryText(&back, "room") != "2" || summaryText(&back, "replaced") != pred.UUID ||
				summaryText(&back, "replaced_as") != store.ReplacedRoom0 || summaryText(&back, "uuid") != life.UUID || life.Provisional {
				t.Fatalf("the alert: %+v, the life %+v", back, life)
			}
			if room == 2 {
				logAfter(t, m, "the move's metadata", logLine("metadata", "0a0204"))
				if !alertOpen(t, r, back.ID) {
					t.Fatal("a move into the alert's own room settled it")
				}
				return
			}
			testkit.Eventually(t, "the alert settled by the move", func() bool { return !alertOpen(t, r, back.ID) })
		})
	}
}

// A returned device's removal from the Cube settles its device_returned.
func TestReturnedRemovedSettles(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), hiddenParked(0x0a0204), stored())
	pred := lifeRow(t, r, "0a0204")
	setHidden(t, r, 0x0a0204)
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+pred.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	m := logMark(t, r.ts)
	setHidden(t, r)
	back, _ := logAfter(t, m, "device_returned", logLine("device_returned", "0a0204"))
	if !alertOpen(t, r, back.ID) {
		t.Fatal("the alert is not open")
	}
	if code, out := do(t, r.ts, "DELETE", confirmBase+"/devices/0a0204", ""); code != 200 {
		t.Fatalf("remove: %d %v", code, out)
	}
	testkit.Eventually(t, "the alert settled by the removal", func() bool { return !alertOpen(t, r, back.ID) })
}

// A predecessor removed by its replacement and paired again, the Cube
// as it began (fakecube.Server.Reset), starts an answered life and
// raises no device_returned: it was neither hidden nor parked.
func TestRemovedPredecessorRepaired(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	pred := lifeRow(t, r, "0a0204")
	path := replacePath("0a0205", pred.UUID, "remove")
	code, p, body := previewOf(t, r.ts, path)
	if code != 200 {
		t.Fatalf("preview: %d %s", code, body)
	}
	if rcode, rout := do(t, r.ts, "POST", path+"&plan="+p.Plan, ""); rcode != 200 || rout["ok"] != true {
		t.Fatalf("run: %d %v", rcode, rout)
	}
	n := r.fc.Connections()
	r.fc.Reset()
	testkit.Eventually(t, "the Cube client's greeting after the reset", func() bool {
		return r.fc.Connections() > n && r.rt.client.Connected()
	}, awayWait)
	r.rt.pumpSync(t)
	testkit.Eventually(t, "the re-paired device's life", func() bool {
		_, ok, err := r.st.DeviceByRF(context.Background(), r.rt.storeID.Load(), "0a0204")
		return err == nil && ok
	})
	life := lifeOfDevice(t, r, "0a0204")
	if life["provisional"] != nil || life["revivable"] != nil || life["uuid"] == pred.UUID || life["life"] != float64(1) {
		t.Fatalf("the re-paired device: %v", life)
	}
	if rows := linesOf(t, r, "device_returned"); len(rows) != 0 {
		t.Fatalf("device_returned for a predecessor removed: %+v", rows)
	}
}

// lifeNotStartedReason's tokens (S1): a move's room that stayed, a life
// ended meanwhile or gone, a re-pairing unanswered, any other error of
// the store. The route reaches only ended (TestDeviceMoveLifeNotStarted):
// it refuses a move answered new within the same room, and of a
// provisional life, before anything is sent.
func TestLifeNotStartedReason(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		err  error
		want string
	}{
		{fmt.Errorf("device 0a0204: new life: %w", errRoomStayed), "stayed"},
		{fmt.Errorf("device 0a0204: new life: %w", store.ErrNotLive), "ended"},
		{store.ErrNoDevice, "ended"},
		{fmt.Errorf("device 0a0204: new life: %w", store.ErrUnanswered), "unanswered"},
		{errors.New("store: database is locked"), "store"},
	} {
		if got := lifeNotStartedReason(c.err); got != c.want {
			t.Errorf("%v: %q, want %q", c.err, got, c.want)
		}
	}
}

// A predecessor on a Cube the server does not serve is hidden: linked
// without a question, its life ended, nothing sent.
func TestReplaceOnAnUnservedCube(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	ctx := context.Background()
	row, err := r.st.AddCube(ctx, store.Cube{Serial: "KEQ0000300"}, 0)
	if err != nil {
		t.Fatal(err)
	}
	in := []store.DeviceInput{{Serial: "MEQ0000304", RFAddress: "0a0304", Type: cube.DeviceRadiatorThermostat.String(), Name: "Heizung Gast"}}
	if _, err := r.st.SyncDevices(ctx, row.ID, "KEQ0000300", in); err != nil {
		t.Fatal(err)
	}
	other, ok, err := r.st.DeviceByRF(ctx, row.ID, "0a0304")
	if err != nil || !ok {
		t.Fatalf("the other Cube's life: %v %v", ok, err)
	}
	received := cubewatch.Lines(r.fc)
	sent := received.Mark()
	if code, out := do(t, r.ts, "POST", confirmBase+"/devices/0a0205/life", `{"replaces": "`+other.UUID+`"}`); code != 200 {
		t.Fatalf("replaces: %d %v", code, out)
	}
	time.Sleep(testkit.Scale(100 * time.Millisecond))
	sameLines(t, received, sent, nil)
	if ended := rowOf(t, r, other.UUID); ended.EndedAt == "" || ended.ReplacedAs != store.ReplacedHidden {
		t.Fatalf("the predecessor's life: %+v", ended)
	}
	if d := lifeRow(t, r, "0a0205"); d.ReplacesID != other.ID {
		t.Fatalf("the new life: %+v", d)
	}
	testkit.Eventually(t, "the device_replaces line", func() bool {
		rows := linesOf(t, r, "device_replaces")
		return len(rows) == 1 && strings.Contains(string(rows[0].Data), `"predecessor":"hidden"`)
	})
}

// A predecessor on a Cube the server serves that has not completed its
// first greeting (secondCube, which never connects) is refused, 503
// cube_not_connected_yet, by POST …/life and by the replacement's route:
// the Cube's device list not read, an active device would read as hidden,
// and its life end replaced hidden. Nothing is linked or ended.
func TestReplaceOnACubeNotGreeted(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored(), alsoCube(secondCube))
	ctx := context.Background()
	row := rowID(t, r.st, secondCube.Serial)
	in := []store.DeviceInput{{Serial: "MEQ0000904", RFAddress: "0a0904", Type: cube.DeviceRadiatorThermostat.String(), Name: "Heizung Gast"}}
	if _, err := r.st.SyncDevices(ctx, row, secondCube.Serial, in); err != nil {
		t.Fatal(err)
	}
	other, ok, err := r.st.DeviceByRF(ctx, row, "0a0904")
	if err != nil || !ok {
		t.Fatalf("the other Cube's life: %v %v", ok, err)
	}
	checkRefusals(t, r.ts, []refusalCase{
		{method: "POST", path: confirmBase + "/devices/0a0205/life", body: `{"replaces": "` + other.UUID + `"}`, status: 503, code: "cube_not_connected_yet"},
		{method: "GET", path: replacePath("0a0205", other.UUID, ""), status: 503, code: "cube_not_connected_yet"},
	})
	if rowOf(t, r, other.UUID).EndedAt != "" || lifeRow(t, r, "0a0205").ReplacesID != 0 {
		t.Fatal("linked to a predecessor whose Cube is not greeted")
	}
}
