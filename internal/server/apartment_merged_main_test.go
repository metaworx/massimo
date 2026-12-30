package server

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
)

// An RT's room by its C line and its window contact's by the metadata
// disagree, after a move the C line has not been read again since: the
// contact's window is no source of the RT's change, for a guest of the
// room neither.
func TestScopedLogAndAContactOfAnotherRoom(t *testing.T) {
	t.Parallel()
	v := startViewRigWith(t, nil, nil, contactsIn(t), confirming(time.Hour, 0))
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "other", guest.Name)
	temp := windowTemp(t, v.rig)
	v.fc.SetDeaf(nobodyRT, true)
	stateOf(t, v.rig, "secret", nobodyRT, "manual", 23)
	md := planCopy(v.rt.client.Snapshot())
	for i := range md.Devices {
		if md.Devices[i].RFAddress == nobodyContact {
			md.Devices[i].RoomID = 1
		}
	}
	if err := v.s.writeMetadata(t.Context(), v.rt, md); err != nil {
		t.Fatal(err)
	}
	v.rt.pumpSync(t)
	if c := v.rt.client.Snapshot().Config(nobodyContact); c == nil || c.RoomID != 2 || v.rt.deviceRoom(nobodyContact.String()) != 1 {
		t.Fatalf("the contact's rooms do not disagree: C line %+v", c)
	}
	window(t, v.rig, nobodyContact, true)
	stateOf(t, v.rig, "secret", nobodyRT, "", temp)
	var text string
	testkit.Eventually(t, "the change in the guest's log", func() bool {
		var code int
		code, text = callAPI(t, v.ts, "GET", "/api/v1/log?level=debug&limit=200", token, "")
		text = compact(t, text)
		return code == 200 && strings.Contains(text, `"set_by":"device"`)
	})
	if strings.Contains(text, `"set_by":"window"`) {
		t.Errorf("the guest reads a window of another room as the source: %s", text)
	}
}

// An apartment's route answers a room's programme as the Cube's does, the
// next switch point included: midnight for a week of one temperature.
func TestApartmentRoomProgramNextSwitch(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	var days []string
	for _, d := range []string{"saturday", "sunday", "monday", "tuesday", "wednesday", "thursday", "friday"} {
		days = append(days, `"`+d+`":[{"temp":17,"until":"06:00"},{"temp":17,"until":"24:00"}]`)
	}
	const cubePath = "/api/v1/cubes/KEQ0000300/rooms/2/program"
	if code, text := callAPI(t, v.ts, "PUT", cubePath, "secret", "{"+strings.Join(days, ",")+"}"); code != 200 {
		t.Fatalf("the week: %d %s", code, text)
	}
	aptPath := "/api/v1/apartments/casa/rooms/" + v.room["KEQ0000300"][2] + "/program"
	next := func(path, key string) string {
		code, text := callAPI(t, v.ts, "GET", path, key, "")
		var out struct {
			Next string `json:"next_switch"`
		}
		if err := json.Unmarshal([]byte(text), &out); err != nil || code != 200 {
			t.Fatalf("%s: %d %s", path, code, text)
		}
		return out.Next
	}
	want := next(cubePath, "secret")
	if !strings.HasSuffix(want, " 00:00") {
		t.Fatalf("the Cube's route: next_switch %q, want midnight", want)
	}
	if got := next(aptPath, token); got != want {
		t.Errorf("the apartment's route: next_switch %q, the Cube's %q", got, want)
	}
}

