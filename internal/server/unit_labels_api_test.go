// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path"
	"reflect"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
	"go.metaworx.ch/massimo/internal/units"
)

// itemLabels is the label path of an item of the unit of the uuid, the
// unit's own for "". An option's item is given plain, its field without ":",
// and put on the wire.
func itemLabels(uuid, item string) string {
	if rest, ok := strings.CutPrefix(item, units.ItemOption); ok {
		if field, value, ok := strings.Cut(rest, ":"); ok {
			item = units.WireOptionItem(field, value)
		}
	}
	if item == "" {
		return "/api/v1/units/" + uuid + "/labels"
	}
	return "/api/v1/units/" + uuid + "/items/" + url.PathEscape(item) + "/labels"
}

// nameOfItem is what a test labels an item with.
func nameOfItem(item string) string {
	if item == "" {
		return "unit"
	}
	return item
}

// unitNames are the labels of the unit a caller of a language reads: the
// unit's, its group's, its mode field's, the mode's two options' and its
// action's.
func unitNames(t *testing.T, r *rig, key, lang string) string {
	t.Helper()
	got := unitsOf(t, r, key, map[string]string{"Accept-Language": lang})
	if len(got) != 1 {
		t.Fatalf("%d units", len(got))
	}
	u := got[0]
	return strings.Join([]string{u.Label, u.Groups[0].Label, u.Fields[0].Label, u.Fields[0].Options[0].Label,
		u.Fields[0].Options[1].Label, u.Actions[0].Label}, "|")
}

// The resolver's order: the owner's label in the caller's language, the
// owner's default, the source's in the caller's language, the source's in
// the description's, the raw key or value. A label set and removed shows at
// the next read.
func TestUnitLabelResolverOrder(t *testing.T) {
	t.Parallel()
	r, _, _, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	for lang, want := range map[string]string{
		"en": "Pellet boiler|Heizkreis|Mode|Bereitschaft|Heizbetrieb|Warmwasser",
		"fr": "Pelletsheizung|Heizkreis|Betriebswahl|Bereitschaft|Heizbetrieb|Warmwasser",
	} {
		if got := unitNames(t, r, owner, lang); got != want {
			t.Errorf("the source's, %s: %s", lang, got)
		}
	}
	items := []string{"", "group:circuit", "field:mode", "option:mode:Standby", "option:mode:Heizbetrieb", "action:dhw_once"}
	put := func(lang, prefix string) {
		t.Helper()
		for _, item := range items {
			path, label := itemLabels(u.ID, item)+"/"+lang, prefix+nameOfItem(item)
			if code, text := callAPI(t, r.ts, "PUT", path, owner, `{"label":" `+label+` "}`); code != 200 || !strings.Contains(text, `"label": "`+label+`"`) {
				t.Fatalf("PUT %s: %d %s", path, code, text)
			}
		}
	}
	all := func(prefix string) string {
		out := make([]string, len(items))
		for i, item := range items {
			out[i] = prefix + nameOfItem(item)
		}
		return strings.Join(out, "|")
	}
	put("default", "d ")
	for _, lang := range []string{"en", "fr"} {
		if got := unitNames(t, r, owner, lang); got != all("d ") {
			t.Errorf("the owner's default, %s: %s", lang, got)
		}
	}
	put("fr", "f ")
	if got := unitNames(t, r, owner, "fr"); got != all("f ") {
		t.Errorf("the owner's in the caller's language: %s", got)
	}
	if got := unitNames(t, r, owner, "en"); got != all("d ") {
		t.Errorf("another language: %s", got)
	}
	if code, text := callAPI(t, r.ts, "GET", itemLabels(u.ID, "field:mode"), owner, ""); code != 200 ||
		!strings.Contains(text, `"default": "d field:mode"`) || !strings.Contains(text, `"fr": "f field:mode"`) {
		t.Errorf("GET: %d %s", code, text)
	}
	for _, lang := range []string{"default", "fr"} {
		if code, text := callAPI(t, r.ts, "DELETE", itemLabels(u.ID, "")+"/"+lang, owner, ""); code != 200 {
			t.Fatalf("DELETE: %d %s", code, text)
		}
	}
	if got := unitNames(t, r, owner, "fr"); !strings.HasPrefix(got, "Pelletsheizung|f group:circuit|") {
		t.Errorf("after the delete: %s", got)
	}
	resp, text := callWith(t, r.ts, "GET", "/api/v1/units/"+u.ID, owner, "", map[string]string{"Accept-Language": "fr"})
	if resp.StatusCode != 200 || !strings.Contains(text, `"label": "f field:mode"`) {
		t.Errorf("one unit: %d %s", resp.StatusCode, text)
	}
}

