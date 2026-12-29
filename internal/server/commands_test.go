// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// callWith sends a request with extra headers and returns the response
// and its body's text: testkit.Request with its defaults, which are this
// helper's, and the headers given over them (an empty token sends the
// bare word Bearer, as the lockout tests rely on).
func callWith(t *testing.T, ts *httptest.Server, method, path, token, body string, headers map[string]string) (*http.Response, string) {
	t.Helper()
	return testkit.Request(t, ts.URL, method, path, token, body, testkit.WithHeaders(headers))
}

func commandOfRow(t *testing.T, ts *httptest.Server, token string, row auditView) commandView {
	t.Helper()
	c, _, _ := commandByID(t, ts, token, row)
	return c
}

func commandByID(t *testing.T, ts *httptest.Server, token string, row auditView) (commandView, int, string) {
	t.Helper()
	st := serverStore(t, ts)
	c, ok, err := st.Command(t.Context(), row.CommandID)
	if err != nil || !ok {
		t.Fatalf("command %d of the audit row: %v %v", row.CommandID, ok, err)
	}
	code, text := callAPI(t, ts, "GET", "/api/v1/commands/"+c.UUID, token, "")
	var v commandView
	json.Unmarshal([]byte(text), &v)
	return v, code, text
}

// stores is each test server's store, by its API, for serverStore: a
// sync.Map, since the tests that keep one run in parallel.
var stores sync.Map // *httptest.Server → *store.Store

// keepStore keeps st as the store of ts for serverStore, until the
// test's end.
func keepStore(t *testing.T, ts *httptest.Server, st *store.Store) {
	stores.Store(ts, st)
	// Not t.Cleanup: the finished test would keep ts, and the server behind
	// it, as long as the binary runs (testkit.Cleanup).
	testkit.Cleanup(t, func() { stores.Delete(ts) })
}

func serverStore(t *testing.T, ts *httptest.Server) *store.Store {
	t.Helper()
	st, _ := stores.Load(ts)
	if st == nil {
		t.Fatal("no store for the server")
	}
	return st.(*store.Store)
}

