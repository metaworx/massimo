// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
	"go.metaworx.ch/massimo/internal/units"
)

// unitDesc is a description with a writable mode, a read-only fault and an
// action, labelled in German and English.
const unitDesc = `{"kind":"heat_source","lang":"de","labels":{"de":"Pelletsheizung","en":"Pellet boiler"},
 "groups":[{"key":"circuit","labels":{"de":"Heizkreis"}}],
 "fields":[{"key":"mode","role":"mode","group":"circuit","type":"enum","writable":true,"labels":{"de":"Betriebswahl","en":"Mode"},
   "options":[{"value":"Standby","labels":{"de":"Bereitschaft"}},{"value":"Heizbetrieb"}]},
  {"key":"fault","role":"fault","type":"bool"}],
 "actions":[{"key":"dhw_once","labels":{"de":"Warmwasser"},"confirm":true,"params":[{"key":"minutes","type":"number","min":0,"max":400,"step":5}]}]}`

const unitPath = "/api/v1/units/boiler"

// unitsOf is what GET /api/v1/units answers a caller.
func unitsOf(t *testing.T, r *rig, key string, headers map[string]string) []unitView {
	t.Helper()
	resp, text := callWith(t, r.ts, "GET", "/api/v1/units", key, "", headers)
	if resp.StatusCode != 200 {
		t.Fatalf("the units: %d %s", resp.StatusCode, text)
	}
	var out []unitView
	if err := json.Unmarshal([]byte(text), &out); err != nil {
		t.Fatal(err)
	}
	return out
}

// writtenUnit is a source's write that is taken.
func writtenUnit(t *testing.T, r *rig, method, path, key, body string) unitWritten {
	t.Helper()
	code, text := callAPI(t, r.ts, method, path, key, body)
	var out unitWritten
	if json.Unmarshal([]byte(text), &out); code != 200 || out.ID == "" {
		t.Fatalf("%s %s: %d %s", method, path, code, text)
	}
	return out
}

// unitRig is a server with users, a source with one unit and its key.
func unitRig(t *testing.T) (*rig, store.Integration, string, unitWritten) {
	t.Helper()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")), quiet())
	i, key := registerHA(t, r.st, integrationCeiling)
	u := writtenUnit(t, r, "PUT", unitPath, key, unitDesc)
	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Standby","fault":false}}`)
	return r, i, key, u
}

