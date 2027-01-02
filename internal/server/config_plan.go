// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// POST /config/plan: what a settings run would send, and what it would
// cost (AP HouseSettings v1.4, Block 2). The request names changes, to
// a thermostat or to every thermostat of a room; the plan holds, per
// room and thermostat, the fields that differ from the values written
// (written, onWay), each with the old and the new one, and the fields
// left out as equal. roomCommands turns a room's differences into the
// radiograms, which the run builds again at the room's turn
// (config_run_room.go). Nothing is sent here.

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"net/http"
	"reflect"
	"slices"
	"strconv"
	"strings"

	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/view"
)

// The figures of a run's cost, estimates in per cent of the hour's
// radio budget: a wakeup about 3, a radiogram 1.25 (wakeupCostPct and
// radioCostPct, radiocost.go), and the ceiling a run never plans above.
const (
	runCeilingPct = 70.0
	// spareSlots are the free memory slots a command leaves over.
	spareSlots = 5
	// maxConfigRunBody is the longest request of a plan or a run.
	maxConfigRunBody = 1 << 16
)

// The warning of a planned room with a member the Cube holds no state
// for.
const warningSilent = "silent"

// configChange is one change of a request: the settings of the
// thermostat RFAddress, or of every thermostat of the room where it is
// empty.
type configChange struct {
	RoomID    int       `json:"room_id"`
	RFAddress string    `json:"rf_address"`
	Set       configSet `json:"set"`
}

// configSet are the values a change sets: the fields of a configuration,
// a week programme's days, and the key lock.
type configSet struct {
	configRequest
	Program json.RawMessage `json:"program"`
	Locked  *bool           `json:"locked"`
}

// configPlanRequest is the body of a plan and of a run: changes, or a
// Retry or Undo of the run held (config_run_again.go).
type configPlanRequest struct {
	Changes []configChange `json:"changes"`
	Of      string         `json:"of"`
	Action  string         `json:"action"`
	RoomID  int            `json:"room_id"` // Retry of one room, 0 for all
}

// configFields are the fields of a plan in their order, a week
// programme's days among them (cfgProgram).
var configFields = func() []string {
	out := []string{cfgComfort, cfgEco, cfgMax, cfgMin, cfgOffset, cfgWindowTemp, cfgWindowMins,
		cfgBoostMins, cfgBoostValve, cfgDecalcDay, cfgDecalcHour, cfgMaxValve, cfgValveOffset}
	for _, d := range []cube.Weekday{cube.Monday, cube.Tuesday, cube.Wednesday, cube.Thursday, cube.Friday, cube.Saturday, cube.Sunday} {
		out = append(out, cfgProgram+d.String())
	}
	return append(out, fieldDisplay, fieldLocked)
}()

// fieldDay is the day of a field of a week programme.
func fieldDay(field string) (cube.Weekday, bool) {
	name, ok := strings.CutPrefix(field, cfgProgram)
	var d cube.Weekday
	if !ok || d.UnmarshalText([]byte(name)) != nil {
		return 0, false
	}
	return d, true
}

