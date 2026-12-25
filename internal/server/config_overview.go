// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// GET /config: the settings and week programmes of all rooms of a Cube in
// one answer (AP HouseSettings v1.3, Block 1). A room's value is what GET
// rooms/{id}/config and …/program give, read by the same functions; a
// thermostat's own values are those written, the ones on their way
// counted (written, programOf), which the per-device writes build on.

import (
	"net/http"
	"slices"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
)

// configOverview is the answer of GET /config.
type configOverview struct {
	Budget cubelan.Budget `json:"budget"`
	Rooms  []overviewRoom `json:"rooms"`
}

// overviewRoom is a room of the answer: its value and programme tag, both
// absent for a room without a thermostat, and its thermostats.
type overviewRoom struct {
	ID          uint8            `json:"id"`
	Name        string           `json:"name"`
	ProgramEtag string           `json:"program_etag,omitempty"`
	Value       *overviewValue   `json:"value,omitempty"`
	Devices     []overviewDevice `json:"devices"`
}

// overviewValue is a room's value: its settings and its week programme,
// each as the room's own GET gives it.
type overviewValue struct {
	roomConfigValues
	Program cube.WeekProgram `json:"program"`
}

// overviewDevice is a thermostat of the answer. Pending and Unconfirmed
// are the fields of Config and Program its device does not show yet, by
// the state of the write (view.Confirmation).
type overviewDevice struct {
	RFAddress   string           `json:"rf_address"`
	Name        string           `json:"name"`
	Type        cube.DeviceType  `json:"type"`
	Silent      bool             `json:"silent"`
	OutOfDate   bool             `json:"out_of_date"`
	Config      overviewConfig   `json:"config"`
	Program     cube.WeekProgram `json:"program"`
	Pending     []string         `json:"pending"`
	Unconfirmed []string         `json:"unconfirmed"`
}

// overviewConfig is a thermostat's own settings. A wall thermostat has no
// window-open time, descaling or valve limits, a radiator thermostat no
// display; a display or lock the Cube holds no valid state for is left
// out, being unknown.
type overviewConfig struct {
	ComfortTemp    float64       `json:"comfort_temp"`
	EcoTemp        float64       `json:"eco_temp"`
	MaxSetpoint    float64       `json:"max_setpoint"`
	MinSetpoint    float64       `json:"min_setpoint"`
	TempOffset     float64       `json:"temp_offset"`
	WindowOpenTemp float64       `json:"window_open_temp"`
	WindowOpenMins *int          `json:"window_open_minutes,omitempty"`
	BoostMinutes   int           `json:"boost_minutes"`
	BoostValvePct  int           `json:"boost_valve_pct"`
	DecalcDay      *cube.Weekday `json:"decalc_day,omitempty"`
	DecalcHour     *int          `json:"decalc_hour,omitempty"`
	MaxValvePct    *int          `json:"max_valve_pct,omitempty"`
	ValveOffsetPct *int          `json:"valve_offset_pct,omitempty"`
	DisplayActual  *bool         `json:"display_actual,omitempty"`
	Locked         *bool         `json:"locked,omitempty"`
}

// shownRoom is a room a principal may see, with its thermostats it may
// see.
type shownRoom struct {
	room        cube.RoomMeta
	thermostats []cube.RFAddress
}

// shownRooms is what a principal may see of a Cube's rooms and their
// thermostats, the one filter of GET /config: today, for everyone, all but
// the hidden room and the hidden devices. Thermostats come as GET
// rooms/{id}/config lists them, radiator thermostats first.
func (rt *runtime) shownRooms(md *cube.Metadata) []shownRoom {
	var out []shownRoom
	for _, room := range rt.hidden().VisibleRooms(md) {
		radiators, walls := roomThermostats(rt, room.ID)
		out = append(out, shownRoom{room: room, thermostats: append(radiators, walls...)})
	}
	return out
}

// getConfigOverview handles GET /config.
func (s *Server) getConfigOverview(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	md := rt.client.Snapshot().Metadata()
	if md == nil {
		return refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	names := map[cube.RFAddress]string{}
	for _, d := range md.Devices {
		names[d.RFAddress] = d.Name
	}
	v := configOverview{Budget: rt.client.Budget(), Rooms: []overviewRoom{}}
	for _, sr := range rt.shownRooms(md) {
		room := overviewRoom{ID: sr.room.ID, Name: sr.room.Name, Devices: []overviewDevice{}}
		if values, ok := rt.roomValues(sr.room.ID); ok {
			if rp, ok := rt.programOfRoom(sr.room.ID); ok {
				room.ProgramEtag, room.Value = rp.etag, &overviewValue{roomConfigValues: values, Program: rp.prog}
			}
		}
		for _, rf := range sr.thermostats {
			d := rt.overviewDevice(rf)
			d.Name = names[rf]
			room.Devices = append(room.Devices, d)
		}
		v.Rooms = append(v.Rooms, room)
	}
	writeJSON(w, http.StatusOK, v)
	return nil
}

// overviewDevice is the thermostat rf, which has a configuration, without
// its name.
func (rt *runtime) overviewDevice(rf cube.RFAddress) overviewDevice {
	snap := rt.client.Snapshot()
	c := rt.written(rf)
	st, _ := snap.State(rf)
	d := overviewDevice{RFAddress: rf.String(), Type: c.Type, Silent: roomorder.Dead(snap, rf), OutOfDate: st.OutOfDate}
	d.Program, _, _ = rt.programOf(rf)
	switch {
	case c.Thermostat != nil:
		t := c.Thermostat
		d.Config = overviewConfig{ComfortTemp: t.ComfortTemp, EcoTemp: t.EcoTemp, MaxSetpoint: t.MaxSetpoint, MinSetpoint: t.MinSetpoint,
			TempOffset: t.TempOffset, WindowOpenTemp: t.WindowOpenTemp, WindowOpenMins: new(t.WindowOpenMins),
			BoostMinutes: t.BoostMinutes, BoostValvePct: t.BoostValvePct, DecalcDay: new(t.DecalcDay), DecalcHour: new(t.DecalcHour),
			MaxValvePct: new(t.MaxValvePct), ValveOffsetPct: new(t.ValveOffsetPct)}
	case c.Wall != nil:
		t := c.Wall
		d.Config = overviewConfig{ComfortTemp: t.ComfortTemp, EcoTemp: t.EcoTemp, MaxSetpoint: t.MaxSetpoint, MinSetpoint: t.MinSetpoint,
			TempOffset: t.TempOffset, WindowOpenTemp: t.WindowOpenTemp, BoostMinutes: t.BoostMinutes, BoostValvePct: t.BoostValvePct}
		if st.Valid {
			d.Config.DisplayActual = st.DisplayActual
		}
	}
	if st.Valid {
		d.Config.Locked = new(st.PanelLocked)
	}
	// A setpoint or mode write on its way is none of these values.
	other := func(f string) bool { return f == "mode" || f == "setpoint" || f == "until" }
	pending, unconfirmed := rt.confirms.split(rf)
	d.Pending = append([]string{}, slices.DeleteFunc(pending, other)...)
	d.Unconfirmed = append([]string{}, slices.DeleteFunc(unconfirmed, other)...)
	return d
}