// A write is a command with its steps; the audit row names it; a retry
// with the Idempotency-Key answers the same and sends nothing twice.
func TestCommandsOfWrites(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	fc, ts, s := r.fc, r.ts, r.s
	received := cubewatch.Lines(fc)
	keepStore(t, ts, s.opts.Store)
	setpoint := "/api/v1/cubes/KEQ0000100/rooms/6/setpoint"
	resp, text := callWith(t, ts, "PUT", setpoint, "secret", `{"mode":"auto"}`, map[string]string{"Idempotency-Key": "k1"})
	if resp.StatusCode != 200 || resp.Header.Get("Idempotent-Replayed") != "" {
		t.Fatalf("setpoint: %d %s", resp.StatusCode, text)
	}
	sent := received.Mark()
	rows := auditRows(t, ts, "secret", "?limit=1")
	if len(rows) != 1 || rows[0].CommandID == 0 {
		t.Fatalf("audit row %+v", rows)
	}
	c := commandOfRow(t, ts, "secret", rows[0])
	if c.State != store.StateAcknowledged || c.Status != 200 || c.Action != "setpoint" || c.Target != "room:6" || c.Cube != "KEQ0000100" || c.User != store.BootstrapUser || c.FinishedAt == nil || len(c.Steps) != 1 {
		t.Fatalf("command %+v", c)
	}
	step := c.Steps[0]
	var req struct {
		Key   string `json:"key"`
		Lines int    `json:"lines"`
		Radio int    `json:"radio"`
	}
	json.Unmarshal(step.Request, &req)
	if step.State != store.StateAcknowledged || step.Target != "" && !strings.HasPrefix(step.Target, "room:") || req.Key != "setpoint:room:6" || req.Lines != 1 || req.Radio != 1 || step.FinishedAt == nil {
		t.Fatalf("step %+v %+v", step, req)
	}
	if !strings.Contains(string(c.Result), `"ok": true`) && !strings.Contains(string(c.Result), `"ok":true`) {
		t.Fatalf("result %s", c.Result)
	}

	// The retry: the same answer, nothing sent, no new rows.
	resp2, text2 := callWith(t, ts, "PUT", setpoint, "secret", `{"mode":"auto"}`, map[string]string{"Idempotency-Key": "k1"})
	if resp2.StatusCode != 200 || resp2.Header.Get("Idempotent-Replayed") != "true" || text2 != text {
		t.Fatalf("replay: %d %q %q (first %q)", resp2.StatusCode, resp2.Header.Get("Idempotent-Replayed"), text2, text)
	}
	if got := received.Since(sent, cubewatch.Type('s')); len(got) != 0 {
		t.Fatalf("the replay sent a radio command: %v", got)
	}
	if again := auditRows(t, ts, "secret", "?limit=10"); len(again) != 1 {
		t.Fatalf("the replay left an audit row: %d", len(again))
	}
	// Another request under the key, a key too long, and a key of
	// another user.
	if resp, _ := callWith(t, ts, "PUT", setpoint, "secret", `{"mode":"manual","temp":20}`, map[string]string{"Idempotency-Key": "k1"}); resp.StatusCode != 422 {
		t.Fatalf("another request under the key: %d", resp.StatusCode)
	}
	if resp, _ := callWith(t, ts, "PUT", setpoint, "secret", `{"mode":"auto"}`, map[string]string{"Idempotency-Key": strings.Repeat("x", 129)}); resp.StatusCode != 400 {
		t.Fatalf("a long key: %d", resp.StatusCode)
	}
	op := userToken(t, s.opts.Store, "op", store.RoleOperator)
	if resp, _ := callWith(t, ts, "PUT", setpoint, op, `{"mode":"auto"}`, map[string]string{"Idempotency-Key": "k1"}); resp.StatusCode != 200 || received.Count(sent, cubewatch.Type('s')) != 1 {
		t.Fatalf("another user's key: %d, radio %v", resp.StatusCode, received.Since(sent, cubewatch.Type('s')))
	}

	// A refused request is no command, a failed one a dropped command.
	viewer := userToken(t, s.opts.Store, "vi", store.RoleViewer)
	callAPI(t, ts, "PUT", setpoint, viewer, `{"mode":"auto"}`)
	if rows := auditRows(t, ts, "secret", "?limit=1"); rows[0].Result != store.ResultRefused || rows[0].CommandID != 0 {
		t.Fatalf("refused request's row %+v", rows[0])
	}
	callAPI(t, ts, "PUT", setpoint, "secret", `{"mode":"turbo"}`)
	rows = auditRows(t, ts, "secret", "?limit=1")
	if c := commandOfRow(t, ts, "secret", rows[0]); c.State != store.StateDropped || c.Status != 400 || len(c.Steps) != 0 {
		t.Fatalf("failed request's command %+v", c)
	}

	// A move is several steps; a user without audit sees own commands only.
	callAPI(t, ts, "PUT", "/api/v1/cubes/KEQ0000100/devices/0a010d", "secret", `{"room_id":5}`)
	rows = auditRows(t, ts, "secret", "?limit=1")
	c, code, _ := commandByID(t, ts, "secret", rows[0])
	if code != 200 || c.Action != "device.update" || len(c.Steps) < 2 {
		t.Fatalf("move: %d %+v", code, c)
	}
	if _, code, _ := commandByID(t, ts, op, rows[0]); code != 404 {
		t.Fatalf("another user's command: %d", code)
	}
	callAPI(t, ts, "PUT", setpoint, op, `{"mode":"auto"}`)
	rows = auditRows(t, ts, "secret", "?limit=1")
	if _, code, _ := commandByID(t, ts, op, rows[0]); code != 200 {
		t.Fatalf("own command: %d", code)
	}
	if code, _ := callAPI(t, ts, "GET", "/api/v1/commands/nope", "secret", ""); code != 404 {
		t.Fatalf("unknown command: %d", code)
	}
}

// A restore's command is sent with its 202 and finished by its run.
func TestRestoreCommand(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	keepStore(t, ts, s.opts.Store)
	code0, data := callAPI(t, ts, "GET", "/api/v1/cubes/KEQ0000100/backup", "secret", "")
	f, err := backup.Unmarshal([]byte(data), false)
	if code0 != 200 || err != nil {
		t.Fatalf("backup: %d %v", code0, err)
	}
	body, _ := f.Marshal(false)
	code, text := callAPI(t, ts, "POST", restoreBase+"/plan", "secret", string(body))
	var plan restorePlan
	json.Unmarshal([]byte(text), &plan)
	if code != 200 || plan.Plan == "" {
		t.Fatalf("plan: %d %s", code, text)
	}
	if code, text := callAPI(t, ts, "POST", restoreBase+"?plan="+plan.Plan, "secret", string(body)); code != 202 {
		t.Fatalf("restore: %d %s", code, text)
	}
	rows := auditRows(t, ts, "secret", "?limit=1")
	var c commandView
	testkit.Within(5*time.Second, func() bool {
		c = commandOfRow(t, ts, "secret", rows[0])
		return store.Final(c.State)
	})
	if c.Action != "restore.start" || c.State != store.StateAcknowledged || c.Status != 202 || !strings.Contains(string(c.Result), `"state"`) {
		t.Fatalf("restore command %+v", c)
	}
}

