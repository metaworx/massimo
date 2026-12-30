// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package backup

import (
	"bytes"
	"context"
	"fmt"
	"maps"
	"slices"
	"strings"

	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/view"
)

// Step is one command of a restore plan with a description for humans.
// The fields after Command are set by a plan made ByStep alone, and name
// the part of the backup the step writes; Command.Key tells the two
// steps of the clock apart.
type Step struct {
	What    string
	Command engine.Command

	// Kind is one of the Step… kinds.
	Kind string
	// Device is the device of a move or a device step, and of the state
	// step of a device in no room.
	Device cube.RFAddress
	// Room is the room a move brings its device into, the room a device
	// step expects its device in, or the room of a state step.
	Room uint8
	// From is the room a move takes its device out of.
	From uint8
	// Out is a move's leave half, which goes before Command, the join
	// half; without lines where there is nothing to leave.
	Out engine.Command
	// State is the mode and setpoint a state step brings the room to, and
	// Members the thermostats of the room it reaches.
	State   *view.State
	Members []cube.RFAddress
}

// The kinds of a step of a plan made ByStep, in the order they are sent.
const (
	StepClock  = "clock"
	StepPortal = "portal"
	StepNames  = "names"
	StepMove   = "move"
	StepDevice = "device"
	StepState  = "state"
)

// Commands are the commands of a step in the order they are sent: a
// move's two halves, else the one.
func (st Step) Commands() []engine.Command {
	if len(st.Out.Lines) > 0 {
		return []engine.Command{st.Out, st.Command}
	}
	return []engine.Command{st.Command}
}

// Plan is what a restore would do.
type Plan struct {
	// moved is where the moves planned so far put their devices.
	moved map[cube.RFAddress]uint8

	Steps []Step
	// Notes list differences that cannot be restored automatically, for
	// example devices that still have to be paired.
	Notes []string
}

// Empty reports whether the plan has nothing to send.
func (p *Plan) Empty() bool { return len(p.Steps) == 0 }

// PlanOptions select what a restore writes.
type PlanOptions struct {
	// Portal also restores the portal URL and whether the Cube polls it.
	// Off by default: a backup from the vendor's portal would otherwise
	// send the Cube back there.
	Portal bool
	// Names, Settings, Programs, Clock can switch off the corresponding
	// group. All are restored when the options are zero.
	SkipNames    bool // rooms and device names
	SkipSettings bool // preset temperatures and valve settings
	SkipPrograms bool // week programs
	SkipClock    bool // NTP servers and time zone rules
	// State also re-applies each thermostat's mode and setpoint from the
	// backup's state section (manual, auto or vacation). Off by default:
	// state is normally live, not configuration.
	State bool
	// Hidden lists devices the plan must never touch, in addition to
	// those of cube.HiddenRoom: they are neither compared nor reported,
	// and the metadata written by the plan keeps them, and the rooms they
	// are in, exactly as the Cube has them.
	Hidden []cube.RFAddress
	// ShowHidden includes the hidden devices.
	ShowHidden bool
	// ByStep plans for a restore that runs step by step (the server's):
	// the names keep each device that is to be moved in its old room, each
	// move is one step, a device's step holds its settings alone, and the
	// state is one step per room. Without it the plan is the one a restore
	// that goes through it at once takes.
	ByStep bool
	// ForceNames plans the names step although the lists agree, for one
	// that was cut off on its way (ByStep).
	ForceNames bool
}

// Current is the live state the plan compares the backup with.
type Current struct {
	Snapshot *cubelan.Snapshot
	NTP      []string // nil when not requested
	// Written is a device's configuration with the writes to it still on
	// their way, which its C line does not show yet; nil where none are
	// known. What differs from the backup in either is planned.
	Written func(cube.RFAddress) *cube.DeviceConfig
}

