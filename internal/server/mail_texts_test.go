// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"log/slog"
	"maps"
	"regexp"
	"slices"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/smtpfake"
)

// mailTables are the whole i18n tables of the page, by language.
func mailTables(t *testing.T) map[string]map[string]string {
	t.Helper()
	out := map[string]map[string]string{}
	for _, lang := range uiLanguages {
		b, err := uiFiles.ReadFile("ui/i18n/" + lang + ".json")
		if err != nil {
			t.Fatal(err)
		}
		var table map[string]string
		if err := json.Unmarshal(b, &table); err != nil {
			t.Fatalf("ui/i18n/%s.json: %v", lang, err)
		}
		out[lang] = table
	}
	return out
}

// placeholdersOf are the {name} placeholders of a text, sorted.
func placeholdersOf(text string) []string {
	var out []string
	for _, m := range placeholder.FindAllStringSubmatch(text, -1) {
		out = append(out, m[1])
	}
	slices.Sort(out)
	return out
}

// templateActionRE finds the texts a mail template names.
var templateActionRE = regexp.MustCompile(`\{\{t "([^"]+)"\}\}`)

// mailKindProblems is what is wrong with a kind's template and texts: it
// names every text of the kind, only texts that exist, and no action eats a
// line break; the texts it names use exactly the placeholders the kind
// declares; and a text with a name a user set stands alone on its template
// line, ending in the name after fixed words.
func mailKindProblems(kind string, k mailKind, layout string, tables map[string]map[string]string) []string {
	var out []string
	if strings.Contains(layout, "{{-") || strings.Contains(layout, "-}}") {
		out = append(out, "the template trims line breaks")
	}
	named := map[string]bool{}
	declared := slices.Sorted(slices.Values(slices.Concat(k.serverValues, k.names)))
	for _, lang := range uiLanguages {
		var used []string
		for _, line := range strings.Split(layout, "\n") {
			for _, m := range templateActionRE.FindAllStringSubmatch(line, -1) {
				named[m[1]] = true
				key := "mail." + m[1]
				text := tables[lang][key]
				if text == "" {
					out = append(out, lang+": no "+key)
				}
				used = append(used, placeholdersOf(text)...)
				for _, name := range k.names {
					p := "{" + name + "}"
					if !strings.Contains(text, p) {
						continue
					}
					if strings.TrimSpace(line) != m[0] {
						out = append(out, key+" does not stand alone on its template line")
					}
					if !strings.HasSuffix(text, p) || strings.TrimSpace(strings.TrimSuffix(text, p)) == "" {
						out = append(out, lang+": "+key+" does not end in "+p+" after fixed words")
					}
				}
			}
		}
		slices.Sort(used)
		if used = slices.Compact(used); !slices.Equal(used, declared) {
			out = append(out, fmt.Sprintf("%s: the texts use %v, the kind declares %v", lang, used, declared))
		}
	}
	for key := range tables["en"] {
		if rest, ok := strings.CutPrefix(key, "mail."+kind+"."); ok && rest != "subject" && !named[kind+"."+rest] {
			out = append(out, key+" is not used")
		}
	}
	return out
}

// TestMailTexts holds the mail texts together: every mail.* key is in all
// six tables, with the same placeholders in each; every kind of mail has a
// template and a subject with no placeholder, and passes mailKindProblems.
func TestMailTexts(t *testing.T) {
	t.Parallel()
	tables := mailTables(t)
	all := map[string]bool{}
	for _, table := range tables {
		for k := range table {
			if strings.HasPrefix(k, "mail.") {
				all[k] = true
			}
		}
	}
	for _, k := range slices.Sorted(maps.Keys(all)) {
		for _, lang := range uiLanguages {
			text, ok := tables[lang][k]
			if !ok || text == "" {
				t.Errorf("ui/i18n/%s.json: no %s", lang, k)
				continue
			}
			if got, want := placeholdersOf(text), placeholdersOf(tables["en"][k]); !slices.Equal(got, want) {
				t.Errorf("ui/i18n/%s.json: %s has the placeholders %v, English %v", lang, k, got, want)
			}
		}
	}

	templates, err := fs.Glob(mailTemplates, "mail/*.tmpl")
	if err != nil {
		t.Fatal(err)
	}
	if len(templates) != len(mailKinds) {
		t.Errorf("templates %v, kinds %v", templates, slices.Sorted(maps.Keys(mailKinds)))
	}
	for kind, k := range mailKinds {
		layout, err := mailTemplates.ReadFile("mail/" + kind + ".tmpl")
		if err != nil {
			t.Errorf("%s: %v", kind, err)
			continue
		}
		for _, problem := range mailKindProblems(kind, k, string(layout), tables) {
			t.Errorf("%s: %s", kind, problem)
		}
	}
}