// Rows left queued or sent by a stopped server are dropped at the next
// start; commands.keep_days is a setting.
func TestCommandsAtStart(t *testing.T) {
	t.Parallel()
	dir := t.TempDir()
	st := storekit.Open(t, dir)
	if _, err := st.AddCommand(t.Context(), store.Command{Action: "setpoint"}); err != nil {
		t.Fatal(err)
	}
	st.Close()
	r := startServer(t, withOptions(storeOptions(t, dir, "secret")))
	ts, s := r.ts, r.s
	if pending, _ := s.opts.Store.Pending(t.Context()); len(pending) != 0 {
		t.Fatalf("pending after the start: %+v", pending)
	}
	code, text := callAPI(t, ts, "PUT", "/api/v1/settings", "secret", `{"commands.keep_days": 30}`)
	if code != 200 || !strings.Contains(text, `"commands.keep_days"`) {
		t.Fatalf("set keep_days: %d %s", code, text)
	}
	var view map[string]settingView
	json.Unmarshal([]byte(text), &view)
	if v := view[store.CommandsKeepDaysKey]; v.Value != "30" || !v.Set || v.Default != "0" || v.Applies != "now" {
		t.Fatalf("keep_days view %+v", v)
	}
	if d, _ := s.opts.Store.CommandsKeepDays(t.Context()); d != 30 {
		t.Fatalf("keep_days %d", d)
	}
	for _, body := range []string{`{"commands.keep_days": -1}`, `{"commands.keep_days": "many"}`, `{"commands.keep_days": 99999}`} {
		if code, _ := callAPI(t, ts, "PUT", "/api/v1/settings", "secret", body); code != 400 {
			t.Errorf("%s: %d", body, code)
		}
	}
	if code, _ := callAPI(t, ts, "PUT", "/api/v1/settings", "secret", `{"commands.keep_days": "7"}`); code != 200 {
		t.Fatalf("keep_days as a string: %d", code)
	}
	if code, _ := callAPI(t, ts, "PUT", "/api/v1/settings", "secret", `{"commands.keep_days": null}`); code != 200 {
		t.Fatalf("keep_days default: %d", code)
	}
	if d, _ := s.opts.Store.CommandsKeepDays(t.Context()); d != 0 {
		t.Fatalf("keep_days after the default %d", d)
	}
}