// NewPlan compares the backup with the Cube's current state and lists the
// commands that bring the Cube back to the backup. Devices in the backup
// that are not paired with the Cube are reported in the notes; the Cube's
// pairing cannot be restored over the LAN.
func NewPlan(f *File, cur Current, opts PlanOptions) (*Plan, error) {
	p := &Plan{}
	snap := cur.Snapshot
	h := snap.Hello()
	if h == nil {
		return nil, fmt.Errorf("restore: no greeting from the cube yet")
	}
	if f.Cube.Serial != "" && h.Serial != f.Cube.Serial {
		p.Notes = append(p.Notes, fmt.Sprintf("the backup is from cube %s, this is cube %s", f.Cube.Serial, h.Serial))
	}

	// Which backup devices exist on this Cube?
	known := map[cube.RFAddress]cube.DeviceMeta{}
	if md := snap.Metadata(); md != nil {
		for _, d := range md.Devices {
			known[d.RFAddress] = d
		}
	}
	for _, rf := range snap.Devices() {
		if _, ok := known[rf]; ok || rf == h.RFAddress {
			continue
		}
		if c := snap.Config(rf); c != nil {
			known[rf] = cube.DeviceMeta{Type: c.Type, RFAddress: rf, Serial: c.Serial, RoomID: c.RoomID}
		}
	}
	ig := view.NewHidden(opts.Hidden, snap.Metadata(), opts.ShowHidden)
	var present, missing []Device
	for _, d := range f.Devices {
		if ig[d.RFAddress] {
			continue
		}
		if _, ok := known[d.RFAddress]; ok {
			present = append(present, d)
		} else {
			missing = append(missing, d)
		}
	}
	for _, d := range missing {
		p.Notes = append(p.Notes, fmt.Sprintf("device %s %q (%s, %s) is not paired with this cube; pair it and restore again", d.RFAddress, d.Name, d.Type, d.Serial))
	}
	for _, rf := range snap.Devices() {
		d, ok := known[rf]
		if !ok || ig[rf] {
			continue
		}
		if _, inBackup := f.Device(rf); !inBackup {
			p.Notes = append(p.Notes, fmt.Sprintf("device %s %q (%s) is paired but not in the backup; it is left as it is", rf, d.Name, d.Type))
		}
	}

	if !opts.SkipClock {
		p.planClock(f, cur, h)
	}
	if opts.Portal {
		p.planPortal(f, snap, h)
	}
	var moves []Device
	moving := map[cube.RFAddress]bool{}
	if opts.ByStep {
		moves = movesOf(f, snap, present, opts)
		for _, d := range moves {
			moving[d.RFAddress] = true
		}
	}
	if !opts.SkipNames {
		if err := p.planNames(f, snap, present, moving, opts.ForceNames); err != nil {
			return nil, err
		}
	}
	for _, d := range moves {
		p.planMoveStep(f, snap, d, known[d.RFAddress])
	}
	for _, d := range present {
		if err := p.planDevice(f, cur, known[d.RFAddress], d, opts); err != nil {
			return nil, err
		}
	}
	if opts.State {
		if opts.ByStep {
			return p, p.planRoomStates(f, snap, known, present, moving)
		}
		for _, d := range present {
			if err := p.planState(snap, known[d.RFAddress], d); err != nil {
				return nil, err
			}
		}
	}
	return p, nil
}

// planState re-applies mode and setpoint from the backup where the
// device reports something else. Boost is not restored.
func (p *Plan) planState(snap *cubelan.Snapshot, cur cube.DeviceMeta, want Device) error {
	s := want.State
	if s == nil || (want.Thermostat == nil && want.Wall == nil) || s.Mode == cube.ModeBoost {
		return nil
	}
	name := want.Name
	if name == "" {
		name = cur.Name
	}
	now, ok := snap.State(want.RFAddress)
	if !ok || !now.Valid {
		p.Notes = append(p.Notes, fmt.Sprintf("device %s %q: no live state from the cube yet; mode and setpoint not compared", want.RFAddress, name))
		return nil
	}
	same := now.Mode == s.Mode && floatPtrEq(now.Setpoint, s.Setpoint)
	if s.Mode == cube.ModeVacation && !untilPtrEq(now.Until, s.Until) {
		same = false
	}
	if same {
		return nil
	}
	temp := 0.0
	if s.Setpoint != nil {
		temp = *s.Setpoint
	}
	var until cube.Until
	if s.Until != nil {
		until = *s.Until
	}
	if s.Mode == cube.ModeAuto {
		temp = 0 // follow the program
	}
	room := cur.RoomID
	if c := snap.Config(want.RFAddress); c != nil {
		room = c.RoomID
	}
	m, err := cube.CmdSetTemperature(cube.SetpointTarget(want.RFAddress, room), temp, s.Mode, until)
	if err != nil {
		return fmt.Errorf("device %s: state: %w", want.RFAddress, err)
	}
	what := fmt.Sprintf("%s %q: %s", want.RFAddress, name, describeState(s.Mode, s.Setpoint, s.Until))
	what += " (now " + describeState(now.Mode, now.Setpoint, now.Until) + ")"
	p.add(what, engine.Command{Key: "restore:state:" + want.RFAddress.String(), Target: want.RFAddress, Lines: []cube.Message{m}})
	return nil
}

func describeState(mode cube.Mode, setpoint *float64, until *cube.Until) string {
	s := mode.String()
	if setpoint != nil && mode != cube.ModeAuto {
		s += fmt.Sprintf(" %.1f°C", *setpoint)
	}
	if mode == cube.ModeVacation && until != nil {
		s += " until " + until.String()
	}
	return s
}

func floatPtrEq(a, b *float64) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func untilPtrEq(a, b *cube.Until) bool {
	if a == nil || b == nil {
		return a == nil && b == nil
	}
	return *a == *b
}

func (p *Plan) add(what string, cmd engine.Command) *Step {
	if cmd.Priority == 0 {
		cmd.Priority = engine.PriorityLow
	}
	p.Steps = append(p.Steps, Step{What: what, Command: cmd})
	return &p.Steps[len(p.Steps)-1]
}

