// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package units

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"regexp"
	"strings"
	"testing"
)

var languages = []string{"de", "en", "fr", "it", "nl", "pl"}

// desc is a description of the given fields and actions.
func desc(fields, actions string) string {
	return `{"kind":"heat_source","lang":"de","fields":[` + fields + `],"actions":[` + actions + `]}`
}

// many are n items, each the format with its number.
func many(n int, format string) string {
	items := make([]string, n)
	for i := range items {
		items[i] = fmt.Sprintf(format, i)
	}
	return strings.Join(items, ",")
}

// Each type, its values allowed and refused.
func TestTypes(t *testing.T) {
	t.Parallel()
	d, err := Parse([]byte(desc(`{"key":"mode","type":"enum","options":[{"value":"Standby"}]},
		{"key":"temp","type":"number","unit":"°C","min":10,"max":20,"step":0.5},
		{"key":"fault","type":"bool"},{"key":"text","type":"text"},{"key":"until","type":"date"}`, "")), languages)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range []struct {
		field string
		value any
		ok    bool
	}{
		{"mode", "Standby", true},
		{"mode", "standby", false},
		{"mode", 1.0, false},
		{"temp", 80.0, true}, // bounds are what may be set, not what is reported
		{"temp", "20", false},
		{"fault", false, true},
		{"fault", "false", false},
		{"text", strings.Repeat("a", MaxText), true},
		{"text", strings.Repeat("a", MaxText+1), false},
		{"until", "2026-12-24", true},
		{"until", "2026-13-01", false},
		{"until", "24.12.2026", false},
		{"text", nil, false},
		{"other", true, false},
	} {
		err := d.CheckValues(map[string]any{c.field: c.value})
		if (err == nil) != c.ok || err != nil && !errors.Is(err, ErrInvalid) {
			t.Errorf("%s = %v: %v, ok %v", c.field, c.value, err, c.ok)
		}
	}
}

// Every bound holds at its limit and refuses one beyond it.
func TestBounds(t *testing.T) {
	t.Parallel()
	field := `{"key":"f%d","type":"bool"}`
	enum := func(n int) string {
		return `{"key":"m","type":"enum","options":[` + many(n, `{"value":"v%d"}`) + `]}`
	}
	action := func(n int) string {
		return `{"key":"a","params":[` + many(n, `{"key":"p%d","type":"bool"}`) + `]}`
	}
	key := func(n int) string { return `{"key":"` + strings.Repeat("k", n) + `","type":"bool"}` }
	option := func(n int) string {
		return `{"key":"m","type":"enum","options":[{"value":"` + strings.Repeat("v", n) + `"}]}`
	}
	measure := func(n int) string {
		return `{"key":"t","type":"number","unit":"` + strings.Repeat("u", n) + `"}`
	}
	choice := func(n int) string {
		return `{"key":"a","params":[{"key":"p","type":"enum","options":[` + many(n, `{"value":"v%d"}`) + `]}]}`
	}
	label := func(n int) string {
		return `{"key":"f","type":"bool","labels":{"de":"` + strings.Repeat("l", n) + `"}}`
	}
	sized := func(n int) string {
		return `{"kind":"heat_source","lang":"de"` + strings.Repeat(" ", n-len(`{"kind":"heat_source","lang":"de"}`)) + `}`
	}
	for name, c := range map[string]struct {
		at, over string
	}{
		"fields":  {desc(many(MaxFields, field), ""), desc(many(MaxFields+1, field), "")},
		"options": {desc(enum(MaxOptions), ""), desc(enum(MaxOptions+1), "")},
		"actions": {desc("", many(MaxActions, `{"key":"a%d"}`)), desc("", many(MaxActions+1, `{"key":"a%d"}`))},
		"params":  {desc("", action(MaxParams)), desc("", action(MaxParams+1))},
		"key":     {desc(key(MaxKey), ""), desc(key(MaxKey+1), "")},
		"label":   {desc(label(MaxText), ""), desc(label(MaxText+1), "")},
		"value":   {desc(option(MaxText), ""), desc(option(MaxText+1), "")},
		"measure": {desc(measure(MaxText), ""), desc(measure(MaxText+1), "")},
		"choices": {desc("", choice(MaxOptions)), desc("", choice(MaxOptions+1))},
		"lang":    {`{"kind":"k","lang":"` + strings.Repeat("a", 35) + `"}`, `{"kind":"k","lang":"` + strings.Repeat("a", 36) + `"}`},
		"size":    {sized(MaxDescription), sized(MaxDescription + 1)},
	} {
		if _, err := Parse([]byte(c.at), languages); err != nil {
			t.Errorf("%s at the limit: %v", name, err)
		}
		if _, err := Parse([]byte(c.over), languages); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s over the limit: %v", name, err)
		}
	}
	for key, ok := range map[string]bool{"a_b.c:d-9": true, "": false, "A": false, "a b": false, "a/b": false, "ä": false} {
		if ValidKey(key) != ok {
			t.Errorf("key %q: %v", key, !ok)
		}
	}
}

