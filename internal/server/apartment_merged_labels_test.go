// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/view"
)

// The stream of all Cubes, which the page follows in place of a Cube's own,
// gives a device as that stream does: named by its label in the language
// lang= asks for, in the burst and in a later event, with its uid and its
// room's; another stream of the same ring keeps the Cube's name.
func TestAllStreamNamesAsACubesStreamDoes(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	const rf = "0a0202"
	if code, text := askInLang(t, r, "PUT", confirmBase+"/devices/"+rf+"/labels/de", "", "", `{"label": "Fensterheizung"}`); code != 200 {
		t.Fatalf("label: %d %s", code, text)
	}
	de := openAll(t, r.ts, "?lang=de", "")
	plain := openAll(t, r.ts, "", "")
	one := openStreamAt(t, r.ts, "?lang=de", "", nil)
	of := func(e testkit.Event) bool { return e.Kind == "state" && strings.Contains(e.Data, `"device":"`+rf+`"`) }
	type told struct{ Name, UID, RoomUID string }
	next := func(w *testkit.Watch[testkit.Event], from testkit.Cursor) (told, testkit.Cursor) {
		t.Helper()
		e, after := w.Await(t, from, "the state event of "+rf, of)
		var ev struct {
			State struct {
				Name    string `json:"name"`
				UID     string `json:"uid"`
				RoomUID string `json:"room_uid"`
			} `json:"state"`
		}
		if err := json.Unmarshal([]byte(e.Data), &ev); err != nil {
			t.Fatal(err)
		}
		return told{ev.State.Name, ev.State.UID, ev.State.RoomUID}, after
	}
	want, c1 := next(one, 0)
	gotDe, cd := next(de, 0)
	gotPlain, cp := next(plain, 0)
	if gotDe != want || want.Name != "Fensterheizung" || want.UID == "" {
		t.Errorf("the burst: %+v, a Cube's stream %+v", gotDe, want)
	}
	if gotPlain.Name != "Heizung Wohnen Fenster" {
		t.Errorf("the burst without lang: %+v", gotPlain)
	}
	var dev view.Device
	for _, d := range r.s.devicesOf(r.rt, view.KindAll) {
		if d.RFAddress == rf {
			dev = d
		}
	}
	r.rt.send(event{Kind: "state", Device: rf, State: dev, Time: time.Now()})
	want, _ = next(one, c1)
	if got, _ := next(de, cd); got != want {
		t.Errorf("a later event: %+v, a Cube's stream %+v", got, want)
	}
	if got, _ := next(plain, cp); got.Name != "Heizung Wohnen Fenster" {
		t.Errorf("a later event without lang: %+v", got)
	}
}

// The stream of all Cubes reads the caller's language and the labels again
// at its keep-alive, as a Cube's stream does: written here past the API, as
// another process writes them.
func TestAllStreamReadsLanguageAndLabelsAgain(t *testing.T) {
	t.Parallel()
	r := startServer(t, rooms(), stored())
	ctx := t.Context()
	const rf = "0a0202"
	u, err := r.st.AddUser(ctx, store.User{Name: "olga", Role: store.RoleOwner}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	_, token, err := r.st.AddToken(ctx, u.ID, store.TokenAPI, "test", time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	var d store.Device
	testkit.Eventually(t, "the device's life", func() bool {
		var ok bool
		d, ok, err = r.st.DeviceByRF(ctx, r.rt.storeID.Load(), rf)
		return err == nil && ok
	})
	var dev view.Device
	for _, x := range r.s.devicesOf(r.rt, view.KindAll) {
		if x.RFAddress == rf {
			dev = x
		}
	}
	all := openAll(t, r.ts, "", token)
	one := openStreamAt(t, r.ts, "", token, nil)
	named := func(w *testkit.Watch[testkit.Event], name string) {
		t.Helper()
		from := w.Mark()
		r.rt.send(event{Kind: "state", Device: rf, State: dev, Time: time.Now()})
		e, _ := w.Await(t, from, "the state event of "+rf, func(e testkit.Event) bool {
			return e.Kind == "state" && strings.Contains(e.Data, `"device":"`+rf+`"`)
		})
		if !strings.Contains(e.Data, `"name":"`+name+`"`) {
			t.Errorf("want %q: %s", name, e.Data)
		}
	}
	named(all, "Heizung Wohnen Fenster")
	named(one, "Heizung Wohnen Fenster")
	if _, _, err := r.st.SetLabel(ctx, store.LabelDevice, d.ID, "de", "Fensterheizung", 0); err != nil {
		t.Fatal(err)
	}
	if _, err := r.st.SetPreference(ctx, u.ID, "ui", json.RawMessage(`{"lang":"de"}`)); err != nil {
		t.Fatal(err)
	}
	r.keepAlive("after the writes", []eventStream{all, one}, nil)
	named(all, "Fensterheizung")
	named(one, "Fensterheizung")
}
