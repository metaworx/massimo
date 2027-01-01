// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package view is the read model of a Cube shared by the API, the status
// command and backups: the live state of a device as the user sees it,
// the rooms and devices that are visible given the hidden set, the rule
// that says when a room accepts room commands, and the number of
// radiograms still pending on the Cube. It reads a cubelan.Snapshot and
// never writes to the Cube.
package view

import (
	"encoding/json"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
)

// Hidden is the set of hidden devices: devices that are paired but never
// report (they would block room commands if they were moved) are parked
// in a room of their own on the Cube and left out of every view and
// every write. The set is the configured list (MASSIMO_CUBE_<SN>_IGNORE)
// plus the devices of cube.HiddenRoom. See docs/cube-protocol.md.
type Hidden map[cube.RFAddress]bool

// NewHidden builds the hidden set: the listed devices plus every device
// the metadata places in cube.HiddenRoom. With show set nothing is hidden.
func NewHidden(list []cube.RFAddress, md *cube.Metadata, show bool) Hidden {
	if show {
		return nil
	}
	set := Set(list)
	if md == nil {
		return set
	}
	for _, d := range md.Devices {
		if d.RoomID == cube.HiddenRoom {
			if set == nil {
				set = Hidden{}
			}
			set[d.RFAddress] = true
		}
	}
	return set
}

// Set builds a hidden set from a list of addresses, nil for none.
func Set(list []cube.RFAddress) Hidden {
	if len(list) == 0 {
		return nil
	}
	set := Hidden{}
	for _, rf := range list {
		set[rf] = true
	}
	return set
}

// Rooms lists the rooms of md that hold only hidden devices (and at
// least one): they are hidden together with their devices.
func (h Hidden) Rooms(md *cube.Metadata) map[uint8]bool {
	hidden := map[uint8]bool{}
	if md == nil || len(h) == 0 {
		return hidden
	}
	count := map[uint8]int{}
	for _, d := range md.Devices {
		if h[d.RFAddress] {
			count[d.RoomID]++
		} else {
			count[d.RoomID] = -1 << 20
		}
	}
	for id, n := range count {
		if n > 0 && id != 0 {
			hidden[id] = true
		}
	}
	return hidden
}

// VisibleRooms returns the rooms of md that are not hidden, in the
// Cube's order.
func (h Hidden) VisibleRooms(md *cube.Metadata) []cube.RoomMeta {
	if md == nil {
		return nil
	}
	hidden := h.Rooms(md)
	var out []cube.RoomMeta
	for _, r := range md.Rooms {
		if !hidden[r.ID] {
			out = append(out, r)
		}
	}
	return out
}

// Room returns the visible room with the given id.
func (h Hidden) Room(md *cube.Metadata, id uint8) (cube.RoomMeta, bool) {
	for _, r := range h.VisibleRooms(md) {
		if r.ID == id {
			return r, true
		}
	}
	return cube.RoomMeta{}, false
}

// State is a device's live state as the API, status and backups show it.
type State struct {
	Mode       cube.Mode   `json:"mode"`
	Setpoint   *float64    `json:"setpoint,omitempty"`
	Until      *cube.Until `json:"until,omitempty"` // end of vacation mode
	ActualTemp *float64    `json:"actual_temp,omitempty"`
	ValvePct   *int        `json:"valve_pct,omitempty"`
	WindowOpen *bool       `json:"window_open,omitempty"`
	BatteryLow bool        `json:"battery_low"`
	Error      bool        `json:"error"`
	// FailedRadiogram is the type of the Cube's last radiogram to the
	// device that failed, present only with Error.
	FailedRadiogram *cube.RadiogramType `json:"failed_radiogram,omitempty"`
	LinkError       bool                `json:"link_error"`
	// PanelLocked is the device's key lock ("LoC" on the display).
	PanelLocked bool `json:"panel_locked,omitempty"`
	// Consistent is a virtual wall thermostat's alone: false while the
	// room's thermostats disagree on mode, setpoint or until.
	Consistent *bool `json:"consistent,omitempty"`

	// windowOnly marks a virtual wall thermostat's state in a room
	// without a reported thermostat: it holds the window alone.
	windowOnly bool
}

// StateOf is the live state of a device, or nil while the Cube holds no
// state for it.
func StateOf(st cube.DeviceState) *State {
	if !st.Valid {
		return nil
	}
	return valuesOf(st)
}