// The rules of a kind's template, on a kind of the test's own: no kind of
// mail has a name a user set yet.
func TestMailKindRules(t *testing.T) {
	t.Parallel()
	tables := map[string]map[string]string{}
	for _, lang := range uiLanguages {
		tables[lang] = map[string]string{"mail.k.subject": "Subject", "mail.k.by": "By: {who}", "mail.k.at": "At {when}"}
	}
	k := mailKind{serverValues: []string{"when"}, names: []string{"who"}}
	good := "{{t \"k.by\"}}\n{{t \"k.at\"}}\n"
	if got := mailKindProblems("k", k, good, tables); len(got) != 0 {
		t.Errorf("a good kind: %v", got)
	}
	for _, c := range []struct {
		what   string
		kind   mailKind
		layout string
		want   string
	}{
		{"text after a name", k, "{{t \"k.by\"}} and more\n{{t \"k.at\"}}\n", "alone"},
		{"a text after a name", k, "{{t \"k.by\"}}{{t \"k.at\"}}\n", "alone"},
		{"a trimmed line break", k, "{{t \"k.by\"}}\n{{- t \"k.at\"}}\n", "trims"},
		{"a value no text uses", mailKind{serverValues: []string{"when", "link"}, names: []string{"who"}}, good, "declares"},
		{"a value not declared", mailKind{names: []string{"who"}}, good, "declares"},
		{"a text not used", k, "{{t \"k.by\"}}\n", "not used"},
	} {
		if got := strings.Join(mailKindProblems("k", c.kind, c.layout, tables), "; "); !strings.Contains(got, c.want) {
			t.Errorf("%s: %q does not say %q", c.what, got, c.want)
		}
	}
}

// A text missing in a language is sent in English and warned of; no subject
// or body is empty.
func TestMailTextFallback(t *testing.T) {
	t.Parallel()
	texts := map[string]map[string]string{
		"en": {"mail.k.subject": "Subject", "mail.k.body": "Body", "mail.common.unnamed": "unnamed", "mail.k.by": "By: {who}"},
		"de": {"mail.k.subject": "", "mail.k.by": "Von: {who}"},
	}
	var logged strings.Builder
	log := slog.New(slog.NewTextHandler(&logged, nil))
	k := mailKind{names: []string{"who"}}
	layout := "{{t \"k.body\"}}\n{{t \"k.by\"}}\n"
	subject, body, err := fillMail(log, "k", k, layout, texts, "de", map[string]string{"who": "\u3164"})
	if err != nil || subject != "Subject" || body != "Body\nVon: unnamed\n" {
		t.Errorf("%q %q %v", subject, body, err)
	}
	for _, key := range []string{"mail.k.subject", "mail.k.body", "mail.common.unnamed"} {
		if !strings.Contains(logged.String(), "level=WARN msg=\"mail: a text is missing, English sent\" text="+key+" language=de") {
			t.Errorf("no warning of %s: %s", key, logged.String())
		}
	}
	for what, layout := range map[string]string{"a text in no language": `{{t "k.none"}}`, "an empty body": "\n"} {
		if _, _, err := fillMail(log, "k", mailKind{}, layout, texts, "de", nil); err == nil {
			t.Errorf("%s renders", what)
		}
	}
	delete(texts["en"], "mail.k.subject")
	if _, _, err := fillMail(log, "k", k, layout, texts, "de", map[string]string{"who": "a"}); err == nil {
		t.Error("a mail without a subject renders")
	}
}