// values are the set's fields by name, with the values as a C line or an
// L entry holds them (configValue); it checks each value's range.
func (c configSet) values() (map[string]any, error) {
	if err := c.validate(); err != nil {
		return nil, err
	}
	out := map[string]any{}
	float := func(f string, v *float64) {
		if v != nil {
			out[f] = *v
		}
	}
	num := func(f string, v *int) {
		if v != nil {
			out[f] = *v
		}
	}
	float(cfgComfort, c.ComfortTemp)
	float(cfgEco, c.EcoTemp)
	float(cfgMax, c.MaxSetpoint)
	float(cfgMin, c.MinSetpoint)
	float(cfgOffset, c.TempOffset)
	float(cfgWindowTemp, c.WindowOpenTemp)
	num(cfgWindowMins, c.WindowOpenMins)
	num(cfgBoostMins, c.BoostMinutes)
	num(cfgBoostValve, c.BoostValvePct)
	num(cfgDecalcHour, c.DecalcHour)
	num(cfgMaxValve, c.MaxValvePct)
	num(cfgValveOffset, c.ValveOffsetPct)
	if c.DecalcDay != nil {
		var d cube.Weekday
		if err := d.UnmarshalText([]byte(*c.DecalcDay)); err != nil {
			return nil, err // validated
		}
		out[cfgDecalcDay] = d
	}
	if c.DisplayActual != nil {
		out[fieldDisplay] = *c.DisplayActual
	}
	if c.Locked != nil {
		out[fieldLocked] = *c.Locked
	}
	if len(c.Program) > 0 && string(c.Program) != "null" {
		// programLines checks every day given, as a write of it does.
		if _, err := programLines(cube.Target{RFAddress: 1}, c.Program); err != nil {
			return nil, err
		}
		var prog cube.WeekProgram
		if err := json.Unmarshal(c.Program, &prog); err != nil {
			return nil, fail(http.StatusBadRequest, "program: %v", err)
		}
		for d := cube.Saturday; d <= cube.Friday; d++ {
			if len(prog[d]) > 0 {
				out[cfgProgram+d.String()] = prog[d]
			}
		}
	}
	return out, nil
}

// requestOf is the fields of want that go into the 0x11, 0x12 and 0x82
// radiograms, as a configuration request (configLines).
func requestOf(want map[string]any) configRequest {
	var q configRequest
	for f, v := range want {
		switch v := v.(type) {
		case float64:
			p := &v
			switch f {
			case cfgComfort:
				q.ComfortTemp = p
			case cfgEco:
				q.EcoTemp = p
			case cfgMax:
				q.MaxSetpoint = p
			case cfgMin:
				q.MinSetpoint = p
			case cfgOffset:
				q.TempOffset = p
			case cfgWindowTemp:
				q.WindowOpenTemp = p
			}
		case int:
			p := &v
			switch f {
			case cfgWindowMins:
				q.WindowOpenMins = p
			case cfgBoostMins:
				q.BoostMinutes = p
			case cfgBoostValve:
				q.BoostValvePct = p
			case cfgDecalcHour:
				q.DecalcHour = p
			case cfgMaxValve:
				q.MaxValvePct = p
			case cfgValveOffset:
				q.ValveOffsetPct = p
			}
		case cube.Weekday:
			name := v.String()
			q.DecalcDay = &name
		case bool:
			if f == fieldDisplay {
				q.DisplayActual = &v
			}
		}
	}
	return q
}

// currentValue is the value of field as rf has it, the writes on their
// way applied: from its C line (written), for the key lock and the
// display mode from its L entry. holds is false for a device that has no
// such setting, as a wall thermostat no valve limits; a nil value with
// holds is one the Cube does not say.
func (rt *runtime) currentValue(rf cube.RFAddress, field string) (value any, holds bool) {
	c := rt.written(rf)
	if c == nil || c.Thermostat == nil && c.Wall == nil {
		return nil, false
	}
	if field != fieldDisplay && field != fieldLocked {
		return configValue(c, field)
	}
	if field == fieldDisplay && c.Wall == nil {
		return nil, false
	}
	_, _, coming := rt.onWay(rf)
	if v, ok := coming[field]; ok {
		return v, true
	}
	st, ok := rt.client.Snapshot().State(rf)
	switch {
	case !ok || !st.Valid:
		return nil, true
	case field == fieldLocked:
		return st.PanelLocked, true
	case st.DisplayActual != nil:
		return *st.DisplayActual, true
	}
	return nil, true
}

// sameValue reports whether two values of a field are the same.
func sameValue(a, b any) bool { return reflect.DeepEqual(a, b) }

// plannedField is a field of a thermostat that differs.
type plannedField struct {
	name     string
	old, new any
}

// plannedDevice and plannedRoom are what a run sends, in the order the
// request names the rooms.
type plannedDevice struct {
	rf     cube.RFAddress
	fields []plannedField
}

type plannedRoom struct {
	id      uint8
	devices []plannedDevice
}