func (p *Plan) planClock(f *File, cur Current, h *cube.Hello) {
	if len(f.NTP) > 0 && cur.NTP != nil && !slices.Equal(f.NTP, cur.NTP) {
		p.add(fmt.Sprintf("set NTP servers to %s (now %s)", strings.Join(f.NTP, ","), strings.Join(cur.NTP, ",")),
			engine.Command{Key: "restore:ntp", Lines: []cube.Message{cube.CmdSetNTP(f.NTP...)}}).Kind = StepClock
	}
	if f.CubeConfig == nil {
		return
	}
	c := cur.Snapshot.Config(h.RFAddress)
	if c == nil || c.Cube == nil {
		p.Notes = append(p.Notes, "the cube's own configuration (C line) was not received; time zone not compared")
		return
	}
	if f.CubeConfig.Winter != c.Cube.Winter || f.CubeConfig.Summer != c.Cube.Summer {
		m, err := cube.CmdSetTimeZone(f.CubeConfig.Winter, f.CubeConfig.Summer)
		if err != nil {
			p.Notes = append(p.Notes, "time zone rules in the backup are invalid: "+err.Error())
			return
		}
		p.add(fmt.Sprintf("set time zone rules to %s/%s (now %s/%s)", f.CubeConfig.Winter.Name, f.CubeConfig.Summer.Name, c.Cube.Winter.Name, c.Cube.Summer.Name),
			engine.Command{Key: "restore:tz", Lines: []cube.Message{m}}).Kind = StepClock
	}
}

func (p *Plan) planPortal(f *File, snap *cubelan.Snapshot, h *cube.Hello) {
	if f.CubeConfig == nil {
		return
	}
	c := snap.Config(h.RFAddress)
	if c == nil || c.Cube == nil {
		return
	}
	var lines []cube.Message
	var what []string
	if f.CubeConfig.PortalURL != c.Cube.PortalURL {
		lines = append(lines, cube.CmdSetPortalURL(f.CubeConfig.PortalURL))
		what = append(what, fmt.Sprintf("portal URL %q (now %q)", f.CubeConfig.PortalURL, c.Cube.PortalURL))
	}
	if f.CubeConfig.PortalEnabled != c.Cube.PortalEnabled {
		iv := int32(-1)
		if f.CubeConfig.PortalEnabled {
			iv = 0
		}
		lines = append(lines, cube.CmdSetPortalInterval(iv))
		what = append(what, fmt.Sprintf("portal polling %v", f.CubeConfig.PortalEnabled))
	}
	if len(lines) > 0 {
		p.add("set "+strings.Join(what, ", "), engine.Command{Key: "restore:portal", Lines: lines}).Kind = StepPortal
	}
}