// The label routes need rename and a unit the caller sees, not
// units.control. The source, a hidden integration and a scoped user do not
// see it, and a deleted unit is seen by none.
func TestUnitLabelRights(t *testing.T) {
	t.Parallel()
	r, i, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	viewer := userToken(t, r.st, "vera", store.RoleViewer)
	guest := userToken(t, r.st, "gina", store.RoleGuest)
	_, renames := registerHAAt(t, r.st, strings.Repeat("9", 32), []string{"read", "rename", "units.read"})
	_, controls := registerHAAt(t, r.st, strings.Repeat("8", 32), []string{"read", "units.read", "units.control"})
	_, blind := registerHAAt(t, r.st, strings.Repeat("7", 32), []string{"read", "rename"})
	made := userToken(t, r.st, "made", store.RoleOwner)
	asAnIntegrations(t, r.st, "made", i)

	type caller struct {
		who     string
		key     string
		headers map[string]string
		code    int
		refusal string
	}
	routes := func(c caller) {
		t.Helper()
		for _, item := range []string{"", "field:mode"} {
			for _, req := range [][3]string{
				{"GET", itemLabels(u.ID, item), ""},
				{"PUT", itemLabels(u.ID, item) + "/de", `{"label":"Nein"}`},
				{"DELETE", itemLabels(u.ID, item) + "/de", ""},
			} {
				resp, text := callWith(t, r.ts, req[0], req[1], c.key, req[2], c.headers)
				if resp.StatusCode != c.code || c.refusal != "" && answerCode(text) != c.refusal {
					t.Errorf("%s: %s %s: %d %s", c.who, req[0], req[1], resp.StatusCode, text)
				}
			}
		}
	}
	hidden := []caller{
		{"the source's own key", key, nil, 404, "unit_unknown"},
		{"a hidden integration", renames, nil, 404, "unit_unknown"},
		{"a scoped user", guest, nil, 404, ""},
		{"rename without units.read", blind, nil, 404, "unit_unknown"},
		{"the key of a user the source made", made, nil, 404, "unit_unknown"},
	}
	for _, c := range hidden {
		routes(c)
	}
	routes(caller{"a viewer", viewer, nil, 403, ""})

	// A hidden unit answers as one that is not there: the status, the
	// headers but the date, and the body but the id it repeats.
	unknown := "01a28c24-0000-7000-8000-000000000000"
	for _, req := range [][3]string{
		{"GET", "", ""},
		{"PUT", "/de", `{"label":"Nein"}`},
		{"DELETE", "/de", ""},
	} {
		answer := func(uuid string) (string, http.Header, int) {
			t.Helper()
			resp, text := callWith(t, r.ts, req[0], itemLabels(uuid, "field:mode")+req[1], renames, req[2], nil)
			h := resp.Header.Clone()
			h.Del("Date")
			return strings.ReplaceAll(text, uuid, "<id>"), h, resp.StatusCode
		}
		hiddenBody, hiddenHead, hiddenCode := answer(u.ID)
		body, head, code := answer(unknown)
		if hiddenCode != code || hiddenBody != body || !reflect.DeepEqual(hiddenHead, head) {
			t.Errorf("%s: hidden %d %v %s, unknown %d %v %s", req[0], hiddenCode, hiddenHead, hiddenBody, code, head, body)
		}
	}
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/integrations/"+i.UUID, "secret", `{"units_to_integrations":true}`); code != 200 {
		t.Fatalf("the flag: %d %s", code, text)
	}
	routes(caller{"the source's own key, the flag on", key, nil, 404, "unit_unknown"})
	routes(caller{"the key of a user the source made, the flag on", made, nil, 404, "unit_unknown"})
	routes(caller{"rename without units.read, the flag on", blind, nil, 404, "unit_unknown"})
	routes(caller{"units.control without rename", controls, nil, 403, ""})
	routes(caller{"a call below the level that renames", renames, asFrom(haAnna, LevelControl, strings.Repeat("9", 32)), 403, ""})
	routes(caller{"rename without units.control", renames, nil, 200, ""})

	if code, text := callAPI(t, r.ts, "PUT", itemLabels(u.ID, "")+"/de", owner, `{"label":"Kessel"}`); code != 200 {
		t.Fatalf("PUT: %d %s", code, text)
	}
	// a log row names the unit, so that the delete keeps its row
	db := storekit.Raw(t, r.st)
	if _, err := db.ExecContext(t.Context(), `INSERT INTO log (uuid, time, kind, source, level, data, unit_id)
		SELECT 'kept', '2026-12-26T00:00:00Z', 'change', 'server', 20, '{}', id FROM units`); err != nil {
		t.Fatal(err)
	}
	if code, text := callAPI(t, r.ts, "DELETE", unitPath, key, ""); code != 200 {
		t.Fatalf("the delete: %d %s", code, text)
	}
	var kept int
	if err := db.QueryRowContext(t.Context(), `SELECT count(*) FROM units WHERE uuid = ? AND deleted_at IS NOT NULL`, u.ID).Scan(&kept); err != nil || kept != 1 {
		t.Fatalf("the deleted unit's row: %d %v", kept, err)
	}
	routes(caller{"a deleted unit", owner, nil, 404, "unit_unknown"})
}