// What makes no description.
func TestRefused(t *testing.T) {
	t.Parallel()
	for name, d := range map[string]string{
		"no JSON":           `{`,
		"no kind":           `{"lang":"de"}`,
		"no lang":           `{"kind":"heat_source"}`,
		"a duplicate role":  desc(`{"key":"a","type":"bool","role":"fault"},{"key":"b","type":"bool","role":"fault"}`, ""),
		"an unknown role":   desc(`{"key":"a","type":"bool","role":"boiler"}`, ""),
		"an unknown type":   desc(`{"key":"a","type":"time"}`, ""),
		"a key twice":       desc(`{"key":"a","type":"bool"},{"key":"a","type":"bool"}`, ""),
		"an action twice":   desc("", `{"key":"a"},{"key":"a"}`),
		"a parameter twice": desc("", `{"key":"a","params":[{"key":"p","type":"bool"},{"key":"p","type":"bool"}]}`),
		"an unknown group":  desc(`{"key":"a","type":"bool","group":"circuit"}`, ""),
		"no options":        desc(`{"key":"a","type":"enum"}`, ""),
		"an option twice":   desc(`{"key":"a","type":"enum","options":[{"value":"x"},{"value":"x"}]}`, ""),
		"options of a bool": desc(`{"key":"a","type":"bool","options":[{"value":"x"}]}`, ""),
		"a bool's bounds":   desc(`{"key":"a","type":"bool","min":1}`, ""),
		"min above max":     desc(`{"key":"a","type":"number","min":2,"max":1}`, ""),
		"a step of nothing": desc(`{"key":"a","type":"number","step":0}`, ""),
		"a group's key":     `{"kind":"heat_source","lang":"de","groups":[{"key":"A"}]}`,
		"an action's key":   desc("", `{"key":"A"}`),
		"a parameter's key": desc("", `{"key":"a","params":[{"key":"A","type":"bool"}]}`),
		"a control in lang": `{"kind":"heat_source","lang":"de\n"}`,
		"a space in lang":   `{"kind":"heat_source","lang":"de CH"}`,
		"an underscore":     `{"kind":"heat_source","lang":"de_CH"}`,
	} {
		if _, err := Parse([]byte(d), languages); !errors.Is(err, ErrInvalid) {
			t.Errorf("%s: %v", name, err)
		}
	}
}