// planNames rebuilds the metadata: the backup's rooms and names for the
// devices that exist, plus whatever the Cube knows about devices that are
// not in the backup.
// A device of moving keeps the room the Cube lists it in, its move's
// step writing the new one; with force the lists are written although
// they agree.
func (p *Plan) planNames(f *File, snap *cubelan.Snapshot, present []Device, moving map[cube.RFAddress]bool, force bool) error {
	cur := snap.Metadata()
	if cur == nil {
		p.Notes = append(p.Notes, "no room/device list (M lines) received from the cube; names not compared")
		return nil
	}
	// Keep the Cube's order of rooms and devices so that an unchanged
	// list encodes to the same bytes.
	backup := map[cube.RFAddress]Device{}
	for _, d := range present {
		backup[d.RFAddress] = d
	}
	want := &cube.Metadata{Header: cur.Header, DaylightSaving: cur.DaylightSaving}
	for _, r := range cur.Rooms {
		if n := f.RoomName(r.ID); n != "" {
			r.Name = n
		}
		want.Rooms = append(want.Rooms, r)
	}
	for _, r := range f.Rooms {
		if !hasRoom(want.Rooms, r.ID) {
			want.Rooms = append(want.Rooms, r)
		}
	}
	seen := map[cube.RFAddress]bool{}
	for _, d := range cur.Devices {
		if b, ok := backup[d.RFAddress]; ok {
			d.Name = b.Name
			if !moving[d.RFAddress] {
				d.RoomID = b.RoomID
			}
		}
		want.Devices = append(want.Devices, d)
		seen[d.RFAddress] = true
	}
	var added []string
	for _, d := range present {
		if !seen[d.RFAddress] && !moving[d.RFAddress] && d.Name != "" {
			// Known to the Cube only by its configuration: list it only
			// when the backup names it, which is what the user wants.
			want.Devices = append(want.Devices, cube.DeviceMeta{Type: d.Type, RFAddress: d.RFAddress, Serial: d.Serial, Name: d.Name, RoomID: d.RoomID})
			added = append(added, fmt.Sprintf("%s: add to the list as %q in room %d", d.RFAddress, d.Name, d.RoomID))
		}
	}
	// Rooms from the backup that no device uses are not created; rooms the
	// Cube already has are kept even when empty, so an unchanged Cube
	// yields an empty plan.
	used := map[uint8]bool{}
	for _, d := range want.Devices {
		used[d.RoomID] = true
	}
	// A room a move brings a device into is made with the names.
	for _, d := range present {
		if moving[d.RFAddress] {
			used[d.RoomID] = true
		}
	}
	want.Rooms = slices.DeleteFunc(want.Rooms, func(r cube.RoomMeta) bool { return !used[r.ID] && !hasRoom(cur.Rooms, r.ID) })
	// A room whose members the restore changes gets its master by the
	// owner's rule (2026-12-08): no master that left stays, a room with
	// no RT or WT gets 000000. A room the Cube has with the same members
	// keeps its master. A room only the backup has is always settled:
	// the backup's master stays where it is still an RT or WT of the
	// room, but a backup can hold a master that is not.
	var settle []uint8
	for _, r := range want.Rooms {
		if !hasRoom(cur.Rooms, r.ID) || !slices.Equal(roomMembers(cur.Devices, r.ID), roomMembers(want.Devices, r.ID)) {
			settle = append(settle, r.ID)
		}
	}
	if len(settle) > 0 {
		cubeio.SettleMasters(want, settle...)
	}

	a, err := want.Encode()
	if err != nil {
		return fmt.Errorf("restore: names: %w", err)
	}
	b, err := cur.Encode()
	if err != nil {
		return fmt.Errorf("restore: current names: %w", err)
	}
	if bytes.Equal(a, b) && !force {
		return nil
	}
	cmds, err := cube.WriteMetadataCommands(want)
	if err != nil {
		return err
	}
	changes := added
	for _, d := range want.Devices {
		for _, c := range cur.Devices {
			if c.RFAddress != d.RFAddress {
				continue
			}
			if c.Name != d.Name {
				changes = append(changes, fmt.Sprintf("%s: %q→%q", d.RFAddress, c.Name, d.Name))
			}
			if c.RoomID != d.RoomID {
				changes = append(changes, fmt.Sprintf("%s: room %d→%d", d.RFAddress, c.RoomID, d.RoomID))
			}
		}
	}
	for _, r := range want.Rooms {
		found := false
		for _, c := range cur.Rooms {
			if c.ID == r.ID {
				found = true
				if c.Name != r.Name {
					changes = append(changes, fmt.Sprintf("room %d: %q→%q", r.ID, c.Name, r.Name))
				}
			}
		}
		if !found {
			changes = append(changes, fmt.Sprintf("room %d: new %q", r.ID, r.Name))
		}
	}
	for _, c := range cur.Rooms {
		if !hasRoom(want.Rooms, c.ID) {
			changes = append(changes, fmt.Sprintf("room %d: remove %q", c.ID, c.Name))
		}
	}
	what := "write room and device names"
	if len(changes) > 0 {
		what += " (" + strings.Join(changes, "; ") + ")"
	} else {
		what += " (same names; order or room addresses differ)"
	}
	p.add(what, engine.Command{Key: "restore:names", Lines: cmds}).Kind = StepNames
	return nil
}

// roomMembers is the sorted addresses of the devices of room in devices.
func roomMembers(devices []cube.DeviceMeta, room uint8) []cube.RFAddress {
	var out []cube.RFAddress
	for _, d := range devices {
		if d.RoomID == room {
			out = append(out, d.RFAddress)
		}
	}
	slices.Sort(out)
	return out
}

func hasRoom(rooms []cube.RoomMeta, id uint8) bool {
	for _, r := range rooms {
		if r.ID == id {
			return true
		}
	}
	return false
}

