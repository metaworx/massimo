// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package core

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"io/fs"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/bytemare/opaque"

	"go.metaworx.ch/massimo/internal/certs"
	"go.metaworx.ch/massimo/internal/serve"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The passwords of the tests, none common and none holding a name of
// theirs.
const (
	ownerPassword = "walnut-river-lantern"
	newPassword   = "copper-meadow-violin"
)

// ownedDir is a data directory of h's (dataDir) with the owner "owner",
// who has no password: what a test of a running server starts from.
func ownedDir(t *testing.T, h *host) string {
	t.Helper()
	dir := dataDir(t, h)
	st := storekit.Open(t, dir)
	if _, err := st.AddFirstOwner(context.Background(), store.User{Name: "owner"}, ""); err != nil {
		t.Fatal(err)
	}
	if err := st.Close(); err != nil {
		t.Fatal(err)
	}
	return dir
}

// ownerKey is a session of the owner "owner" of dir's store, for a request
// of its API.
func ownerKey(t *testing.T, dir string) string {
	t.Helper()
	st := storekit.Open(t, dir)
	defer st.Close()
	u, ok, err := st.User(context.Background(), "owner")
	if err != nil || !ok {
		t.Fatalf("the owner: %v %v", ok, err)
	}
	_, secret, err := st.AddSession(context.Background(), u.ID, "test", time.Now().Add(time.Hour), true)
	if err != nil {
		t.Fatal(err)
	}
	return secret
}

// answered is a write's answer.
func answered(t *testing.T, js string, err error) userAnswer {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	var a userAnswer
	if err := json.Unmarshal([]byte(js), &a); err != nil {
		t.Fatalf("answer %q: %v", js, err)
	}
	return a
}

// listed is Users of h over dir.
func listed(t *testing.T, h *host, dir string) []string {
	t.Helper()
	js, err := h.users(dir)
	if err != nil {
		t.Fatal(err)
	}
	var names []string
	if err := json.Unmarshal([]byte(js), &names); err != nil {
		t.Fatalf("Users %q: %v", js, err)
	}
	return names
}