// A label in a language that is not one of the UI's is dropped wherever it
// stands, and the description's own language is kept (H6).
func TestUnknownLanguagesDropped(t *testing.T) {
	t.Parallel()
	l := `"labels":{"de":"ja","rm":"gie"}`
	d, err := Parse([]byte(`{"kind":"heat_source","lang":"rm",`+l+`,
		"groups":[{"key":"g",`+l+`}],
		"fields":[{"key":"m","type":"enum","group":"g",`+l+`,"options":[{"value":"x",`+l+`}]}],
		"actions":[{"key":"a",`+l+`,"params":[{"key":"p","type":"enum",`+l+`,"options":[{"value":"x",`+l+`}]}]}]}`), languages)
	if err != nil {
		t.Fatal(err)
	}
	b, err := json.Marshal(d)
	if err != nil {
		t.Fatal(err)
	}
	if d.Lang != "rm" || strings.Contains(string(b), "gie") || strings.Count(string(b), `"de":"ja"`) != 7 {
		t.Errorf("%s", b)
	}
}

// The plan's example description validates (AP HeatSource v1.3, "Design").
func TestExampleDescription(t *testing.T) {
	t.Parallel()
	d, err := Parse([]byte(`{"kind": "heat_source", "lang": "de", "labels": {"de": "Pelletsheizung"},
 "groups": [{"key": "circuit", "labels": {"de": "Heizkreis"}}],
 "fields": [
   {"key": "mode", "role": "mode", "group": "circuit", "type": "enum", "writable": true,
    "labels": {"de": "Betriebswahl"},
    "options": [{"value": "Standby", "labels": {"de": "Standby"}}, {"value": "Heizbetrieb"}]},
   {"key": "activity", "role": "activity", "group": "circuit", "type": "enum", "options": [{"value": "Standby"}]},
   {"key": "fault", "role": "fault", "type": "bool"},
   {"key": "holiday_until", "group": "circuit", "type": "date", "writable": true}],
 "actions": [
   {"key": "dhw_once", "labels": {"de": "Warmwasser einmal laden"}, "confirm": true,
    "params": [{"key": "temperature", "type": "number", "unit": "°C", "min": 10, "max": 75, "step": 0.5}]},
   {"key": "timed_target", "params": [
     {"key": "temperature", "type": "number", "unit": "°C", "min": 10, "max": 30, "step": 0.5},
     {"key": "minutes", "type": "number", "min": 0, "max": 400, "step": 5}]}]}`), languages)
	if err != nil || len(d.Fields) != 4 || len(d.Actions) != 2 || len(d.Actions[1].Params) != 2 || !d.Fields[0].Writable {
		t.Fatalf("%+v %v", d, err)
	}
}

// A refusal repeats at most MaxEcho bytes of what it refuses, the cut marked
// and no character split.
func TestRefusalCutsWhatItRepeats(t *testing.T) {
	t.Parallel()
	long := strings.Repeat("x", 4000)
	for name, d := range map[string]string{
		"kind":     `{"kind":"` + long + `","lang":"de"}`,
		"key":      desc(`{"key":"`+long+`","type":"bool"}`, ""),
		"role":     desc(`{"key":"a","type":"bool","role":"`+long+`"}`, ""),
		"type":     desc(`{"key":"a","type":"`+long+`"}`, ""),
		"group":    desc(`{"key":"a","type":"bool","group":"`+long+`"}`, ""),
		"a number": `{"kind":` + strings.Repeat("1", 4000) + `}`,
	} {
		_, err := Parse([]byte(d), languages)
		if !errors.Is(err, ErrInvalid) || len(err.Error()) > 400 {
			t.Errorf("%s: %.500v", name, err)
		}
	}
	if err := (Description{}).CheckValues(map[string]any{long: true}); err == nil || len(err.Error()) > 200 || !strings.Contains(err.Error(), "…") {
		t.Errorf("a value's field: %.500v", err)
	}
	if got := Cut("aé", 2); got != "a…" {
		t.Errorf("cut %q", got)
	}
}

