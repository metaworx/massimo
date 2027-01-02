package server

import (
	"encoding/json"
	"log/slog"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/store"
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

// A settings run's lines are the house's: an apartment's stream says of a
// held room's only that something changed, and nothing of a run with no held
// room (HouseSettings, Block 10a).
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
	text := strings.Join(seen, "\n")
	if strings.Contains(text, `"Kind":"config_run"`) || !strings.Contains(text, `"Kind":"config_run_room"`) ||
		strings.Contains(text, "run-of-the-house") || strings.Contains(text, "failed") {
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

// A proxy client's refused command is the house's: no guest's log, alert
// list or stream tells of it.
func TestScopedReadersAndARefusedProxyCommand(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	guest, token := v.guest(t, "gast", "guest", 0)
	v.stayNow(t, v.st.Now(), "casa", guest.Name)
	stream := v.openApt(t, token, "", "")
	v.rt.proxyEvent(proxy.Event{Kind: proxy.EventCommandRefused, Level: slog.LevelWarn, Remote: "192.0.2.7:5000"})
	const kind = "proxy_command_refused"
	testkit.Eventually(t, "the owner's log and alerts tell of it", func() bool {
		_, log := callAPI(t, v.ts, "GET", "/api/v1/log?limit=200", "secret", "")
		_, alerts := callAPI(t, v.ts, "GET", "/api/v1/log/alerts", "secret", "")
		return strings.Contains(log, kind) && strings.Contains(alerts, kind)
	})
	for _, path := range []string{"/api/v1/log?level=debug&limit=200", "/api/v1/log/alerts"} {
		if code, text := callAPI(t, v.ts, "GET", path, token, ""); code != 200 || strings.Contains(text, kind) || strings.Contains(text, "192.0.2.7") {
			t.Errorf("the guest's %s: %d %s", path, code, text)
		}
	}
	// a line the stream carries, after it
	v.s.emitBy(v.rt, event{Kind: "drift", Device: v.roomDevice(t, v.rt, 1).RFAddress})
	var (
		seen []string
		cur  testkit.Cursor
	)
	stream.Await(t, cur, "the line after it", func(e testkit.Event) bool {
		b, _ := json.Marshal(e)
		seen = append(seen, string(b))
		return e.Kind == "drift"
	})
	if text := strings.Join(seen, "\n"); strings.Contains(text, kind) {
		t.Errorf("the guest's stream tells of it: %s", text)
	}
}

// A guest's PATCH of a preference writes its own document alone, merged
// into it, with the limit of a PUT.
func TestScopedPatchOfAPreference(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/roles/guest", "secret", `{"capabilities":["read","preferences"]}`); code != 200 {
		t.Fatalf("the guest role: %d %s", code, text)
	}
	// preferences are a signed-in user's, not an API key's: sessions
	signedIn := func(name string) (store.User, string) {
		u, _ := v.guest(t, name, "guest", 0)
		_, secret, err := v.st.AddSession(t.Context(), u.ID, "test", time.Now().Add(time.Hour), false)
		if err != nil {
			t.Fatal(err)
		}
		return u, secret
	}
	gina, ginaKey := signedIn("gina")
	hana, hanaKey := signedIn("hana")
	v.stayNow(t, v.st.Now(), "casa", gina.Name)
	v.stayNow(t, v.st.Now(), "casa", hana.Name)
	const path = "/api/v1/me/preferences/ui.settings"
	must := func(method, key, body string, want int) string {
		t.Helper()
		code, text := callAPI(t, v.ts, method, path, key, body)
		if code != want {
			t.Fatalf("%s %s: %d %s, want %d", method, body, code, text, want)
		}
		return compact(t, text)
	}
	must("PUT", hanaKey, `{"theme":"light"}`, 200)
	must("PUT", ginaKey, `{"theme":"dark","lang":"de"}`, 200)
	must("PATCH", ginaKey, `{"lang":"fr"}`, 200)
	if got := must("GET", ginaKey, "", 200); !strings.Contains(got, `"lang":"fr"`) || !strings.Contains(got, `"theme":"dark"`) {
		t.Errorf("gina's document: %s", got)
	}
	if got := must("GET", hanaKey, "", 200); got != `{"theme":"light"}` {
		t.Errorf("hana's document after gina's PATCH: %s", got)
	}
	big := `{"big":"` + strings.Repeat("a", store.MaxPreferenceBytes-20) + `"}`
	must("PUT", ginaKey, big+strings.Repeat(" ", 40), 413)
	must("PATCH", ginaKey, big, 413) // with the stored fields, past the limit
}

// A line that counts further failed commands is no scoped reader's, in
// its log, its alerts and its stream: the first line stands for it, and
// is settled as the owner's is. The owner reads the counts.
func TestScopedReadersAndACountOfFailedCommands(t *testing.T) {
	t.Parallel()
	v := startViewRig(t)
	rooms := map[string]uint8{"casa": 1, "other": 2}
	tokens, streams := map[string]string{}, map[string]aptStream{}
	for apartment := range rooms {
		u, token := v.guest(t, "of-"+apartment, "guest", 0)
		v.stayNow(t, v.st.Now(), apartment, u.Name)
		tokens[apartment] = token
		streams[apartment] = openAptStream(t, v.ts, apartment, token, "", "")
	}
	o := v.s.newObserver(v.rt).(*stepObserver)
	step := func(room uint8, state, level string) {
		o.stepEvent(engine.Command{RoomID: room, Asked: &askedBy{by: setByProxy, remote: "192.0.2.7:5000"}}, 0, 0, state, level, map[string]any{})
	}
	step(1, store.StateFailed, "warn")
	step(1, store.StateFailed, "warn")
	for range 3 {
		step(2, store.StateFailed, "warn")
	}
	v.rt.commandLines.close() // what is counted is written
	// commands are how many lines of the kind command a text has, and how
	// many of them count further ones.
	commands := func(path, token string) (int, int) {
		code, text := callAPI(t, v.ts, "GET", path, token, "")
		if code != 200 {
			t.Fatalf("%s: %d %s", path, code, text)
		}
		text = compact(t, text)
		return strings.Count(text, `"kind":"command"`), strings.Count(text, `"more":`)
	}
	testkit.Eventually(t, "the owner reads the count lines", func() bool {
		_, counts := commands("/api/v1/log?level=debug&limit=200", "secret")
		open, _ := commands("/api/v1/log/alerts", "secret")
		return counts == 2 && open > 0
	})
	for apartment, token := range tokens {
		for _, path := range []string{"/api/v1/log?level=debug&limit=200", "/api/v1/log/alerts"} {
			if lines, counts := commands(path, token); lines != 1 || counts != 0 {
				t.Errorf("the guest of %s, %s: %d command lines, %d counts", apartment, path, lines, counts)
			}
		}
		// a line the stream carries, after them
		v.s.emitBy(v.rt, event{Kind: "drift", Device: v.roomDevice(t, v.rt, rooms[apartment]).RFAddress})
		var (
			carried int
			cur     testkit.Cursor
		)
		streams[apartment].Await(t, cur, "the line after them", func(e testkit.Event) bool {
			if e.Kind == "command" {
				carried++
			}
			return e.Kind == "drift"
		})
		if carried != 1 {
			t.Errorf("the guest of %s, its stream: %d command lines", apartment, carried)
		}
	}
	step(1, "acknowledged", "info")
	testkit.Eventually(t, "its first line settled, the other room's open", func() bool {
		casa, _ := commands("/api/v1/log/alerts", tokens["casa"])
		other, _ := commands("/api/v1/log/alerts", tokens["other"])
		return casa == 0 && other == 1
	})
}