// planDevice compares one device's configuration and queues the radio
// commands that differ, after a wakeup of its room.
func (p *Plan) planDevice(f *File, live Current, cur cube.DeviceMeta, want Device, opts PlanOptions) error {
	name := want.Name
	if name == "" {
		name = cur.Name
	}
	snap := live.Snapshot
	c := snap.Config(want.RFAddress)
	if c == nil {
		if want.Thermostat != nil || want.Wall != nil {
			p.Notes = append(p.Notes, fmt.Sprintf("device %s %q: no configuration (C line) received yet; settings not compared", want.RFAddress, name))
		}
		return nil
	}
	room := c.RoomID
	if !opts.SkipSettings && want.RoomID != room && cubeio.Linkable(want.Type) {
		if !opts.ByStep {
			p.planMove(f, snap, want, name, room)
		}
		room = want.RoomID
	}
	if want.Thermostat == nil && want.Wall == nil {
		return nil // nothing else to configure (shutter contact, eco switch)
	}
	written := c
	if live.Written != nil {
		if o := live.Written(want.RFAddress); o != nil && (o.Thermostat != nil) == (c.Thermostat != nil) && (o.Wall != nil) == (c.Wall != nil) {
			written = o
		}
	}
	t := cube.Target{RFAddress: want.RFAddress, RoomID: room}
	var lines []cube.Message
	var what []string

	switch {
	case want.Thermostat != nil && c.Thermostat != nil:
		w, h, o := want.Thermostat, c.Thermostat, written.Thermostat
		if !opts.SkipSettings {
			if tempsOf(w) != tempsOf(h) || tempsOf(w) != tempsOf(o) {
				m, err := cube.CmdSetTemperatures(t, cube.TemperatureSettings{Comfort: w.ComfortTemp, Eco: w.EcoTemp, Max: w.MaxSetpoint, Min: w.MinSetpoint,
					Offset: w.TempOffset, WindowOpen: w.WindowOpenTemp, WindowOpenMinutes: w.WindowOpenMins})
				if err != nil {
					return fmt.Errorf("device %s: temperatures: %w", want.RFAddress, err)
				}
				lines = append(lines, m)
				what = append(what, fmt.Sprintf("temperatures comfort %.1f eco %.1f max %.1f min %.1f offset %+.1f window %.1f/%dmin",
					w.ComfortTemp, w.EcoTemp, w.MaxSetpoint, w.MinSetpoint, w.TempOffset, w.WindowOpenTemp, w.WindowOpenMins))
			}
			if valveOf(w) != valveOf(h) || valveOf(w) != valveOf(o) {
				m, err := cube.CmdSetValveConfig(t, cube.ValveSettings{BoostMinutes: w.BoostMinutes, BoostValvePct: w.BoostValvePct, DecalcDay: w.DecalcDay,
					DecalcHour: w.DecalcHour, MaxValvePct: w.MaxValvePct, ValveOffsetPct: w.ValveOffsetPct})
				if err != nil {
					return fmt.Errorf("device %s: valve settings: %w", want.RFAddress, err)
				}
				lines = append(lines, m)
				what = append(what, fmt.Sprintf("valve boost %dmin/%d%% decalc %s %02d:00 max %d%% offset %d%%",
					w.BoostMinutes, w.BoostValvePct, w.DecalcDay, w.DecalcHour, w.MaxValvePct, w.ValveOffsetPct))
			}
		}
		if !opts.SkipPrograms {
			days, err := programDiff(t, w.WeekProgram, h.WeekProgram, o.WeekProgram)
			if err != nil {
				return fmt.Errorf("device %s: %w", want.RFAddress, err)
			}
			for _, d := range days {
				lines = append(lines, d.lines...)
				what = append(what, "program "+d.day.String())
			}
		}
	case want.Wall != nil && c.Wall != nil:
		w, h, o := want.Wall, c.Wall, written.Wall
		// The original software writes wall thermostats with the same
		// commands as radiator thermostats; the values a wall thermostat
		// does not store (window-open minutes, decalcification, valve
		// limits) are taken from a radiator thermostat in the same room,
		// else from the software's defaults.
		ref := cubeio.RoomRadiator(snap, room, want.RFAddress)
		if !opts.SkipSettings {
			if wallOf(w) != wallOf(h) || wallOf(w) != wallOf(o) {
				m, err := cube.CmdSetTemperatures(t, cube.TemperatureSettings{Comfort: w.ComfortTemp, Eco: w.EcoTemp, Max: w.MaxSetpoint, Min: w.MinSetpoint,
					Offset: w.TempOffset, WindowOpen: w.WindowOpenTemp, WindowOpenMinutes: ref.WindowOpenMins})
				if err != nil {
					return fmt.Errorf("device %s: temperatures: %w", want.RFAddress, err)
				}
				lines = append(lines, m)
				what = append(what, fmt.Sprintf("temperatures comfort %.1f eco %.1f max %.1f min %.1f offset %+.1f window %.1f",
					w.ComfortTemp, w.EcoTemp, w.MaxSetpoint, w.MinSetpoint, w.TempOffset, w.WindowOpenTemp))
			}
			if w.DisplayActual != nil {
				if now, ok := snap.State(want.RFAddress); ok && now.Valid && now.DisplayActual != nil && *now.DisplayActual != *w.DisplayActual {
					lines = append(lines, cube.CmdSetDisplayActual(t, *w.DisplayActual))
					shown := "setpoint"
					if *w.DisplayActual {
						shown = "measured temperature"
					}
					what = append(what, "display shows "+shown)
				}
			}
			if boostOf(w) != boostOf(h) || boostOf(w) != boostOf(o) {
				m, err := cube.CmdSetValveConfig(t, cube.ValveSettings{BoostMinutes: w.BoostMinutes, BoostValvePct: w.BoostValvePct, DecalcDay: ref.DecalcDay,
					DecalcHour: ref.DecalcHour, MaxValvePct: ref.MaxValvePct, ValveOffsetPct: ref.ValveOffsetPct})
				if err != nil {
					return fmt.Errorf("device %s: boost: %w", want.RFAddress, err)
				}
				lines = append(lines, m)
				what = append(what, fmt.Sprintf("boost %dmin/%d%%", w.BoostMinutes, w.BoostValvePct))
			}
		}
		if !opts.SkipPrograms {
			days, err := programDiff(t, w.WeekProgram, h.WeekProgram, o.WeekProgram)
			if err != nil {
				return fmt.Errorf("device %s: %w", want.RFAddress, err)
			}
			for _, d := range days {
				lines = append(lines, d.lines...)
				what = append(what, "program "+d.day.String())
			}
		}
	default:
		p.Notes = append(p.Notes, fmt.Sprintf("device %s %q: backup type %s does not match the cube's %s; skipped", want.RFAddress, name, want.Type, c.Type))
		return nil
	}
	if len(lines) == 0 {
		return nil
	}
	st := p.add(fmt.Sprintf("%s %q: %s", want.RFAddress, name, strings.Join(what, ", ")),
		engine.Command{Key: "restore:" + want.RFAddress.String(), Target: want.RFAddress, RoomID: room, Wakeup: true, Lines: lines})
	st.Kind, st.Device, st.Room = StepDevice, want.RFAddress, room
	// A device not in the group of the room woken is woken itself.
	st.Command.WakeTarget = opts.ByStep && c.RoomID != room
	return nil
}

