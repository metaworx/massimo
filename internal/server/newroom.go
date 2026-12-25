// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A room made with its first device (AP NewRoom, Block 1): PUT
// …/devices/{rf} with room_name appends the room to a copy of the
// metadata, and the device's move or add runs on that copy, so that the
// write lists the room and settles its master as any room's
// (cubeio.SettleMasters). A room is never made empty.

import (
	"net/http"
	"slices"
	"strings"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// withNewRoom returns a copy of md with a room named name appended, and
// the room's id: the lowest from 1 to 254 that no room of md, hidden
// ones included, no entry of a device in md and no C line in snap names
// (D2-A, D5-A), so that the new room takes over no other room's device;
// 255 is cube.HiddenRoom. md stays as it is. The copy shares md's
// devices, which a move and an add copy before they change them.
func withNewRoom(snap *cubelan.Snapshot, md *cube.Metadata, name string) (*cube.Metadata, uint8, error) {
	var taken [256]bool
	for _, room := range md.Rooms {
		taken[room.ID] = true
	}
	for _, d := range md.Devices {
		taken[d.RoomID] = true
	}
	for _, rf := range snap.Devices() {
		if c := snap.Config(rf); c != nil {
			taken[c.RoomID] = true
		}
	}
	for id := uint8(1); id < cube.HiddenRoom; id++ {
		if !taken[id] {
			cp := *md
			cp.Rooms = append(slices.Clone(md.Rooms), cube.RoomMeta{ID: id, Name: strings.TrimSpace(name)})
			return &cp, id, nil
		}
	}
	return nil, 0, refuse(http.StatusConflict, codeRoomIDsFull)
}

// forgetRoomState drops what is left over for the id room from an earlier
// room of that id, which is not a new room's. A re-send of that room's
// unconfirmed setpoint counts as superseded (setpointAsked), so that it
// does not reach the new room. Massimo's setpoint and a held state are
// dropped, which would reach the new room's first device, and the day's
// re-send, which would leave the new room without one. The limit that
// seedRoomChecks restores from the log, as after a restart, goes by the
// id, so an earlier room's re-send of the day then counts for the new
// one: accepted.
func (rt *runtime) forgetRoomState(room uint8) {
	rt.setpointAsked(cube.Target{RoomID: room, Room: true})
	d := &rt.drift
	d.mu.Lock()
	defer d.mu.Unlock()
	delete(d.intent, room)
	delete(d.holds, room)
	delete(d.resent, room)
}