// The source's own key writes its unit; every other caller is refused, or
// writes a unit of its own, and the source's stays as it was. A body over
// 64 KiB, a value its field does not allow and a key that is none are 400.
func TestUnitProviderRoutes(t *testing.T) {
	t.Parallel()
	r, i, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	made := userToken(t, r.st, "made", store.RoleOwner)
	asAnIntegrations(t, r.st, "made", i)
	_, other := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)

	for _, c := range []struct {
		who     string
		key     string
		headers map[string]string
	}{
		{"the owner", owner, nil},
		{"the key of a user the integration made", made, nil},
		{"a call for one of its users", key, as(haAnna, LevelAdmin)},
	} {
		for _, req := range [][3]string{{"PUT", unitPath, unitDesc}, {"PATCH", unitPath + "/state", `{"values":{"mode":"Heizbetrieb"}}`}} {
			resp, text := callWith(t, r.ts, req[0], req[1], c.key, req[2], c.headers)
			if resp.StatusCode != 403 || answerCode(text) != "unit_source_only" {
				t.Errorf("%s: %s %s: %d %s", c.who, req[0], req[1], resp.StatusCode, text)
			}
		}
	}

	// Another integration has no unit under the source's key: its patch
	// finds none, and its put makes one of its own.
	if code, text := callAPI(t, r.ts, "PATCH", unitPath+"/state", other, `{"values":{"mode":"Heizbetrieb"}}`); code != 404 || answerCode(text) != "unit_unknown" {
		t.Errorf("another integration patches: %d %s", code, text)
	}
	if theirs := writtenUnit(t, r, "PUT", unitPath, other, `{"kind":"heat_source","lang":"de"}`); theirs.ID == u.ID {
		t.Errorf("another integration wrote the source's unit %s", u.ID)
	}
	got := unitsOf(t, r, owner, nil)
	if len(got) != 2 || got[0].ID != u.ID || got[0].Values["mode"] != "Standby" || len(got[0].Fields) != 2 {
		t.Fatalf("the source's unit after it: %+v", got)
	}

	long := strings.Repeat("k", units.MaxKey+1)
	for _, c := range [][3]string{
		{"PUT", "/api/v1/units/" + long, unitDesc},
		{"PUT", "/api/v1/units/Boiler", unitDesc},
		{"PUT", "/api/v1/units/%2e", unitDesc},
		{"PUT", "/api/v1/units/%2e%2e", unitDesc},
		{"PUT", unitPath, `{"kind":"heat_source"}`},
		{"PATCH", "/api/v1/units/" + long + "/state", `{}`},
		{"PATCH", unitPath + "/state", `{"values":{"mode":"Aus"}}`},
		{"PATCH", unitPath + "/state", `{"values":{"mode":"Heizbetrieb","nothing":1}}`},
		{"PATCH", unitPath + "/state", `{"state":{}}`},
		{"PATCH", unitPath + "/state", `{"available":true} {}`},
	} {
		if code, text := callAPI(t, r.ts, c[0], c[1], key, c[2]); code != 400 || len(text) > 600 {
			t.Errorf("%s %.60s %.60s: %d %.300s", c[0], c[1], c[2], code, text)
		}
	}
	pad := strings.Repeat(" ", units.MaxDescription)
	for _, c := range [][3]string{
		{"PUT", unitPath, `{"kind":"heat_source","lang":"de"` + pad + `}`},
		{"PATCH", unitPath + "/state", `{"values":{}` + pad + `}`},
	} {
		if code, text := callAPI(t, r.ts, c[0], c[1], key, c[2]); code != 413 || answerCode(text) != "unit_body_too_large" {
			t.Errorf("%s of a long body: %d %.300s", c[0], code, text)
		}
	}
	if got := unitsOf(t, r, owner, nil); got[0].Values["mode"] != "Standby" {
		t.Errorf("a refused patch wrote: %v", got[0].Values)
	}
}

// A description put is an audit row without its body and no command row, and
// one line of the unit's log; a state patch is not even an audit row.
func TestUnitWritesAndTheAudit(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")), quiet())
	i, key := registerHA(t, r.st, integrationCeiling)
	commands := func() (n int) {
		t.Helper()
		if err := storekit.Raw(t, r.st).QueryRowContext(t.Context(), `SELECT count(*) FROM commands`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before, m := commands(), logMarkAs(t, r.ts, "secret")
	u := writtenUnit(t, r, "PUT", unitPath, key, unitDesc)
	rows := auditRows(t, r.ts, "secret", "?limit=1000")
	if len(rows) != 1 || rows[0].Action != "unit.describe" || rows[0].Target != "unit:"+u.ID || rows[0].Result != store.ResultOK ||
		strings.Contains(string(rows[0].Detail), "Pellet") || detailOf(t, rows[0])["bytes"] == nil {
		t.Fatalf("the put's row: %+v %s", rows, rows[0].Detail)
	}
	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"values":{"mode":"Standby"},"available":true}`)
	if n := len(auditRows(t, r.ts, "secret", "?limit=1000")); n != 1 {
		t.Errorf("a patch left a row: %d rows", n)
	}
	if n := commands(); n != before {
		t.Errorf("%d command rows of the unit writes", n-before)
	}
	// against a line that does come
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"units_to_integrations":true}`); code != 200 ||
		!strings.Contains(text, `"units_to_integrations": true`) {
		t.Fatalf("the flag: %d %s", code, text)
	}
	line, _ := logAfter(t, m, "the flag's line", func(e event) bool { return e.Summary["action"] == "integration.update" })
	changes, err := json.Marshal(line.Summary["changes"])
	if err != nil || !strings.Contains(string(changes), `"units_to_integrations"`) {
		t.Errorf("the flag's line: %s %v", changes, err)
	}
	if got := logLines(t, m, func(e event) bool { return e.Summary["action"] == "unit.describe" }); len(got) != 1 || got[0].Kind != "unit_describe" {
		t.Errorf("a unit's put's lines: %+v", got)
	}
	if code, text := callAPI(t, r.ts, "GET", "/api/v1/integrations/"+i.UUID, "secret", ""); code != 200 || !strings.Contains(text, `"units_to_integrations": true`) {
		t.Errorf("the flag read: %d %s", code, text)
	}
}