// signsIn reports whether the user name signs in with pw, by OPAQUE, as a
// browser does, against the store.
func signsIn(t *testing.T, st *store.Store, name, pw string) bool {
	t.Helper()
	c, err := opaque.DefaultConfiguration().Client()
	if err != nil {
		t.Fatal(err)
	}
	ke1, err := c.GenerateKE1([]byte(pw))
	if err != nil {
		t.Fatal(err)
	}
	start, err := st.StartOpaque(context.Background(), name, ke1.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	ke2, err := c.Deserialize.KE2(start.KE2)
	if err != nil {
		t.Fatal(err)
	}
	m, p, l, err := store.ParseKSF(store.OpaqueKSF)
	if err != nil {
		t.Fatal(err)
	}
	ke3, _, _, err := c.GenerateKE3(ke2, nil, nil, store.BrowserKSF(m, p, l))
	if err != nil {
		return false
	}
	return st.FinishOpaque(start, ke3.Serialize()) == nil
}

// The phone's server never runs open (D205-C): Start refuses a data
// directory with no store, without making one, and a store without a user,
// without opening a server; with the owner made it serves.
func TestStartRefusesAStoreWithoutAUser(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	opened, open := 0, h.open
	h.open = func(ctx context.Context, cfg serve.Config) (*serve.Instance, error) {
		opened++
		return open(ctx, cfg)
	}

	none := dataDir(t, h)
	err := h.start(none, "127.0.0.1:0", quiet)
	if !errors.Is(err, errNoOwner) || !strings.Contains(err.Error(), "no owner") {
		t.Fatalf("Start without a store: %v", err)
	}
	if _, err := os.Stat(store.Path(none)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Start made a store to refuse it: %v", err)
	}

	empty := dataDir(t, h)
	storekit.Open(t, empty).Close()
	if err := h.start(empty, "127.0.0.1:0", quiet); !errors.Is(err, errNoOwner) {
		t.Fatalf("Start over a store without a user: %v", err)
	}
	if st := statusOf(t, h.statusJSON()); st.Running || opened != 0 {
		t.Fatalf("after the refused starts: %+v, the server was opened %d times", st, opened)
	}

	js, err := h.createOwner(empty, "anna", ownerPassword)
	if a := answered(t, js, err); a.Refused != "" {
		t.Fatalf("CreateOwner: %+v", a)
	}
	if err := h.start(empty, "127.0.0.1:0", quiet); err != nil {
		t.Fatalf("Start with the owner: %v", err)
	}
	healthy(t, statusOf(t, h.statusJSON()).Address)
}

// The first owner is made only while the server has no user, with the
// rules massimo user add has; an integration's users are none.
func TestCreateOwnerOnlyWhileThereIsNone(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	dir := dataDir(t, h)

	if got := listed(t, h, dir); len(got) != 0 {
		t.Fatalf("Users without a store %q", got)
	}
	if _, err := os.Stat(store.Path(dir)); !errors.Is(err, fs.ErrNotExist) {
		t.Fatalf("Users made a store: %v", err)
	}

	for _, c := range []struct{ name, password, refused string }{
		{"anna", "short", "too_short"},
		{"anna", strings.Repeat("a1b2", 20), "too_long"},
		{"anna", "password1", "common"},
		{"anna", "anna-walnut-river", "context"},
		{"An Na", ownerPassword, "bad_name"},
	} {
		js, err := h.createOwner(dir, c.name, c.password)
		if a := answered(t, js, err); a.Refused != c.refused {
			t.Errorf("CreateOwner(%q) with a password refused %q: %+v", c.name, c.refused, a)
		}
	}
	if got := listed(t, h, dir); len(got) != 0 {
		t.Fatalf("after the refusals: %q", got)
	}

	// An integration's users are not the server's: CreateOwner still
	// makes the first owner.
	st := storekit.Open(t, dir)
	req, err := st.AddIntegrationRequest(context.Background(), store.IntegrationRequest{Kind: store.KindHomeAssistant, Name: "Casa Esempio",
		InstanceID: "0123456789abcdef0123456789abcdef", URL: "http://ha.example:8123", AppVersion: "2026.11.1", Remote: "192.0.2.7"}, "K7Q2PX")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.ApproveIntegration(context.Background(), req.UUID, nil, "", 0); err != nil {
		t.Fatal(err)
	}
	st.Close()
	if got := listed(t, h, dir); len(got) != 0 {
		t.Fatalf("Users of an integration alone %q", got)
	}

	js, err := h.createOwner(dir, " Anna ", ownerPassword)
	if a := answered(t, js, err); a != (userAnswer{}) {
		t.Fatalf("CreateOwner: %+v", a)
	}
	st = storekit.Open(t, dir)
	u, ok, err := st.User(context.Background(), "anna")
	if err != nil || !ok || u.Role != store.RoleOwner || !signsIn(t, st, "anna", ownerPassword) {
		t.Fatalf("the owner: %+v %v %v", u, ok, err)
	}
	st.Close()

	js, err = h.createOwner(dir, "bert", newPassword)
	if a := answered(t, js, err); a.Refused != "owner_exists" {
		t.Fatalf("a second owner: %+v", a)
	}
	if got := listed(t, h, dir); !slices.Equal(got, []string{"anna"}) {
		t.Fatalf("Users %q", got)
	}
}

// A new password ends the user's sessions and no one else's; the second
// factor goes only where asked, as massimo user totp off takes it, with
// the code the next sign-in asks; refusals change nothing. It works while
// the server runs, which refuses the session then, and while it does not.
func TestSetPasswordEndsSessionsAndDropsTheFactorOnlyWhereAsked(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	dir := dataDir(t, h)
	js, err := h.createOwner(dir, "anna", ownerPassword)
	answered(t, js, err)
	if err := h.start(dir, "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	addr := statusOf(t, h.statusJSON()).Address

	ctx := context.Background()
	st := storekit.Open(t, dir)
	bert, err := st.AddUser(ctx, store.User{Name: "bert", Role: store.RoleOperator}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.SetFactor(ctx, bert.ID, []byte("placeholder-secret-0"), 1); err != nil {
		t.Fatal(err)
	}
	anna, _, err := st.User(ctx, "anna")
	if err != nil {
		t.Fatal(err)
	}
	session := func(u store.User) string {
		t.Helper()
		_, secret, err := st.AddSession(ctx, u.ID, "test", time.Now().Add(time.Hour), true)
		if err != nil {
			t.Fatal(err)
		}
		return secret
	}
	me := func(secret string) int {
		t.Helper()
		resp, _ := testkit.Request(t, "https://"+addr, http.MethodGet, "/api/v1/me", secret, "", anyCert)
		return resp.StatusCode
	}
	has := func() bool {
		t.Helper()
		u, _, err := st.User(ctx, "bert")
		if err != nil {
			t.Fatal(err)
		}
		return u.HasFactor
	}

	annas, berts := session(anna), session(bert)
	if me(annas) != http.StatusOK || me(berts) != http.StatusOK {
		t.Fatal("the sessions do not answer")
	}

	// a refused password changes nothing
	for _, c := range []struct{ name, password, refused string }{
		{"bert", "short", "too_short"},
		{"bert", "bert-walnut-river", "context"},
		{"nobody", newPassword, "no_user"},
	} {
		js, err := h.setPassword(dir, c.name, c.password, true)
		if a := answered(t, js, err); a.Refused != c.refused {
			t.Errorf("SetPassword(%q) refused %q: %+v", c.name, c.refused, a)
		}
	}
	if me(berts) != http.StatusOK || !has() || signsIn(t, st, "bert", newPassword) {
		t.Fatal("a refused SetPassword changed something")
	}

	js, err = h.setPassword(dir, "Bert", newPassword, false)
	if a := answered(t, js, err); a != (userAnswer{}) {
		t.Fatalf("SetPassword: %+v", a)
	}
	if me(berts) != http.StatusUnauthorized || me(annas) != http.StatusOK || !has() || !signsIn(t, st, "bert", newPassword) {
		t.Fatalf("after the new password: bert's session %d, anna's %d, factor %v", me(berts), me(annas), has())
	}

	// the factor off, while the server is stopped
	if err := h.stop(); err != nil {
		t.Fatal(err)
	}
	session(bert)
	js, err = h.setPassword(dir, "bert", ownerPassword, true)
	a := answered(t, js, err)
	if a.Refused != "" || len(a.Code) != 11 || a.Code[5] != '-' {
		t.Fatalf("SetPassword with the factor off: %+v", a)
	}
	if until, err := time.Parse(time.RFC3339, a.Until); err != nil || !until.After(time.Now()) {
		t.Fatalf("the code ends %q: %v", a.Until, err)
	}
	if has() || !signsIn(t, st, "bert", ownerPassword) {
		t.Fatalf("the factor stays: %v", has())
	}
	if tok, err := st.Tokens(ctx, bert.ID); err != nil || len(tok) != 0 {
		t.Fatalf("bert's tokens after: %v %v", tok, err)
	}

	// the code lost: with the factor off again, a new one takes its place,
	// which the sign-in asks as it asked the lost one, expired or void ones
	// too; without the switch the one there is stays
	asked := func(code string) bool {
		t.Helper()
		_, ok, _, err := st.JudgeSetupCode(ctx, bert.ID, code, false)
		if err != nil {
			t.Fatal(err)
		}
		return ok
	}
	js, err = h.setPassword(dir, "bert", newPassword, false)
	if b := answered(t, js, err); b != (userAnswer{}) || !asked(a.Code) {
		t.Fatalf("SetPassword without the switch: %+v, the code still good %v", b, asked(a.Code))
	}
	for range store.FactorMaxFailures {
		if _, _, _, err := st.JudgeSetupCode(ctx, bert.ID, "wrong-code0", true); err != nil {
			t.Fatal(err)
		}
	}
	js, err = h.setPassword(dir, "bert", ownerPassword, true)
	again := answered(t, js, err)
	if again.Refused != "" || len(again.Code) != 11 || again.Code == a.Code || again.Until == "" {
		t.Fatalf("SetPassword with the factor off again: %+v", again)
	}
	if c, ok, err := st.SetupCodeOf(ctx, bert.ID); err != nil || !ok || !c.AtSignIn || c.ReplacesPassword || c.Failures != 0 {
		t.Fatalf("bert's code after: %+v %v %v", c, ok, err)
	}
	if asked(a.Code) || !asked(again.Code) || !signsIn(t, st, "bert", ownerPassword) {
		t.Fatalf("the lost code good %v, the new one %v", asked(a.Code), asked(again.Code))
	}

	// a user without a factor and whose sign-in asks no code: nothing to take
	// away, no code, though one stands that sets a factor up
	js, err = h.setPassword(dir, "anna", newPassword, true)
	if a := answered(t, js, err); a != (userAnswer{}) {
		t.Fatalf("SetPassword of a user without a factor: %+v", a)
	}
	if _, _, err := st.MakeSetupCode(ctx, anna.ID, store.SetupCodeUse{}); err != nil {
		t.Fatal(err)
	}
	js, err = h.setPassword(dir, "anna", ownerPassword, true)
	if a := answered(t, js, err); a != (userAnswer{}) {
		t.Fatalf("SetPassword of a user with a code the sign-in does not ask: %+v", a)
	}
}

// No password reaches the log, an answer, an error, Status or a file of
// the data directory.
func TestAPasswordIsKeptNowhere(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	logger, records := testkit.LogWatch(slog.LevelDebug)
	h.logger = logger
	dir := dataDir(t, h)
	refused := "anna-" + newPassword
	said := []string{}
	note := func(js string, err error) {
		said = append(said, js)
		if err != nil {
			said = append(said, err.Error())
		}
	}
	note(h.createOwner(dir, "anna", refused))
	note(h.createOwner(dir, "anna", ownerPassword))
	note(h.createOwner(dir, "bert", newPassword))
	if err := h.start(dir, "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	note(h.setPassword(dir, "anna", newPassword, true))
	note(h.setPassword(dir, "anna", refused, false))
	note(h.setPassword(dir, "nobody", ownerPassword, false))
	said = append(said, h.statusJSON())
	// a store that cannot be opened: the error says why, not what was sent,
	// and the log has it, which the app's own log cannot; the refusals
	// before are answers and no failures
	const failed = "core: a call on the users failed"
	records.HasNot(t, 0, "a refusal logged as a failure", testkit.Msg(failed))
	bad := dataDir(t, h)
	if err := os.WriteFile(store.Path(bad), []byte("not a database"), 0o600); err != nil {
		t.Fatal(err)
	}
	mark := records.Mark()
	note(h.createOwner(bad, "anna", ownerPassword))
	note(h.setPassword(bad, "anna", newPassword, false))
	note(h.users(bad))
	for _, call := range []string{"CreateOwner", "SetPassword", "Users"} {
		rec, _ := records.Has(t, mark, "the failed "+call+" in the log", testkit.MsgAt(slog.LevelWarn, failed, "call", call))
		if !strings.Contains(rec.Attrs["error"], "not a database") {
			t.Errorf("%s: the log does not say why: %s", call, rec)
		}
	}
	if err := h.stop(); err != nil {
		t.Fatal(err)
	}

	for _, r := range records.Since(0, nil) {
		said = append(said, r.Line)
	}
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := os.ReadFile(path)
		said = append(said, string(b))
		return err
	})
	if err != nil {
		t.Fatal(err)
	}
	for _, pw := range []string{ownerPassword, newPassword, refused} {
		for _, s := range said {
			if strings.Contains(s, pw) {
				t.Errorf("the password %q is in %.200q", pw, s)
			}
		}
	}
}

// CA is the key of the certificate authority a start makes, in the form
// the app pins it by, and "" where there is no store.
func TestCAIsTheKeyOfTheStartedServersAuthority(t *testing.T) {
	t.Parallel()
	h := testHost(t)
	if got, err := h.ca(dataDir(t, h)); err != nil || got != "" {
		t.Fatalf("CA without a store: %q, %v", got, err)
	}
	dir := ownedDir(t, h)
	before, err := h.ca(dir)
	if err != nil || before == "" {
		t.Fatalf("CA before the first start: %q, %v", before, err)
	}
	if err := h.start(dir, "127.0.0.1:0", quiet); err != nil {
		t.Fatal(err)
	}
	cert, err := certs.ReadCA(dir)
	if err != nil {
		t.Fatal(err)
	}
	if want := base64.StdEncoding.EncodeToString(cert.RawSubjectPublicKeyInfo); before != want {
		t.Fatalf("CA %q, the key of the authority's certificate %q", before, want)
	}
}