// A shorter commands.keep_days set through the PUT removes within
// moments the finished commands older than it, the events' writer
// pruning them, their steps with them and their audit rows kept, naming
// no command, where they waited for the next write an hour after the
// last prune; a newer finished command stays, and the PUT's own (AP
// ServerLimits v1.1, Block 6). The store's clock starts three days back
// and catches up with the real time.
func TestCommandsKeepDaysPrunesAtOnce(t *testing.T) {
	t.Parallel()
	day := 24 * time.Hour
	clock := testkit.NewClock(time.Now().UTC().Add(-3 * day).Truncate(time.Millisecond))
	r := startServer(t, withOptions(storeOptionsAt(t, t.TempDir(), "secret", clock.Now)))
	ts, st := r.ts, r.s.opts.Store
	ctx := t.Context()
	old, err := st.AddCommand(ctx, store.Command{Action: "setpoint"})
	if err != nil {
		t.Fatal(err)
	}
	step, _ := st.AddStep(ctx, old.ID, store.Command{Target: "device:0a010d"})
	st.SetCommandState(ctx, step.ID, store.StateAcknowledged, 0, nil)
	st.SetCommandState(ctx, old.ID, store.StateAcknowledged, 200, nil)
	auditID, _ := st.Audit(ctx, store.AuditEntry{Action: "setpoint", CommandID: old.ID})
	// Now, a write prunes with nothing to remove, and finishes; the PUT
	// comes within the hour.
	clock.Add(3 * day)
	newer, _ := st.AddCommand(ctx, store.Command{Action: "setpoint"})
	st.SetCommandState(ctx, newer.ID, store.StateAcknowledged, 200, nil)
	if code, text := callAPI(t, ts, "PUT", "/api/v1/settings", "secret", `{"commands.keep_days": 2}`); code != 200 {
		t.Fatalf("keep_days 2: %d %s", code, text)
	}
	// By their uuids: SQLite gives the next row the id a removed last one had.
	testkit.Eventually(t, "the command finished three days ago pruned after the PUT", func() bool {
		_, ok, _ := st.CommandByUUID(ctx, old.UUID)
		return !ok
	})
	if _, ok, _ := st.CommandByUUID(ctx, step.UUID); ok {
		t.Fatal("its step kept")
	}
	if _, ok, _ := st.CommandByUUID(ctx, newer.UUID); !ok {
		t.Fatal("the newer command removed")
	}
	rows := auditRows(t, ts, "secret", "?limit=100")
	var mine, put *auditView
	for i := range rows {
		switch {
		case rows[i].ID == auditID:
			mine = &rows[i]
		case rows[i].Action == "settings.update" && put == nil:
			put = &rows[i]
		}
	}
	if mine == nil || mine.CommandID != 0 {
		t.Fatalf("the removed command's audit row: %+v, want it kept naming none", mine)
	}
	if put == nil || put.CommandID == 0 {
		t.Fatalf("the PUT's audit row: %+v, want its command", put)
	}
	if _, ok, _ := st.Command(ctx, put.CommandID); !ok {
		t.Fatal("the PUT's own command removed")
	}
}

// A new API key is shown once: neither the command row of its creation,
// nor GET /api/v1/commands/{id}, nor a replay of the request with its
// Idempotency-Key gives the secret out again.
func TestTokenCreationKeepsNoSecret(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	keepStore(t, ts, s.opts.Store)
	userToken(t, s.opts.Store, "anna", store.RoleViewer)
	headers := map[string]string{"Idempotency-Key": "key-1"}
	resp, text := callWith(t, ts, "POST", "/api/v1/users/anna/tokens", "secret", `{"label":"laptop"}`, headers)
	var made struct {
		Token string `json:"token"`
		ID    int64  `json:"id"`
	}
	if json.Unmarshal([]byte(text), &made); resp.StatusCode != 201 || made.Token == "" || made.ID == 0 {
		t.Fatalf("token: %d %s", resp.StatusCode, text)
	}
	rows := auditRows(t, ts, "secret", "?limit=1")
	if len(rows) != 1 || rows[0].Action != "token.add" || rows[0].CommandID == 0 {
		t.Fatalf("audit row %+v", rows)
	}
	c, ok, err := s.opts.Store.Command(t.Context(), rows[0].CommandID)
	if err != nil || !ok {
		t.Fatalf("command row: %v %v", ok, err)
	}
	if strings.Contains(string(c.Result), made.Token) {
		t.Errorf("the command row keeps the secret: %s", c.Result)
	}
	if _, code, body := commandByID(t, ts, "secret", rows[0]); code != 200 || strings.Contains(body, made.Token) {
		t.Errorf("GET /api/v1/commands/{id} gives the secret out: %d %s", code, body)
	}
	resp2, text2 := callWith(t, ts, "POST", "/api/v1/users/anna/tokens", "secret", `{"label":"laptop"}`, headers)
	var again struct {
		Token *string `json:"token"`
		ID    int64   `json:"id"`
	}
	json.Unmarshal([]byte(text2), &again)
	if resp2.StatusCode != 201 || resp2.Header.Get("Idempotent-Replayed") != "true" || again.Token != nil || again.ID != made.ID {
		t.Errorf("replay: %d %q %s", resp2.StatusCode, resp2.Header.Get("Idempotent-Replayed"), text2)
	}

	// A new secret for the key (AP KeyLife, Block 5): its command keeps no
	// secret either, and a retry with its Idempotency-Key answers without
	// one and gives the key no other.
	headers = map[string]string{"Idempotency-Key": "key-2"}
	path := "/api/v1/users/anna/tokens/" + strconv.FormatInt(made.ID, 10) + "/rekey"
	resp3, text3 := callWith(t, ts, "POST", path, "secret", "", headers)
	var re rekeyed
	if json.Unmarshal([]byte(text3), &re); resp3.StatusCode != 200 || re.Token == "" || re.ID != made.ID {
		t.Fatalf("new secret: %d %s", resp3.StatusCode, text3)
	}
	rows = auditRows(t, ts, "secret", "?limit=1")
	if len(rows) != 1 || rows[0].Action != "token.rekey" || rows[0].CommandID == 0 {
		t.Fatalf("audit row of the new secret %+v", rows)
	}
	c, ok, err = s.opts.Store.Command(t.Context(), rows[0].CommandID)
	if err != nil || !ok {
		t.Fatalf("command row of the new secret: %v %v", ok, err)
	}
	if strings.Contains(string(c.Result), re.Token) || strings.Contains(string(rows[0].Detail), re.Token) {
		t.Errorf("the command or audit row keeps the new secret: %s %s", c.Result, rows[0].Detail)
	}
	if _, code, body := commandByID(t, ts, "secret", rows[0]); code != 200 || strings.Contains(body, re.Token) {
		t.Errorf("GET /api/v1/commands/{id} gives the new secret out: %d %s", code, body)
	}
	resp4, text4 := callWith(t, ts, "POST", path, "secret", "", headers)
	var again2 struct {
		Token *string `json:"token"`
		ID    int64   `json:"id"`
	}
	json.Unmarshal([]byte(text4), &again2)
	if resp4.StatusCode != 200 || resp4.Header.Get("Idempotent-Replayed") != "true" || again2.Token != nil || again2.ID != made.ID {
		t.Errorf("replay of the new secret: %d %q %s", resp4.StatusCode, resp4.Header.Get("Idempotent-Replayed"), text4)
	}
	if code, text := callAPI(t, ts, "GET", "/api/v1/me", re.Token, ""); code != 200 {
		t.Errorf("the replay gave the key another secret: %d %s", code, text)
	}
}