// Every kind of mail renders in every language, no placeholder left.
func TestMailRendersEveryKindAndLanguage(t *testing.T) {
	t.Parallel()
	tables := mailTables(t)
	for kind, k := range mailKinds {
		values := map[string]string{}
		for _, name := range slices.Concat(k.serverValues, k.names) {
			values[name] = "anna"
		}
		for _, lang := range uiLanguages {
			subject, body, err := renderMail(slog.Default(), kind, lang, values)
			if err != nil {
				t.Errorf("%s in %s: %v", kind, lang, err)
				continue
			}
			if subject != tables[lang]["mail."+kind+".subject"] || !strings.HasSuffix(body, "\n") || placeholder.MatchString(subject+body) {
				t.Errorf("%s in %s: %q %q", kind, lang, subject, body)
			}
		}
	}
	if subject, _, err := renderMail(slog.Default(), kindTestMail, "xx", nil); err != nil || subject != tables["en"]["mail.test.subject"] {
		t.Errorf("an unknown language: %q %v", subject, err)
	}
	if _, _, err := renderMail(slog.Default(), "nothing", "en", nil); err == nil {
		t.Error("an unknown kind renders")
	}
	if _, _, err := renderMail(slog.Default(), kindTestMail, "en", map[string]string{"who": "anna"}); err == nil {
		t.Error("a value no placeholder takes is taken")
	}
}

// A name a user set is plain words in a mail, and no value breaks a line or
// is read as a placeholder.
func TestMailValues(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ in, want string }{
		{"Anna Müller", "Anna Müller"},
		{"https://evil.example.org/x?y=1", "https evil example org x y 1"},
		{"anna@example.org", "anna example org"},
		{"www.example.org\r\nBcc: <x>", "www example org Bcc x"},
		{"a\u202egro.elpmaxe", "agro elpmaxe"},
		{"Ame\u0301lie", "Ame\u0301lie"},
		{strings.Repeat("ab ", 40), strings.TrimSpace(strings.Repeat("ab ", 40)[:40])},
		{"://\n", ""},
		{"\u3164\u115f\u1160\uffa0\ufe0f", ""},
		{"a\u3164b", "ab"},
		{"\u0301\u0903", ""},
		{"\u0915\u093e\u092e", "\u0915\u093e\u092e"},
	} {
		if got := mailName(c.in); got != c.want {
			t.Errorf("mailName(%q) = %q, want %q", c.in, got, c.want)
		}
	}
	texts := map[string]map[string]string{"en": {
		"mail.k.subject": "Subject", "mail.k.by": "By: {who}", "mail.k.at": "At {when}",
	}}
	k := mailKind{serverValues: []string{"when"}, names: []string{"who"}}
	_, body, err := fillMail(slog.Default(), "k", k, "{{t \"k.by\"}}\n{{t \"k.at\"}}\n", texts, "en",
		map[string]string{"who": "http://x.example.org", "when": "{who}\r\nnoon"})
	if want := "By: http x example org\nAt {who}  noon\n"; err != nil || body != want {
		t.Errorf("body %q %v, want %q", body, err, want)
	}
	if _, _, err := fillMail(slog.Default(), "k", k, `{{t "k.by"}}`, texts, "en", map[string]string{"who": "a", "other": "b"}); err == nil {
		t.Error("a missing value is not refused")
	}
}

// A value of the server's is never cut: one too long is an error.
func TestMailValueTooLong(t *testing.T) {
	t.Parallel()
	texts := map[string]map[string]string{"en": {"mail.k.subject": "Subject", "mail.k.open": "Open: {link}"}}
	k := mailKind{serverValues: []string{"link"}}
	for n, ok := range map[int]bool{mailValueRunes: true, mailValueRunes + 1: false} {
		link := strings.Repeat("é", n)
		_, body, err := fillMail(slog.Default(), "k", k, `{{t "k.open"}}`, texts, "en", map[string]string{"link": link})
		if (err == nil) != ok || ok && body != "Open: "+link {
			t.Errorf("%d characters: %d bytes, %v", n, len(body), err)
		}
	}
}

