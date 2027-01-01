// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Which room a line of the log is of (AP SetpointHistory v1.1, Block 2),
// by the Cube's room number; remember turns it into the store's row
// (roomRowID).

import (
	"context"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// eventRoom is the room of an event's line: a device's is the room the
// Cube's metadata has the device in now; where that says none, the one
// the event knows (a device that has left, or a command's room); a
// room's own event's is its room.
func (rt *runtime) eventRoom(ev event) uint8 {
	if ev.Device == "" {
		return ev.room
	}
	if room := rt.deviceRoom(ev.Device); room != 0 {
		return room
	}
	for _, c := range ev.ListChanges {
		if c.leftRoom != 0 {
			return c.leftRoom
		}
	}
	return ev.room
}

// deviceRoom is the room number of a device, by its radio address, as
// the Cube's metadata has it now; 0 for a device of no room, or one the
// metadata does not hold.
func (rt *runtime) deviceRoom(rf string) uint8 {
	a, err := cube.ParseRFAddress(rf)
	if err != nil {
		return 0
	}
	if md := rt.client.Snapshot().Metadata(); md != nil {
		for _, d := range md.Devices {
			if d.RFAddress == a {
				return d.RoomID
			}
		}
	}
	return 0
}

// ofDeletion reports whether an event's line is one of room's deletion,
// or of a device that left with it: the request's change line, the
// list's line, and the lines of a device the metadata no longer holds.
func (rt *runtime) ofDeletion(ev event, room uint8) bool {
	if ev.deletion || slices.ContainsFunc(ev.ListChanges, func(c listChange) bool { return c.What == "room_deleted" && c.Room == room }) {
		return true
	}
	if ev.Device == "" && ev.Serial == "" {
		return false
	}
	md := rt.client.Snapshot().Metadata()
	return md != nil && !slices.ContainsFunc(md.Devices, func(d cube.DeviceMeta) bool {
		return d.RFAddress.String() == ev.Device || ev.Serial != "" && d.Serial == ev.Serial
	})
}

// serialRoom is deviceRoom by the device's serial number.
func (rt *runtime) serialRoom(serial string) uint8 {
	if md := rt.client.Snapshot().Metadata(); md != nil {
		for _, d := range md.Devices {
			if d.Serial == serial {
				return d.RoomID
			}
		}
	}
	return 0
}

// deviceRoomOf is deviceRoom of the Cube and device a path names; 0
// where either is unknown.
func (s *Server) deviceRoomOf(sn, name string) uint8 {
	s.mu.RLock()
	rt := s.cubes[strings.ToLower(sn)]
	s.mu.RUnlock()
	if rt == nil {
		return 0
	}
	rf, err := deviceOf(rt, name)
	if err != nil {
		return 0
	}
	return rt.deviceRoom(rf.String())
}

// forgetAsked drops every Cube's record of requests (asked.go) after a
// restore that the server goes on from without a restart: the command's
// and the users' rows it names may be gone, and a state row that names
// one would not be stored.
func (s *Server) forgetAsked() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, rt := range s.cubes {
		rt.asked.forgetAll()
		if run := rt.runs.current(); run != nil {
			run.forgetRows()
		}
	}
}

// endRuns ends every Cube's live settings run after a restore of the
// server's users or integrations: the ids of its starter may be somebody
// else's, as the store's rows of these runs say already. A Cube's restore
// goes on, nobody's (D13-A), as its row does.
func (s *Server) endRuns() {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, rt := range s.cubes {
		switch run := rt.runs.current(); {
		case run == nil:
		case run.restore != nil:
			run.disown()
		default:
			run.end(whyStarter)
		}
	}
}

// refreshRooms reads each Cube's rooms and devices from the store again, after a
// restore that the server goes on from without a restart: the rows it
// knows may be gone, or others. The restore is done whether or not its
// client still waits, so the read does not end with the request.
func (s *Server) refreshRooms(ctx context.Context) {
	ctx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 30*time.Second)
	defer cancel()
	s.mu.RLock()
	rts := make([]*runtime, 0, len(s.cubes))
	for _, rt := range s.cubes {
		rts = append(rts, rt)
	}
	s.mu.RUnlock()
	for _, rt := range rts {
		if rt.storeID.Load() != 0 {
			rt.vwt.sync.Lock()
			rt.vwt.mu.Lock()
			rt.vwt.roomIDs, rt.vwt.goneRooms = nil, nil // none carried over: a row's id may be another room's now
			rt.vwt.mu.Unlock()
			_ = s.syncRoomsLocked(ctx, rt) // logged there
			rt.vwt.sync.Unlock()
			rt.forgetDevices() // none carried over, as above
			s.syncDevices(ctx, rt)
		}
	}
}