// The step observer never makes the queue wait on the store: with the
// store's write lock held by another connection, as an events batch or
// a slow handler holds it, its calls still return at once, and the step
// rows are written once the lock is free.
func TestStepObserverDoesNotWaitOnTheStore(t *testing.T) {
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	keepStore(t, ts, s.opts.Store)
	st := s.opts.Store
	parent, err := st.AddCommand(t.Context(), store.Command{Action: "setpoint"})
	if err != nil {
		t.Fatal(err)
	}
	conn, err := storekit.Raw(t, st).Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(t.Context(), "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	o := s.newObserver(s.runtimes()[0])
	cmd := engine.Command{ID: parent.UUID, Seq: 1, Lines: []cube.Message{{Type: 's', Data: "AARAAAAACgENBms="}}}
	start := time.Now()
	o.Enqueued(cmd)
	o.Started(cmd)
	o.Finished(cmd, engine.Result{})
	took := time.Since(start)
	conn.ExecContext(t.Context(), "ROLLBACK")
	conn.Close()
	// The store's own wait for a lock is 5 s, which a call that did wait
	// would take; 500 ms scaled stays under it up to scale 9.
	if took > testkit.Scale(500*time.Millisecond) {
		t.Fatalf("the observer waited %s on the store's lock", took)
	}
	var c store.Command
	if !testkit.Within(5*time.Second, func() bool {
		c, _, _ = st.Command(t.Context(), parent.ID)
		return len(c.Steps) == 1 && c.Steps[0].State == store.StateAcknowledged
	}) {
		t.Fatalf("steps after the lock: %+v", c.Steps)
	}
}

// A retry whose first request was in flight when the server stopped,
// its row dropped at the start with no status answered, gets 503 with
// what the row says, not a panic.
func TestReplayOfADroppedCommand(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	st := s.opts.Store
	owner, _, _ := st.User(t.Context(), store.BootstrapUser)
	path, body := "/api/v1/cubes/KEQ0000100/rooms/6/setpoint", `{"mode":"auto"}`
	fp := fingerprint(&auditInfo{method: "PUT", path: path, body: []byte(body)}, "")
	req, _ := json.Marshal(map[string]any{"method": "PUT", "path": path, "query": "", "hash": fp})
	if _, err := st.AddCommand(t.Context(), store.Command{UserID: owner.ID, Key: "key-1", Action: "setpoint", Request: req}); err != nil {
		t.Fatal(err)
	}
	if n, err := st.DropUnfinished(t.Context(), codeServerRestarted.format, codeServerRestarted.name); err != nil || n != 1 {
		t.Fatalf("dropped %d: %v", n, err)
	}
	resp, text := callWith(t, ts, "PUT", path, "secret", body, map[string]string{"Idempotency-Key": "key-1"})
	if resp.StatusCode != 503 || resp.Header.Get("Idempotent-Replayed") != "true" || text != `{"code":"server_restarted","error":"server restarted"}` {
		t.Fatalf("the replay: %d %q %s", resp.StatusCode, resp.Header.Get("Idempotent-Replayed"), text)
	}
}

// A replay answers what the first request answered: a restore's 202
// with its id and steps, also once its run has finished the command.
func TestReplayOfARestoreKeepsItsAnswer(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	ts, s := r.ts, r.s
	keepStore(t, ts, s.opts.Store)
	_, data := callAPI(t, ts, "GET", "/api/v1/cubes/KEQ0000100/backup", "secret", "")
	f, err := backup.Unmarshal([]byte(data), false)
	if err != nil {
		t.Fatal(err)
	}
	body, _ := f.Marshal(false)
	_, text := callAPI(t, ts, "POST", restoreBase+"/plan", "secret", string(body))
	var plan restorePlan
	json.Unmarshal([]byte(text), &plan)
	headers := map[string]string{"Idempotency-Key": "restore-1"}
	resp, first := callWith(t, ts, "POST", restoreBase+"?plan="+plan.Plan, "secret", string(body), headers)
	if resp.StatusCode != 202 {
		t.Fatalf("restore: %d %s", resp.StatusCode, first)
	}
	rows := auditRows(t, ts, "secret", "?limit=1")
	var c commandView
	testkit.Within(5*time.Second, func() bool {
		c = commandOfRow(t, ts, "secret", rows[0])
		return store.Final(c.State)
	})
	if !store.Final(c.State) || !strings.Contains(string(c.Result), `"state"`) {
		t.Fatalf("the run did not finish the command: %+v", c)
	}
	resp2, again := callWith(t, ts, "POST", restoreBase+"?plan="+plan.Plan, "secret", string(body), headers)
	var a, b map[string]any
	json.Unmarshal([]byte(first), &a)
	json.Unmarshal([]byte(again), &b)
	if resp2.StatusCode != 202 || resp2.Header.Get("Idempotent-Replayed") != "true" || len(b) != len(a) || b["id"] != a["id"] || b["steps"] != a["steps"] {
		t.Fatalf("the replay: %d %s, first %s", resp2.StatusCode, again, first)
	}
}

// firstAnswer replays an answer that was not JSON as its text, a run's
// 202 as its answer, and any other result as it is.
func TestFirstAnswer(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		status       int
		result, want string
	}{
		{500, `{"answer":"plain text"}`, "plain text"},
		{202, `{"answer":{"id":"r1","steps":2},"id":"r1","state":"done"}`, `{"id":"r1","steps":2}`},
		{200, `{"ok":true}`, `{"ok":true}`},
		{200, `{"answer":{"x":1},"other":2}`, `{"answer":{"x":1},"other":2}`},
	} {
		if got := string(firstAnswer(store.Command{Status: c.status, Result: json.RawMessage(c.result)})); got != c.want {
			t.Errorf("%d %s: %s, want %s", c.status, c.result, got, c.want)
		}
	}
}

// stopping is a context that has ended, whose queue drains as the write
// starts to wait: its ticket and its context are both ready then.
type stopping struct {
	context.Context
	once  *sync.Once
	drain func()
}

func (c stopping) Done() <-chan struct{} {
	c.once.Do(c.drain)
	return c.Context.Done()
}

// A write whose context ends as its queue stops returns: the queue's
// answer for it says the same as the context.
func TestSendWriteWhileTheQueueStops(t *testing.T) {
	t.Parallel()
	ended, cancel := context.WithCancel(context.Background())
	cancel()
	done := make(chan struct{})
	go func() {
		defer close(done)
		// Which of the two the write takes first is chance, each time.
		for range 100 {
			rt := &runtime{queue: engine.NewQueue(nil, engine.Options{})}
			ctx := stopping{Context: ended, once: &sync.Once{}, drain: func() { _ = rt.queue.Run(ended) }}
			rt.sendWrite(ctx, engine.Command{Lines: []cube.Message{cube.CmdList}})
		}
	}()
	select {
	case <-done:
	case <-time.After(testkit.Scale(10 * time.Second)):
		t.Fatal("a write never returned")
	}
}
