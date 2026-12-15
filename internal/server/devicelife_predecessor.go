// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A replacement's predecessor (AP Apartments v1.2, Block 2a,
// devicelife_replace.go): the state it is in, which decides how it is
// replaced, and the steps of an active or an unpaired one, with the state
// each leaves it in, which a run that stops answers (T3).

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"slices"

	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// The states of a predecessor (AP Apartments v1.2, Block 2a, step 4).
// predUnpaired is a removal that stopped after its t: (T3): an open life
// on this Cube, not hidden, whose device has no C line, whether the
// metadata still names it or not; predecessor=remove completes it.
// predHiddenInRoom is a device on the hidden list (MASSIMO_CUBE_<SN>_IGNORE)
// of this Cube that the Cube's metadata still has in a visible room (not
// room 0, not the hidden room): it still holds its place there, which the
// new device takes, so it is replaced as an active one is, by a choice,
// room0 or remove (D50-D, set aside from D24.6's hidden for this case).
const (
	predEnded        = "ended"
	predHidden       = "hidden"
	predHiddenInRoom = "hidden_in_room"
	predActive       = "active"
	predActiveOther  = "active_other_cube"
	predUnpaired     = "unpaired"
)

// The states a replacement's run leaves the predecessor in on the Cube,
// which a run that stops answers as predecessor_left (repairAction.left,
// T3): as before the run; out of its room's links, still listed in its
// room; no longer paired, still in the room and device list; in room 0
// under its parked name, paired; gone from the Cube.
const (
	leftUnchanged = "unchanged"
	leftUnlinked  = "unlinked"
	leftUnpaired  = "unpaired"
	leftParked    = "parked"
	leftRemoved   = "removed"
)