// planMove re-wires a device into another room as the original software
// does: unlink it from every device of the old room in both directions
// and remove its group, then link it with every device of the new room
// in both directions and set the new group. Each half follows a wakeup
// of the room concerned, and the device's own where that room's would
// miss it (cubeio.MoveCommands); a device whose C line names no room
// has nothing to leave.
func (p *Plan) planMove(f *File, snap *cubelan.Snapshot, want Device, name string, oldRoom uint8) {
	rf, typ := want.RFAddress, want.Type
	out, in := moveHalves(f, snap, rf, oldRoom, want.RoomID, p.moved)
	left, joined := partners(f, snap, rf, typ, oldRoom, want.RoomID, p.moved)
	p.note(rf, want.RoomID)
	if len(out.Lines) > 0 { // nothing to leave where its C line names no room
		p.add(fmt.Sprintf("%s %q: leave room %d (%d partners)", rf, name, oldRoom, left), out)
	}
	p.add(fmt.Sprintf("%s %q: join room %d (%d partners)", rf, name, want.RoomID, joined), in)
}

// joinMembers is the backup's layout of room, limited to the devices in it
// now: the partners of a device that joins it. A device is in it where the
// Cube's list or its C line says so, and where moved, the moves planned
// before this one, puts it there. One that is to come later links with
// this one when it does.
func joinMembers(f *File, snap *cubelan.Snapshot, room uint8, moved map[cube.RFAddress]uint8) []cube.DeviceMeta {
	known := map[cube.RFAddress]bool{}
	here := map[cube.RFAddress]bool{}
	if md := snap.Metadata(); md != nil {
		for _, d := range md.Devices {
			known[d.RFAddress] = true
			here[d.RFAddress] = d.RoomID == room
		}
	}
	var members []cube.DeviceMeta
	for _, d := range f.Devices {
		in := here[d.RFAddress]
		if c := snap.Config(d.RFAddress); c != nil && c.RoomID == room {
			in = true
		}
		if to, ok := moved[d.RFAddress]; ok {
			in = to == room
		}
		if d.RoomID == room && known[d.RFAddress] && in {
			members = append(members, cube.DeviceMeta{Type: d.Type, RFAddress: d.RFAddress, RoomID: d.RoomID})
		}
	}
	return members
}

func partners(f *File, snap *cubelan.Snapshot, rf cube.RFAddress, typ cube.DeviceType, from, to uint8, moved map[cube.RFAddress]uint8) (left, joined int) {
	if from != 0 {
		left = cubeio.PartnerCount(cubeio.RoomMembers(snap, from, nil), rf, typ)
	}
	return left, cubeio.PartnerCount(joinMembers(f, snap, to, moved), rf, typ)
}

// MoveHalves are the two commands that move the backup's device rf from
// room from into room to (cubeio.MoveCommands): out leaves, and has no
// lines where there is nothing to leave, in joins the backup's layout of
// the new room.
func MoveHalves(f *File, snap *cubelan.Snapshot, rf cube.RFAddress, from, to uint8) (out, in engine.Command) {
	return moveHalves(f, snap, rf, from, to, nil)
}

// note keeps that the plan so far puts rf into room to.
func (p *Plan) note(rf cube.RFAddress, to uint8) {
	if p.moved == nil {
		p.moved = map[cube.RFAddress]uint8{}
	}
	p.moved[rf] = to
}

// moveHalves is MoveHalves after the moves in moved, planned before it.
func moveHalves(f *File, snap *cubelan.Snapshot, rf cube.RFAddress, from, to uint8, moved map[cube.RFAddress]uint8) (out, in engine.Command) {
	d, _ := f.Device(rf)
	out, in = cubeio.MoveCommands(snap, rf, d.Type, from, to, joinMembers(f, snap, to, moved), nil)
	out.Priority, in.Priority = engine.PriorityLow, engine.PriorityLow
	return out, in
}

// movesOf are the devices of present that a restore moves, the master
// the backup names for a room before the room's others, so that a room
// the moves fill gets it.
func movesOf(f *File, snap *cubelan.Snapshot, present []Device, opts PlanOptions) []Device {
	if opts.SkipSettings {
		return nil
	}
	var out []Device
	for _, d := range present {
		if c := snap.Config(d.RFAddress); c != nil && d.RoomID != c.RoomID && cubeio.Linkable(d.Type) {
			out = append(out, d)
		}
	}
	master := func(d Device) int {
		for _, r := range f.Rooms {
			if r.ID == d.RoomID && r.RFAddress == d.RFAddress {
				return 0
			}
		}
		return 1
	}
	slices.SortStableFunc(out, func(a, b Device) int { return master(a) - master(b) })
	return out
}