// valuesOf is the values of a device's entry, valid or out of date.
func valuesOf(st cube.DeviceState) *State {
	return &State{Mode: st.Mode, Setpoint: st.Setpoint, Until: st.Until, ActualTemp: st.ActualTemp, ValvePct: st.ValvePct,
		WindowOpen: st.WindowOpen, BatteryLow: st.BatteryLow, Error: st.Error, FailedRadiogram: st.FailedRadiogram, LinkError: st.LinkError,
		PanelLocked: st.PanelLocked}
}

// Device is one device with its name, room and live state.
type Device struct {
	RFAddress string          `json:"rf_address"`
	Type      cube.DeviceType `json:"type"`
	Name      string          `json:"name"`
	// UID is the uuid of the device's live life in the server's store
	// (AP Apartments v1.4, Block 7), the name the apartment's device
	// routes take; empty where the server has none, a virtual wall
	// thermostat among them.
	UID string `json:"uid,omitempty"`
	// StoredName is the name the Cube holds, where Name is resolved to a
	// label (AP Apartments v1.4, Block 5); empty where none was resolved.
	StoredName string `json:"stored_name,omitempty"`
	RoomID     uint8  `json:"room_id"`
	Serial     string `json:"serial,omitempty"`
	// Unlisted marks a device the Cube holds a configuration or state
	// for that is not in its room and device list.
	Unlisted bool `json:"unlisted,omitempty"`
	// Virtual marks a room's virtual wall thermostat (vwt.go), which the
	// server computes and which is no device of the Cube's.
	Virtual bool `json:"virtual,omitempty"`
	// RoomUID is a virtual wall thermostat's room's uid.
	RoomUID string `json:"room_uid,omitempty"`
	// Reported is true when the Cube holds state for the device, that
	// is, the device has transmitted since the Cube's last restart.
	Reported bool   `json:"reported"`
	State    *State `json:"state,omitempty"`
	// ModeBeforeBoost is, for a thermostat in a boost, the mode it had
	// when the boost began, or the one sent to it that it did not show
	// yet (cubelan.StateTimes): auto, manual or vacation. "" outside a
	// boost and where the server did not see it begin; a virtual wall
	// thermostat has none.
	ModeBeforeBoost string `json:"mode_before_boost,omitempty"`
	// OutOfDate marks a device the Cube has not heard for some minutes
	// (its entry's valid bit cleared, 0x02 alone): Reported is false and
	// State absent, and LastKnown holds the values of its last report,
	// with LastSeen and Received as old as they are.
	OutOfDate bool   `json:"out_of_date,omitempty"`
	LastKnown *State `json:"last_known,omitempty"`
	// Received is, per value of State, when the server saw its current
	// value appear (see cubelan.StateTimes): the age of each value. A
	// time equal to the Cube's observed_since means the value was there
	// already and may be older.
	Received map[string]time.Time `json:"received,omitempty"`
	// LastSeen is when the device's entry in the Cube's device list last
	// changed, the closest the Cube lets a client get to the device's
	// last transmission; a device that reports unchanged values does not
	// move it.
	LastSeen *time.Time `json:"last_seen,omitempty"`
	// Window is an open window's times, for a device whose state says a
	// window is open (SetWindow): when the server saw it open, and when
	// it counts as open too long, first as a warning, then as an alert.
	Window *WindowTimes `json:"window,omitempty"`
	// Battery is a reported device's battery level, ok, weak or low,
	// which the server keeps from the history of its battery flag
	// (internal/battery); empty for a virtual wall thermostat and a
	// device without a state.
	Battery string `json:"battery,omitempty"`
	// Clock is a thermostat's clock as the server estimates it at its
	// programme's switch points (AP ClockWakeup v1.1, Block 5); absent
	// for a virtual wall thermostat and a device that is no thermostat.
	Clock *Clock `json:"clock,omitempty"`
	// ComfortTemp and EcoTemp are a thermostat's comfort and eco
	// temperatures, from its configuration (C line); absent for another
	// device and where the Cube sent none. A client marks a setpoint
	// that is one of them, as the device's display does.
	ComfortTemp *float64 `json:"comfort_temp,omitempty"`
	EcoTemp     *float64 `json:"eco_temp,omitempty"`
	// Stale marks a thermostat whose entry has not changed for its
	// type's stale threshold (Staleness): it may be out of range or out
	// of battery, and its values may be old. Shutter contacts and eco buttons transmit only
	// on events and are never stale.
	Stale bool `json:"stale,omitempty"`
	// Sources is a virtual wall thermostat's alone: the radio addresses
	// its actual_temp came from, those its mode came from (the boosting
	// ones during a boost), and those its setpoint and until came from,
	// the one whose state it shows first (setpoint).
	Sources map[string][]string `json:"sources,omitempty"`
	// Mismatches are the differences the server finds between the
	// device's C line and the metadata, or between it and the other
	// members of its room (Mismatch); the server sets them, none
	// elsewhere.
	Mismatches []Mismatch `json:"mismatches,omitempty"`
	// Confirmation is a write the device has not shown yet, which the
	// server keeps (its confirm.go); a virtual wall thermostat has its
	// room's.
	Confirmation *Confirmation `json:"confirmation,omitempty"`

	// follows, modeAt and setpointAt are what the room's state rule
	// (roomorder.State) takes of a thermostat with a state beside it, for
	// its room's virtual wall thermostat (vwt.go): whether it is in auto
	// at its week programme's temperature at the Cube's time
	// (roomorder.Following, which RoomsOf notes, setFollows), and when
	// its mode and its setpoint changed by someone's hand
	// (roomorder.ChangedAt, which DeviceOf notes).
	follows            bool
	modeAt, setpointAt time.Time
}