// Who sees a unit, one rule after the other: never its own source, another
// integration only with the flag, a scoped principal not at all, and who
// holds no units.read is refused; who sees it controls it only with
// units.control, and a writable field or an action alone.
func TestUnitVisibility(t *testing.T) {
	t.Parallel()
	r, i, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	viewer := userToken(t, r.st, "vera", store.RoleViewer)
	guest := userToken(t, r.st, "gina", store.RoleGuest)
	made := userToken(t, r.st, "made", store.RoleManager)
	asAnIntegrations(t, r.st, "made", i)
	_, twin := registerHAAt(t, r.st, haInstance, integrationCeiling)
	otherInstance := strings.Repeat("9", 32)
	_, other := registerHAAt(t, r.st, otherInstance, integrationCeiling)
	_, deaf := registerHAAt(t, r.st, strings.Repeat("8", 32), []string{"read"})
	one := "/api/v1/units/" + u.ID

	type caller struct {
		who     string
		key     string
		headers map[string]string
	}
	source := []caller{
		{"the source's own key", key, nil},
		{"a user the source acts for", key, as(haAnna, LevelControl)},
		{"a user the source made", made, nil},
		{"the same installation", twin, nil},
		{"a user of the same installation", twin, as(haBruno, LevelControl)},
	}
	others := []caller{
		{"another integration", other, nil},
		{"a user of another integration", other, asFrom(haAnna, LevelControl, otherInstance)},
	}
	none := func(c caller) {
		t.Helper()
		if got := unitsOf(t, r, c.key, c.headers); len(got) != 0 {
			t.Errorf("%s sees %d units", c.who, len(got))
		}
		resp, text := callWith(t, r.ts, "GET", one, c.key, "", c.headers)
		if resp.StatusCode != 404 || answerCode(text) != "unit_unknown" {
			t.Errorf("%s: %s: %d %s", c.who, one, resp.StatusCode, text)
		}
	}
	for _, c := range append(slices.Clone(source), others...) {
		none(c)
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"units_to_integrations":true}`); code != 200 {
		t.Fatalf("the flag: %d %s", code, text)
	}
	for _, c := range source {
		none(c)
	}
	for _, c := range others {
		if got := unitsOf(t, r, c.key, c.headers); len(got) != 1 || got[0].ID != u.ID {
			t.Errorf("%s with the flag: %+v", c.who, got)
		}
	}

	// A scoped principal with no apartment sees none.
	if got := unitsOf(t, r, guest, nil); len(got) != 0 {
		t.Errorf("a guest sees %d units", len(got))
	}
	if code, text := callAPI(t, r.ts, "GET", one, guest, ""); code != 404 || answerCode(text) != "unit_unknown" {
		t.Errorf("a guest: %s: %d %s", one, code, text)
	}
	if code, text := callAPI(t, r.ts, "GET", "/api/v1/units", deaf, ""); code != 403 || !strings.Contains(text, "units.read") {
		t.Errorf("without units.read: %d %s", code, text)
	}

	controls := func(key string) (out []string) {
		t.Helper()
		got := unitsOf(t, r, key, nil)
		if len(got) != 1 {
			t.Fatalf("%d units", len(got))
		}
		for _, f := range got[0].Fields {
			if f.Control {
				out = append(out, unitFieldItem+f.Key)
			}
		}
		for _, a := range got[0].Actions {
			if a.Control {
				out = append(out, unitActionItem+a.Key)
			}
		}
		return out
	}
	if got := controls(viewer); len(got) != 0 {
		t.Errorf("a viewer controls %v", got)
	}
	if got, want := controls(owner), []string{"field:mode", "action:dhw_once"}; !slices.Equal(got, want) {
		t.Errorf("the owner controls %v, want %v", got, want)
	}

	// The names, in the caller's language, else in the description's, else
	// the key or value.
	for lang, want := range map[string][]string{
		"de": {"Pelletsheizung", "Heizkreis", "Betriebswahl", "Bereitschaft", "Heizbetrieb", "fault", "Warmwasser", "minutes"},
		"en": {"Pellet boiler", "Heizkreis", "Mode", "Bereitschaft", "Heizbetrieb", "fault", "Warmwasser", "minutes"},
	} {
		v := unitsOf(t, r, viewer, map[string]string{"Accept-Language": lang})[0]
		got := []string{v.Label, v.Groups[0].Label, v.Fields[0].Label, v.Fields[0].Options[0].Label, v.Fields[0].Options[1].Label,
			v.Fields[1].Label, v.Actions[0].Label, v.Actions[0].Params[0].Label}
		if !slices.Equal(got, want) || v.Fields[0].Options[0].Value != "Standby" || v.Values["mode"] != "Standby" {
			t.Errorf("%s: %q, want %q", lang, got, want)
		}
	}
}

// A revoked, a deleted (DELETE revokes) and a disabled integration leave
// their units unavailable, and the units of a removed one are in no read.
func TestUnitsOfAnEndedIntegration(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, method, body string }{
		{"disabled", "PUT", `{"state":"disabled"}`},
		{"revoked", "DELETE", ""},
	} {
		t.Run(c.name, func(t *testing.T) {
			t.Parallel()
			r, i, _, u := unitRig(t)
			viewer := userToken(t, r.st, "vera", store.RoleViewer)
			userToken(t, r.st, "boss", store.RoleOwner)
			if got := unitsOf(t, r, viewer, nil); len(got) != 1 || !got[0].Available {
				t.Fatalf("before: %+v", got)
			}
			if code, text := callAPI(t, r.ts, c.method, "/api/v1/integrations/"+i.UUID, "secret", c.body); code != 200 {
				t.Fatalf("%s: %d %s", c.method, code, text)
			}
			if got := unitsOf(t, r, viewer, nil); len(got) != 1 || got[0].ID != u.ID || got[0].Available {
				t.Errorf("after: %+v", got)
			}
			// removed, as a restore of the integrations leaves it (D6-C)
			if _, err := storekit.Raw(t, r.st).ExecContext(t.Context(), `UPDATE integrations SET deleted_at = '2026-12-25T00:00:00Z' WHERE id = ?`, i.ID); err != nil {
				t.Fatal(err)
			}
			if got := unitsOf(t, r, viewer, nil); len(got) != 0 {
				t.Errorf("of a removed integration: %+v", got)
			}
			if code, text := callAPI(t, r.ts, "GET", "/api/v1/units/"+u.ID, viewer, ""); code != 404 {
				t.Errorf("one of a removed integration: %d %s", code, text)
			}
		})
	}
}

// A list reads the caller's integration and each source once, however many
// units and controls it shows.
func TestUnitListReadsEachIntegrationOnce(t *testing.T) {
	t.Parallel()
	opts := storeOptions(t, t.TempDir(), "secret")
	var reads atomic.Int64
	st := opts.Store
	opts.unitIntegrationRead = func(ctx context.Context, id int64) (store.Integration, bool, error) {
		reads.Add(1)
		return st.IntegrationByID(ctx, id)
	}
	r := startServer(t, withOptions(opts), quiet())
	i, key := registerHA(t, r.st, integrationCeiling)
	j, second := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
	writtenUnit(t, r, "PUT", unitPath, key, unitDesc)
	writtenUnit(t, r, "PUT", unitPath+"2", key, unitDesc)
	writtenUnit(t, r, "PUT", unitPath, second, unitDesc)
	for _, integration := range []store.Integration{i, j} {
		if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+integration.UUID, "secret", `{"units_to_integrations":true}`); code != 200 {
			t.Fatalf("the flag: %d %s", code, text)
		}
	}
	made := userToken(t, r.st, "made", store.RoleOwner)
	_, third := registerHAAt(t, r.st, strings.Repeat("8", 32), integrationCeiling)
	k, _ := registerHAAt(t, r.st, strings.Repeat("7", 32), integrationCeiling)
	asAnIntegrations(t, r.st, "made", k)
	for _, c := range []struct {
		who, key string
		want     int64
	}{
		{"an integration's key", third, 2},        // the two sources
		{"a made user's key", made, 3},            // and the maker
		{"a user of no integration", "secret", 0}, // no source is asked
	} {
		reads.Store(0)
		if got := unitsOf(t, r, c.key, nil); len(got) != 3 || reads.Load() != c.want {
			t.Errorf("%s: %d units, %d reads, want %d", c.who, len(got), reads.Load(), c.want)
		}
	}
}

// A refused description leaves no text of its body in the audit: the row
// keeps the status and the error's code.
func TestRefusedUnitDescriptionAudit(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")), quiet())
	_, key := registerHA(t, r.st, integrationCeiling)
	body := `{"kind":"heat_source","lang":"de","fields":[{"key":"secretkey","type":"enum","options":[{"value":"GeheimerWert"},{"value":"GeheimerWert"}]}]}`
	if code, text := callAPI(t, r.ts, "PUT", unitPath, key, body); code != 400 || !strings.Contains(text, "GeheimerWert") {
		t.Fatalf("the refused put: %d %s", code, text)
	}
	rows := auditRows(t, r.ts, "secret", "?limit=1000")
	if len(rows) != 1 || rows[0].Result != store.ResultFailed || rows[0].Target != "unit:boiler" {
		t.Fatalf("the row: %+v", rows)
	}
	if d := string(rows[0].Detail); strings.Contains(d, "Geheim") || strings.Contains(d, "secretkey") || detailOf(t, rows[0])["status"] != float64(400) {
		t.Errorf("the row's detail: %s", d)
	}
}

// A description's language is taken by its primary subtag for the label a
// caller's language lacks.
func TestUnitLabelOfARegionalDescription(t *testing.T) {
	t.Parallel()
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")), quiet())
	_, key := registerHA(t, r.st, integrationCeiling)
	writtenUnit(t, r, "PUT", unitPath, key, `{"kind":"heat_source","lang":"de-CH","labels":{"de":"Pelletsheizung"}}`)
	viewer := userToken(t, r.st, "vera", store.RoleViewer)
	if got := unitsOf(t, r, viewer, map[string]string{"Accept-Language": "fr"}); len(got) != 1 || got[0].Label != "Pelletsheizung" {
		t.Errorf("the label: %+v", got)
	}
}

// A user bounded by its maker sees no unit; a scoped caller finds no
// provider route, and a session is refused on both; a change of the
// integration that says nothing of the flag keeps it; and a hidden unit's
// answer is an unknown one's in status, headers and body.
func TestUnitCallersAndTheHiddenAnswer(t *testing.T) {
	t.Parallel()
	r, i, _, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	guest := userToken(t, r.st, "gina", store.RoleGuest)
	bounded := userToken(t, r.st, "vera", store.RoleViewer)
	if _, err := storekit.Raw(t, r.st).ExecContext(t.Context(), `UPDATE users SET bound_by_maker = 1,
		invited_by = (SELECT id FROM users WHERE name = 'gina') WHERE name = 'vera'`); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{"/api/v1/units", "/api/v1/units/" + u.ID} {
		code, text := callAPI(t, r.ts, "GET", path, bounded, "")
		if path == "/api/v1/units" && (code != 200 || strings.TrimSpace(text) != "[]") || path != "/api/v1/units" && (code != 404 || answerCode(text) != "unit_unknown") {
			t.Errorf("a maker-bounded user: %s: %d %s", path, code, text)
		}
	}
	boss, ok, err := r.st.User(t.Context(), "boss")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	_, session, err := r.st.AddSession(t.Context(), boss.ID, "browser", time.Now().Add(SessionLifetime), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, req := range [][3]string{{"PUT", unitPath, unitDesc}, {"PATCH", unitPath + "/state", `{}`}} {
		if code, text := callAPI(t, r.ts, req[0], req[1], guest, req[2]); code != 404 || answerCode(text) != "" {
			t.Errorf("a scoped caller: %s: %d %s", req[0], code, text)
		}
		if code, text := callAPI(t, r.ts, req[0], req[1], session, req[2]); code != 403 || answerCode(text) != "unit_source_only" {
			t.Errorf("a session: %s: %d %s", req[0], code, text)
		}
	}

	flag := "/api/v1/integrations/" + i.UUID
	for _, body := range []string{`{"units_to_integrations":true}`, `{"name":"Casa Nuova"}`} {
		if code, text := callAPI(t, r.ts, "PUT", flag, "secret", body); code != 200 || !strings.Contains(text, `"units_to_integrations": true`) {
			t.Errorf("%s: %d %s", body, code, text)
		}
	}
	if code, text := callAPI(t, r.ts, "PUT", flag, "secret", `{"units_to_integrations":false}`); code != 200 {
		t.Fatalf("the flag off: %d %s", code, text)
	}

	_, other := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
	unknown := "01a28c24-0000-7000-8000-000000000000"
	read := func(id string) (int, http.Header, string) {
		resp, text := callWith(t, r.ts, "GET", "/api/v1/units/"+id, other, "", nil)
		h := resp.Header.Clone()
		h.Del("Date")
		return resp.StatusCode, h, strings.ReplaceAll(text, id, "<id>")
	}
	hc, hh, hb := read(u.ID)
	uc, uh, ub := read(unknown)
	if hc != 404 || hc != uc || hb != ub || !maps.EqualFunc(hh, uh, slices.Equal[[]string]) {
		t.Errorf("hidden %d %v %s, unknown %d %v %s", hc, hh, hb, uc, uh, ub)
	}
	if code, _ := callAPI(t, r.ts, "GET", "/api/v1/units/"+u.ID, owner, ""); code != 200 {
		t.Errorf("the owner: %d", code)
	}
}

// The delete is the source's own key's alone: it takes the unit from every
// read, is an audit row and no command row, and its key put again is a new
// unit. A new unit beyond the most is 409, one the source has passes.
func TestUnitDeleteAndLimit(t *testing.T) {
	t.Parallel()
	r, i, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	_, other := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
	made := userToken(t, r.st, "made", store.RoleOwner)
	asAnIntegrations(t, r.st, "made", i)
	boss, ok, err := r.st.User(t.Context(), "boss")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	_, session, err := r.st.AddSession(t.Context(), boss.ID, "browser", time.Now().Add(SessionLifetime), false)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		who, key string
		headers  map[string]string
	}{
		{"the owner", owner, nil},
		{"a session", session, nil},
		{"the key of a user the integration made", made, nil},
		{"a call for one of its users", key, as(haAnna, LevelAdmin)},
	} {
		if resp, text := callWith(t, r.ts, "DELETE", unitPath, c.key, "", c.headers); resp.StatusCode != 403 || answerCode(text) != "unit_source_only" {
			t.Errorf("%s: %d %s", c.who, resp.StatusCode, text)
		}
	}
	for _, c := range [][2]string{{unitPath, other}, {unitPath + "2", key}} {
		if code, text := callAPI(t, r.ts, "DELETE", c[0], c[1], ""); code != 404 || answerCode(text) != "unit_unknown" {
			t.Errorf("a key the caller does not hold: %d %s", code, text)
		}
	}
	for n := 1; n < units.MaxUnits; n++ {
		writtenUnit(t, r, "PUT", fmt.Sprintf("%s%d", unitPath, n), key, unitDesc)
	}
	if code, text := callAPI(t, r.ts, "PUT", unitPath+"-more", key, unitDesc); code != 409 || answerCode(text) != "unit_limit" {
		t.Errorf("one more: %d %s", code, text)
	}
	writtenUnit(t, r, "PUT", unitPath, key, unitDesc)
	writtenUnit(t, r, "PATCH", unitPath+"/state", key, `{"available":true}`)
	// a line of history names the unit
	var row int64
	if err := storekit.Raw(t, r.st).QueryRowContext(t.Context(), `INSERT INTO log (uuid, time, kind, source, level, data, unit_id)
		SELECT 'x', '2026-12-25T00:00:00Z', 'change', 'server', 20, '{}', id FROM units WHERE uuid = ? RETURNING unit_id`, u.ID).Scan(&row); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, r.ts, "DELETE", unitPath, key, ""); code != 200 {
		t.Fatalf("delete: %d %s", code, text)
	}
	if code, _ := callAPI(t, r.ts, "GET", "/api/v1/units/"+u.ID, owner, ""); code != 404 {
		t.Errorf("the deleted unit: %d", code)
	}
	// its row, kept for the line that names it, is judged by its source as a
	// live one's is, and nothing of it is to control
	old, ok, err := r.st.HistoryUnit(t.Context(), row)
	if err != nil || !ok || !old.Deleted {
		t.Fatalf("for history: %+v %v %v", old, ok, err)
	}
	for who, c := range map[string]struct {
		key  string
		want bool
	}{"the owner": {owner, true}, "a user the source made": {made, false}} {
		tok, ok, err := r.st.TokenByHash(t.Context(), store.HashToken(c.key))
		if err != nil || !ok {
			t.Fatal(ok, err)
		}
		p, err := r.s.principalFor(t.Context(), tok, r.s.now())
		if err != nil {
			t.Fatal(err)
		}
		visible, err := r.s.unitVisible(t.Context(), r.s.newUnitViewer(p), old)
		control, err2 := r.s.unitItemAllowed(t.Context(), r.s.newUnitViewer(p), old, unitFieldItem+"mode")
		if err != nil || err2 != nil || visible != c.want || control {
			t.Errorf("%s: visible %v, control %v, %v %v", who, visible, control, err, err2)
		}
	}
	if again := writtenUnit(t, r, "PUT", unitPath, key, unitDesc); again.ID == u.ID {
		t.Errorf("the key again is the old unit")
	}
	var deleted []auditView
	for _, row := range auditRows(t, r.ts, "secret", "?limit=1000") {
		if row.Action == "unit.delete" && row.Result == store.ResultOK {
			deleted = append(deleted, row)
		}
	}
	if len(deleted) != 1 || deleted[0].Target != "unit:"+u.ID || deleted[0].CommandID != 0 {
		t.Errorf("the delete's rows: %+v", deleted)
	}
}

// Showing an integration's units to others asks for the password and needs
// units.read; switching it off needs neither.
func TestUnitsFlagAsks(t *testing.T) {
	t.Parallel()
	r, _ := askedServer(t, "secret", newAskClock())
	i, _ := registerHA(t, r.st, integrationCeiling)
	if _, err := r.st.AddRole(t.Context(), store.Role{Key: "linker", Capabilities: []string{"read", "integrations"}}, 0); err != nil {
		t.Fatal(err)
	}
	owner, _ := keyWithPassword(t, r.st, "boss", store.RoleOwner, "placeholder-pass-1")
	linker, _ := keyWithPassword(t, r.st, "lina", "linker", "placeholder-pass-1")
	path := "/api/v1/integrations/" + i.UUID
	put := func(key, body string, status int, code string) {
		t.Helper()
		got, text := callAPI(t, r.ts, "PUT", path, key, body)
		if got != status || answerCode(text) != code {
			t.Errorf("%s: %d %s, want %d %s", body, got, text, status, code)
		}
	}
	put(owner, `{"units_to_integrations":true}`, 403, "password_needed")
	put(linker, `{"units_to_integrations":true}`, 403, "capability_required")
	if now, _, err := r.st.IntegrationByUUID(t.Context(), i.UUID); err != nil || now.UnitsToIntegrations {
		t.Fatalf("a refused change wrote: %v %v", now.UnitsToIntegrations, err)
	}
	// a session just signed in has entered the password
	put(passwordSignIn(t, r.ts, "boss", "placeholder-pass-1"), `{"units_to_integrations":true}`, 200, "")
	put(linker, `{"units_to_integrations":false}`, 200, "")
}

// A re-enabled integration's units stay unavailable until its state says
// available: not by a description, nor by values alone (HeatSource.D21-A).
func TestUnitsAfterAReenable(t *testing.T) {
	t.Parallel()
	r, i, key, _ := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	for _, state := range []string{"disabled", "active"} {
		if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"state":"`+state+`"}`); code != 200 {
			t.Fatalf("%s: %d %s", state, code, text)
		}
	}
	for _, c := range []struct {
		method, path, body string
		want               bool
	}{
		{"PUT", unitPath, unitDesc, false},
		{"PUT", unitPath, `{"kind":"heat_source","lang":"de"}`, false},
		{"PATCH", unitPath + "/state", `{"values":{}}`, false},
		{"PATCH", unitPath + "/state", `{"available":true}`, true},
	} {
		if got := writtenUnit(t, r, c.method, c.path, key, c.body); got.Available != c.want || unitsOf(t, r, owner, nil)[0].Available != c.want {
			t.Errorf("%s %s: available %v, want %v", c.method, c.body, got.Available, c.want)
		}
	}
}

