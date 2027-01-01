// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The device's lives and the lives it may replace, for the page's ⋯ menu
// (AP Apartments v1.4, Block 3, D48-A; docs/api-v1.md, "Device lives"):
// GET …/devices/{rf}/lives lists every life of the device on every Cube
// the store keeps, GET …/devices/{rf}/predecessors the lives the device
// may replace, each with the state that decides which route replaces it.

import (
	"context"
	"net/http"
	"slices"
	"strings"
)

// lifeEntry is one life of a device in GET …/devices/{rf}/lives.
type lifeEntry struct {
	UUID    string `json:"uuid"`
	Life    uint16 `json:"life"`
	Cube    string `json:"cube"`
	Started string `json:"started_at"`
	Ended   string `json:"ended_at,omitempty"`
	// Room is where the life is, or ended, null where it had none or the
	// room is gone.
	Room        *offerRoom `json:"room"`
	Provisional bool       `json:"provisional,omitempty"`
	// MergedInto is the life a provisional row continues (a revival);
	// Replaces the life of another device this one replaces, ReplacedBy
	// the life that replaced this one, ReplacedAs how it ended then.
	MergedInto string `json:"merged_into,omitempty"`
	Replaces   string `json:"replaces,omitempty"`
	ReplacedBy string `json:"replaced_by,omitempty"`
	ReplacedAs string `json:"replaced_as,omitempty"`
}

// deviceLives handles GET …/devices/{rf}/lives: every life of the
// device's device_key across the Cubes the store keeps, oldest first.
func (s *Server) deviceLives(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	_, _, d, err := s.liveDevice(r, rt)
	if err != nil {
		return err
	}
	ctx := r.Context()
	lives, err := rt.store.DeviceLives(ctx, d)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	look := s.newLookup(rt)
	out := make([]lifeEntry, 0, len(lives))
	for _, l := range lives {
		serial, err := look.cubeSerial(ctx, l.CubeID)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		out = append(out, lifeEntry{UUID: l.UUID, Life: l.Life, Cube: serial, Started: l.StartedAt, Ended: l.EndedAt,
			Room: look.room(ctx, l.RoomID), Provisional: l.Provisional, MergedInto: l.MergedIntoUUID,
			Replaces: l.ReplacesUUID, ReplacedBy: l.ReplacedByUUID, ReplacedAs: l.ReplacedAs})
	}
	writeJSON(w, http.StatusOK, map[string]any{"lives": out})
	return nil
}

// predecessorView is a life the device may replace in GET
// …/devices/{rf}/predecessors: State is the predecessor's (predActive,
// predHiddenInRoom, predUnpaired, predHidden, predEnded), which decides the route that
// replaces it; EndedAt is set for an ended one.
type predecessorView struct {
	UUID string `json:"uuid"`
	// Cube is the serial of the Cube the life is of: its own, or another
	// the store keeps.
	Cube    string     `json:"cube"`
	Name    string     `json:"name"`
	Type    string     `json:"type"`
	State   string     `json:"state"`
	Room    *offerRoom `json:"room"`
	EndedAt string     `json:"ended_at,omitempty"`
}

// predecessorOrder is the order the candidates are listed in, by state.
var predecessorOrder = []string{predActive, predHiddenInRoom, predUnpaired, predHidden, predEnded}

// lookup reads the Cubes and rooms of lives within one request, each
// once: a list of lives asks the same few rooms again and again.
type lookup struct {
	s     *Server
	rt    *runtime
	cubes map[int64]string
	rooms map[int64]*offerRoom
}

// newLookup starts a lookup over the store of rt.
func (s *Server) newLookup(rt *runtime) *lookup {
	return &lookup{s: s, rt: rt, cubes: map[int64]string{}, rooms: map[int64]*offerRoom{}}
}

// cubeSerial is the serial of the Cube of store row id, "" for one the
// store no longer has.
func (l *lookup) cubeSerial(ctx context.Context, id int64) (string, error) {
	if serial, ok := l.cubes[id]; ok {
		return serial, nil
	}
	c, found, err := l.rt.store.CubeByID(ctx, id)
	if err != nil {
		return "", err
	}
	serial := ""
	if found {
		serial = c.Serial
	}
	l.cubes[id] = serial
	return serial, nil
}

// room is the room of store row id as roomRef gives it, read once.
func (l *lookup) room(ctx context.Context, id int64) *offerRoom {
	if r, ok := l.rooms[id]; ok {
		return r
	}
	r := l.s.roomRef(ctx, l.rt, id)
	l.rooms[id] = r
	return r
}

// devicePredecessors handles GET …/devices/{rf}/predecessors: the lives
// of every Cube the store keeps that a link accepts (store.Predecessors,
// the rules of replacesCheck), each with its Cube and its state, less the
// ones the server's states refuse: an active life on another Cube
// (replaces_active_other_cube), and a life of another Cube that has not
// greeted yet, whose state is not known (a link would be 503 there). The
// state is read from the Cube's whole greeting, so that the answer is 503
// cube_not_connected_yet until the device's own Cube's first greeting is
// complete, as the routes that replace are.
func (s *Server) devicePredecessors(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	rf, _, d, err := s.liveDevice(r, rt)
	if err != nil {
		return err
	}
	ctx := r.Context()
	preds, err := rt.store.Predecessors(ctx, d.ID)
	if err != nil {
		return replacesRefusal(err, rf, "")
	}
	look := s.newLookup(rt)
	out := make([]predecessorView, 0, len(preds))
	for _, p := range preds {
		state, _, err := s.predecessorState(rt, p)
		if err != nil {
			if p.CubeID != rt.storeID.Load() {
				continue
			}
			return err
		}
		if state == predActiveOther {
			continue
		}
		serial, err := look.cubeSerial(ctx, p.CubeID)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		out = append(out, predecessorView{UUID: p.UUID, Cube: serial, Name: p.CubeName, Type: p.Type, State: state,
			Room: look.room(ctx, p.RoomID), EndedAt: p.EndedAt})
	}
	slices.SortStableFunc(out, func(a, b predecessorView) int {
		if c := slices.Index(predecessorOrder, a.State) - slices.Index(predecessorOrder, b.State); c != 0 {
			return c
		}
		return strings.Compare(strings.ToLower(a.Name), strings.ToLower(b.Name))
	})
	writeJSON(w, http.StatusOK, map[string]any{"predecessors": out})
	return nil
}