// setFollows notes whether a thermostat with a state is in auto at its
// week programme's temperature at cubeNow, the Cube's time, where clock
// says it is known (roomorder.Following), from its entry and its C line
// in snap.
func (d *Device) setFollows(snap *cubelan.Snapshot, cubeNow time.Time, clock bool) {
	if d.State == nil || !d.Type.IsThermostat() {
		return
	}
	rf, err := cube.ParseRFAddress(d.RFAddress)
	if err != nil {
		return
	}
	st, _ := snap.State(rf)
	_, d.follows = roomorder.Following(st, roomorder.Program(snap.Config(rf)), cubeNow, clock)
}

// member is a thermostat's view as its room's state is decided over it
// (roomorder.State); false for another device, and for one without a
// state or a setpoint.
func (d Device) member() (roomorder.Member, bool) {
	rf, err := cube.ParseRFAddress(d.RFAddress)
	if err != nil || !d.Type.IsThermostat() || d.State == nil || d.State.Setpoint == nil {
		return roomorder.Member{}, false
	}
	st := cube.DeviceState{RFAddress: rf, Type: d.Type, Valid: true, Mode: d.State.Mode, Setpoint: d.State.Setpoint, Until: d.State.Until}
	return roomorder.Member{RF: rf, Type: d.Type, State: st, Follows: d.follows, ModeAt: d.modeAt, SetpointAt: d.setpointAt}, true
}

// Confirmation says that a write is not confirmed yet: the device, or a
// member of the room, does not show what it set. It is pending until the
// write's deadline, then unconfirmed, until the devices show it or a newer
// write of the same values replaces it.
type Confirmation struct {
	State string `json:"state"` // pending or unconfirmed
	// Since is when the Cube took the oldest of the writes still open.
	Since time.Time `json:"since"`
	// Fields are the values not shown yet: mode, setpoint, until, locked
	// and display_actual of the device's L entry, and the configuration's
	// values of its C line by their API names (comfort_temp …
	// valve_offset_pct), a day's programme as program.<day>, the second
	// part of a long day's program.<day>.2.
	Fields []string `json:"fields"`
	// Devices are a room's: its members that do not show it, by radio
	// address.
	Devices []string `json:"devices,omitempty"`
}

// Clock is a thermostat's clock as the server estimates it (AP
// ClockWakeup v1.1, Block 5, D8-A to D10-A): known, how far it is ahead
// of the server's, negative behind, in whole minutes, when the server
// saw the switch point that told it, and its level by the settings
// clock_warn and clock_error; or not known, why, and since when where an
// event that can change the clock made it so.
type Clock struct {
	// Level is ok, warn or error for a clock known, unknown for one not.
	Level   string     `json:"level"`
	OffsetS *int       `json:"offset_s,omitempty"`
	Seen    *time.Time `json:"seen,omitempty"`
	// Why names the event since which it is not known (batteries,
	// wall_return, time_change, cube_restart, clock_set), or what gives
	// no estimate (no_report, not_auto, no_switch, waiting).
	Why   string     `json:"why,omitempty"`
	Since *time.Time `json:"since,omitempty"`
}

