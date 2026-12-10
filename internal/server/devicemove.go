// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A device's move, planned before it is run (AP MoveSplit): the
// plan half sends nothing and writes nothing, the run half sends and
// writes what the plan built.

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/view"
)

// deviceMove is a device's move as planDeviceMove plans it: the rooms it
// leaves and enters, and the two commands (cubeio.MoveCommands) that
// take it out of the one and into the other, none where the room stays.
type deviceMove struct {
	rf       cube.RFAddress
	typ      cube.DeviceType
	from, to uint8          // the rooms left and entered; equal where the room stays
	out, in  engine.Command // MoveCommands' halves, empty where the room stays
}

// moves reports whether the device changes its room.
func (m deviceMove) moves() bool { return m.to != m.from }

// hold is the room whose state a thermostat that moves is held in
// (before.hold), its new room; 0 where the device is no thermostat or
// its room stays.
func (m deviceMove) hold() uint8 {
	if m.moves() && m.typ.IsThermostat() {
		return m.to
	}
	return 0
}

// addSteps adds the move's steps to the repair a: nothing where the room
// stays; else the unlink of the room left, where out has lines (a
// room or a group to leave), then the link into the room entered,
// both rooms for the read-back, and the room to hold, where hold gives
// one (repairAction.hold).
func (m deviceMove) addSteps(a *repairAction) {
	if !m.moves() {
		return
	}
	if len(m.out.Lines) > 0 {
		a.steps = append(a.steps, repairCmd{what: fmt.Sprintf("unlink %s from room %d", m.rf, m.from), cmd: m.out})
	}
	a.steps = append(a.steps, repairCmd{what: fmt.Sprintf("link %s into room %d", m.rf, m.to), cmd: m.in})
	a.rooms = append(a.rooms, m.from, m.to)
	if room := m.hold(); room != 0 {
		a.hold = room
	}
}

// planDeviceMove plans the move of the device c, now in room from, into
// room to, and edits cp, the caller's own copy of the metadata, as the
// move will be written: the entry of the device, the last one with its
// address, gets name (trimmed, where given) and the room to; where cp
// lists none, one is made in to, named by name, else by
// defaultDeviceName. The masters of the rooms the entry leaves and
// enters are settled (cubeio.SettleMasters), those of the room entered
// alone for an entry made, none where the entry's room stays. The room
// entered has its members from cp, as the caller has changed it, the
// old room's and the masters' from snap, and the hidden devices are no
// partners (MoveCommands). A wall thermostat that moves and would be the
// second of to is refused (secondWall) before cp is touched. The room's
// range and existence are the caller's to check: a caller may place a
// device on purpose into a room whose devices are all hidden, which
// view.Hidden.Room calls unknown. Nothing is sent or written.
func planDeviceMove(snap *cubelan.Snapshot, hidden view.Hidden, cp *cube.Metadata, c *cube.DeviceConfig, from, to uint8, name *string) (deviceMove, error) {
	rf := c.RFAddress
	m := deviceMove{rf: rf, typ: c.Type, from: from, to: to}
	if m.moves() && c.Type == cube.DeviceWallThermostat {
		if other, ok := secondWall(cp, rf, to); ok {
			return deviceMove{}, refuse(http.StatusConflict, codeRoomWallTaken, to, other.String())
		}
	}
	if m.moves() {
		var members []cube.DeviceMeta
		for _, d := range cp.Devices {
			if d.RoomID == to && d.RFAddress != rf {
				members = append(members, d)
			}
		}
		m.out, m.in = cubeio.MoveCommands(snap, rf, c.Type, from, to, members, hidden)
	}
	idx := -1
	for i, d := range cp.Devices {
		if d.RFAddress == rf {
			idx = i
		}
	}
	if idx < 0 {
		entry := cube.DeviceMeta{Type: c.Type, RFAddress: rf, Serial: c.Serial, RoomID: to}
		if name != nil {
			entry.Name = strings.TrimSpace(*name)
		} else {
			entry.Name = defaultDeviceName("", c.Type, roomDeviceNames(cp, to))
		}
		cp.Devices = append(cp.Devices, entry)
		cubeio.SettleMasters(cp, to) // the room entered
		return m, nil
	}
	prev := cp.Devices[idx].RoomID
	if name != nil {
		cp.Devices[idx].Name = strings.TrimSpace(*name)
	}
	cp.Devices[idx].RoomID = to
	if prev != to {
		cubeio.SettleMasters(cp, prev, to) // the rooms left and entered
	}
	return m, nil
}

// runDeviceMove runs the move m that planDeviceMove planned and writes
// cp, the metadata it edited. Where the room changes, it checks the
// capability configure where the copy follows (withCopy); a thermostat's
// new room's state is read before the links and held once they reached a
// member of the room (roomBefore); the links go out first, then in, each
// waited on, an out without lines skipped; then watchStructure starts
// reading back the change. The metadata is written once the links went
// through, at once where the room stays; where the room changed, the
// device is read again and its C line followed (afterWrite). It returns
// the placement, its room 0 where the room stayed.
func (s *Server) runDeviceMove(ctx context.Context, r *http.Request, rt *runtime, m deviceMove, cp *cube.Metadata, withCopy bool) (placement, error) {
	var at placement
	if m.moves() {
		if withCopy {
			if err := s.require(r, "configure"); err != nil {
				return placement{}, err
			}
		}
		var was before
		if room := m.hold(); room != 0 {
			was = s.roomBefore(rt, room, m.rf) // before the links
			at.state, at.at = was.state(), was.at
		}
		watch := rt.beginStructure("move", m.rf, m.from, m.to)
		for _, cmd := range []engine.Command{m.out, m.in} {
			if len(cmd.Lines) == 0 {
				continue // nothing to leave: no room, no group
			}
			res := rt.enqueue(ctx, cmd).Wait(ctx)
			if cmd.Key == m.in.Key {
				was.hold(rt, cubeio.Reached(cmd, res)) // the link half reached the room
			}
			if err := s.commandError(rt, res, 0); err != nil {
				return placement{}, err
			}
		}
		at.pending = rt.watchStructure(watch)
	}
	if err := s.writeMetadata(ctx, rt, cp); err != nil {
		return placement{}, err
	}
	if !m.moves() {
		return placement{}, nil
	}
	rt.writer().Reread(ctx, m.rf)
	rt.afterWrite(m.rf) // the C line names the new room once the device acknowledged
	at.room = m.to
	return at, nil
}
