// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Which room a line of the log is of (AP SetpointHistory v1.1, Block 2),
// by the Cube's room number; remember turns it into the store's row
// (roomRowID).

import (
	"context"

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

// refreshRooms reads each Cube's rooms from the store again, after a
// restore that the server goes on from without a restart: the rows it
// knows may be gone, or others.
func (s *Server) refreshRooms(ctx context.Context) {
	s.mu.RLock()
	rts := make([]*runtime, 0, len(s.cubes))
	for _, rt := range s.cubes {
		rts = append(rts, rt)
	}
	s.mu.RUnlock()
	for _, rt := range rts {
		if rt.storeID.Load() != 0 {
			rt.vwt.mu.Lock()
			rt.vwt.roomIDs = nil // none carried over: a row's id may be another room's now
			rt.vwt.mu.Unlock()
			s.syncRooms(ctx, rt)
		}
	}
}
