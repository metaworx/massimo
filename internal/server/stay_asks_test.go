// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/store"
)

// stayAskRig is a maker rig with the password's asks on and two callers
// that give stays: keeper, an unscoped holder of apartments, for kid, and
// mia, the scoped maker whose stay in casa runs from an hour ago to ten
// hours ahead, for dave.
type stayAskRig struct {
	makerRig
	actors []stayActor
}

type stayActor struct {
	name, token string
	who         store.User
	target      store.User
}

func startStayAsks(t *testing.T) stayAskRig {
	t.Helper()
	m := startMaker(t)
	if _, err := m.s.opts.Store.AddRole(t.Context(), store.Role{Key: "keep", Capabilities: []string{"read", "apartments"}}, 0); err != nil {
		t.Fatal(err)
	}
	keeper := m.user(t, "keeper", "keep", 0)
	kid := m.user(t, "kid", store.RoleGuest, 0)
	m.s.opts.asksOff = false
	return stayAskRig{m, []stayActor{
		{"unscoped", m.key(t, keeper), keeper, kid},
		{"scoped maker", m.miaKey, m.mia, m.dave},
	}}
}

// stays is the path of the stay routes, id being a stay's or "".
func stayPath(user, id string) string {
	p := "/api/v1/apartments/casa/users/" + user + "/stays"
	if id != "" {
		p += "/" + id
	}
	return p
}

// call sends the request as the actor, with a proof of its password where
// proved, and answers the status and the refusal's code.
func (g stayAskRig) call(t *testing.T, a stayActor, method, path, body string, proved bool) (int, string) {
	t.Helper()
	proof := ""
	if proved {
		proof = proofFor(t, g.s, a.who.ID)
	}
	return askedWith(t, g.ts, method, path, a.token, body, proof)
}

// seed puts the actor's target in casa from h1 to h2 hours from now, "" as
// a nil start, and returns the row.
func (g stayAskRig) seed(t *testing.T, a stayActor, from *float64, to float64) store.Stay {
	t.Helper()
	st := g.s.opts.Store
	rows, err := st.StaysOf(t.Context(), a.target.UUID)
	if err != nil {
		t.Fatal(err)
	}
	for _, r := range rows {
		if _, _, err := st.EndStay(t.Context(), "casa", a.target.UUID, r.ID, true, 0); err != nil {
			t.Fatal(err)
		}
	}
	starts := ""
	if from != nil {
		starts = g.local(*from)
	}
	s, err := st.AddStay(t.Context(), "casa", a.target.UUID, starts, g.local(to), 0)
	if err != nil {
		t.Fatal(err)
	}
	return s
}

// The stay routes ask for the password as giving access does elsewhere
// (AP Apartments v1.4, D58-A): a stay given always, a change only where the
// stay grows, an end never; for an unscoped holder of apartments and for a
// scoped maker alike.
func TestStayRoutesAskWhereTheyGive(t *testing.T) {
	t.Parallel()
	g := startStayAsks(t)
	st := g.s.opts.Store
	hr := func(h float64) string { return `"` + g.local(h) + `"` }
	for _, a := range g.actors {
		body := `{"starts_local":` + hr(2) + `,"ends_local":` + hr(5) + `}`
		// POST asks, and a refused one writes nothing
		if code, c := g.call(t, a, "POST", stayPath(a.target.Name, ""), body, false); code != 403 || c != "password_needed" {
			t.Errorf("%s: POST unasked: %d %q", a.name, code, c)
		}
		if rows, _ := st.StaysOf(t.Context(), a.target.UUID); len(rows) != 0 {
			t.Errorf("%s: a stay was written unasked: %v", a.name, rows)
		}
		if code, c := g.call(t, a, "POST", stayPath(a.target.Name, ""), body, true); code != 201 {
			t.Errorf("%s: POST asked: %d %q", a.name, code, c)
		}

		// PUT asks only where the stay grows
		cases := []struct {
			what string
			from *float64 // the stay's start before; nil for none
			body string
			asks bool
		}{
			{"a later end", fh(2), `{"starts_local":` + hr(2) + `,"ends_local":` + hr(6) + `}`, true},
			{"an earlier end", fh(2), `{"starts_local":` + hr(2) + `,"ends_local":` + hr(4) + `}`, false},
			{"an earlier start", fh(2), `{"starts_local":` + hr(1) + `,"ends_local":` + hr(5) + `}`, true},
			{"a later start", fh(2), `{"starts_local":` + hr(3) + `,"ends_local":` + hr(5) + `}`, false},
			{"no change", fh(2), body, false},
			{"a start removed, so that it starts at the creation", fh(2), `{"ends_local":` + hr(5) + `}`, true},
			{"an end-only stay as it was", nil, `{"ends_local":` + hr(5) + `}`, false},
			{"an end-only stay's end earlier", nil, `{"ends_local":` + hr(4) + `}`, false},
			{"an end-only stay's end later", nil, `{"ends_local":` + hr(6) + `}`, true},
		}
		for _, c := range cases {
			s := g.seed(t, a, c.from, 5)
			path := stayPath(a.target.Name, s.ID)
			code, code2 := g.call(t, a, "PUT", path, c.body, false)
			if c.asks {
				if code != 403 || code2 != "password_needed" {
					t.Errorf("%s: PUT %s unasked: %d %q, want password_needed", a.name, c.what, code, code2)
				}
				if code, code2 = g.call(t, a, "PUT", path, c.body, true); code != 200 {
					t.Errorf("%s: PUT %s asked: %d %q", a.name, c.what, code, code2)
				}
			} else if code != 200 {
				t.Errorf("%s: PUT %s asked for nothing: %d %q", a.name, c.what, code, code2)
			}
		}
	}
}