// A source takes a value back with a null (HeatSource.D39-A): the unit's
// answers and its event have no value for the field, the operating mode's
// removal is a line of the log, and a null for no field refuses the patch.
func TestUnitValueTakenBack(t *testing.T) {
	t.Parallel()
	c := startCmdRig(t)
	state := unitPath + "/state"
	writtenUnit(t, c.r, "PATCH", state, c.key, `{"values":{"mode":"Standby","eco":true}}`)
	w := openUnits(t, c.r, "", c.owner, nil)
	_, _, from := unitEventOf(t, w, 0, unitEvent, c.unit)
	values := func() map[string]any {
		t.Helper()
		got := unitsOf(t, c.r, c.owner, nil)
		if len(got) != 1 {
			t.Fatalf("the units: %+v", got)
		}
		return got[0].Values
	}
	if resp, text := callWith(t, c.r.ts, "PATCH", state, c.key, `{"values":{"eco":null,"nothing":null}}`, nil); resp.StatusCode != 400 {
		t.Errorf("a null for no field: %d %s", resp.StatusCode, text)
	}
	if got := values(); len(got) != 2 {
		t.Errorf("after the refused patch: %v", got)
	}

	writtenUnit(t, c.r, "PATCH", state, c.key, `{"values":{"eco":null}}`)
	_, data, from := unitEventOf(t, w, from, unitStateEvent, c.unit)
	if got := data["values"].(map[string]any); len(got) != 1 || got["mode"] != "Standby" {
		t.Errorf("the event's values: %v", got)
	}
	if got := values(); len(got) != 1 {
		t.Errorf("the values: %v", got)
	}
	// nothing to take back changes nothing
	writtenUnit(t, c.r, "PATCH", state, c.key, `{"values":{"eco":null}}`)
	writtenUnit(t, c.r, "PATCH", state, c.key, `{"values":{"mode":null}}`)
	_, data, _ = unitEventOf(t, w, from, unitStateEvent, c.unit)
	if got := data["values"].(map[string]any); len(got) != 0 {
		t.Errorf("the next event, of the mode: %v", got)
	}
	lines := c.lines(t, "unit_mode")
	i := slices.IndexFunc(lines, func(e event) bool { return e.Summary["from"] == "Standby" })
	if len(lines) != 2 || i < 0 {
		t.Fatalf("the lines: %+v", lines)
	}
	if _, has := lines[i].Summary["to"]; has {
		t.Errorf("a removal's line says to: %v", lines[i].Summary)
	}
}