// StaleAfter is how long a radiator thermostat's entry may stay
// unchanged before the device counts as stale: 50 h. An idle one changes
// its entry once a day, and not on its decalcification day, so 48 h pass
// over a weekend (docs/cube-protocol.md, "How devices report"); while
// heating it changes more often. StaleAfterWall is a wall thermostat's,
// 24 h: one reports every 3 minutes. Stale is a hint, not a fault.
// They are the defaults; the functions below take the thresholds as a
// Staleness (serve passes the store's stale_after and stale_after_wall).
const (
	StaleAfter     = 50 * time.Hour
	StaleAfterWall = 24 * time.Hour
)

// Staleness is the stale thresholds by type: Radiator for radiator
// thermostats, Wall for wall thermostats; 0 or less takes StaleAfter and
// StaleAfterWall.
type Staleness struct {
	Radiator, Wall time.Duration
}

// after is the stale threshold of a device of type t.
func (s Staleness) after(t cube.DeviceType) time.Duration {
	if t == cube.DeviceWallThermostat {
		if s.Wall > 0 {
			return s.Wall
		}
		return StaleAfterWall
	}
	if s.Radiator > 0 {
		return s.Radiator
	}
	return StaleAfter
}

// now is the clock of the stale rule, replaced in tests.
var now = time.Now

// DeviceOf builds the view of one device from the metadata, its
// configuration and its live state. The metadata names the device and
// its room; the configuration, when present, has the last word on the
// type and gives a thermostat's comfort and eco temperatures. stale
// holds the stale thresholds.
func DeviceOf(snap *cubelan.Snapshot, rf cube.RFAddress, stale Staleness) Device {
	st, _ := snap.State(rf)
	d := Device{RFAddress: rf.String(), Type: st.Type}
	if md := snap.Metadata(); md != nil {
		found := false
		for _, m := range md.Devices {
			if m.RFAddress == rf {
				d.Name, d.RoomID, d.Serial, d.Type, found = m.Name, m.RoomID, m.Serial, m.Type, true
			}
		}
		d.Unlisted = !found
	}
	if c := snap.Config(rf); c != nil {
		d.Type = c.Type
		if d.Serial == "" {
			d.Serial, d.RoomID = c.Serial, c.RoomID
		}
		switch {
		case c.Thermostat != nil:
			d.ComfortTemp, d.EcoTemp = new(c.Thermostat.ComfortTemp), new(c.Thermostat.EcoTemp)
		case c.Wall != nil:
			d.ComfortTemp, d.EcoTemp = new(c.Wall.ComfortTemp), new(c.Wall.EcoTemp)
		}
	}
	d.Reported = st.Valid
	d.State = StateOf(st)
	if st.OutOfDate {
		d.OutOfDate, d.LastKnown = true, valuesOf(st)
	}
	if t, ok := snap.Times(rf); ok && (st.Valid || st.OutOfDate) {
		changed := t.Changed
		if st.OutOfDate {
			// The entry changed when it went out of date; the device was
			// last heard when its newest value appeared.
			changed = time.Time{}
			for _, at := range t.Fields {
				if at.After(changed) {
					changed = at
				}
			}
		}
		d.LastSeen = &changed
		if len(t.Fields) > 0 {
			d.Received = t.Fields
		}
		if st.Valid {
			d.modeAt, d.setpointAt = roomorder.ChangedAt(t, "mode"), roomorder.ChangedAt(t, "setpoint")
		}
		thermostat := d.Type.IsThermostat()
		d.Stale = thermostat && now().Sub(changed) > stale.after(d.Type)
		if thermostat && st.Valid && st.Mode == cube.ModeBoost {
			d.ModeBeforeBoost = t.ModeBeforeBoost
		}
	}
	return d
}

// WindowWarnAfter and WindowAlertAfter are how long a window may stay
// open, by default, before it counts as open too long: a warning, then
// an alert (the settings window_warn_after and window_alert_after).
const (
	WindowWarnAfter  = 5 * time.Minute
	WindowAlertAfter = 10 * time.Minute
)

// WindowTimes are an open window's times: when the server saw it open,
// and when it counts as open too long, as a warning and as an alert. A
// client tells the state from its clock, between two answers too.
type WindowTimes struct {
	OpenSince time.Time `json:"open_since"`
	WarnAt    time.Time `json:"warn_at"`
	AlertAt   time.Time `json:"alert_at"`
}

