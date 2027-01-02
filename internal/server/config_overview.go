// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// GET /config: the settings and week programmes of all rooms of a Cube in
// one answer (AP HouseSettings v1.4, Block 1). One rule holds for every
// value of it: one on its way shows the new value and is named in pending,
// one past its write's deadline shows what the device shows and is named
// in unconfirmed (written, onWay). A room's value is decided over those
// values by the function behind GET rooms/{id}/config, so that the two
// room routes and it agree where nothing is on its way.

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

// overviewValue is a room's value: its settings and its week programme.
// A room without a radiator thermostat leaves out what only they hold:
// the five fields below hide the embedded ones and are nil there.
type overviewValue struct {
	roomConfigValues
	WindowOpenMins *int             `json:"window_open_minutes,omitempty"`
	DecalcDay      *cube.Weekday    `json:"decalc_day,omitempty"`
	DecalcHour     *int             `json:"decalc_hour,omitempty"`
	MaxValvePct    *int             `json:"max_valve_pct,omitempty"`
	ValveOffsetPct *int             `json:"valve_offset_pct,omitempty"`
	Program        cube.WeekProgram `json:"program"`
}

// overviewDevice is a thermostat of the answer. Silent says that the Cube
// holds no valid state for it, out of date (OutOfDate) or not reported
// since its restart. Pending and Unconfirmed are the fields of Config and
// Program its device does not show yet (onWay).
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
// display; a display or lock that no write is bringing and the Cube holds
// no valid state for is left out, being unknown.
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
// thermostats, the one filter of GET /config: all but the hidden room and
// the hidden devices, and on an apartment's route the rooms of its set. Thermostats come as GET
// rooms/{id}/config lists them, radiator thermostats first.
func (rt *runtime) shownRooms(md *cube.Metadata, set cubeRooms) []shownRoom {
	var out []shownRoom
	for _, room := range rt.hidden().VisibleRooms(md) {
		if !set.has(room.ID) {
			continue
		}
		radiators, walls := roomThermostats(rt, room.ID)
		out = append(out, shownRoom{room: room, thermostats: append(radiators, walls...)})
	}
	return out
}

// getConfigOverview handles GET /config.
func (s *Server) getConfigOverview(w http.ResponseWriter, r *http.Request) error {
	// A limited caller reads it to configure, as a resident (D25-A); a guest
	// reads its rooms' settings one by one.
	limited := limitedCaller(r)
	if limited {
		if err := s.require(r, "configure"); err != nil {
			return err
		}
	}
	rt, err := s.runCube(r, false)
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
	for _, sr := range rt.shownRooms(md, cubeRoomsOf(r.Context())) {
		room := overviewRoom{ID: sr.room.ID, Name: sr.room.Name, Devices: []overviewDevice{}}
		if limited {
			room.Name = labelledName(r.Context(), rt, sr.room.ID, sr.room.Name)
		}
		if rp, ok := rt.programOfRoom(sr.room.ID); ok {
			if value, ok := rt.overviewValue(sr.room.ID); ok {
				room.ProgramEtag, room.Value = rp.etag, value
			}
		}
		for _, rf := range sr.thermostats {
			if d, ok := rt.overviewDevice(rf); ok {
				d.Name = names[rf]
				if limited {
					d.Name = labelledDevice(r.Context(), rt, rf, d.Name)
				}
				room.Devices = append(room.Devices, d)
			}
		}
		v.Rooms = append(v.Rooms, room)
	}
	if limited {
		writeJSON(w, http.StatusOK, limitedOverview{configOverview: v})
		return nil
	}
	writeJSON(w, http.StatusOK, v)
	return nil
}

// overviewValue is room's value over the configurations as written.
func (rt *runtime) overviewValue(room uint8) (*overviewValue, bool) {
	values, prog, ok := rt.roomValues(room, rt.written)
	if !ok {
		return nil, false
	}
	v := &overviewValue{roomConfigValues: values, Program: prog}
	if radiators, _ := roomThermostats(rt, room); len(radiators) > 0 {
		v.WindowOpenMins, v.DecalcDay, v.DecalcHour = new(values.WindowOpenMins), new(values.DecalcDay), new(values.DecalcHour)
		v.MaxValvePct, v.ValveOffsetPct = new(values.MaxValvePct), new(values.ValveOffsetPct)
	}
	return v, true
}

// overviewDevice is the thermostat rf without its name; false where the
// Cube holds no configuration of one for it, as of a device removed since
// the rooms were listed.
func (rt *runtime) overviewDevice(rf cube.RFAddress) (overviewDevice, bool) {
	c := rt.written(rf)
	if c == nil || c.Thermostat == nil && c.Wall == nil {
		return overviewDevice{}, false
	}
	snap := rt.client.Snapshot()
	st, _ := snap.State(rf)
	d := overviewDevice{RFAddress: rf.String(), Type: c.Type, Silent: roomorder.Dead(snap, rf), OutOfDate: st.OutOfDate}
	// What the state says, unless a write is bringing another value.
	pending, unconfirmed, coming := rt.onWay(rf)
	var display, locked *bool
	if st.Valid {
		display, locked = st.DisplayActual, new(st.PanelLocked)
	}
	if v, ok := coming[fieldDisplay].(bool); ok {
		display = new(v)
	}
	if v, ok := coming[fieldLocked].(bool); ok {
		locked = new(v)
	}
	if t := c.Thermostat; t != nil {
		d.Program = t.WeekProgram
		d.Config = overviewConfig{ComfortTemp: t.ComfortTemp, EcoTemp: t.EcoTemp, MaxSetpoint: t.MaxSetpoint, MinSetpoint: t.MinSetpoint,
			TempOffset: t.TempOffset, WindowOpenTemp: t.WindowOpenTemp, WindowOpenMins: new(t.WindowOpenMins),
			BoostMinutes: t.BoostMinutes, BoostValvePct: t.BoostValvePct, DecalcDay: new(t.DecalcDay), DecalcHour: new(t.DecalcHour),
			MaxValvePct: new(t.MaxValvePct), ValveOffsetPct: new(t.ValveOffsetPct)}
	} else {
		t := c.Wall
		d.Program = t.WeekProgram
		d.Config = overviewConfig{ComfortTemp: t.ComfortTemp, EcoTemp: t.EcoTemp, MaxSetpoint: t.MaxSetpoint, MinSetpoint: t.MinSetpoint,
			TempOffset: t.TempOffset, WindowOpenTemp: t.WindowOpenTemp, BoostMinutes: t.BoostMinutes, BoostValvePct: t.BoostValvePct,
			DisplayActual: display}
	}
	d.Config.Locked = locked
	// A setpoint or mode write on its way is none of these values.
	other := func(f string) bool { return f == "mode" || f == "setpoint" || f == "until" }
	d.Pending = append([]string{}, slices.DeleteFunc(pending, other)...)
	d.Unconfirmed = append([]string{}, slices.DeleteFunc(unconfirmed, other)...)
	return d, true
}