// "." and ".." are no keys; a label, a unit of measure and an option's
// value hold no control or bidi-control character.
func TestRefusedKeysAndCharacters(t *testing.T) {
	t.Parallel()
	for _, key := range []string{".", ".."} {
		if ValidKey(key) {
			t.Errorf("%q is a key", key)
		}
	}
	if !ValidKey("a.b") || !ValidKey("...") {
		t.Error("a dot within a key is refused")
	}
	for _, c := range []string{"\u0007", "\u009b", "\u202e", "\u2066", "\u200b"} {
		for _, d := range []string{
			`{"kind":"a","lang":"de","labels":{"de":"x` + c + `"}}`,
			`{"kind":"a","lang":"de","fields":[{"key":"f","type":"text","unit":"x` + c + `"}]}`,
			`{"kind":"a","lang":"de","fields":[{"key":"f","type":"enum","options":[{"value":"x` + c + `"}]}]}`,
		} {
			if _, err := Parse([]byte(d), []string{"de"}); !errors.Is(err, ErrInvalid) {
				t.Errorf("%s: %v", d, err)
			}
		}
	}
	if _, err := Parse([]byte(`{"kind":"a","lang":"de","labels":{"de":"\ud83d\udc69\u200d\ud83d\udcbb"}}`), []string{"de"}); err != nil {
		t.Errorf("a joined emoji: %v", err)
	}
}

// Every item of a unit is a path segment that nothing can decode or resolve:
// the keys of groups, fields and actions hold no more than ValidKey allows,
// and an option's value, any text, travels base64url.
func TestItemsOnTheWire(t *testing.T) {
	t.Parallel()
	safe := regexp.MustCompile(`^[A-Za-z0-9._~:-]+$`)
	hostile := []string{"Tag/Nacht", "a/../../../OTHER", "..", ".", "%2F", "%", "?", "#", "a b", "x:y", "Économie – 暖房", "\x00", "\\", ";"}
	for _, value := range hostile {
		for _, field := range []string{"mode", "a:b", "..a"} {
			wire := WireOptionItem(field, value)
			item, ok := ItemOfWire(wire)
			if !safe.MatchString(wire) || url.PathEscape(wire) != wire || !ok || item != OptionItem(field, value) {
				t.Errorf("%q of %s: %q, back %q %v", value, field, wire, item, ok)
			}
		}
		if value == ".." || value == "." {
			continue // no keys either: TestRefusedKeysAndCharacters
		}
		key, err := json.Marshal(value)
		if err != nil {
			t.Fatal(err)
		}
		for _, d := range []string{
			`{"kind":"a","lang":"de","groups":[{"key":` + string(key) + `}]}`,
			desc(`{"key":`+string(key)+`,"type":"bool"}`, ""),
			desc("", `{"key":`+string(key)+`}`),
		} {
			// "x:y" is a key, and as safe as one
			if _, err := Parse([]byte(d), languages); (err == nil) != (value == "x:y") {
				t.Errorf("%s: %v", d, err)
			}
		}
	}
	// what a key may hold, all of it, is safe after each prefix
	for _, key := range []string{"abcdefghijklmnopqrstuvwxyz0123456789_.:-", "...", "a..b"} {
		for _, prefix := range []string{ItemGroup, ItemField, ItemAction} {
			if item, ok := ItemOfWire(prefix + key); !ValidKey(key) || !safe.MatchString(prefix+key) || !ok || item != prefix+key {
				t.Errorf("%q: %q %v", prefix+key, item, ok)
			}
		}
	}
	for _, wire := range []string{"option:mode", "option:mode:Tag/Nacht", "option:mode:YQ==", "option:mode:Yh", "option:mode:YQ\n", "option:mode:_w", "option:mode:x:%"} {
		if item, ok := ItemOfWire(wire); ok {
			t.Errorf("%q: taken as %q", wire, item)
		}
	}
}

// Of the wire forms one stored item is read from, that of an option there is.
func TestHasWireOption(t *testing.T) {
	t.Parallel()
	d := Description{Fields: []Field{{Value: Value{Key: "a", Options: []Option{{Value: "b:aa"}}}}}}
	if !d.HasWireOption(WireOptionItem("a", "b:aa")) || d.HasWireOption(WireOptionItem("a:b", "aa")) {
		t.Error("the field the form splits to is not asked")
	}
}