// SetWindow gives a device whose state says a window is open its
// window's times, from when the server saw it open and the two limits;
// none to any other.
func (d *Device) SetWindow(warn, alert time.Duration) {
	d.Window = nil
	if d.State == nil || d.State.WindowOpen == nil || !*d.State.WindowOpen {
		return
	}
	since := d.Received["window_open"]
	if since.IsZero() {
		return
	}
	d.Window = &WindowTimes{OpenSince: since, WarnAt: since.Add(warn), AlertAt: since.Add(alert)}
}

// Devices lists every visible device, in the order the Cube reported
// them, without the Cube itself; stale as for DeviceOf.
func Devices(snap *cubelan.Snapshot, h Hidden, stale Staleness) []Device {
	var out []Device
	hello := snap.Hello()
	for _, rf := range snap.Devices() {
		if hello != nil && rf == hello.RFAddress || h[rf] {
			continue
		}
		out = append(out, DeviceOf(snap, rf, stale))
	}
	return out
}

// Room is a visible room with its devices.
type Room struct {
	ID   uint8  `json:"id"`
	Name string `json:"name"`
	// StoredName is the name the Cube holds, where Name is resolved to a
	// label (AP Apartments v1.4, Block 5); empty where none was resolved.
	StoredName string `json:"stored_name,omitempty"`
	// UID is the room's uid in the server's store, kept for the room's
	// life; empty where the server has none.
	UID string `json:"room_uid,omitempty"`
	// Thermostat is the radio address of the thermostat whose state is
	// the room's (RoomMajority.D9, D19-A): the one its virtual wall
	// thermostat takes its setpoint and until from (RoomsOf sets it, the
	// first of the virtual wall thermostat's sources.setpoint), by
	// roomorder.State: what more than half of the room's thermostats
	// show, else the newest change, else the first of its order; during
	// a boost the same over those that do not boost, so that the room's
	// tile and its virtual wall thermostat show one setpoint. Where no
	// thermostat of the room has a state, the server names the first of
	// its order, as its room commands name it (cubeio.RoomAddressee);
	// absent for a room without a thermostat.
	Thermostat string `json:"thermostat,omitempty"`
	// ComfortTemp and EcoTemp are the room's comfort and eco
	// temperatures, as its configuration is decided over its thermostats
	// (cubeio.RoomConfig: what more than half share, else the first of the
	// order's, one out of date passed over while every thermostat has
	// reported since the Cube's restart and another is alive), absent for a
	// room without a thermostat; a client marks a setpoint of the room that
	// is one of them. The server sets them, none elsewhere.
	ComfortTemp *float64 `json:"comfort_temp,omitempty"`
	EcoTemp     *float64 `json:"eco_temp,omitempty"`
	// MinSetpoint and MaxSetpoint are the room's lowest and highest
	// setpoint, as its configuration is decided over its thermostats
	// (cubeio.RoomConfig, as for ComfortTemp), absent for a room without a
	// thermostat; a client offers the room's setpoints within them, 4.5
	// being OFF and 30.5 ON there as in any setpoint. The server sets them,
	// none elsewhere.
	MinSetpoint *float64 `json:"min_setpoint,omitempty"`
	MaxSetpoint *float64 `json:"max_setpoint,omitempty"`
	// Ready is true when every member of the room has reported since the
	// Cube's last restart; the Cube discards room commands otherwise.
	Ready bool `json:"ready"`
	// Stale is set when a device of the room is stale (Device.Stale).
	Stale   bool     `json:"stale,omitempty"`
	Devices []Device `json:"devices"`
	// Mismatches are the differences the server finds between the
	// Cube's C lines and its metadata that concern the room, and among
	// its members (Mismatch); the server sets them, none elsewhere.
	Mismatches []Mismatch `json:"mismatches,omitempty"`
	// Confirmation is what its members have not shown of the writes to
	// them (Device.Confirmation), set by the server.
	Confirmation *Confirmation `json:"confirmation,omitempty"`
}

// Rooms lists the visible rooms in the Cube's order, each with the
// visible devices the metadata places in it; stale as for
// DeviceOf.
func Rooms(snap *cubelan.Snapshot, h Hidden, stale Staleness) []Room {
	md := snap.Metadata()
	if md == nil {
		return nil
	}
	devs := Devices(snap, h, stale)
	var out []Room
	for _, r := range h.VisibleRooms(md) {
		room := Room{ID: r.ID, Name: r.Name, Ready: len(Silent(snap, r.ID, h)) == 0, Devices: []Device{}}
		for _, d := range devs {
			if d.RoomID == r.ID && !d.Unlisted {
				room.Devices = append(room.Devices, d)
				room.Stale = room.Stale || d.Stale
			}
		}
		out = append(out, room)
	}
	return out
}