// What a PUT refuses: an item the description does not have, a language that
// is none, a label that is empty, too long or holds a control or format
// character, no label and a body too long. A DELETE of an item never there
// is that of a label not set.
func TestUnitLabelRefusals(t *testing.T) {
	t.Parallel()
	r, _, _, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	ok := `{"label":"Kessel"}`
	for _, c := range []struct {
		path, body string
		code       int
		refusal    string
	}{
		{itemLabels(u.ID, "field:none") + "/de", ok, 400, "unknown_item"},
		{itemLabels(u.ID, "mode") + "/de", ok, 400, "unknown_item"},
		{itemLabels(u.ID, "option:mode:Aus") + "/de", ok, 400, "unknown_item"},
		{itemLabels(u.ID, "") + "/rm", ok, 400, "label_language_bad"},
		{itemLabels(u.ID, "") + "/de", `{"label":""}`, 400, "label_bad"},
		{itemLabels(u.ID, "") + "/de", `{"label":"` + strings.Repeat("x", store.MaxLabel+1) + `"}`, 400, "label_bad"},
		{itemLabels(u.ID, "") + "/de", `{"label":"a\u0007b"}`, 400, "label_bad"},
		{itemLabels(u.ID, "") + "/de", `{"label":"a\u202eb"}`, 400, "label_bad"},
		{itemLabels(u.ID, "") + "/de", `{}`, 400, ""},
		{itemLabels(u.ID, "") + "/de", `{"name":"x"}`, 400, ""},
		{itemLabels(u.ID, "") + "/de", `{"label":"` + strings.Repeat(" ", 1<<16) + `"}`, 413, "unit_body_too_large"},
		{itemLabels("none", "") + "/de", ok, 404, "unit_unknown"},
		// not the redirect of the mux to the unit's own label route
		{itemLabels(u.ID, "..") + "/de", ok, 404, ""},
		{itemLabels(u.ID, ".") + "/de", ok, 404, ""},
	} {
		if code, text := callAPI(t, r.ts, "PUT", c.path, owner, c.body); code != c.code || c.refusal != "" && answerCode(text) != c.refusal || len(text) > 600 {
			t.Errorf("PUT %s %.60s: %d %.300s", c.path, c.body, code, text)
		}
	}
	if code, text := callAPI(t, r.ts, "DELETE", itemLabels(u.ID, "field:none")+"/de", owner, ""); code != 200 {
		t.Errorf("DELETE of no item: %d %s", code, text)
	}
	for _, item := range []string{".", ".."} {
		for _, method := range []string{"GET", "DELETE"} {
			path := itemLabels(u.ID, item)
			if method == "DELETE" {
				path += "/de"
			}
			if code, text := callAPI(t, r.ts, method, path, owner, ""); code != 404 {
				t.Errorf("%s %s: %d %s", method, path, code, text)
			}
		}
	}
	if code, text := callAPI(t, r.ts, "GET", itemLabels(u.ID, ""), owner, ""); code != 200 || strings.Contains(text, "Kessel") {
		t.Errorf("the unit's own labels after them: %d %s", code, text)
	}
}

