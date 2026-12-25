// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net/http"

	"go.metaworx.ch/massimo/internal/view"
)

// The heat-demand summary (AP HeatSource v1.3, Block 8; docs/api-v1.md,
// "GET /api/v1/demand"): the rooms of every Cube that call for heat, read
// from each Cube's state as its room list shows it; nothing is sent.

// demandRoom is a room that calls for heat.
type demandRoom struct {
	// CubeSerial is empty for a scoped principal, which is told no Cube,
	// and before the Cube has reported it.
	CubeSerial string   `json:"cube_serial,omitempty"`
	RoomUID    string   `json:"room_uid,omitempty"`
	ActualTemp *float64 `json:"actual_temp,omitempty"`
	Setpoint   float64  `json:"setpoint"`
}

// demandView is the answer of GET /api/v1/demand. LowestSetpoint and
// HighestSetpoint are absent where no room calls.
type demandView struct {
	Count           int          `json:"count"`
	LowestSetpoint  *float64     `json:"lowest_setpoint,omitempty"`
	HighestSetpoint *float64     `json:"highest_setpoint,omitempty"`
	Rooms           []demandRoom `json:"rooms"`
}

// add counts a calling room in.
func (v *demandView) add(r demandRoom) {
	v.Rooms = append(v.Rooms, r)
	v.Count = len(v.Rooms)
	if v.LowestSetpoint == nil || r.Setpoint < *v.LowestSetpoint {
		v.LowestSetpoint = new(r.Setpoint)
	}
	if v.HighestSetpoint == nil || r.Setpoint > *v.HighestSetpoint {
		v.HighestSetpoint = new(r.Setpoint)
	}
}

// callsForHeat says whether a room calls for heat by the state of its
// virtual wall thermostat: a valve open (above 0 %), or the actual
// temperature below the setpoint. A room without a setpoint never calls,
// one without an actual temperature by its valves alone.
func callsForHeat(s *view.State) bool {
	if s == nil || s.Setpoint == nil {
		return false
	}
	return s.ValvePct != nil && *s.ValvePct > 0 || s.ActualTemp != nil && *s.ActualTemp < *s.Setpoint
}

// getDemand handles GET /api/v1/demand. A scoped principal gets the rooms
// of its scope alone, without their Cube.
func (s *Server) getDemand(w http.ResponseWriter, r *http.Request) error {
	p := principalOf(r)
	out := demandView{Rooms: []demandRoom{}}
	for _, rt := range s.runtimes() {
		// Every room has one virtual wall thermostat in this view, whose
		// values are the room's.
		for _, room := range s.listedRooms(rt, view.KindVirtual) {
			if !roomScoped(p, room.UID) {
				continue
			}
			for _, d := range room.Devices {
				if !d.Virtual || !callsForHeat(d.State) {
					continue
				}
				dr := demandRoom{RoomUID: room.UID, ActualTemp: d.State.ActualTemp, Setpoint: *d.State.Setpoint}
				if !p.scoped() {
					dr.CubeSerial = rt.cubeSerial()
				}
				out.add(dr)
			}
		}
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}
