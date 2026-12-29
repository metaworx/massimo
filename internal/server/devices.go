// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The devices' lives (AP Apartments v1.1, Block 1; docs/store.md section
// 5, migration 0400): the runtime keeps each device's life and room, by
// radio address, from the store (SyncDevices), in step with the Cube's
// metadata, so that the log's room_id and device_id name the room and the
// life of each row when it is written.

import (
	"context"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/view"
)

// syncDevices brings the runtime's device cache in step with the Cube's
// metadata: the store's SyncDevicesReturns, then the cache by radio
// address. A device of a hidden room is taken too (the pump drops its
// events), so that its lives are kept (B13). It holds livesMu, so that an
// answer to a device's life (devicelife_api.go) runs before or after it,
// never between its sync and the cache. A replaced device seen again with
// a new life writes device_returned (returned).
func (s *Server) syncDevices(ctx context.Context, rt *runtime) {
	md := rt.client.Snapshot().Metadata()
	if md == nil {
		return
	}
	s.keepDevices(ctx, rt, deviceInputs(md, rt.hidden()))
}

// keepDevices is syncDevices for the devices of in.
func (s *Server) keepDevices(ctx context.Context, rt *runtime, in []store.DeviceInput) {
	st, id := rt.store, rt.storeID.Load()
	if st == nil || id == 0 {
		return
	}
	rt.livesMu.Lock()
	rows, back, err := st.SyncDevicesReturns(ctx, id, rt.cubeSerial(), in)
	if err != nil {
		rt.livesMu.Unlock()
		s.log.Error("devices not kept in step with the cube", "cube", rt.cubeSerial(), "error", err)
		return
	}
	rt.setDevices(rows)
	rt.livesMu.Unlock()
	labelsChanged() // a device may have a new life
	for _, b := range back {
		s.returned(ctx, rt, b)
	}
}

// returned writes device_returned at warn (AP Apartments v1.2, Block 2a,
// D24.5): a device a replacement ended while it was hidden or kept paired
// in room 0 is seen again, with a new life; the line names the device,
// its serial, room, the room of its life when it ended, the one its
// successor took (null for none), with that room's uid, and the uuids of
// the successor and of the new life. The device's move into another room
// settles it, its removal too, and a person (logalerts.go).
func (s *Server) returned(ctx context.Context, rt *runtime, b store.Return) {
	var room any
	summary := map[string]any{"uuid": b.Device.UUID, "replaced": b.Replaced.UUID, "successor": b.Successor, "replaced_as": b.Replaced.ReplacedAs}
	if b.Replaced.RoomID != 0 {
		if rm, ok, err := rt.store.RoomByRowID(ctx, b.Replaced.RoomID); err != nil {
			s.log.Error("returned device's room not read", "cube", rt.cubeSerial(), "error", err)
		} else if ok {
			room, summary["room_uid"] = int(rm.RoomID), rm.UUID
		}
	}
	summary["room"] = room
	// A user's event, nothing the Cube refused: Info in the server's
	// log, though the line is at warn, an alert (T13).
	s.log.Info("replaced device returned", "cube", rt.cubeSerial(), "device", b.Device.RFAddress, "successor", b.Successor)
	rt.emit(event{Kind: "device_returned", Device: b.Device.RFAddress, Serial: b.Device.Serial, Source: "device", Level: "warn", Time: s.now(), Summary: summary})
}

// setUID gives a device's view the uuid of its live life, where the
// runtime's cache has one.
func (rt *runtime) setUID(d *view.Device) {
	if d.Virtual {
		return
	}
	if life, ok := rt.deviceOf(d.RFAddress); ok {
		d.UID = life.UUID
	}
}

// withUIDs gives each device of a list its uid.
func (rt *runtime) withUIDs(devs []view.Device) []view.Device {
	for i := range devs {
		rt.setUID(&devs[i])
	}
	return devs
}

// forgetDevices empties the cache, for the sync after a restore. The moves
// that failed stay, for their retry: the sync drops those whose life is
// gone (pruneMoves).
func (rt *runtime) forgetDevices() {
	rt.devicesMu.Lock()
	rt.devices = nil
	rt.devicesMu.Unlock()
}

// deviceOf returns the device's life and room, by radio address, from the
// runtime's cache; ok is false where the cache has none.
func (rt *runtime) deviceOf(rf string) (store.Device, bool) {
	rt.devicesMu.Lock()
	defer rt.devicesMu.Unlock()
	d, ok := rt.devices[rf]
	return d, ok
}