// An option's value is the source's text: whatever it holds, it travels
// base64url in one segment of the path, and the label is that option's. One
// that left the description can still be read and removed, not set.
func TestUnitLabelOfAnOptionWithAnyValue(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	values := []string{"Tag/Nacht", "a/../../../OTHER", "..", "/", "50 % ?#&;", "%2F", "Économie été – 暖房", "x:y", strings.Repeat("ü", units.MaxText/2)}
	describe := func(values []string) {
		t.Helper()
		options := make([]string, len(values))
		for i, v := range values {
			options[i] = `{"value":"` + v + `"}`
		}
		writtenUnit(t, r, "PUT", unitPath, key, `{"kind":"heat_source","lang":"de","fields":[{"key":"mode","type":"enum","options":[`+
			strings.Join(options, ",")+`]}]}`)
	}
	describe(values)
	for i, v := range values {
		path := itemLabels(u.ID, "option:mode:"+v)
		label := "n" + string(rune('a'+i))
		if code, text := callAPI(t, r.ts, "PUT", path+"/de", owner, `{"label":"`+label+`"}`); code != 200 {
			t.Errorf("PUT %q as %s: %d %s", v, path, code, text)
		}
		if code, text := callAPI(t, r.ts, "GET", path, owner, ""); code != 200 || !strings.Contains(text, `"de": "`+label+`"`) {
			t.Errorf("GET %q: %d %s", v, code, text)
		}
	}
	got := unitsOf(t, r, owner, map[string]string{"Accept-Language": "de"})
	for i, o := range got[0].Fields[0].Options {
		if want := "n" + string(rune('a'+i)); o.Value != values[i] || o.Label != want {
			t.Errorf("option %q: %q %q, want %q", values[i], o.Value, o.Label, want)
		}
	}

	describe(values[1:])
	left := itemLabels(u.ID, "option:mode:"+values[0])
	for _, c := range []struct {
		method, path, body string
		code               int
		want               string
	}{
		{"PUT", left + "/de", `{"label":"x"}`, 400, "unknown_item"},
		{"GET", left, "", 200, `"de": "na"`},
		{"DELETE", left + "/de", "", 200, `"ok": true`},
		{"GET", left, "", 200, `"labels": {}`},
	} {
		if code, text := callAPI(t, r.ts, c.method, c.path, owner, c.body); code != c.code || !strings.Contains(text, c.want) {
			t.Errorf("an option that left: %s: %d %s", c.method, code, text)
		}
	}
}

// An option's item has one form on the wire: the plain value, padding, other
// letters and bytes that are no UTF-8 are refused by every method, of a unit
// the caller sees.
func TestUnitLabelItemEncoding(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	for _, item := range []string{"option:mode:Standby", "option:mode:U3RhbmRieQ==", "option:mode:a%2Fb", "option:mode:_w", "option:mode:Yh",
		"option:mode:U3RhbmRieQ%0A", "option:mode"} {
		base := "/api/v1/units/" + u.ID + "/items/" + item + "/labels"
		for _, req := range [][3]string{{"GET", base, ""}, {"PUT", base + "/de", `{"label":"x"}`}, {"DELETE", base + "/de", ""}} {
			if code, text := callAPI(t, r.ts, req[0], req[1], owner, req[2]); code != 400 || answerCode(text) != "unit_item_encoding" {
				t.Errorf("%s %s: %d %s", req[0], item, code, text)
			}
			// the source does not see its unit, however it writes the item
			if code, text := callAPI(t, r.ts, req[0], req[1], key, req[2]); code != 403 && code != 404 {
				t.Errorf("the source: %s %s: %d %s", req[0], item, code, text)
			}
		}
	}
}

