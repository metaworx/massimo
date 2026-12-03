// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The devices' lives (AP Apartments v1.1, Block 1; docs/store.md section
// 5, migration 0106): the runtime keeps each device's life and room, by
// radio address, from the store (SyncDevices), in step with the Cube's
// metadata, so that the log's room_id and device_id name the room and the
// life of each row when it is written.

import (
	"context"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// syncDevices brings the runtime's device cache in step with the Cube's
// metadata: the store's SyncDevices, then the cache by radio address. A
// device of a hidden room is taken too (the pump drops its events), so
// that its lives are kept (B13).
func (s *Server) syncDevices(ctx context.Context, rt *runtime) {
	md := rt.client.Snapshot().Metadata()
	if md == nil {
		return
	}
	st, id := rt.store, rt.storeID.Load()
	if st == nil || id == 0 {
		return
	}
	var in []store.DeviceInput
	for _, d := range md.Devices {
		if d.RFAddress == cube.ZeroAddress {
			continue
		}
		in = append(in, store.DeviceInput{Serial: d.Serial, RFAddress: d.RFAddress.String(), Type: d.Type.String(), Name: d.Name, RoomID: d.RoomID})
	}
	rows, err := st.SyncDevices(ctx, id, rt.cubeSerial(), in)
	if err != nil {
		s.log.Error("devices not kept in step with the cube", "cube", rt.cubeSerial(), "error", err)
		return
	}
	cache := make(map[string]store.Device, len(rows))
	for _, d := range rows {
		cache[d.RFAddress] = d
	}
	rt.devicesMu.Lock()
	rt.devices = cache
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
