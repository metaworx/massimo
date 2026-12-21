// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"net/http/httptest"
	"slices"
	"strconv"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The filtered routes for a scoped principal (AP Apartments v1.5, Block
// 10, part 10d): GET /api/v1/commands/{id} gives its own command of a room of
// its scope in a short form, and the log, its alerts and the settle its own
// account's lines alone. An unscoped principal is unchanged. The rig is the
// view rig's two Cubes with the apartment "casa" (rooms of both Cubes) and
// "other".

// filteredWorld is the users and the commands of the filtered routes' tests.
type filteredWorld struct {
	viewRig
	gina, gus, hana, mara store.User // a guest with a stay; another; one with no stay; a maker with a stay
	ginaKey, gusKey       string
	hanaKey, maraKey      string
	mia                   store.User // made by mara, bound to its scope
	// ginaCasa is gina's command of a room of casa (made through the
	// route), ginaOutside her command of a room outside her scope, ginaUser
	// one of her account, gusCasa gus's command of casa, ownerCasa the
	// owner's.
	ginaCasa, ginaOutside, ginaUser, gusCasa, ownerCasa store.Command
}

func startFilteredWorld(t *testing.T) filteredWorld {
	t.Helper()
	v := startViewRig(t)
	v.scopeWorld(t)
	w := filteredWorld{viewRig: v}
	w.gina, w.ginaKey = v.guest(t, "gina", store.RoleGuest, 0)
	w.gus, w.gusKey = v.guest(t, "gus", store.RoleGuest, 0)
	w.hana, w.hanaKey = v.guest(t, "hana", store.RoleGuest, 0)
	w.mara, w.maraKey = v.guest(t, "mara", store.RoleGuest, 0)
	w.mia, _ = v.guest(t, "mia", store.RoleGuest, w.mara.ID)
	for _, u := range []store.User{w.gina, w.gus, w.mara} {
		v.stayNow(t, time.Now(), "casa", u.Name)
	}
	// gina's command of a room of casa, through the apartment's route
	room := v.room["KEQ0000300"][2]
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/apartments/casa/rooms/"+room+"/setpoint", w.ginaKey, `{"mode":"manual","temp":21}`); code != 200 {
		t.Fatalf("gina's setpoint: %d %s", code, text)
	}
	w.ginaCasa = w.lastCommandOf(t, w.gina)
	// the rest are rows of the store, as the routes the scope closes would
	// have made them
	ctx := t.Context()
	row := func(u store.User, cube string, target, action string) store.Command {
		t.Helper()
		c, err := v.st.AddCommand(ctx, store.Command{CubeID: v.cubeIDOf(t, cube), UserID: u.ID, Action: action, Target: target, Request: json.RawMessage(`{"method":"PUT"}`)})
		if err != nil {
			t.Fatal(err)
		}
		if err := v.st.SetCommandState(ctx, c.ID, store.StateAcknowledged, 200, json.RawMessage(`{"ok":true,"budget":{"free":9},"discarded":false}`)); err != nil {
			t.Fatal(err)
		}
		c, _, _ = v.st.Command(ctx, c.ID)
		return c
	}
	w.ginaOutside = row(w.gina, "KEQ0000100", "room:2", "room.setpoint") // "other"'s room
	w.gusCasa = row(w.gus, "KEQ0000100", "room:1", "room.setpoint")
	w.ownerCasa = row(store.User{}, "KEQ0000100", "room:1", "room.setpoint")
	c, err := v.st.AddCommand(ctx, store.Command{UserID: w.gina.ID, Action: "user.update", Target: "user:gina", Request: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	w.ginaUser = c
	return w
}

// cubeIDOf is the store id of the Cube served with the serial.
func (v viewRig) cubeIDOf(t *testing.T, serial string) int64 {
	t.Helper()
	rt := v.s.runtimeOfSerial(serial)
	if rt == nil || rt.storeID.Load() == 0 {
		t.Fatalf("the Cube %s has no row", serial)
	}
	return rt.storeID.Load()
}

// lastCommandOf is the newest write command of the user, read from the
// audit as the owner.
func (w filteredWorld) lastCommandOf(t *testing.T, u store.User) store.Command {
	t.Helper()
	for _, row := range auditRows(t, w.ts, "secret", "?user="+u.Name) {
		if row.CommandID != 0 && strings.HasSuffix(row.Action, "setpoint") {
			c, ok, err := w.st.Command(t.Context(), row.CommandID)
			if err != nil || !ok {
				t.Fatalf("command %d: %v %v", row.CommandID, ok, err)
			}
			return c
		}
	}
	t.Fatalf("no setpoint command of %s in the audit", u.Name)
	return store.Command{}
}

// getCommandAs asks GET /api/v1/commands/{id} for the id, as the key's
// user or, through an integration's key, as its headers say.
func (w filteredWorld) getCommandAs(t *testing.T, key, id string, headers map[string]string) (int, string) {
	t.Helper()
	resp, body := callWith(t, w.ts, "GET", "/api/v1/commands/"+id, key, "", headers)
	return resp.StatusCode, body
}

// failedSignIns are the ids of the failed sign-ins GET /api/v1/me lists.
func failedSignInsOf(t *testing.T, ts *httptest.Server, key string, headers map[string]string) []int64 {
	t.Helper()
	resp, body := callWith(t, ts, "GET", "/api/v1/me", key, "", headers)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /me: %d %s", resp.StatusCode, body)
	}
	var out struct {
		Failed []failedSignIn `json:"failed_sign_ins"`
	}
	if err := json.Unmarshal([]byte(body), &out); err != nil {
		t.Fatal(err)
	}
	var ids []int64
	for _, f := range out.Failed {
		ids = append(ids, f.ID)
	}
	return ids
}

// logIDs are the ids of the lines GET /api/v1/log gives, by the query.
func logIDsOf(t *testing.T, ts *httptest.Server, key, query string, headers map[string]string) []int64 {
	t.Helper()
	return lineIDs(logLinesOf(t, ts, key, query, headers))
}

// logLinesOf are the lines of GET /log as the key reads them, as JSON objects,
// by id.
func logLinesOf(t *testing.T, ts *httptest.Server, key, query string, headers map[string]string) []map[string]any {
	t.Helper()
	resp, body := callWith(t, ts, "GET", "/api/v1/log"+query, key, "", headers)
	if resp.StatusCode != 200 {
		t.Fatalf("GET /log%s: %d %s", query, resp.StatusCode, body)
	}
	var lines []map[string]any
	if err := json.Unmarshal([]byte(body), &lines); err != nil {
		t.Fatalf("the log: %v: %s", err, body)
	}
	return lines
}

// lineIDs are the ids of lines.
func lineIDs(lines []map[string]any) []int64 {
	var out []int64
	for _, l := range lines {
		out = append(out, int64(l["id"].(float64)))
	}
	return out
}

// A scoped principal's command: its own command of a room of its scope
// answers in the short form; its own command of a room outside the scope,
// of its account, another's and an unknown id answer one 404; an unscoped
// principal's answer is as it was.
func TestScopedCommandsFilter(t *testing.T) {
	t.Parallel()
	w := startFilteredWorld(t)

	short := func(what, key string, c store.Command) {
		t.Helper()
		for _, id := range []string{c.UUID, strconv.FormatInt(c.ID, 10)} {
			code, text := w.getCommandAs(t, key, id, nil)
			if code != 200 {
				t.Fatalf("%s by %s: %d %s", what, id, code, text)
			}
			var got map[string]json.RawMessage
			if err := json.Unmarshal([]byte(text), &got); err != nil {
				t.Fatal(err)
			}
			keys := make([]string, 0, len(got))
			for k := range got {
				keys = append(keys, k)
			}
			slices.Sort(keys)
			if want := []string{"action", "created_at", "finished_at", "id", "result", "state", "status", "updated_at"}; !slices.Equal(keys, want) {
				t.Errorf("%s: the fields %v, want %v", what, keys, want)
			}
			for _, banned := range []string{"cube", "target", "user", "request", "steps", "audit", "budget", "KEQ", "room"} {
				if _, ok := got[banned]; ok || strings.Contains(text, `"`+banned+`"`) {
					t.Errorf("%s: %q shown: %s", what, banned, text)
				}
			}
			var res map[string]any
			json.Unmarshal(got["result"], &res)
			if res["ok"] != true || res["discarded"] != false || len(res) > 3 {
				t.Errorf("%s: result %s, want ok and not discarded", what, got["result"])
			}
			if got["id"] == nil || !strings.Contains(string(got["id"]), c.UUID) || !strings.Contains(string(got["action"]), c.Action) {
				t.Errorf("%s: id or action: %s", what, text)
			}
		}
	}
	short("gina's own command of casa", w.ginaKey, w.ginaCasa)

	// a command not answered yet has no result, which would read as a failure
	running, err := w.st.AddCommand(t.Context(), store.Command{CubeID: w.cubeIDOf(t, "KEQ0000300"), UserID: w.gina.ID, Action: "room.setpoint", Target: "room:02", Request: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	if code, text := w.getCommandAs(t, w.ginaKey, running.UUID, nil); code != 200 || strings.Contains(text, `"result"`) || !strings.Contains(text, `"state"`) {
		t.Errorf("a command with no result: %d %s", code, text)
	}

	// a failed command: its code alone, and not its words
	failed, err := w.st.AddCommand(t.Context(), store.Command{CubeID: w.cubeIDOf(t, "KEQ0000300"), UserID: w.gina.ID, Action: "room.setpoint", Target: "room:2", Request: json.RawMessage(`{}`)})
	if err != nil {
		t.Fatal(err)
	}
	if err := w.st.SetCommandState(t.Context(), failed.ID, store.StateDropped, 409, json.RawMessage(`{"error":"room 2 of KEQ0000300 is busy","code":"command_discarded","params":{"room":2},"confirmation":"pending"}`)); err != nil {
		t.Fatal(err)
	}
	code, text := w.getCommandAs(t, w.ginaKey, strconv.FormatInt(failed.ID, 10), nil)
	var fv struct {
		State  string         `json:"state"`
		Status int            `json:"status"`
		Result map[string]any `json:"result"`
	}
	if err := json.Unmarshal([]byte(text), &fv); err != nil || code != 200 || fv.State != "dropped" || fv.Status != 409 ||
		fv.Result["ok"] != false || fv.Result["code"] != "command_discarded" || fv.Result["confirmation"] != "pending" || len(fv.Result) != 4 ||
		strings.Contains(text, "KEQ0000300") || strings.Contains(text, "busy") || strings.Contains(text, "params") {
		t.Errorf("a failed command: %d %s", code, text)
	}

	// everything else is one 404, byte for byte but the id asked
	unknown := "00000000-0000-4000-8000-000000000000"
	_, want := w.getCommandAs(t, w.ginaKey, unknown, nil)
	if code, _ := w.getCommandAs(t, w.ginaKey, unknown, nil); code != 404 || !strings.Contains(want, "command_unknown") {
		t.Fatalf("an unknown id: %d %s", code, want)
	}
	for what, c := range map[string]struct {
		key string
		cmd store.Command
	}{
		"gina's own command of a room outside her scope": {w.ginaKey, w.ginaOutside},
		"gina's own command of her account":              {w.ginaKey, w.ginaUser},
		"gus's command of casa, asked by gina":           {w.ginaKey, w.gusCasa},
		"the owner's command of casa, asked by gina":     {w.ginaKey, w.ownerCasa},
		"gina's command of casa, asked by gus":           {w.gusKey, w.ginaCasa},
		"gina's command of casa, asked by hana":          {w.hanaKey, w.ginaCasa},
		"gina's command of casa, asked by the maker":     {w.maraKey, w.ginaCasa},
	} {
		for _, id := range []string{c.cmd.UUID, strconv.FormatInt(c.cmd.ID, 10)} {
			code, text := w.getCommandAs(t, c.key, id, nil)
			_, wantHere := w.getCommandAs(t, c.key, unknown, nil)
			if code != 404 || text != strings.ReplaceAll(wantHere, unknown, id) {
				t.Errorf("%s by %s: %d %s, want the 404 of an unknown id: %s", what, id, code, text, wantHere)
			}
		}
	}

	// a command of a device is of the room the device is in now, by its
	// serial or its radio address; one in another apartment's room, one of
	// no room and one of a name no device has are as unknown
	devs, err := w.st.Devices(t.Context(), w.cubeIDOf(t, "KEQ0000100"))
	if err != nil {
		t.Fatal(err)
	}
	roomsOf, err := w.st.Rooms(t.Context(), w.cubeIDOf(t, "KEQ0000100"))
	if err != nil {
		t.Fatal(err)
	}
	var inCasa, inOther store.Device
	for _, d := range devs {
		for _, r := range roomsOf {
			switch {
			case r.ID == d.RoomID && r.RoomID == 1 && inCasa.ID == 0:
				inCasa = d
			case r.ID == d.RoomID && r.RoomID == 2 && inOther.ID == 0:
				inOther = d
			}
		}
	}
	if inCasa.ID == 0 || inOther.ID == 0 {
		t.Fatalf("no device in casa's room 1 (%v) or in other's room 2 (%v)", inCasa.ID, inOther.ID)
	}
	deviceRow := func(target string) store.Command {
		c, err := w.st.AddCommand(t.Context(), store.Command{CubeID: w.cubeIDOf(t, "KEQ0000100"), UserID: w.gina.ID, Action: "device.setpoint", Target: target, Request: json.RawMessage(`{}`)})
		if err != nil {
			t.Fatal(err)
		}
		return c
	}
	for _, target := range []string{"device:" + inCasa.Serial, "device:" + strings.ToLower(inCasa.Serial), "device:" + inCasa.RFAddress, "room:01"} {
		if code, text := w.getCommandAs(t, w.ginaKey, deviceRow(target).UUID, nil); code != 200 {
			t.Errorf("gina's command of %s, in casa: %d %s", target, code, text)
		}
	}
	for _, target := range []string{"device:" + inOther.Serial, "device:" + inOther.RFAddress, "device:ZZZ0000999", "cube:KEQ0000100", "room:77", "room:x"} {
		c := deviceRow(target)
		code, text := w.getCommandAs(t, w.ginaKey, c.UUID, nil)
		if code != 404 || text != strings.ReplaceAll(want, unknown, c.UUID) {
			t.Errorf("gina's command of %s: %d %s", target, code, text)
		}
	}
	// the scope check holds the principal's own account itself, not the
	// route's check before it: another user's command in casa is not in
	// the scope of gina's principal
	pg := &principal{mode: modeUsers, user: w.gina, scope: &store.Scope{Rooms: []string{w.room["KEQ0000100"][1]}}}
	if in, err := w.s.commandInScope(t.Context(), w.st, pg, w.gusCasa); err != nil || in {
		t.Errorf("gus's command in gina's scope: %v %v", in, err)
	}
	if in, err := w.s.commandInScope(t.Context(), w.st, pg, w.ownerCasa); err != nil || in {
		t.Errorf("a command of no user in gina's scope: %v %v", in, err)
	}

	// an unscoped principal's answer is as it was: the owner reads all
	for what, c := range map[string]store.Command{"gina's": w.ginaCasa, "outside": w.ginaOutside, "account": w.ginaUser, "gus's": w.gusCasa} {
		code, text := w.getCommandAs(t, "secret", c.UUID, nil)
		var v commandView
		if code != 200 || json.Unmarshal([]byte(text), &v) != nil || v.ID != c.UUID || v.Request == nil || v.Steps == nil || v.Target != c.Target || strings.Contains(text, `"user":`) != (c.UserID != 0) {
			t.Errorf("the owner reads the command of %s: %d %s", what, code, text)
		}
	}
}

// A call through an integration for a user linked to a scoped user is
// scoped as the user is: the user's own command of its room in short, the
// others as unknown.
func TestScopedCommandsThroughAnIntegration(t *testing.T) {
	t.Parallel()
	w := startFilteredWorld(t)
	i, key := registerHA(t, w.st, []string{"read", "setpoint"})
	actsAs(t, w.s, key, haAnna, LevelAdmin)
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, "secret", `{"user":"gina"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	h := as(haAnna, LevelAdmin)
	code, text := w.getCommandAs(t, key, w.ginaCasa.UUID, h)
	if code != 200 || strings.Contains(text, `"cube"`) || strings.Contains(text, `"steps"`) || !strings.Contains(text, `"result"`) {
		t.Errorf("a call for gina, her command of casa: %d %s", code, text)
	}
	_, unknown := w.getCommandAs(t, key, "none", h)
	for what, c := range map[string]store.Command{"outside": w.ginaOutside, "gus's": w.gusCasa, "her account's": w.ginaUser} {
		code, text := w.getCommandAs(t, key, c.UUID, h)
		if code != 404 || text != strings.ReplaceAll(unknown, "none", c.UUID) {
			t.Errorf("a call for gina, %s: %d %s", what, code, text)
		}
	}
	// the integration's own key, linked to no one, is its own user's and
	// unscoped: gina's command is not its own, and an owner-less unscoped user
	// with no audit sees its own alone
	if code, _ := w.getCommandAs(t, key, w.ginaCasa.UUID, nil); code != 404 {
		t.Errorf("the integration's own key, gina's command: %d", code)
	}
}

// The log, its alerts and the settle for a scoped principal: its own
// account's failed sign-ins, no room's line, an alert of the house 404 to
// settle; an unscoped principal's are as they were.
func TestScopedLogFilter(t *testing.T) {
	t.Parallel()
	w := startFilteredWorld(t)
	st := w.st
	// the house's alerts: a Cube's line that a person settles, and the
	// failed sign-ins of gina, hana, mia (made by mara) and a name no user has
	cubeID := w.cubeIDOf(t, "KEQ0000100")
	insertLine(t, st, cubeID, event{Kind: "unconfirmed", Source: "queue", Level: "warn", Summary: map[string]any{"room": 1}})
	house := storeEventID(t, st, cubeID, "unconfirmed")
	failed := map[string]int64{}
	for _, name := range []string{"gina", "hana", "mia", "nobody"} {
		failed[name] = addFailedSignIn(t, st, name, time.Time{})
	}
	failed["gina2"] = addFailedSignIn(t, st, "gina", time.Time{})
	// a scoped maker whose role holds guests, with a stay, its own failed
	// sign-in and a user it made that has one
	if _, err := st.AddRole(t.Context(), store.Role{Key: "hostr", Capabilities: []string{"read", "guests"}}, 0); err != nil {
		t.Fatal(err)
	}
	rex, rexKey := w.guest(t, "rex", "hostr", 0)
	w.stayNow(t, time.Now(), "casa", rex.Name)
	w.guest(t, "kid", store.RoleGuest, rex.ID)
	failed["rex"] = addFailedSignIn(t, st, "rex", time.Time{})
	failed["kid"] = addFailedSignIn(t, st, "kid", time.Time{})
	failed["gus"] = addFailedSignIn(t, st, "gus", time.Time{}) // a user rex did not make, though in its apartment
	// rex resets kid's second factor: the audit's line, which a holder of
	// guests without audit never sees or settles (logAlerts, D128-A)
	insertLine(t, st, 0, event{Kind: kindFactorReset, Source: "server", Level: "warn", userID: rex.ID,
		Summary: map[string]any{"user": "kid"}, audit: true})
	reset := storeEventID(t, st, 0, kindFactorReset)

	// Since AP Apartments v1.5, Block 12 a guest with a stay also reads the
	// rows of its rooms written in its stays (TestScopedLogReadsItsWindows):
	// the pump's lines of casa's rooms here. This test is about the lines it
	// planted, and the house's, which no scoped principal reads.
	planted := []int64{house, reset}
	for _, id := range failed {
		planted = append(planted, id)
	}
	mine := func(ids []int64) []int64 {
		var out []int64
		for _, id := range ids {
			if slices.Contains(planted, id) {
				out = append(out, id)
			}
		}
		return out
	}
	for what, c := range map[string]struct {
		key  string
		name string
		own  []int64
		// made are the failed sign-ins of the users it made that it sees
		// and settles: none until the owner's D62 says a maker keeps them
		made []int64
	}{
		"a guest with a stay":    {w.ginaKey, "gina", []int64{failed["gina2"], failed["gina"]}, nil},
		"a guest with no stay":   {w.hanaKey, "hana", []int64{failed["hana"]}, nil},
		"a maker, its own alone": {w.maraKey, "mara", nil, nil},
		// AP Apartments v1.5, Block 10, D62-A: its own and the made user's
		"a maker holding guests": {rexKey, "rex", []int64{failed["rex"]}, []int64{failed["kid"]}},
	} {
		if got := failedSignInsOf(t, w.ts, c.key, nil); !slices.Equal(got, c.own) {
			t.Fatalf("%s: me lists %v, want %v", what, got, c.own)
		}
		// the log: the own lines alone, oldest first, whatever it asks for
		want := slices.Clone(c.own)
		want = append(want, c.made...)
		slices.Sort(want) // the log, oldest first
		if got := mine(logIDsOf(t, w.ts, c.key, "", nil)); !slices.Equal(got, want) {
			t.Errorf("%s: the log lists %v, want %v", what, got, want)
		}
		for _, q := range []string{"?level=debug", "?limit=1000", "?kind=login_failed", "?source=server"} {
			if got := mine(logIDsOf(t, w.ts, c.key, q, nil)); !slices.Equal(got, want) {
				t.Errorf("%s: the log%s lists %v, want %v", what, q, got, want)
			}
		}
		for _, q := range []string{"?kind=connected", "?source=cube", "?device=0a0102", "?level=error", "?command=1"} {
			if got := mine(logIDsOf(t, w.ts, c.key, q, nil)); len(got) != 0 {
				t.Errorf("%s: the log%s lists %v, want none", what, q, got)
			}
		}
		// a cursor beyond the newest id is no 409, which would tell the
		// house log's newest id: an empty page
		if resp, body := callWith(t, w.ts, "GET", "/api/v1/log?after=999999999", c.key, "", nil); resp.StatusCode != 200 || strings.TrimSpace(body) != "[]" {
			t.Errorf("%s: after beyond the newest: %d %s, want 200 []", what, resp.StatusCode, body)
		}
		// the alerts: the own ones alone, each to settle, none of the house's
		alerts, _ := alertsOf(t, w.ts, c.key, "")
		alerts = slices.DeleteFunc(alerts, func(a alertView) bool { return !slices.Contains(planted, a.ID) })
		wantAlerts := slices.Clone(want)
		slices.Reverse(wantAlerts) // the alerts, newest first
		if gotIDs := alertIDs(alerts); !slices.Equal(gotIDs, wantAlerts) {
			t.Errorf("%s: the alerts %v, want %v: the house's among them is a leak", what, gotIDs, wantAlerts)
		}
		for _, a := range alerts {
			if a.Kind != "login_failed" || a.Settle == nil || !*a.Settle {
				t.Errorf("%s: alert %+v, want a failed sign-in to settle", what, a)
			}
		}
		// an alert of the house, another's failed sign-in and a Cube's line:
		// 404 to settle, as an unknown one
		unknown, _ := settleAlertBody(t, w.ts, c.key, 999999999)
		for what2, id := range map[string]int64{"the house's": house, "another's": failed["nobody"], "mia's": failed["mia"], "kid's": failed["kid"], "gus's": failed["gus"], "kid's reset": reset} {
			if slices.Contains(c.made, id) {
				continue
			}
			status, code := settleAlert(t, w.ts, c.key, id)
			body, _ := settleAlertBody(t, w.ts, c.key, id)
			if status != 404 || code != "alert_unknown" || body != strings.ReplaceAll(unknown, "999999999", strconv.FormatInt(id, 10)) {
				t.Errorf("%s settles %s alert: %d %s %s", what, what2, status, code, body)
			}
		}
	}

	// nobody saw the house's alert settled, and its line is still open
	if alerts, _ := alertsOf(t, w.ts, "secret", ""); !slices.Contains(alertIDs(alerts), house) {
		t.Errorf("the owner's alerts %v miss the house's %d", alertIDs(alerts), house)
	}

	// gina settles her own: it leaves her alerts, the log and me
	if status, code := settleAlert(t, w.ts, w.ginaKey, failed["gina"]); status != 200 {
		t.Fatalf("gina settles her own: %d %s", status, code)
	}
	if got := failedSignInsOf(t, w.ts, w.ginaKey, nil); !slices.Equal(got, []int64{failed["gina2"]}) {
		t.Errorf("gina's me after her settle: %v", got)
	}
	if got := mine(logIDsOf(t, w.ts, w.ginaKey, "", nil)); !slices.Equal(got, []int64{failed["gina2"]}) {
		t.Errorf("gina's log after her settle: %v", got)
	}

	if code, _ := callAPI(t, w.ts, "GET", "/api/v1/log?after=999999999", "secret", ""); code != 409 {
		t.Errorf("the owner's after beyond the newest: %d, want 409", code)
	}
	// an unscoped principal is as it was: the owner's log holds every kind's
	// lines, its alerts the house's and everyone's failed sign-ins
	all := logIDsOf(t, w.ts, "secret", "?level=debug&limit=1000", nil)
	for _, id := range []int64{house, failed["nobody"], failed["mia"], failed["hana"]} {
		if !slices.Contains(all, id) {
			t.Errorf("the owner's log misses line %d", id)
		}
	}
	if len(all) < 6 {
		t.Errorf("the owner's log has %d lines", len(all))
	}
	ownerAlerts, _ := alertsOf(t, w.ts, "secret", "")
	for _, id := range []int64{house, failed["nobody"], failed["mia"], failed["hana"], failed["gina2"]} {
		if !slices.Contains(alertIDs(ownerAlerts), id) {
			t.Errorf("the owner's alerts miss %d: %v", id, alertIDs(ownerAlerts))
		}
	}
	if status, code := settleAlert(t, w.ts, "secret", house); status != 200 {
		t.Errorf("the owner settles the house's alert: %d %s", status, code)
	}
}

// A call through an integration for a user linked to a scoped user has no
// account of its own to list: it sees no line, no alert, and settles none,
// the linked user's own failed sign-in included.
func TestScopedLogThroughAnIntegration(t *testing.T) {
	t.Parallel()
	w := startFilteredWorld(t)
	own := addFailedSignIn(t, w.st, "gina", time.Time{})
	insertLine(t, w.st, w.cubeIDOf(t, "KEQ0000100"), event{Kind: "unconfirmed", Source: "queue", Level: "warn", Summary: map[string]any{"room": 1}})
	house := storeEventID(t, w.st, w.cubeIDOf(t, "KEQ0000100"), "unconfirmed")
	i, key := registerHA(t, w.st, []string{"read", "setpoint"})
	actsAs(t, w.s, key, haAnna, LevelAdmin)
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, "secret", `{"user":"gina"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	for what, h := range map[string]map[string]string{"a call for gina's": as(haAnna, LevelAdmin)} {
		if got := logIDsOf(t, w.ts, key, "?level=debug", h); len(got) != 0 {
			t.Errorf("%s: the log lists %v", what, got)
		}
		resp, body := callWith(t, w.ts, "GET", "/api/v1/log/alerts", key, "", h)
		var alerts struct {
			Alerts []alertView `json:"alerts"`
		}
		if json.Unmarshal([]byte(body), &alerts) != nil || resp.StatusCode != 200 || len(alerts.Alerts) != 0 {
			t.Errorf("%s: the alerts: %d %s", what, resp.StatusCode, body)
		}
		for _, id := range []int64{own, house} {
			resp, body := callWith(t, w.ts, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(id, 10)+"/settle", key, "", h)
			if resp.StatusCode != 404 || !strings.Contains(body, "alert_unknown") {
				t.Errorf("%s: settles %d: %d %s", what, id, resp.StatusCode, body)
			}
		}
	}
}

// storeEventID is the id of the newest line of a kind of the Cube cubeID.
func storeEventID(t *testing.T, st *store.Store, cubeID int64, kind string) int64 {
	t.Helper()
	rows := storekit.Events(t, st, store.EventQuery{CubeID: cubeID, Kind: kind, Audit: true, Limit: 1})
	if len(rows) == 0 {
		t.Fatalf("no line of kind %s", kind)
	}
	return rows[0].ID
}

// settleAlertBody is the body and status of the settle of the alert id.
func settleAlertBody(t *testing.T, ts *httptest.Server, key string, id int64) (string, int) {
	t.Helper()
	status, body := callAPI(t, ts, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(id, 10)+"/settle", key, "")
	return body, status
}

// isSubset reports whether every id of got is one of want.
func isSubset(got, want []int64) bool {
	for _, id := range got {
		if !slices.Contains(want, id) {
			return false
		}
	}
	return true
}

// A call through an integration for a user linked to a scoped maker that
// holds guests gets neither the maker's own lines nor the made users': the
// narrower of logAlerts' rules and the own account's (AP Apartments v1.5,
// Block 10, D62-A).
func TestScopedMakerLogThroughAnIntegration(t *testing.T) {
	t.Parallel()
	w := startFilteredWorld(t)
	if _, err := w.st.AddRole(t.Context(), store.Role{Key: "hostr", Capabilities: []string{"read", "guests"}}, 0); err != nil {
		t.Fatal(err)
	}
	rex, rexKey := w.guest(t, "rex", "hostr", 0)
	w.stayNow(t, time.Now(), "casa", rex.Name)
	w.guest(t, "kid", store.RoleGuest, rex.ID)
	own, kid := addFailedSignIn(t, w.st, "rex", time.Time{}), addFailedSignIn(t, w.st, "kid", time.Time{})
	// the pump's alerts of casa's rooms, written in rex's stay, are rex's too
	// (Block 12): the account's alone are the ones asked for here
	ofAccount := func(as []alertView) []int64 {
		return alertIDs(slices.DeleteFunc(as, func(a alertView) bool { return a.Kind != "login_failed" }))
	}
	if got := ofAccount(mustAlerts(t, w.ts, rexKey)); !slices.Equal(got, []int64{kid, own}) {
		t.Fatalf("the maker's own alerts: %v, want %v", got, []int64{kid, own})
	}
	i, key := registerHA(t, w.st, []string{"read", "guests"})
	actsAs(t, w.s, key, haAnna, LevelAdmin)
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, "secret", `{"user":"rex"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	h := as(haAnna, LevelAdmin)
	if got := logIDsOf(t, w.ts, key, "?level=debug", h); len(got) != 0 {
		t.Errorf("the log lists %v", got)
	}
	resp, body := callWith(t, w.ts, "GET", "/api/v1/log/alerts", key, "", h)
	var alerts struct {
		Alerts []alertView `json:"alerts"`
	}
	if json.Unmarshal([]byte(body), &alerts) != nil || resp.StatusCode != 200 || len(alerts.Alerts) != 0 {
		t.Errorf("the alerts: %d %s", resp.StatusCode, body)
	}
	for _, id := range []int64{own, kid} {
		resp, body := callWith(t, w.ts, "POST", "/api/v1/log/alerts/"+strconv.FormatInt(id, 10)+"/settle", key, "", h)
		if resp.StatusCode != 404 || !strings.Contains(body, "alert_unknown") {
			t.Errorf("settles %d: %d %s", id, resp.StatusCode, body)
		}
	}
}

func mustAlerts(t *testing.T, ts *httptest.Server, key string) []alertView {
	t.Helper()
	alerts, _ := alertsOf(t, ts, key, "")
	return alerts
}

// A call through an integration for a user linked to a scoped guest gets no
// room's row, though the guest reads it itself (AP Apartments v1.5, Block 12,
// D65-A).
func TestScopedLogOfAnIntegrationHasNoRoomRows(t *testing.T) {
	t.Parallel()
	w := startFilteredWorld(t)
	room1 := w.roomRowID(t, "KEQ0000100", 1)
	id := w.roomLine(t, "KEQ0000100", time.Now().Add(time.Minute), room1, 0, event{Source: "device", Device: "0a0102", Summary: map[string]any{"n": 1}})
	if got := logIDsOf(t, w.ts, w.ginaKey, "?level=debug", nil); !slices.Contains(got, id) {
		t.Fatalf("gina reads %v, want the row %d of her room", got, id)
	}
	i, key := registerHA(t, w.st, []string{"read", "setpoint"})
	actsAs(t, w.s, key, haAnna, LevelAdmin)
	if code, text := callAPI(t, w.ts, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, "secret", `{"user":"gina"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	if got := logIDsOf(t, w.ts, key, "?level=debug&limit=1000", as(haAnna, LevelAdmin)); slices.Contains(got, id) {
		t.Errorf("a call through an integration for gina reads the room's row %d: %v", id, got)
	}
	ws, err := w.s.scopedWindows(t.Context(), w.st, &principal{mode: modeUsers, user: w.gina, integration: &store.Integration{}})
	if err != nil || len(ws) != 0 {
		t.Errorf("an integration's windows: %v %v", ws, err)
	}
}