// planMoveStep is a move as one step (ByStep).
func (p *Plan) planMoveStep(f *File, snap *cubelan.Snapshot, want Device, cur cube.DeviceMeta) {
	name := want.Name
	if name == "" {
		name = cur.Name
	}
	rf, from := want.RFAddress, snap.Config(want.RFAddress).RoomID
	out, in := moveHalves(f, snap, rf, from, want.RoomID, p.moved)
	left, joined := partners(f, snap, rf, want.Type, from, want.RoomID, p.moved)
	p.note(rf, want.RoomID)
	in.Key = "restore:move:" + rf.String()
	p.Steps = append(p.Steps, Step{What: fmt.Sprintf("%s %q: move from room %d (%d partners) to room %d (%d partners)", rf, name, from, left, want.RoomID, joined),
		Command: in, Out: out, Kind: StepMove, Device: rf, From: from, Room: want.RoomID})
}

// MovedList is md, the Cube's room and device list, with rf in room to,
// as a move's step writes it once the links are sent: the room is made
// where the list has none, named as in the backup, and the masters of the
// rooms left and entered are settled (cubeio.SettleMasters), a room
// without one taking the backup's where that is its member. changed is
// false where the list names the room already.
func MovedList(f *File, md *cube.Metadata, rf cube.RFAddress, to uint8) (out *cube.Metadata, changed bool) {
	want, ok := f.Device(rf)
	if !ok {
		return md, false
	}
	cp := *md
	cp.Devices = slices.Clone(md.Devices)
	cp.Rooms = slices.Clone(md.Rooms)
	i := slices.IndexFunc(cp.Devices, func(d cube.DeviceMeta) bool { return d.RFAddress == rf })
	var from uint8
	if i < 0 {
		if want.Name == "" {
			return md, false // as the names, which list it only when the backup names it
		}
		cp.Devices = append(cp.Devices, cube.DeviceMeta{Type: want.Type, RFAddress: rf, Serial: want.Serial, Name: want.Name, RoomID: to})
	} else {
		from = cp.Devices[i].RoomID
		if from == to {
			return md, false
		}
		cp.Devices[i].RoomID = to
	}
	if to != 0 && !hasRoom(cp.Rooms, to) {
		name := f.RoomName(to)
		if name == "" {
			name = fmt.Sprintf("Room %d", to)
		}
		cp.Rooms = append(cp.Rooms, cube.RoomMeta{ID: to, Name: name})
	}
	for j, r := range cp.Rooms {
		if r.ID != to || r.RFAddress != 0 {
			continue
		}
		for _, b := range f.Rooms {
			if b.ID == to {
				cp.Rooms[j].RFAddress = b.RFAddress
			}
		}
	}
	cubeio.SettleMasters(&cp, from, to)
	return &cp, true
}

// SameState reports whether a shows the mode b names and, outside auto,
// which follows the week programme, its setpoint, and for a holiday its
// end.
func SameState(a, b *view.State) bool {
	switch {
	case a == nil || b == nil || a.Mode != b.Mode:
		return false
	case a.Mode == cube.ModeAuto:
		return true
	case !floatPtrEq(a.Setpoint, b.Setpoint):
		return false
	}
	return a.Mode != cube.ModeVacation || untilPtrEq(a.Until, b.Until)
}

// StateCommand is the command that brings the room, or for room 0 the
// device addressee, to s.
func StateCommand(addressee cube.RFAddress, room uint8, s *view.State) (engine.Command, error) {
	temp := 0.0
	if s.Setpoint != nil && s.Mode != cube.ModeAuto {
		temp = *s.Setpoint
	}
	var until cube.Until
	if s.Until != nil && s.Mode == cube.ModeVacation {
		until = *s.Until
	}
	m, err := cube.CmdSetTemperature(cube.SetpointTarget(addressee, room), temp, s.Mode, until)
	if err != nil {
		return engine.Command{}, err
	}
	key := "restore:state:" + addressee.String()
	if room != 0 {
		key = fmt.Sprintf("restore:state:room:%d", room)
	}
	return engine.Command{Key: key, Priority: engine.PriorityLow, Target: addressee, Lines: []cube.Message{m}}, nil
}

// planRoomStates is the state of a plan made ByStep: a room setpoint
// reaches every member, so a room has one step, and a device in no room
// its own. Where the backup's members differ, the majority holds, on a tie
// the master's. A boost is not restored.
func (p *Plan) planRoomStates(f *File, snap *cubelan.Snapshot, known map[cube.RFAddress]cube.DeviceMeta, present []Device, moving map[cube.RFAddress]bool) error {
	groups := map[uint8][]Device{}
	var loose []Device
	for _, d := range present {
		if d.Thermostat == nil && d.Wall == nil {
			continue
		}
		room := known[d.RFAddress].RoomID
		if c := snap.Config(d.RFAddress); c != nil {
			room = c.RoomID
		}
		if moving[d.RFAddress] {
			room = d.RoomID
		}
		if room == 0 {
			loose = append(loose, d)
			continue
		}
		groups[room] = append(groups[room], d)
	}
	for _, room := range slices.Sorted(maps.Keys(groups)) {
		if err := p.planRoomState(f, snap, room, groups[room]); err != nil {
			return err
		}
	}
	for _, d := range loose {
		if err := p.planRoomState(f, snap, 0, []Device{d}); err != nil {
			return err
		}
	}
	return nil
}