// A settings run's lines are the house's: an apartment's stream carries
// none, a room's of the guest's neither.
func TestApartmentStreamAndASettingsRun(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	d := v.roomDevice(t, v.rt, 1)
	stream := v.openApt(t, token, "", "")
	// as config_run.go writes them: a room's line names its room
	line := func(kind string) event {
		return systemEvent(kind, 0, map[string]any{"id": "run-of-the-house", "state": "failed"})
	}
	ofRoom := line("config_run_room")
	ofRoom.room = 1
	v.s.emitBy(v.rt, line("config_run"))
	v.s.emitBy(v.rt, ofRoom)
	// a line the stream carries, after them
	v.s.emitBy(v.rt, event{Kind: "drift", Device: d.RFAddress})
	var (
		seen []string
		cur  testkit.Cursor
	)
	stream.Await(t, cur, "the line after the run's", func(e testkit.Event) bool {
		b, _ := json.Marshal(e)
		seen = append(seen, string(b))
		return e.Kind == "drift"
	})
	if text := strings.Join(seen, "\n"); strings.Contains(text, "config_run") || strings.Contains(text, "run-of-the-house") {
		t.Errorf("the guest's stream tells of the run: %s", text)
	}
}

// A guest reads a change back at midnight as the week programme's, and a
// device of the room that follows it, whose own programme holds another
// temperature then, as linked, with the partner.
func TestScopedLogAtMidnight(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Now())
	v := startViewRigWith(t, clock, nil, confirming(time.Hour, 0), cubeAt(0, 1),
		ownProgrammes(t, map[cube.RFAddress][]cube.SwitchPoint{linkedWT: flat(19), linkedRT: flat(17), linkedRT2: flat(19)}))
	deafen(v.rig, linkedDevices...)
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	reading(t, v.rig, "auto", map[cube.RFAddress]float64{linkedWT: 19, linkedRT: 6, linkedRT2: 6})
	clock.Add(time.Second)
	isUnsent(t, stateOf(t, v.rig, "secret", linkedRT, "", 17), setByProgram)
	isLinked(t, stateOf(t, v.rig, "secret", linkedRT2, "", 17), linkedRT)
	var lines []map[string]any
	testkit.Eventually(t, "both changes in the guest's log", func() bool {
		lines = logLinesOf(t, v.ts, token, "?level=debug&limit=200", nil)
		var program, linked bool
		for _, l := range lines {
			state, _ := l["state"].(map[string]any)
			now, _ := state["state"].(map[string]any)
			if now["setpoint"] != 17.0 {
				continue
			}
			switch l["device"] {
			case linkedRT.String():
				program = l["set_by"] == setByProgram
			case linkedRT2.String():
				summary, _ := l["summary"].(map[string]any)
				linked = l["set_by"] == setByLinked && summary["partner"] == linkedRT.String()
			}
		}
		return program && linked
	})
}

// A guest reads of each room whether the connection to its Cube is lost; a
// reconnect on purpose does not show.
func TestScopedApartmentRoomsSayConnected(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	of := map[string]string{v.room["KEQ0000100"][1]: "KEQ0000100", v.room["KEQ0000300"][2]: "KEQ0000300"}
	read := func() map[string]any {
		code, text := callAPI(t, v.ts, "GET", "/api/v1/apartments/casa/rooms", token, "")
		var rooms []map[string]any
		if err := json.Unmarshal([]byte(text), &rooms); err != nil || code != 200 {
			t.Fatalf("the rooms: %d %s", code, text)
		}
		got := map[string]any{}
		for _, r := range rooms {
			got[of[r["room_uid"].(string)]] = r["connected"]
		}
		return got
	}
	if got := read(); got["KEQ0000100"] != true || got["KEQ0000300"] != true {
		t.Fatalf("both Cubes connected: %v", got)
	}
	// a reconnect on purpose, held at the greeting
	v.fc2.SetSilent(true)
	done := make(chan error, 1)
	go func() { done <- v.rt2.client.Reconnect(t.Context()) }()
	testkit.Eventually(t, "the second Cube's reconnect under way", func() bool { return !v.rt2.client.Connected() })
	if got := read(); got["KEQ0000300"] != true {
		t.Errorf("during a reconnect on purpose: %v", got)
	}
	v.fc2.SetSilent(false)
	if err := <-done; err != nil {
		t.Fatal(err)
	}
	if got := read(); got["KEQ0000300"] != true {
		t.Errorf("after it: %v", got)
	}
	v.fc2.Close()
	testkit.Eventually(t, "the second Cube's room not connected", func() bool {
		got := read()
		return got["KEQ0000100"] == true && got["KEQ0000300"] == false
	})
}