// equalField is a field left out of a plan, its thermostat having the
// value already.
type equalField struct {
	RFAddress string `json:"rf_address"`
	Field     string `json:"field"`
}

// runPlan is a request's plan.
type runPlan struct {
	rooms []plannedRoom
	equal []equalField
	hash  string
}

// planChanges works out what the request's changes come to: each
// thermostat's fields that differ from what it has. A later change wins
// over an earlier one of the same field. It refuses an unknown room or
// thermostat, a value out of range, a minimum above the maximum, and a
// request that changes nothing. A room or a device outside set is refused
// exactly as one the Cube does not have.
func (s *Server) planChanges(rt *runtime, req configPlanRequest, set cubeRooms) (runPlan, error) {
	p := runPlan{equal: []equalField{}}
	md := rt.client.Snapshot().Metadata()
	if md == nil {
		return p, refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	var order []uint8
	devices := map[uint8][]cube.RFAddress{}               // of each room named, in the room's order
	want := map[uint8]map[cube.RFAddress]map[string]any{} // what each is to hold
	bounds := map[cube.RFAddress]bool{}                   // a minimum or maximum was set
	for _, ch := range req.Changes {
		if ch.RoomID < 1 || ch.RoomID > 255 {
			return p, refuse(http.StatusNotFound, codeRoomUnknown, ch.RoomID)
		}
		room := uint8(ch.RoomID)
		if _, ok := rt.hidden().Room(md, room); !ok || !set.has(room) {
			return p, refuse(http.StatusNotFound, codeRoomUnknown, room)
		}
		if _, ok := want[room]; !ok {
			radiators, walls := roomThermostats(rt, room)
			order = append(order, room)
			devices[room] = append(radiators, walls...)
			want[room] = map[cube.RFAddress]map[string]any{}
		}
		values, err := ch.Set.values()
		if err != nil {
			return p, err
		}
		targets := devices[room]
		if ch.RFAddress != "" {
			rf, err := deviceOfRooms(rt, set, ch.RFAddress)
			if err != nil {
				return p, err
			}
			if !slices.Contains(devices[room], rf) {
				return p, refuse(http.StatusNotFound, codeDeviceUnknown, rf.String())
			}
			targets = []cube.RFAddress{rf}
		} else {
			if _, ok := values[cfgOffset]; ok {
				return p, refuse(http.StatusBadRequest, codeConfigFieldNotForRoom, cfgOffset, room)
			}
			if len(targets) == 0 {
				return p, noThermostat(rt, http.StatusConflict, room)
			}
		}
		// A setting the named thermostat's type lacks is refused, one that
		// no thermostat of the room has as well.
		for _, f := range configFields {
			if _, ok := values[f]; !ok {
				continue
			}
			has := slices.ContainsFunc(targets, func(rf cube.RFAddress) bool {
				_, holds := rt.currentValue(rf, f)
				return holds || rt.written(rf) == nil
			})
			switch {
			case has:
			case ch.RFAddress != "":
				return p, refuse(http.StatusBadRequest, codeConfigFieldNotForDevice, f, targets[0].String())
			default:
				return p, refuse(http.StatusBadRequest, codeConfigFieldNotForRoom, f, room)
			}
		}
		for _, rf := range targets {
			if want[room][rf] == nil {
				want[room][rf] = map[string]any{}
			}
			for f, v := range values {
				want[room][rf][f] = v
				if f == cfgMin || f == cfgMax {
					bounds[rf] = true
				}
			}
		}
	}
	for _, room := range order {
		pr := plannedRoom{id: room}
		for _, rf := range devices[room] {
			if bounds[rf] {
				low, _ := rt.currentValue(rf, cfgMin)
				high, _ := rt.currentValue(rf, cfgMax)
				if v, ok := want[room][rf][cfgMin]; ok {
					low = v
				}
				if v, ok := want[room][rf][cfgMax]; ok {
					high = v
				}
				l, lok := low.(float64)
				h, hok := high.(float64)
				if lok && hok && l > h {
					return p, refuse(http.StatusBadRequest, codeConfigMinAboveMax, rf.String())
				}
			}
			d := plannedDevice{rf: rf}
			for _, f := range configFields {
				v, ok := want[room][rf][f]
				if !ok {
					continue
				}
				old, holds := rt.currentValue(rf, f)
				switch {
				case !holds: // a change of the whole room, which this one leaves out
				case sameValue(old, v):
					p.equal = append(p.equal, equalField{RFAddress: rf.String(), Field: f})
				default:
					d.fields = append(d.fields, plannedField{name: f, old: old, new: v})
				}
			}
			if len(d.fields) > 0 {
				pr.devices = append(pr.devices, d)
			}
		}
		if len(pr.devices) > 0 {
			p.rooms = append(p.rooms, pr)
		}
	}
	if len(p.rooms) == 0 {
		return p, refuse(http.StatusBadRequest, codeConfigNothingToSend)
	}
	p.hash = p.sum()
	return p, nil
}

// sum is the plan's hash, over its rooms, thermostats, fields and their
// old and new values.
func (p runPlan) sum() string {
	h := sha256.New()
	for _, r := range p.rooms {
		for _, d := range r.devices {
			for _, f := range d.fields {
				from, _ := json.Marshal(f.old)
				to, _ := json.Marshal(f.new)
				fmt.Fprintf(h, "%d %s %s %s %s\n", r.id, d.rf, f.name, from, to)
			}
		}
	}
	return hex.EncodeToString(h.Sum(nil))
}

// fieldRef is a field of a thermostat.
type fieldRef struct {
	rf    cube.RFAddress
	field string
}

// runPiece is the radiograms of one kind of a thermostat's settings, or
// of one day of a room's or a thermostat's week programme: what a command
// is not split further than. group names the pieces that stay in one
// command where a room's commands are split: a thermostat's settings, or
// a day.
type runPiece struct {
	group  string
	lines  []cube.Message
	refs   [][]fieldRef // of each line
	slots  int
	target cube.RFAddress // the device addressed, 0 for the room
}

// runCommand is one command of a room: a wakeup of it and the radiograms.
type runCommand struct {
	lines  []cube.Message
	refs   [][]fieldRef
	slots  int
	target cube.RFAddress
	// roomWide says that a radiogram of it is addressed to the room.
	roomWide bool
}

// cost is the estimate of the command's share of the hour's budget.
func (c runCommand) cost() float64 {
	return wakeupCostPct + radioCostPct*float64(len(c.lines))
}

func (c *runCommand) add(p runPiece) {
	c.lines = append(c.lines, p.lines...)
	c.refs = append(c.refs, p.refs...)
	c.slots += p.slots
	c.roomWide = c.roomWide || p.target == 0
	if c.target == 0 {
		c.target = p.target
	}
}

// slotCapacity is the Cube's memory slots as far as it is known.
func slotCapacity(b cubelan.Budget) int { return max(b.MaxSlots, cubelan.MemorySlots) }

// packSlots are the memory slots a room's commands are packed against:
// the free ones now, so that a large room goes in parts, once every single
// piece fits into them, else the Cube's.
func packSlots(pieces []runPiece, b cubelan.Budget) int {
	capacity := slotCapacity(b)
	if b.UpdatedAt.IsZero() {
		return capacity
	}
	for _, p := range pieces {
		if p.slots+spareSlots > b.FreeMemorySlots {
			return capacity
		}
	}
	return min(capacity, b.FreeMemorySlots)
}

// packCommands puts the pieces of a room into as few commands as maxCost
// and the slots allow: one, where it fits, else one per group, else one
// per piece.
func packCommands(pieces []runPiece, capacity int, maxCost float64) []runCommand {
	fits := func(c runCommand) bool { return c.cost() <= maxCost && c.slots+spareSlots <= capacity }
	join := func(ps []runPiece) runCommand {
		var c runCommand
		for _, p := range ps {
			c.add(p)
		}
		return c
	}
	if len(pieces) == 0 {
		return nil
	}
	if all := join(pieces); fits(all) {
		return []runCommand{all}
	}
	var groups []string
	by := map[string][]runPiece{}
	for _, p := range pieces {
		if by[p.group] == nil {
			groups = append(groups, p.group)
		}
		by[p.group] = append(by[p.group], p)
	}
	var out []runCommand
	for _, g := range groups {
		if c := join(by[g]); fits(c) {
			out = append(out, c)
			continue
		}
		for _, p := range by[g] {
			out = append(out, join([]runPiece{p}))
		}
	}
	return out
}

// roomPieces are the radiograms that bring room's thermostats to want,
// their fields that are still to be sent. A day of the week programme goes
// to the room where no member of it is silent and every radiator and wall
// thermostat of it ends with that day, else to each thermostat; everything
// else goes to each thermostat (AP HouseSettings v1.4, "What is sent").
// silentNow says that a member is silent, which keeps every day from
// going to the room.
func (s *Server) roomPieces(rt *runtime, room uint8, order []cube.RFAddress, want map[cube.RFAddress]map[string]any, silentNow bool) ([]runPiece, error) {
	snap := rt.client.Snapshot()
	var out []runPiece
	for _, rf := range order {
		fields := want[rf]
		c := snap.Config(rf)
		if len(fields) == 0 || c == nil {
			continue
		}
		var temps, valve, display = map[string]any{}, map[string]any{}, map[string]any{}
		for f, v := range fields {
			switch f {
			case cfgComfort, cfgEco, cfgMax, cfgMin, cfgOffset, cfgWindowTemp, cfgWindowMins:
				temps[f] = v
			case cfgBoostMins, cfgBoostValve, cfgDecalcDay, cfgDecalcHour, cfgMaxValve, cfgValveOffset:
				valve[f] = v
			case fieldDisplay:
				display[f] = v
			}
		}
		group := "device " + rf.String()
		add := func(part map[string]any, lines []cube.Message) {
			p := runPiece{group: group, lines: lines, slots: len(lines), target: rf}
			var refs []fieldRef
			for _, f := range configFields {
				if _, ok := part[f]; ok {
					refs = append(refs, fieldRef{rf, f})
				}
			}
			for range lines {
				p.refs = append(p.refs, refs)
			}
			out = append(out, p)
		}
		for _, part := range []map[string]any{temps, valve, display} {
			if len(part) == 0 {
				continue
			}
			lines, err := configLines(rt, rf, c, requestOf(part))
			if err != nil {
				return nil, err
			}
			add(part, lines)
		}
		if v, ok := fields[fieldLocked].(bool); ok {
			add(map[string]any{fieldLocked: v}, []cube.Message{cube.CmdLockControls(cube.Target{RFAddress: rf}, v)})
		}
	}
	days, err := s.dayPieces(rt, room, order, want, silentNow)
	if err != nil {
		return nil, err
	}
	return append(out, days...), nil
}

// dayPieces are the radiograms of the week programme's days of want.
func (s *Server) dayPieces(rt *runtime, room uint8, order []cube.RFAddress, want map[cube.RFAddress]map[string]any, silent bool) ([]runPiece, error) {
	snap := rt.client.Snapshot()
	addr, addressed := cubeio.RoomAddressee(snap, room, rt.hidden())
	// A room command reaches the hidden members too, and the Cube discards
	// it while any member, a window contact as well, has no state.
	members := cubeio.ConfigMembers(snap, room, nil)
	var out []runPiece
	for d := cube.Saturday; d <= cube.Friday; d++ {
		field := cfgProgram + d.String()
		var day cube.DayProgram
		var to []cube.RFAddress
		for _, rf := range order {
			if v, ok := want[rf][field].(cube.DayProgram); ok {
				day, to = v, append(to, rf)
			}
		}
		if len(to) == 0 {
			continue
		}
		whole := addressed && !silent
		for _, m := range members {
			if !m.Type.IsThermostat() {
				continue
			}
			end, ok := want[m.RFAddress][field]
			if !ok {
				end, _ = rt.currentValue(m.RFAddress, field)
			}
			whole = whole && sameValue(end, day)
		}
		group := "day " + strconv.Itoa(int(d))
		if whole {
			lines, err := cube.CmdSetDayProgram(cube.Target{RFAddress: addr, RoomID: room, Room: true}, d, day)
			if err != nil {
				return nil, passed(http.StatusBadRequest, err, codeConfigNotEncodable)
			}
			refs := make([]fieldRef, len(to))
			for i, rf := range to {
				refs[i] = fieldRef{rf, field}
			}
			p := runPiece{group: group, lines: lines, slots: len(lines) * len(members)}
			for range lines {
				p.refs = append(p.refs, refs)
			}
			out = append(out, p)
			continue
		}
		for _, rf := range to {
			own, ok := want[rf][field].(cube.DayProgram)
			if !ok {
				continue
			}
			lines, err := cube.CmdSetDayProgram(cube.Target{RFAddress: rf}, d, own)
			if err != nil {
				return nil, passed(http.StatusBadRequest, err, codeConfigNotEncodable)
			}
			p := runPiece{group: group, lines: lines, slots: len(lines), target: rf}
			for range lines {
				p.refs = append(p.refs, []fieldRef{{rf, field}})
			}
			out = append(out, p)
		}
	}
	return out, nil
}

// roomCommands are the commands of a planned room, or of what is left of
// it, each of at most maxCost where that can be.
func (s *Server) roomCommands(rt *runtime, room uint8, order []cube.RFAddress, want map[cube.RFAddress]map[string]any, maxCost float64, split bool) ([]runCommand, error) {
	pieces, err := s.roomPieces(rt, room, order, want, len(view.Silent(rt.client.Snapshot(), room, nil)) > 0)
	if err != nil {
		return nil, err
	}
	slots := slotCapacity(rt.client.Budget())
	if split {
		slots = packSlots(pieces, rt.client.Budget())
	}
	return packCommands(pieces, slots, maxCost), nil
}

// wants are a planned room's fields by thermostat, with their new values,
// and the thermostats in their order.
func (r plannedRoom) wants() ([]cube.RFAddress, map[cube.RFAddress]map[string]any) {
	var order []cube.RFAddress
	want := map[cube.RFAddress]map[string]any{}
	for _, d := range r.devices {
		order = append(order, d.rf)
		want[d.rf] = map[string]any{}
		for _, f := range d.fields {
			want[d.rf][f.name] = f.new
		}
	}
	return order, want
}

// The answer of POST /config/plan.
type configPlanView struct {
	Plan         string         `json:"plan"`
	CostPct      int            `json:"cost_pct"`
	DutyCyclePct int            `json:"duty_cycle_pct"`
	CeilingPct   int            `json:"ceiling_pct"`
	RoomsNow     int            `json:"rooms_now"`
	Backup       bool           `json:"backup"`
	Rooms        []planRoomView `json:"rooms"`
	Equal        []equalField   `json:"equal"`
	// Changed are the fields a Retry or an Undo leaves alone, something
	// else having changed them since.
	Changed []equalField `json:"changed,omitempty"`
	// Stuck is there where the Cube may send nothing on of what it takes.
	Stuck *stuckView `json:"stuck,omitempty"`
}

type planRoomView struct {
	RoomID     uint8            `json:"room_id"`
	Wakeups    int              `json:"wakeups"`
	Radiograms int              `json:"radiograms"`
	CostPct    int              `json:"cost_pct"`
	Warnings   []string         `json:"warnings"`
	Devices    []planDeviceView `json:"devices"`
}

type planDeviceView struct {
	RFAddress string           `json:"rf_address"`
	Changes   []planChangeView `json:"changes"`
}

type planChangeView struct {
	Field string `json:"field"`
	Old   any    `json:"old"`
	New   any    `json:"new"`
}

// planView is a plan with its cost, as the Cube is now.
func (s *Server) planView(rt *runtime, p runPlan) (configPlanView, error) {
	b := rt.client.Budget()
	v := configPlanView{Plan: p.hash, DutyCyclePct: b.DutyCyclePct, CeilingPct: int(runCeilingPct),
		Backup: rt.store != nil && rt.storeID.Load() != 0, Rooms: []planRoomView{}, Equal: p.equal, Stuck: s.mayBeStuck(rt)}
	total, fits := 0.0, !b.UpdatedAt.IsZero()
	for _, r := range p.rooms {
		order, want := r.wants()
		commands, err := s.roomCommands(rt, r.id, order, want, runCeilingPct, true)
		if err != nil {
			return v, err
		}
		rv := planRoomView{RoomID: r.id, Wakeups: len(commands), Warnings: []string{}, Devices: []planDeviceView{}}
		cost := 0.0
		for _, c := range commands {
			rv.Radiograms += len(c.lines)
			cost += c.cost()
		}
		rv.CostPct = int(math.Ceil(cost))
		if len(view.Silent(rt.client.Snapshot(), r.id, nil)) > 0 {
			rv.Warnings = append(rv.Warnings, warningSilent)
		}
		for _, d := range r.devices {
			dv := planDeviceView{RFAddress: d.rf.String(), Changes: []planChangeView{}}
			for _, f := range d.fields {
				dv.Changes = append(dv.Changes, planChangeView{Field: f.name, Old: f.old, New: f.new})
			}
			rv.Devices = append(rv.Devices, dv)
		}
		total += cost
		if fits = fits && float64(b.DutyCyclePct)+total <= runCeilingPct; fits {
			v.RoomsNow++
		}
		v.Rooms = append(v.Rooms, rv)
	}
	v.CostPct = int(math.Ceil(total))
	return v, nil
}

// readPlanRequest reads the body of a plan or a run; a change of a key
// lock needs the capability lock too.
func (s *Server) readPlanRequest(w http.ResponseWriter, r *http.Request) (configPlanRequest, error) {
	var req configPlanRequest
	r.Body = http.MaxBytesReader(w, r.Body, maxConfigRunBody)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return req, fail(http.StatusBadRequest, "bad body: %v", err)
	}
	if req.Of != "" || req.Action != "" {
		switch {
		case req.Of == "" || req.Action != actionRetry && req.Action != actionUndo:
			return req, fail(http.StatusBadRequest, "\"of\" takes \"action\": \"retry\" or \"undo\"")
		case len(req.Changes) > 0:
			return req, fail(http.StatusBadRequest, "\"of\" takes no changes")
		case req.RoomID < 0 || req.RoomID > 255 || req.RoomID != 0 && req.Action != actionRetry:
			return req, fail(http.StatusBadRequest, "room_id is a room of a retry")
		}
		return req, nil
	}
	if req.RoomID != 0 {
		return req, fail(http.StatusBadRequest, "room_id is a room of a retry")
	}
	for _, ch := range req.Changes {
		if ch.Set.Locked != nil {
			return req, s.require(r, "lock")
		}
	}
	return req, nil
}

// planConfigRun handles POST /config/plan.
func (s *Server) planConfigRun(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.runCube(r, true)
	if err != nil {
		return err
	}
	req, err := s.readPlanRequest(w, r)
	if err != nil {
		return err
	}
	if err := rt.otherSerial(); err != nil {
		return err
	}
	var p runPlan
	var changed []equalField
	if req.Of != "" {
		old, err := s.runHeld(r, rt, req.Of)
		if err != nil {
			return err
		}
		again, err := s.planAgain(rt, old, req.Action, uint8(req.RoomID), cubeRoomsOf(r.Context()), limitedCaller(r))
		if err != nil {
			return err
		}
		p, changed = again.runPlan, again.changed
	} else if p, err = s.planChanges(rt, req, cubeRoomsOf(r.Context())); err != nil {
		return err
	}
	v, err := s.planView(rt, p)
	if err != nil {
		return err
	}
	v.Changed = changed
	if limitedCaller(r) {
		// that the Cube may be stuck is said, its slots are not
		if v.Stuck != nil {
			v.Stuck = &stuckView{}
		}
		writeJSON(w, http.StatusOK, limitedPlanView{configPlanView: v})
		return nil
	}
	writeJSON(w, http.StatusOK, v)
	return nil
}