func (p *Plan) planRoomState(f *File, snap *cubelan.Snapshot, room uint8, devices []Device) error {
	var master cube.RFAddress
	for _, r := range f.Rooms {
		if r.ID == room {
			master = r.RFAddress
		}
	}
	var target *view.State
	best, bestMaster := 0, false
	for _, d := range devices {
		if d.State == nil || d.State.Mode == cube.ModeBoost {
			continue
		}
		n, hasMaster := 0, false
		for _, o := range devices {
			if SameState(o.State, d.State) {
				n++
				hasMaster = hasMaster || o.RFAddress == master
			}
		}
		if n > best || n == best && hasMaster && !bestMaster {
			target, best, bestMaster = d.State, n, hasMaster
		}
	}
	if target == nil {
		return nil
	}
	label := fmt.Sprintf("room %d", room)
	if room == 0 {
		label = fmt.Sprintf("%s %q", devices[0].RFAddress, devices[0].Name)
	}
	var members []cube.RFAddress
	var differs cube.RFAddress
	var shows *view.State
	known := false
	for _, d := range devices {
		members = append(members, d.RFAddress)
		now, ok := snap.State(d.RFAddress)
		if !ok || !now.Valid {
			continue
		}
		known = true
		if v := view.StateOf(now); shows == nil && !SameState(v, target) {
			differs, shows = d.RFAddress, v
		}
	}
	if !known {
		p.Notes = append(p.Notes, label+": no live state from the cube yet; mode and setpoint not compared")
		return nil
	}
	if shows == nil {
		return nil
	}
	cmd, err := StateCommand(differs, room, target)
	if err != nil {
		return fmt.Errorf("%s: state: %w", label, err)
	}
	what := fmt.Sprintf("%s: %s (now %s)", label, describeState(target.Mode, target.Setpoint, target.Until), describeState(shows.Mode, shows.Setpoint, shows.Until))
	st := p.add(what, cmd)
	st.Kind, st.Room, st.State, st.Members = StepState, room, target, members
	if room == 0 {
		st.Device = differs
	}
	return nil
}

type dayChange struct {
	day   cube.Weekday
	lines []cube.Message
}

// What a configuration radiogram carries of a radiator thermostat's (RT)
// and a wall thermostat's (WT) configuration, to compare.
func tempsOf(c *cube.ThermostatConfig) [7]float64 {
	return [7]float64{c.ComfortTemp, c.EcoTemp, c.MaxSetpoint, c.MinSetpoint, c.TempOffset, c.WindowOpenTemp, float64(c.WindowOpenMins)}
}

func valveOf(c *cube.ThermostatConfig) [6]int {
	return [6]int{int(c.BoostMinutes), int(c.BoostValvePct), int(c.DecalcDay), int(c.DecalcHour), int(c.MaxValvePct), int(c.ValveOffsetPct)}
}

func wallOf(c *cube.WallConfig) [6]float64 {
	return [6]float64{c.ComfortTemp, c.EcoTemp, c.MaxSetpoint, c.MinSetpoint, c.TempOffset, c.WindowOpenTemp}
}

func boostOf(c *cube.WallConfig) [2]int {
	return [2]int{int(c.BoostMinutes), int(c.BoostValvePct)}
}

func programDiff(t cube.Target, want, have, written cube.WeekProgram) ([]dayChange, error) {
	var out []dayChange
	for d := cube.Saturday; d <= cube.Friday; d++ {
		if len(want[d]) == 0 || slices.Equal(want[d], have[d]) && slices.Equal(want[d], written[d]) {
			continue
		}
		lines, err := cube.CmdSetDayProgram(t, d, want[d])
		if err != nil {
			return nil, fmt.Errorf("program %s: %w", d, err)
		}
		out = append(out, dayChange{day: d, lines: lines})
	}
	return out, nil
}

// Sender sends a step's command and waits for its result, as
// cubeio.Writer does.
type Sender interface {
	Do(ctx context.Context, cmd engine.Command, reread ...cube.RFAddress) engine.Result
}

// Run sends the plan's steps through the queue one after the other and
// returns one result per step; metadata writes are mirrored into the
// snapshot. It stops at the first failure; done, if not nil, is called
// after each step.
func (p *Plan) Run(ctx context.Context, w Sender, done func(i int, s Step, r engine.Result)) ([]engine.Result, error) {
	var out []engine.Result
	for i, s := range p.Steps {
		r := w.Do(ctx, s.Command)
		out = append(out, r)
		if done != nil {
			done(i, s, r)
		}
		if r.Err != nil {
			return out, fmt.Errorf("step %d (%s): %w", i+1, s.What, r.Err)
		}
	}
	return out, nil
}
