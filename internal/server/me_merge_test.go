// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/base64"
	"encoding/json"
	"fmt"
	"reflect"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
)

// decodedDoc is a document decoded, so that two are compared by their
// content.
func decodedDoc(t *testing.T, text string) any {
	t.Helper()
	var v any
	if err := json.Unmarshal([]byte(text), &v); err != nil {
		t.Fatalf("%q: %v", text, err)
	}
	return v
}

// PATCH lays the body over what is stored (RFC 7396), the schemes by
// name, and answers what that made.
func TestPreferencesMerge(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret"))).ts
	prefs := "/api/v1/me/preferences/"
	write := func(method, path, body string) any {
		t.Helper()
		code, text := callAPI(t, ts, method, prefs+path, "secret", body)
		if code != 200 {
			t.Fatalf("%s %s %s: %d %s", method, path, body, code, text)
		}
		var v preferenceView
		json.Unmarshal([]byte(text), &v)
		return decodedDoc(t, string(v.Value))
	}
	patch := func(path, body string) any {
		t.Helper()
		return write("PATCH", path, body)
	}
	for _, c := range []struct{ name, path, body, want string }{
		{"no stored document", "ui", `{"poll":5,"gone":null}`, `{"poll":5}`},
		{"a field added", "ui", `{"theme":"dark"}`, `{"poll":5,"theme":"dark"}`},
		{"a field replaced", "ui", `{"poll":9}`, `{"poll":9,"theme":"dark"}`},
		{"null removes", "ui", `{"theme":null}`, `{"poll":9}`},
		{"nested", "x", `{"a":{"b":1,"c":2},"l":[1,2]}`, `{"a":{"b":1,"c":2},"l":[1,2]}`},
		{"nested merge, a list replaced", "x", `{"a":{"b":null,"d":3},"l":[3]}`, `{"a":{"c":2,"d":3},"l":[3]}`},
		{"not an object replaces", "x", `[1]`, `[1]`},
		{"an object over that", "x", `{"n":12345678901234567}`, `{"n":12345678901234567}`},
		{"null inside a new nested object", "y", `{"new":{"a":1,"b":null,"c":{"d":null}}}`, `{"new":{"a":1,"c":{}}}`},
		{"a scheme handed to a server with none", "schemes",
			`{"format":"massimo-schemes/1","schemes":{"A":{"name":"A","light":{"bg":"#111"}}}}`,
			`{"format":"massimo-schemes/1","schemes":[{"name":"A","light":{"bg":"#111"}}]}`},
		{"a second added", "schemes", `{"schemes":{"B":{"name":"B"}}}`,
			`{"format":"massimo-schemes/1","schemes":[{"name":"A","light":{"bg":"#111"}},{"name":"B"}]}`},
		{"one changed, whole, in its place", "schemes", `{"schemes":{"A":{"name":"A","dark":{}}}}`,
			`{"format":"massimo-schemes/1","schemes":[{"name":"A","dark":{}},{"name":"B"}]}`},
		{"one removed, one that is not there too", "schemes", `{"schemes":{"A":null,"Z":null}}`,
			`{"format":"massimo-schemes/1","schemes":[{"name":"B"}]}`},
		{"the last removed", "schemes", `{"schemes":{"B":null}}`, `{"format":"massimo-schemes/1","schemes":[]}`},
		{"a list replaces", "schemes", `{"schemes":[{"name":"C"}]}`, `{"format":"massimo-schemes/1","schemes":[{"name":"C"}]}`},
		{"notify, no stored document", "notify", `{"frost":{"on":true,"below_c":5}}`, `{"frost":{"on":true,"below_c":5}}`},
		{"notify, another kind", "notify", `{"update":{"on":true}}`, `{"frost":{"on":true,"below_c":5},"update":{"on":true}}`},
		{"log.seen", "log.seen", `{"all":3,"lines":[7]}`, `{"all":3,"lines":[7]}`},
		{"log.seen, one field", "log.seen", `{"all":4}`, `{"all":4,"lines":[7]}`},
	} {
		if got := patch(c.path, c.body); !reflect.DeepEqual(got, decodedDoc(t, c.want)) {
			t.Errorf("%s: %v, want %s", c.name, got, c.want)
		}
	}
	if code, text := callAPI(t, ts, "GET", prefs+"x", "secret", ""); code != 200 || !strings.Contains(text, "12345678901234567") {
		t.Errorf("a long number: %d %s", code, text)
	}

	// PUT replaces, as before.
	if got := write("PUT", "ui", `{"expert":true}`); !reflect.DeepEqual(got, decodedDoc(t, `{"expert":true}`)) {
		t.Errorf("a PUT: %v", got)
	}
	// Two schemes of one name, as another client may have stored them,
	// are both removed.
	write("PUT", "schemes", `{"schemes":[{"name":"D"},{"name":"E"},{"name":"D","light":{}}]}`)
	if got := patch("schemes", `{"schemes":{"D":null}}`); !reflect.DeepEqual(got, decodedDoc(t, `{"schemes":[{"name":"E"}]}`)) {
		t.Errorf("two equal names removed: %v", got)
	}

	// A removed preference starts anew.
	callAPI(t, ts, "DELETE", prefs+"ui", "secret", "")
	if got := patch("ui", `{"clock":"cube"}`); !reflect.DeepEqual(got, decodedDoc(t, `{"clock":"cube"}`)) {
		t.Errorf("after a removal: %v", got)
	}

	// Refused, and nothing written.
	half := `"` + strings.Repeat("x", store.MaxPreferenceBytes/2) + `"`
	patch("big", `{"a":`+half+`}`)
	for _, c := range []struct {
		path, body string
		want       int
	}{
		{"big", `{"b":` + half + `}`, 413},
		{"big", `{"a":null,"b":"` + strings.Repeat("x", store.MaxPreferenceBytes) + `"}`, 413},
		{"ui", ``, 400},
		{"ui", `nope`, 400},
		{"ui", `{} {}`, 400},
		{"notify", `{"frost":{"below_c":99}}`, 400},
		{"notify", `{"nonsense":{"on":true}}`, 400},
		{"log.seen", `{"other":1}`, 400},
		{"schemes", `{"schemes":{"A":{"name":"B"}}}`, 400},
		{"schemes", `{"schemes":{"A":1}}`, 400},
	} {
		if code, text := callAPI(t, ts, "PATCH", prefs+c.path, "secret", c.body); code != c.want {
			t.Errorf("patch %s with %.60s: %d %s, want %d", c.path, c.body, code, text, c.want)
		}
	}
	code, text := callAPI(t, ts, "GET", prefs+"notify", "secret", "")
	if code != 200 || !reflect.DeepEqual(decodedDoc(t, text), decodedDoc(t, `{"frost":{"on":true,"below_c":5},"update":{"on":true}}`)) {
		t.Errorf("notify after the refusals: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "GET", prefs+"big", "secret", ""); code != 200 || strings.Contains(text, `"b"`) {
		t.Errorf("big after the refusals: %d %d bytes", code, len(text))
	}
}

// Changes of different settings and schemes at the same moment all hold.
func TestPreferencesMergeAtOnce(t *testing.T) {
	t.Parallel()
	ts := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret"))).ts
	const n = 8
	var wg sync.WaitGroup
	for i := range n {
		for path, body := range map[string]string{
			"ui":      fmt.Sprintf(`{"k%d":%d}`, i, i),
			"schemes": fmt.Sprintf(`{"schemes":{"s%d":{"name":"s%d"}}}`, i, i),
		} {
			wg.Add(1)
			go func() {
				defer wg.Done()
				resp, text, err := testkit.TryRequest(ts.URL, "PATCH", "/api/v1/me/preferences/"+path, "secret", body)
				if err != nil || resp.StatusCode != 200 {
					t.Errorf("patch %s %s: %s %v", path, body, text, err)
				}
			}()
		}
	}
	wg.Wait()
	_, text := callAPI(t, ts, "GET", "/api/v1/me/preferences", "secret", "")
	var all struct {
		UI      map[string]int
		Schemes struct{ Schemes []struct{ Name string } }
	}
	if err := json.Unmarshal([]byte(text), &all); err != nil || len(all.UI) != n || len(all.Schemes.Schemes) != n {
		t.Fatalf("%d settings and %d schemes of %d: %s %v", len(all.UI), len(all.Schemes.Schemes), n, text, err)
	}
}

// A PATCH needs what a PUT needs, and its audit row says that it changed
// a part.
func TestPreferencesMergeRightsAndAudit(t *testing.T) {
	t.Parallel()
	rg := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, st := rg.ts, rg.s.opts.Store
	guest := userToken(t, st, "u-guest", store.RoleGuest)
	path := "/api/v1/me/preferences/ui"
	if code, text := callAPI(t, ts, "PATCH", path, guest, `{"poll":5}`); code != 403 || errorOf(text) != `capability "preferences" required` {
		t.Errorf("a guest's patch: %d %s", code, text)
	}
	if code, _ := callAPI(t, ts, "PATCH", path, "", `{"poll":5}`); code != 401 {
		t.Errorf("a patch without a token: %d", code)
	}
	if code, text := callAPI(t, ts, "PATCH", path, "secret", `{"poll":5}`); code != 200 {
		t.Fatalf("patch: %d %s", code, text)
	}
	var rows []string
	for _, r := range auditRows(t, ts, "secret", "?user=owner&limit=20") {
		if strings.HasPrefix(r.Target, "preference:") {
			rows = append(rows, r.Action+" "+r.Target)
		}
	}
	if !reflect.DeepEqual(rows, []string{"preference.change preference:ui"}) {
		t.Errorf("audit rows: %q", rows)
	}
	open := startServer(t, withOptions(storeOptions(t, t.TempDir(), ""))).ts
	if code, _ := callAPI(t, open, "PATCH", path, "", `{}`); code != 409 {
		t.Errorf("an open server: %d", code)
	}
}

// The notification rules are read anew after a PATCH: the user who
// turned a kind off with one is not told, another still is.
func TestPreferencesMergeRefreshesRules(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	var logs *testkit.Watch[testkit.Record]
	opts.Logger, logs = testkit.LogWatch(nil)
	opts.PollInterval = 100 * time.Millisecond
	rg := startServer(t, withOptions(opts))
	fc, ts, s := rg.fc, rg.ts, rg.s
	op := userToken(t, s.opts.Store, "op", store.RoleOperator)
	for i, token := range []string{"secret", op} {
		if code, text := callAPI(t, ts, "POST", "/api/v1/me/push", token, subscription(t, fmt.Sprintf("https://push.example.net/send/%d", i), "phone")); code != 201 {
			t.Fatalf("subscribe: %d %s", code, text)
		}
	}
	testkit.Eventually(t, "the cube", func() bool {
		var c cubeView
		return getJSON(t, ts, "secret", "/api/v1/cubes/KEQ0000100", &c) == 200 && c.Connected
	})
	greeting := recorded(t)
	l := greeting[len(greeting)-1]
	raw, _ := base64.StdEncoding.DecodeString(l.Data)
	copy(raw, []byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, 0x12, 0x01, 30, 42, 0, 0, 0})
	at := logs.Mark()
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)})
	logs.Await(t, at, "the first state", func(r testkit.Record) bool { return r.Attrs["device"] == "0a010d" })
	if code, text := callAPI(t, ts, "PATCH", "/api/v1/me/preferences/notify", "secret", `{"device_error":{"on":false}}`); code != 200 {
		t.Fatalf("patch: %d %s", code, text)
	}
	raw[5] |= 0x08
	fc.SetDeviceList(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(raw)})
	// The users are told in the order they subscribed, the owner first:
	// by the operator's line, one for the owner would be there.
	logs.Await(t, at, "the operator's notification", testkit.Msg("notification", "kind", "device_error", "user", "op"))
	if got := logs.Since(0, testkit.Msg("notification")); len(got) != 1 {
		t.Fatalf("%d notifications, want the operator's alone: %v", len(got), got)
	}
}
