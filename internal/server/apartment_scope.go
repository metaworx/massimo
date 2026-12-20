// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The apartment's view for a scoped principal (AP Apartments v1.4, Block 9,
// part 9c; Design summary "Scope", D4-A, D53-B): what a user of a stay sees
// of its apartment, and what is left out of it.
//
//   - It reaches an apartment's routes only for an apartment of its scope,
//     and the rooms of the scope in it (apartmentScoped, roomScoped); an
//     apartment or a room outside is answered as one that does not exist.
//   - What names a Cube, a device's serial, the name the Cube holds for a
//     room or a device, and who started a command, is left out of what it
//     reads and of its stream's events: it shows the guest nothing of the
//     house beyond its rooms. Anything these functions do not know to be
//     harmless is left out (fail closed).
//   - Its stream is a forced resync, never a replay, so that a cursor from an
//     earlier stay replays nothing of the gap between stays; it ends at the
//     scope's until and carries the user's own notifications of its rooms
//     (AP Apartments v1.5, Block 11; apartmentEvents).
//
// No route of the Cubes is narrowed here: their mode is unscoped, which
// authorize answers as a path no route serves (route_modes.go; AP Apartments
// v1.5, Block 10, part 10e).

import "go.metaworx.ch/massimo/internal/view"

// scopedDevice is a device as a scoped principal sees it: without the
// serial of a device the Cube holds, which names it to the house, and
// without the name the Cube holds beside the label. A virtual wall
// thermostat's serial is the server's own and stays, the page's key.
func scopedDevice(d view.Device) view.Device {
	d.StoredName = ""
	// the findings name other rooms and devices of the Cube (congruence.go)
	d.Mismatches = nil
	if !d.Virtual {
		d.Serial = ""
	}
	return d
}

// scopedRoom is a room as a scoped principal sees it (scopedDevice).
func scopedRoom(r view.Room) view.Room {
	r.StoredName = ""
	r.Mismatches = nil
	devs := make([]view.Device, len(r.Devices))
	for i, d := range r.Devices {
		devs[i] = scopedDevice(d)
	}
	r.Devices = devs
	return r
}

// scopedEvent is the event as a scoped principal's apartment stream writes
// it: without the serial of the device or the Cube it is of, without its
// summary (a battery's level excepted) and its error text, and without who
// started it (by, effective_user, real_user: other people's names).
// The state of a device is a scoped one; a state of another shape is left
// out. The event is the ring's, shared by every subscriber: it is copied
// where it changes.
func scopedEvent(ev event) event {
	ev.Serial, ev.CubeSerial = "", ""
	// What an event's summary and error say is free: a change's target is a
	// device's serial, an unconfirmed's devices are listed by serial, a
	// rename's set holds the Cube's names, a socket failure's text the
	// Cube's address. Only a battery's level is kept, which the page reads;
	// the code and params of a failure stay.
	ev.Error = ""
	if lvl, ok := ev.Summary["level"]; ok && ev.Kind == "battery" {
		ev.Summary = map[string]any{"level": lvl}
	} else {
		ev.Summary = nil
	}
	ev.By, ev.EffectiveUser, ev.RealUser = nil, nil, nil
	if n := ev.Notification; n != nil {
		// the Cube's serial and the device's: the room's own are kept
		cp := *n
		cp.Cube, cp.Serial = "", ""
		ev.Notification = &cp
	}
	switch st := ev.State.(type) {
	case nil:
	case view.Device:
		ev.State = scopedDevice(st)
	case *view.Device:
		if st != nil {
			cp := scopedDevice(*st)
			ev.State = &cp
		}
	default:
		ev.State = nil
	}
	return ev
}