// predecessorState sorts a predecessor the store took (CheckReplaces,
// so neither merged nor a re-pairing unanswered): ended; unpaired, an
// open life on the Cube of rt whose device is no longer paired there
// (unpairedOn); hidden, an open life that is not in its Cube's visible
// list (view.Devices: the hidden list and the hidden room left out), or
// one of a Cube the server does not serve, except one of the hidden list
// of the Cube of rt whose entry in the metadata is in a visible room
// (hidden_in_room); active, an open life in the
// visible list of the Cube of rt; or active on another Cube. It returns
// the runtime of the predecessor's Cube where the server serves it. A
// predecessor whose Cube the server serves is not sorted until that
// Cube's first greeting is complete (greeted): 503
// cube_not_connected_yet, as a repair before the Cube's list is read.
func (s *Server) predecessorState(rt *runtime, pred store.Device) (string, *runtime, error) {
	if pred.EndedAt != "" {
		return predEnded, nil, nil
	}
	prt := rt
	if pred.CubeID != rt.storeID.Load() {
		prt = s.runtimeOfRow(pred.CubeID)
	}
	if prt == nil {
		return predHidden, nil, nil
	}
	if !greeted(prt) {
		return "", prt, refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	rf, err := cube.ParseRFAddress(pred.RFAddress)
	switch {
	case err != nil:
		return predHidden, prt, nil
	case prt == rt && unpairedOn(rt, rf):
		return predUnpaired, prt, nil
	case !visibleOn(prt, rf):
		if prt == rt && hiddenInRoom(rt, rf) {
			return predHiddenInRoom, prt, nil
		}
		return predHidden, prt, nil
	case prt != rt:
		return predActiveOther, prt, nil
	}
	return predActive, prt, nil
}

// greeted reports whether the Cube of rt has completed its first
// greeting since the start (cubelan.Client.Ready, closed at its L line).
// Until then the snapshot holds none of the Cube's devices, or not every
// C line yet: a device paired has no C line and is in no device list, as
// an unpaired or a hidden one is not, whether its room and device list is
// read already or not. A later greeting keeps the C lines of the one
// before until its own L line (cubelan.Snapshot.endGreetingLocked), so
// that from the first greeting's end on the snapshot always holds a whole
// greeting's.
func greeted(rt *runtime) bool {
	select {
	case <-rt.client.Ready():
		return true
	default:
		return false
	}
}

// unpairedOn reports whether rf, a device with an open life on the Cube
// of rt, is no longer paired there (AP Apartments v1.2, Block 2a, T3): not
// hidden, and without a C line in a snapshot that holds the Cube's
// metadata, whether the metadata still names it or not. A removal's t:
// drops it from the snapshot's metadata too (cubelan.Client.ForgetDevice),
// and after a reconnect the Cube's metadata names it again until a
// metadata write leaves it out. The caller has made sure that the
// snapshot holds a whole greeting (greeted): within the first, a device
// paired has no C line yet either.
func unpairedOn(rt *runtime, rf cube.RFAddress) bool {
	snap := rt.client.Snapshot()
	return snap.Metadata() != nil && snap.Config(rf) == nil && !rt.hidden()[rf]
}

// hiddenInRoom reports whether rf is a device of the hidden list of the
// Cube of rt, still paired there (the snapshot holds it) and still listed
// by the Cube's metadata in a visible room: not room 0, not the hidden
// room (cube.HiddenRoom).
func hiddenInRoom(rt *runtime, rf cube.RFAddress) bool {
	snap := rt.client.Snapshot()
	md := snap.Metadata()
	if md == nil || !rt.hidden()[rf] || !slices.Contains(snap.Devices(), rf) {
		return false
	}
	return slices.ContainsFunc(md.Devices, func(m cube.DeviceMeta) bool {
		return m.RFAddress == rf && m.RoomID != 0 && m.RoomID != cube.HiddenRoom
	})
}

// visibleOn reports whether rf is in the visible device list of the
// Cube of rt, as view.Devices lists it: a device the snapshot holds, not
// the Cube itself, not hidden.
func visibleOn(rt *runtime, rf cube.RFAddress) bool {
	snap := rt.client.Snapshot()
	if h := snap.Hello(); h != nil && h.RFAddress == rf {
		return false
	}
	return slices.Contains(snap.Devices(), rf) && !rt.hidden()[rf]
}

// predecessorSteps adds to a the steps of an active, a hidden_in_room or
// an unpaired predecessor by the choice (D24.2), changes its entry in cp, and says
// what state each step leaves it in (repairAction.left, T3). room0 takes
// it out of its room (cubeio.MoveCommands' out half) and parks it in
// room 0 under its parked name (cubeio.ParkedName); remove unpairs it
// (cubeio.RemoveCommands: the unlink, t: with the force flag) and drops
// its entry. One parked already, by a run that stopped past its metadata
// write, has no step out of its room and keeps its entry (T2); one
// unpaired already, by a removal that stopped after its t:, has only its
// entry dropped. It returns the name and the room, on this Cube, that
// the new device takes: its entry's, or for one parked or no longer
// listed its row's, which the sync keeps (store.DeviceInput.Parked); and
// how its life ends.
func (s *Server) predecessorSteps(ctx context.Context, a *repairAction, rt *runtime, pred store.Device, choice string, cp *cube.Metadata) (string, uint8, store.ReplaceEnd, error) {
	snap, hidden := rt.client.Snapshot(), rt.hidden()
	prf, _ := cube.ParseRFAddress(pred.RFAddress)
	pc := snap.Config(prf)
	pidx := slices.IndexFunc(cp.Devices, func(m cube.DeviceMeta) bool { return m.RFAddress == prf })
	ptype, name, room := cube.DeviceType(0), pred.CubeName, uint8(0)
	if pc != nil {
		ptype, room = pc.Type, pc.RoomID
	}
	parked := pidx >= 0 && parkedEntry(cp.Devices[pidx])
	end := store.ReplaceEnd{As: choice, KeepRoom: true}
	if pidx >= 0 && !parked {
		ptype, name = cp.Devices[pidx].Type, cp.Devices[pidx].Name
		if cp.Devices[pidx].RoomID != 0 {
			room = cp.Devices[pidx].RoomID
		}
		end = store.ReplaceEnd{As: choice, Room: rt.roomRowID(room), Name: name}
	} else {
		if pidx >= 0 {
			ptype = cp.Devices[pidx].Type
		}
		r, err := s.roomOnCube(ctx, rt, cp, pred.RoomID)
		if err != nil {
			return "", 0, store.ReplaceEnd{}, err
		}
		room = r
	}
	if room != 0 {
		a.rooms = append(a.rooms, room)
	}
	switch {
	case pc == nil: // unpaired: the rest of its removal
		a.left = leftUnpaired
	case parked:
		a.left = leftParked
	case pc.RoomID == 0 && pidx >= 0 && cp.Devices[pidx].RoomID != 0:
		// Out of its room's group, still listed in it: an earlier run's
		// unlink half went through, and that run stopped after it.
		a.left = leftUnlinked
	}
	switch choice {
	case store.ReplacedRoom0:
		if parked {
			a.details["parked_name"] = cp.Devices[pidx].Name
			return name, room, end, nil
		}
		pname, err := cubeio.ParkedName(pred.Serial, ptype)
		switch {
		case errors.Is(err, cubeio.ErrNoParkWord):
			return "", 0, store.ReplaceEnd{}, refuse(http.StatusConflict, codeReplacesUnparkable, prf.String(), ptype.String())
		case err != nil:
			return "", 0, store.ReplaceEnd{}, passed(http.StatusBadRequest, err, codeMetadataNotWritten)
		}
		out, _ := cubeio.MoveCommands(snap, prf, ptype, room, 0, nil, hidden)
		if len(out.Lines) > 0 {
			a.steps = append(a.steps, repairCmd{what: fmt.Sprintf("unlink %s from room %d", prf, room), cmd: out, leaves: leftUnlinked})
		}
		if pidx >= 0 {
			cp.Devices[pidx].RoomID, cp.Devices[pidx].Name = 0, pname
		} else {
			cp.Devices = append(cp.Devices, cube.DeviceMeta{Type: ptype, RFAddress: prf, Serial: pred.Serial, Name: pname})
		}
		a.metadataLeaves = leftParked
		a.reread = append(a.reread, prf)
		a.details["parked_name"] = pname
	case store.ReplacedRemove:
		if pc != nil {
			unlink, del, ok := cubeio.RemoveCommands(snap, prf, ptype, hidden)
			if ok {
				a.steps = append(a.steps, repairCmd{what: fmt.Sprintf("unlink %s from room %d", prf, unlink.RoomID), cmd: unlink, leaves: leftUnlinked})
			}
			a.steps = append(a.steps, repairCmd{what: "remove " + prf.String() + " from the cube", cmd: del, done: func() { rt.client.ForgetDevice(prf) },
				leaves: leftUnpaired})
		}
		if pidx >= 0 {
			cp.Devices = slices.Delete(cp.Devices, pidx, pidx+1)
		}
		a.metadataLeaves = leftRemoved
	}
	return name, room, end, nil
}

// parkedEntry reports whether m, a device's entry in the metadata, is
// parked: in room 0 under the name a replacement parks a predecessor
// with (cubeio.ParkedName), of its serial as the store keeps it (D24.2).
func parkedEntry(m cube.DeviceMeta) bool {
	if m.RoomID != 0 {
		return false
	}
	name, err := cubeio.ParkedName(store.DeviceSerial(m.Serial), m.Type)
	return err == nil && m.Name == name
}

// roomOnCube is the Cube's number of the room of store row id where it
// is a room of md on the Cube of rt; 0 for none, another Cube's, or the
// hidden room (cube.HiddenRoom), the parking room of devices that never
// report. A room whose devices are all hidden counts: the views hide it
// with them (view.Hidden.Rooms, the one way a room is hidden besides the
// hidden room; the hidden list names devices alone), and the new device,
// shown, takes a hidden predecessor's place there, which is what a
// replacement is for.
func (s *Server) roomOnCube(ctx context.Context, rt *runtime, md *cube.Metadata, id int64) (uint8, error) {
	if id == 0 {
		return 0, nil
	}
	rm, ok, err := rt.store.RoomByRowID(ctx, id)
	if err != nil {
		return 0, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok || rm.CubeID != rt.storeID.Load() || rm.RoomID == cube.HiddenRoom {
		return 0, nil
	}
	if !slices.ContainsFunc(md.Rooms, func(r cube.RoomMeta) bool { return r.ID == rm.RoomID }) {
		return 0, nil
	}
	return rm.RoomID, nil
}