// A source's own key lists the keys of its units, the oldest first and no
// deleted one (HeatSource.D41-A); every other caller is refused.
func TestUnitSourceKeys(t *testing.T) {
	t.Parallel()
	r, _, key, _ := unitRig(t)
	const path = "/api/v1/unit-source-keys"
	_, other := registerHAAt(t, r.st, strings.Repeat("9", 32), integrationCeiling)
	writtenUnit(t, r, "PUT", "/api/v1/units/solar", key, unitDesc)
	writtenUnit(t, r, "PUT", "/api/v1/units/a-pump", key, unitDesc)
	deleteUnit(t, r, unitPath, key)
	got := func(key string) string {
		t.Helper()
		resp, text := callWith(t, r.ts, "GET", path, key, "", nil)
		if resp.StatusCode != 200 {
			t.Fatalf("the keys: %d %s", resp.StatusCode, text)
		}
		var out any
		if err := json.Unmarshal([]byte(text), &out); err != nil {
			t.Fatal(err)
		}
		raw, _ := json.Marshal(out)
		return string(raw)
	}
	if text := got(key); text != `{"source_keys":["solar","a-pump"]}` {
		t.Errorf("the source's: %s", text)
	}
	if text := got(other); text != `{"source_keys":[]}` {
		t.Errorf("another integration's: %s", text)
	}
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	for _, who := range []struct {
		key     string
		headers map[string]string
	}{{owner, nil}, {key, as(haAnna, LevelAdmin)}} {
		if resp, text := callWith(t, r.ts, "GET", path, who.key, "", who.headers); resp.StatusCode != 403 || answerCode(text) != "unit_source_only" {
			t.Errorf("another caller: %d %s", resp.StatusCode, text)
		}
	}
}
