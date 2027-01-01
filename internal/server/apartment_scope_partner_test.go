// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
)

// A scoped reader is told the partner of a linked change where it is a
// device of the line's own room, and nothing else of its summary; on a row
// of a move, read by the room the device left, neither it nor "linked", nor
// "window": the partner and the window are of the room the device went to.
func TestScopedReaderAndALinkedChangesPartner(t *testing.T) {
	t.Parallel()
	in := nameRule{partner: func(cube, room int64, rf string) bool { return cube == 1 && room == 2 && rf == "0a0202" }}
	line := func(by string, room int64, moved bool) event {
		return event{Kind: "state", SetBy: by, cubeRow: 1, roomRow: room, moved: moved, Summary: map[string]any{"partner": "0a0202", "remote": "192.0.2.7"}}
	}
	named := map[string]any{"partner": "0a0202"}
	for _, r := range []struct {
		name    string
		told    event
		setBy   string
		summary map[string]any
	}{
		{"linked, on the stream", in.told(line(setByLinked, 2, false)), setByLinked, named},
		{"linked, in the log", in.row(line(setByLinked, 2, false)), setByLinked, named},
		{"a partner of another room", in.row(line(setByLinked, 3, false)), setByLinked, nil},
		{"a rule that knows no rooms", nameRule{}.row(line(setByLinked, 2, false)), setByLinked, nil},
		{"a moved row", in.row(line(setByLinked, 2, true)), setByOther, nil},
		{"a window on a moved row", in.row(line(setByWindow, 2, true)), setByOther, nil},
		{"a window on a moved row, on the stream", in.told(line(setByWindow, 2, true)), setByOther, nil},
		{"a window of the room", in.row(line(setByWindow, 2, false)), setByWindow, nil},
		{"another source with a partner", in.row(line(setByProgram, 2, false)), setByProgram, nil},
	} {
		if r.told.SetBy != r.setBy || !reflect.DeepEqual(r.told.Summary, r.summary) {
			t.Errorf("%s: %q %v, want %q %v", r.name, r.told.SetBy, r.told.Summary, r.setBy, r.summary)
		}
	}
}

// A device moved from another apartment's room into the guest's, whose
// change follows a device of the room it was in: the guest reads "linked"
// without it, in the log and on the stream. A partner of the line's own
// room is named, until it leaves the room.
func TestLinkedPartnerOfAnotherRoom(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	move := func(rf string, room uint8) {
		t.Helper()
		if code, out := callAPI(t, v.ts, "PUT", confirmBase+"/devices/"+rf, "secret", fmt.Sprintf(`{"room_id":%d}`, room)); code != 200 {
			t.Fatalf("move %s: %d %s", rf, code, out)
		}
		testkit.Eventually(t, "the move in the store", func() bool {
			d, ok := v.rt.deviceOf(rf)
			return ok && d.RoomID == v.rt.roomRow(room)
		})
	}
	stream := v.openApt(t, token, "", "")
	var cur testkit.Cursor
	// follows emits a linked change of rf after partner and returns it as
	// the guest's stream writes it
	follows := func(rf, partner string) string {
		t.Helper()
		i := slices.IndexFunc(v.s.devicesOf(v.rt, view.KindAll), func(d view.Device) bool { return d.RFAddress == rf })
		v.s.emitBy(v.rt, event{Kind: "state", Device: rf, SetBy: setByLinked, Summary: map[string]any{"partner": partner}, State: v.s.devicesOf(v.rt, view.KindAll)[i]})
		e, next := stream.Await(t, cur, "the linked line of "+rf, func(e testkit.Event) bool {
			b, _ := json.Marshal(e)
			return strings.Contains(string(b), `linked`) && strings.Contains(string(b), rf)
		})
		cur = next
		b, _ := json.Marshal(e)
		return string(b)
	}
	read := func() string {
		code, text := callAPI(t, v.ts, "GET", "/api/v1/log?level=debug&limit=200", token, "")
		if code != 200 {
			t.Fatalf("log: %d %s", code, text)
		}
		return compact(t, text)
	}

	move("0a0204", 1)
	if got := follows("0a0204", "0a0205"); strings.Contains(got, "0a0205") {
		t.Errorf("the stream names a device of another room: %s", got)
	}
	testkit.Eventually(t, "the line in the log", func() bool { return strings.Contains(read(), `"set_by":"linked"`) })
	if text := read(); strings.Contains(text, "partner") {
		t.Errorf("the log names a device of another room: %s", text)
	}

	if got := follows("0a0201", "0a0202"); !strings.Contains(got, `partner`) {
		t.Errorf("the stream, a partner of the room: %s", got)
	}
	testkit.Eventually(t, "the partner in the log", func() bool { return strings.Contains(read(), `"partner":"0a0202"`) })
	move("0a0202", 2)
	if text := read(); strings.Contains(text, `"partner":"0a0202"`) {
		t.Errorf("the log names a partner that left the room: %s", text)
	}
}

// Through the guest's log: the guest reads the partner of a linked
// change in its room, and setpoints=no_program leaves the line out as it
// leaves the week programme's.
func TestScopedLogAndALinkedChange(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	d := v.roomDevice(t, v.rt, 1)
	v.s.emitBy(v.rt, event{Kind: "state", Device: d.RFAddress, SetBy: setByLinked, Summary: map[string]any{"partner": "0a0202"}, State: d})
	read := func(query string) string {
		code, text := callAPI(t, v.ts, "GET", "/api/v1/log?level=debug"+query, token, "")
		if code != 200 {
			t.Fatalf("log%s: %d %s", query, code, text)
		}
		return compact(t, text)
	}
	testkit.Eventually(t, "the linked line", func() bool { return strings.Contains(read(""), `"set_by":"linked"`) })
	if text := read(""); !strings.Contains(text, `"summary":{"partner":"0a0202"}`) {
		t.Errorf("the partner: %s", text)
	}
	if text := read("&setpoints=no_program"); strings.Contains(text, `"set_by":"linked"`) {
		t.Errorf("no_program: %s", text)
	}
}