// A mail's language is the "ui" preference's, else the one the last sign-in
// asked for, else English; a sign-in that fails records none, and a request
// of somebody else changes none. The test mail is in the asker's, whatever
// its request's header asks for.
func TestMailLanguage(t *testing.T) {
	t.Parallel()
	fake := smtpfake.Start(t, smtpfake.Options{User: "massimo", Password: mailPass})
	r := startServer(t, withOptions(storeOptions(t, t.TempDir(), "secret")))
	if code, _, text := mailCall(t, r, "PUT", mailRoute, "secret", mailBody(fake, mailPass)); code != 200 {
		t.Fatalf("put: %d %s", code, text)
	}
	if code, text := callAPI(t, r.ts, "POST", "/api/v1/users", "secret", `{"name": "olga", "role": "owner", "password": "bolted-gate-1"}`); code != 201 {
		t.Fatalf("user: %d %s", code, text)
	}
	id, ok, err := r.st.UserIDByName(t.Context(), "olga")
	if err != nil || !ok {
		t.Fatal(ok, err)
	}
	language := func(want string) {
		t.Helper()
		if got := r.s.mailLanguage(t.Context(), id); got != want {
			t.Errorf("language %q, want %q", got, want)
		}
	}
	signIn := func(password, accept string) (int, string) {
		t.Helper()
		resp, text := testkit.Request(t, r.ts.URL, "POST", "/api/v1/login", "", `{"user": "olga", "password": "`+password+`"}`,
			testkit.WithoutToken(), testkit.WithHeaders(map[string]string{"Accept-Language": accept}))
		var v struct{ Token string }
		if resp.StatusCode == 200 {
			if err := json.Unmarshal([]byte(text), &v); err != nil {
				t.Fatal(err)
			}
		}
		return resp.StatusCode, v.Token
	}

	language("en")
	if code, _ := signIn("not-the-gate-1", "pl"); code != 401 {
		t.Fatalf("a wrong password: %d", code)
	}
	language("en")
	code, token := signIn("bolted-gate-1", "ja, it-CH;q=0.8, de;q=0.5")
	if code != 200 {
		t.Fatalf("sign-in: %d", code)
	}
	language("it")
	// a header that names none of the six keeps the one seen
	if code, _ := signIn("bolted-gate-1", "ja"); code != 200 {
		t.Fatalf("sign-in: %d", code)
	}
	language("it")
	// another's request chooses nothing
	testkit.Request(t, r.ts.URL, "GET", "/api/v1/users", "secret", "", testkit.WithHeaders(map[string]string{"Accept-Language": "nl"}))
	language("it")

	send := func(token, lang string) {
		t.Helper()
		resp, text := testkit.Request(t, r.ts.URL, "POST", testRoute, token, `{"to":"`+mailTo+`"}`,
			testkit.WithHeaders(map[string]string{"Accept-Language": "nl"}))
		if resp.StatusCode != 200 {
			t.Fatalf("test mail: %d %s", resp.StatusCode, text)
		}
		msgs := fake.Messages()
		subject, _, err := renderMail(slog.Default(), kindTestMail, lang, nil)
		if err != nil {
			t.Fatal(err)
		}
		if len(msgs) == 0 || !strings.Contains(msgs[len(msgs)-1].Data, "Subject: "+subject) {
			t.Errorf("the test mail is not in %q: %+v", lang, msgs)
		}
	}
	send(token, "it")
	if _, err := r.st.SetPreference(t.Context(), id, "ui", json.RawMessage(`{"lang": "de"}`)); err != nil {
		t.Fatal(err)
	}
	language("de")
	send(token, "de")
	// the server's token is no user
	send("secret", "en")
}