// One stored item is read from two wire forms where a field's key holds ":";
// a write takes the form of the option there is alone.
func TestUnitLabelItemOfAnotherField(t *testing.T) {
	t.Parallel()
	r, _, key, u := unitRig(t)
	owner := userToken(t, r.st, "boss", store.RoleOwner)
	writtenUnit(t, r, "PUT", unitPath, key, `{"kind":"heat_source","lang":"de","fields":[{"key":"a","type":"enum","options":[{"value":"b:aa"}]}]}`)
	other := "/api/v1/units/" + u.ID + "/items/" + units.WireOptionItem("a:b", "aa") + "/labels/de"
	if code, text := callAPI(t, r.ts, "PUT", other, owner, `{"label":"x"}`); code != 400 || answerCode(text) != "unknown_item" {
		t.Errorf("the other field's form: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "PUT", itemLabels(u.ID, "option:a:b:aa")+"/de", owner, `{"label":"x"}`); code != 200 {
		t.Errorf("the option's own form: %d %s", code, text)
	}
}

// A segment of dots, however written, is no item: 404 and no redirect.
func TestUnitLabelItemOfDots(t *testing.T) {
	t.Parallel()
	r, _, _, u := unitRig(t)
	for _, dots := range []string{".", "..", "%2e", "%2E", "%2e%2e", "%2E%2e", ".%2e", "%2E."} {
		for _, rest := range []string{"/labels", "/labels/de"} {
			method := "GET"
			if rest != "/labels" {
				method = "DELETE"
			}
			if code := unredirected(t, r, method, "/api/v1/units/"+u.ID+"/items/"+dots+rest, nil); code != 404 {
				t.Errorf("%s %s%s: %d", method, dots, rest, code)
			}
		}
	}
}

// unredirected is the status of a request with the server's key, a redirect
// not followed.
func unredirected(t *testing.T, r *rig, method, path string, headers map[string]string) int {
	t.Helper()
	// Built by hand, not through testkit.Request: a redirect must not be followed.
	req, err := http.NewRequestWithContext(t.Context(), method, r.ts.URL+path, strings.NewReader(`{"label":"x"}`))
	if err != nil {
		t.Fatal(err)
	}
	req.Header.Set("Authorization", "Bearer secret")
	req.Header.Set("Content-Type", "application/json")
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := noRedirect.Do(req)
	if err != nil {
		t.Fatal(err)
	}
	resp.Body.Close()
	return resp.StatusCode
}

// A write another site's page sends is noted before the mux redirects its
// path: the row holds the route of the cleaned path and nothing of an
// option's value. The same paths with a key are redirected and write no row.
func TestUnitLabelPathsNotCleaned(t *testing.T) {
	t.Parallel()
	r, _, _, u := unitRig(t)
	const secret = "U3RhbmRieQ"
	unit := "/api/v1/units/" + u.ID
	item := "/items/option:mode:" + secret
	kept := unit + "/items/option:mode:/labels/de"
	paths := []struct{ sent, want string }{
		{unit + "/././items/option:mode:" + secret + "/labels/de", kept},
		{unit + "///items/option:mode:" + secret + "/labels/de", kept},
		{"//api/v1/units/" + u.ID + item + "/labels/de", kept},
		{unit + item + "/x/../labels/de", kept},
		{unit + item + "/../../labels/de", unit + "/labels/de"},
		{unit + item + "/labels/de/../../../../labels/de", unit + "/labels/de"},
		{unit + item + "/../../../../reload", "/api/v1/reload"},
		{unit + item + "/labels/" + strings.Repeat("z", 3000), unit + "/items/option:mode:/labels/…"},
		{unit + "/labels/" + secret, unit + "/labels/…"},
		{unit + "/./labels/DE", unit + "/labels/DE"},
		{unit + item + "/labels/default", unit + "/items/option:mode:/labels/default"},
	}
	rows := len(auditRows(t, r.ts, "secret", "?limit=1000"))
	for _, p := range paths {
		method := "PUT"
		if p.want == "/api/v1/reload" {
			method = "POST"
		}
		if code := unredirected(t, r, method, p.sent, map[string]string{"Sec-Fetch-Site": "cross-site"}); code != 403 {
			t.Errorf("another site's %.200s: %d", p.sent, code)
		}
		var noted []string
		r.s.refusals.mu.Lock()
		for addr, f := range r.s.refusals.open {
			noted = append(noted, f.path)
			if strings.Contains(f.target+f.sn, secret) {
				t.Errorf("%.200s: target %q %q", p.sent, f.target, f.sn)
			}
			r.s.refusals.takeLocked(addr)
		}
		r.s.refusals.mu.Unlock()
		if len(noted) != 1 || noted[0] != p.want {
			t.Errorf("%.200s noted as %.300q, want %s", p.sent, noted, p.want)
		}
	}
	for _, p := range paths {
		// a path that is clean reaches its route
		if clean := path.Clean(p.sent); clean != p.sent {
			if code := unredirected(t, r, "PUT", p.sent, nil); code != 307 {
				t.Errorf("with a key, %.200s: %d", p.sent, code)
			}
		}
	}
	if got := auditRows(t, r.ts, "secret", "?limit=1000"); len(got) != rows {
		t.Errorf("%d rows, want %d", len(got), rows)
	}
}

// A label written is an audit row without its body, of a refused one with
// the error's code alone, and no command row; a label that changed is a line
// of the unit's log. Its path
// holds no option's value and no text that is no item, however long.
func TestUnitLabelAudit(t *testing.T) {
	t.Parallel()
	r, _, _, u := unitRig(t)
	commands := func() (n int) {
		t.Helper()
		if err := storekit.Raw(t, r.st).QueryRowContext(t.Context(), `SELECT count(*) FROM commands`).Scan(&n); err != nil {
			t.Fatal(err)
		}
		return n
	}
	before, m := commands(), logMarkAs(t, r.ts, "secret")
	rows := len(auditRows(t, r.ts, "secret", "?limit=1000"))
	base := "/api/v1/units/" + u.ID
	writes := []struct {
		method, item, body string
		code               int
		path               string // as the row keeps it, under the unit
	}{
		{"PUT", "field:mode", `{"label":"Geheim"}`, 200, "/items/field:mode/labels/de"},
		{"PUT", "field:none", `{"label":"Geheim"}`, 400, "/items/field:none/labels/de"},
		{"DELETE", "field:mode", "", 200, "/items/field:mode/labels/de"},
		{"PUT", "option:mode:Standby", `{"label":"Geheim"}`, 200, "/items/option:mode:/labels/de"},
		{"PUT", "option:mode:Verborgen", `{"label":"Geheim"}`, 400, "/items/option:mode:/labels/de"},
		{"DELETE", "option:mode:Standby", "", 200, "/items/option:mode:/labels/de"},
		{"DELETE", "Verborgen", "", 200, "/items/…/labels/de"},
		{"DELETE", "option:Verborgen", "", 400, "/items/…/labels/de"},
		{"DELETE", "option:mode:" + strings.Repeat("V", units.MaxText), "", 200, "/items/option:mode:/labels/de"},
		{"PUT", "field:" + strings.Repeat("Verborgen", 20000), `{"label":"Geheim"}`, 400, "/items/…/labels/de"},
		{"DELETE", "option:mode:" + strings.Repeat("Verborgen", 20000), "", 200, "/items/option:mode:/labels/de"},
		{"PUT", "", `{"label":"Geheim"}`, 200, "/labels/de"},
		{"DELETE", "", "", 200, "/labels/de"},
	}
	for _, c := range writes {
		if code, text := callAPI(t, r.ts, c.method, itemLabels(u.ID, c.item)+"/de", "secret", c.body); code != c.code {
			t.Fatalf("%s %.60s: %d %.300s", c.method, c.item, code, text)
		}
	}
	got := auditRows(t, r.ts, "secret", "?limit=1000")
	if len(got) != rows+len(writes) {
		t.Fatalf("%d rows, want %d", len(got), rows+len(writes))
	}
	actions := map[string]int{}
	for i, c := range writes {
		row := got[len(writes)-1-i] // the newest first
		actions[row.Action]++
		detail := string(row.Detail)
		if row.Target != "unit:"+u.ID || detailOf(t, row)["path"] != base+c.path || len(detail) > 600 {
			t.Errorf("row %d %s %s: %.600s", i, row.Action, row.Target, detail)
		}
		long := units.WireOptionItem("mode", strings.Repeat("V", units.MaxText))
		for _, text := range []string{"Geheim", "Standby", "Verborgen", strings.TrimPrefix(units.WireOptionItem("mode", "Standby"), "option:mode:"),
			strings.TrimPrefix(long, "option:mode:")[:40]} {
			if strings.Contains(detail, text) {
				t.Errorf("row %d holds %q: %.600s", i, text, detail)
			}
		}
		if e := detailOf(t, row)["error"]; row.Result == store.ResultFailed && e != "unknown_item" && e != "unit_item_encoding" {
			t.Errorf("a refused row's error: %v", e)
		}
	}
	if actions["unit.label"] != 6 || actions["unit.label_remove"] != 7 {
		t.Errorf("actions: %v", actions)
	}
	if n := commands(); n != before {
		t.Errorf("%d command rows of the labels", n-before)
	}
	// against a line that does come
	if code, text := callAPI(t, r.ts, "PUT", "/api/v1/roles/manager/labels/de", "secret", `{"label":"Leitung"}`); code != http.StatusOK {
		t.Fatalf("a role's label: %d %s", code, text)
	}
	logAfter(t, m, "the role label's line", func(e event) bool { return e.Summary["action"] == "role.label" })
	lines := logLines(t, m, func(e event) bool { s, _ := e.Summary["action"].(string); return strings.HasPrefix(s, "unit.") })
	if len(lines) == 0 {
		t.Error("no line of the unit's labels")
	}
	for _, l := range lines {
		if !slices.Contains([]string{"unit_describe", "unit_label", "unit_label_remove"}, l.Kind) {
			t.Errorf("a unit's change is a line of the kind %q", l.Kind)
		}
	}
}

// A request refused before anyone is known, or as another site's, is
// counted with its path as a row keeps it, also where the mux has set no
// path values.
func TestRecordedPath(t *testing.T) {
	t.Parallel()
	const pattern = "PUT /api/v1/units/{id}/items/{item}/labels/{lang}"
	for path, want := range map[string]string{
		"/api/v1/units/x/items/option%3Amode%3ATag%2FNacht/labels/de":                                                "/api/v1/units/x/items/option:mode:/labels/de",
		"/api/v1/units/x/items/" + units.WireOptionItem("mode", strings.Repeat("ü", units.MaxText/2)) + "/labels/de": "/api/v1/units/x/items/option:mode:/labels/de",
		"/api/v1/units/x/items/action:dhw_once/labels/de":                                                            "/api/v1/units/x/items/action:dhw_once/labels/de",
		"/api/v1/units/x/items/Verborgen/labels/de":                                                                  "/api/v1/units/x/items/…/labels/de",
		"/api/v1/units/x/items/action:dhw_once/labels/Verborgen":                                                     "/api/v1/units/x/items/action:dhw_once/labels/…",
		"/api/v1/units/" + strings.Repeat("x", units.MaxKey+1) + "/items/group:circuit/labels/de": "/api/v1/units/" +
			strings.Repeat("x", units.MaxKey) + "…/items/group:circuit/labels/de",
	} {
		req := httptest.NewRequest("PUT", path, nil)
		if got := recordedPath(req, pattern); got != want {
			t.Errorf("%.80s: %.200s, want %.200s", path, got, want)
		}
		ra := newRefusalAudit(func(refusal) {})
		ra.note(req, pattern, "unit.label", "192.0.2.1", http.StatusForbidden)
		ra.mu.Lock()
		noted := ra.open["192.0.2.1"].path
		ra.mu.Unlock()
		ra.close()
		if noted != want {
			t.Errorf("the refusal of %.80s: %.200s", path, noted)
		}
	}
}