// Silent lists the visible members of a room the Cube holds no state
// for: devices that have not transmitted since the Cube's last restart.
// Observed on hardware: the Cube discards room commands while a room has
// such a member. Membership is the device's group as its configuration
// (C line) gives it, which is what the Cube itself goes by; a device the
// Cube sent no configuration for counts by the metadata's room.
func Silent(snap *cubelan.Snapshot, room uint8, h Hidden) []cube.RFAddress {
	listed := map[cube.RFAddress]uint8{}
	if md := snap.Metadata(); md != nil {
		for _, d := range md.Devices {
			listed[d.RFAddress] = d.RoomID
		}
	}
	var out []cube.RFAddress
	for _, rf := range snap.Devices() {
		if h[rf] {
			continue
		}
		member := false
		if c := snap.Config(rf); c != nil {
			member = c.Type != cube.DeviceCube && c.RoomID == room
		} else if id, ok := listed[rf]; ok {
			member = id == room
		}
		if !member {
			continue
		}
		if roomorder.Dead(snap, rf) {
			out = append(out, rf)
		}
	}
	return out
}

// Counts returns the number of visible rooms and of visible listed
// devices.
func Counts(snap *cubelan.Snapshot, h Hidden) (rooms, devices int) {
	md := snap.Metadata()
	if md == nil {
		return 0, 0
	}
	for _, d := range md.Devices {
		if !h[d.RFAddress] {
			devices++
		}
	}
	return len(h.VisibleRooms(md)), devices
}

// Answers splits the visible listed devices, the ones Counts counts, by
// whether the Cube holds a valid state for them: answering ones have one;
// silent ones have none, are out of date, or carry a link error. The
// room's virtual wall thermostats are the server's own, not in the Cube's
// list, and so in neither count.
func Answers(snap *cubelan.Snapshot, h Hidden) (answering, silent int) {
	md := snap.Metadata()
	if md == nil {
		return 0, 0
	}
	for _, d := range md.Devices {
		if h[d.RFAddress] {
			continue
		}
		if st, _ := snap.State(d.RFAddress); st.Valid && !st.OutOfDate && !st.LinkError {
			answering++
		} else {
			silent++
		}
	}
	return answering, silent
}

// Pending is the number of radiograms the Cube has sent and no device
// has acknowledged yet (memory slots in use); their effect is not in the
// device states yet. It comes from the budget when one was observed,
// else from the greeting where that carries the slots; with no slot
// free, every slot is in use.
func Pending(snap *cubelan.Snapshot, b cubelan.Budget) int {
	if b.UpdatedAt.IsZero() {
		if h := snap.Hello(); h != nil && len(h.Fields) > 6 {
			b = cubelan.Budget{FreeMemorySlots: h.FreeMemorySlots, MaxSlots: h.FreeMemorySlots, UpdatedAt: snap.HelloAt()}
		}
	}
	return b.Pending()
}

// Change is one value of a device's state before and after a report; a
// value the device did not have is null.
type Change struct {
	From any `json:"from"`
	To   any `json:"to"`
}

// Changes lists what differs between two states of a device, by the
// names of State's fields, plus "reported" when the Cube gained or lost
// the device's state. It is nil when nothing differs; old is nil for a
// device the Cube held no state for.
func Changes(old, cur *State) map[string]Change {
	a, b := stateFields(old), stateFields(cur)
	var out map[string]Change
	add := func(k string, from, to any) {
		if out == nil {
			out = map[string]Change{}
		}
		out[k] = Change{From: from, To: to}
	}
	if (old == nil) != (cur == nil) {
		add("reported", old != nil, cur != nil)
	}
	for k, v := range b {
		if w, ok := a[k]; !ok || !sameValue(v, w) {
			add(k, a[k], v)
		}
	}
	for k, v := range a {
		if _, ok := b[k]; !ok {
			add(k, v, nil)
		}
	}
	return out
}

// stateFields is a state as its JSON object, nil for none.
func stateFields(s *State) map[string]any {
	if s == nil {
		return nil
	}
	raw, _ := json.Marshal(s)
	var m map[string]any
	json.Unmarshal(raw, &m)
	return m
}

func sameValue(a, b any) bool {
	x, _ := json.Marshal(a)
	y, _ := json.Marshal(b)
	return string(x) == string(y)
}