// An end removed asks an unscoped holder of apartments; a scoped maker whose
// own stay ends is refused it as stay_outside_yours before it is asked, as
// PUT /api/v1/users refuses before it asks.
func TestStayEndRemovedAsksAfterTheRefusals(t *testing.T) {
	t.Parallel()
	g := startStayAsks(t)
	keeper, maker := g.actors[0], g.actors[1]
	s := g.seed(t, keeper, fh(2), 5)
	open := `{"starts_local":"` + g.local(2) + `"}`
	if code, c := g.call(t, keeper, "PUT", stayPath(keeper.target.Name, s.ID), open, false); code != 403 || c != "password_needed" {
		t.Errorf("keeper, end removed, unasked: %d %q", code, c)
	}
	if code, c := g.call(t, keeper, "PUT", stayPath(keeper.target.Name, s.ID), open, true); code != 200 {
		t.Errorf("keeper, end removed, asked: %d %q", code, c)
	}
	s = g.seed(t, maker, fh(2), 5)
	if code, c := g.call(t, maker, "PUT", stayPath(maker.target.Name, s.ID), open, false); code != 400 || c != "stay_outside_yours" {
		t.Errorf("maker, end removed past its own: %d %q, want stay_outside_yours unasked", code, c)
	}
	// and a maker's stay in an apartment that is not its scope's
	if code, c := g.call(t, maker, "POST", "/api/v1/apartments/villa/users/dave/stays", open, false); code != 400 || c != "stay_outside_yours" {
		t.Errorf("maker, another apartment, unasked: %d %q", code, c)
	}
}

// An end-only stay starts at its row's creation, which a change keeps: the
// ask compares from there, not from the moment of the change.
func TestStayEndOnlyKeepsItsCreatedStartForTheAsk(t *testing.T) {
	t.Parallel()
	g := startStayAsks(t)
	for _, a := range g.actors {
		s := g.seed(t, a, nil, 5)
		g.clock.Add(2 * time.Hour)
		// from an hour after its creation: inside the stay, which began at its
		// creation; counted from now it would be before the start
		body := `{"starts_local":"` + g.local(-1) + `","ends_local":"` + g.local(3) + `"}`
		if code, c := g.call(t, a, "PUT", stayPath(a.target.Name, s.ID), body, false); code != 200 {
			t.Errorf("%s: a start after the creation asked: %d %q", a.name, code, c)
		}
		// the end only, as it was: still from the creation, so no change
		s = g.seed(t, a, nil, 5)
		g.clock.Add(2 * time.Hour)
		var got store.Stay
		if code, c := g.call(t, a, "PUT", stayPath(a.target.Name, s.ID), `{"ends_local":"`+g.local(2)+`"}`, false); code != 200 {
			t.Fatalf("%s: an earlier end asked: %d %q", a.name, code, c)
		}
		rows, _ := g.s.opts.Store.StaysOf(t.Context(), a.target.UUID)
		for _, r := range rows {
			if r.ID == s.ID {
				got = r.Stay
			}
		}
		if got.StartsLocal != "" || !got.CreatedAt.Equal(s.CreatedAt) {
			t.Errorf("%s: the end-only stay changed its start: %+v", a.name, got)
		}
		g.clock.Add(-4 * time.Hour)
	}
}

// DELETE never asks: a coming stay is deleted and a current one ended, by an
// unscoped holder of apartments and by a scoped maker.
func TestStayDeleteNeverAsks(t *testing.T) {
	t.Parallel()
	g := startStayAsks(t)
	for _, a := range g.actors {
		for _, from := range []float64{2, -0.5} {
			s := g.seed(t, a, fh(from), 5)
			code, text := callAPI(t, g.ts, "DELETE", stayPath(a.target.Name, s.ID), a.token, "")
			if code != 200 {
				var e map[string]any
				json.Unmarshal([]byte(text), &e)
				t.Errorf("%s: DELETE from %v: %d %v", a.name, from, code, e)
			}
		}
	}
}
