// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Configuration writes compared with the C line (AP RoomConfirm v1.0,
// Block 2). The Cube changes a device's C line only once the device has
// acknowledged a configuration write: in a test of 2026-11-15
// (docs/cube-protocol.md) a written day was in it exactly as sent within 17 s.
// So the follow-up's re-reads of the C line (followup.go) compare it with what
// was written, field by field: the preset temperatures,
// the offset and the window-open settings of 0x11, the boost,
// decalcification and valve settings of 0x12, and the days of the week
// programme of 0x10. Each written device is a write of its own,
// confirmed once its C line shows every field, and not confirmed after the
// follow-up's last re-read, about six minutes on: the same unconfirmed event as
// a setpoint's names the fields, and the device's confirmation holds them until
// a later C line shows them, a line at info then, or a newer write sets them.
// A write whose radiograms do not decode, a room group's among them,
// keeps the follow-up's "changed at all". A write that changes nothing,
// whose every radiogram decodes to values the C line held already before it,
// to a device with no configuration write still open, has its follow-up end at
// the first re-read (changesNothing, AP SteadyTests v1.12, Block 58, D59-B).

import (
	"context"
	"maps"
	"reflect"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// The fields of a C line that confirm a configuration write, as the API
// names the configuration's values; a day of the week programme is
// program.<day>, the second part of a long day program.<day>.2.
const (
	cfgComfort     = "comfort_temp"
	cfgEco         = "eco_temp"
	cfgMax         = "max_setpoint"
	cfgMin         = "min_setpoint"
	cfgOffset      = "temp_offset"
	cfgWindowTemp  = "window_open_temp"
	cfgWindowMins  = "window_open_minutes"
	cfgBoostMins   = "boost_minutes"
	cfgBoostValve  = "boost_valve_pct"
	cfgDecalcDay   = "decalc_day"
	cfgDecalcHour  = "decalc_hour"
	cfgMaxValve    = "max_valve_pct"
	cfgValveOffset = "valve_offset_pct"
	cfgProgram     = "program."
)

// wallFields are the fields a wall thermostat's C line holds, beside its
// week programme: no window-open time, decalcification or valve limits.
var wallFields = map[string]bool{cfgComfort: true, cfgEco: true, cfgMax: true, cfgMin: true, cfgOffset: true, cfgWindowTemp: true,
	cfgBoostMins: true, cfgBoostValve: true}

// programField is the field of a part of a day's programme.
func programField(p cube.DayProgramPart) string {
	f := cfgProgram + p.Day.String()
	if p.From > 0 {
		f += ".2"
	}
	return f
}

// sets reports whether a write of want sets field: a day's first part
// sets its second too, which it ends or another radiogram of the write
// sets.
func sets(want map[string]any, field string) bool {
	if _, ok := want[field]; ok {
		return true
	}
	first, second := strings.CutSuffix(field, ".2")
	_, ok := want[first]
	return second && ok
}

// configWant is what a configuration radiogram sets in a C line, by
// field, and the kind of write; false for one that does not decode or
// is no 0x10, 0x11 or 0x12.
func configWant(c cube.RadioCommand) (string, map[string]any, bool) {
	switch c.Command {
	case cube.RFSetTemperatures:
		t, err := c.Temperatures()
		if err != nil {
			return "", nil, false
		}
		return writeConfig, map[string]any{cfgComfort: t.Comfort, cfgEco: t.Eco, cfgMax: t.Max, cfgMin: t.Min, cfgOffset: t.Offset,
			cfgWindowTemp: t.WindowOpen, cfgWindowMins: t.WindowOpenMinutes}, true
	case cube.RFSetValveConfig:
		v, err := c.ValveSettings()
		if err != nil {
			return "", nil, false
		}
		return writeConfig, map[string]any{cfgBoostMins: v.BoostMinutes, cfgBoostValve: v.BoostValvePct, cfgDecalcDay: v.DecalcDay,
			cfgDecalcHour: v.DecalcHour, cfgMaxValve: v.MaxValvePct, cfgValveOffset: v.ValveOffsetPct}, true
	case cube.RFSetWeekProgram:
		p, err := c.DayProgram()
		if err != nil {
			return "", nil, false
		}
		return writeDays, map[string]any{programField(p): p}, true
	}
	return "", nil, false
}

// forDevice is want without the fields rf's C line does not hold.
func forDevice(snap *cubelan.Snapshot, rf cube.RFAddress, want map[string]any) map[string]any {
	c := snap.Config(rf)
	if c == nil || c.Wall == nil {
		return want
	}
	out := map[string]any{}
	for f, v := range want {
		if wallFields[f] || strings.HasPrefix(f, cfgProgram) {
			out[f] = v
		}
	}
	return out
}

// writtenConfig is t with the values of the configuration writes to rf
// still on their way, the older first: those the device's C line does not
// show yet and that are not past their last re-read, from when a write
// starts from what the device shows again (AP ConfigWrites v1.0, D3-A),
// and those a copy or a repair sent (noteSent). merged takes it, since
// each radiogram carries every value of its kind.
func (rt *runtime) writtenConfig(rf cube.RFAddress, t cube.ThermostatConfig) cube.ThermostatConfig {
	c := &rt.confirms
	c.mu.Lock()
	defer c.mu.Unlock()
	c.expireLocked()
	cfg := rt.client.Snapshot().Config(rf)
	c.settleLocked(cfg, rf)
	return c.appliedLocked(cfg, rf, t)
}

// appliedLocked is t with the values on their way to rf, whose C line's
// configuration is cfg.
func (c *confirmations) appliedLocked(cfg *cube.DeviceConfig, rf cube.RFAddress, t cube.ThermostatConfig) cube.ThermostatConfig {
	type set struct {
		at     time.Time
		fields []string
		want   map[string]any
	}
	var sets []set
	for _, w := range c.writes {
		if w.byConfig && !w.late && len(w.open[rf]) > 0 {
			sets = append(sets, set{w.at, w.open[rf], w.want})
		}
	}
	for _, n := range c.sent {
		if n.rf == rf {
			sets = append(sets, set{n.at, missingConfig(cfg, n.want), n.want})
		}
	}
	slices.SortStableFunc(sets, func(a, b set) int { return a.at.Compare(b.at) })
	for _, w := range sets {
		for _, f := range slices.Sorted(slices.Values(w.fields)) { // a long day's second part after its first
			setConfig(&t, f, w.want[f])
		}
	}
	return t
}

// setConfig sets field, a configuration field of configWant, to v in t.
func setConfig(t *cube.ThermostatConfig, field string, v any) {
	switch field {
	case cfgComfort:
		t.ComfortTemp = v.(float64)
	case cfgEco:
		t.EcoTemp = v.(float64)
	case cfgMax:
		t.MaxSetpoint = v.(float64)
	case cfgMin:
		t.MinSetpoint = v.(float64)
	case cfgOffset:
		t.TempOffset = v.(float64)
	case cfgWindowTemp:
		t.WindowOpenTemp = v.(float64)
	case cfgWindowMins:
		t.WindowOpenMins = v.(int)
	case cfgBoostMins:
		t.BoostMinutes = v.(int)
	case cfgBoostValve:
		t.BoostValvePct = v.(int)
	case cfgDecalcDay:
		t.DecalcDay = v.(cube.Weekday)
	case cfgDecalcHour:
		t.DecalcHour = v.(int)
	case cfgMaxValve:
		t.MaxValvePct = v.(int)
	case cfgValveOffset:
		t.ValveOffsetPct = v.(int)
	default:
		if p, ok := v.(cube.DayProgramPart); ok {
			day := t.WeekProgram[p.Day]
			t.WeekProgram[p.Day] = append(slices.Clone(day[:min(p.From, len(day))]), p.Points...)
		}
	}
}

// sentNote is what a copy or a repair set in a device's configuration,
// held until its C line shows it or pendingTimeout passed. Unlike a write
// of the API it is not reported (AP ConfigWrites v1.1, D5-A): the room
// checks pause while a write to a room is pending (roomConfirming), which
// a device just brought in would cause. The fields a newer write
// sets are taken out of want (replaceLocked).
type sentNote struct {
	rf   cube.RFAddress
	at   time.Time
	want map[string]any
	// claimed marks a note a follow-up began after (claimSent).
	claimed bool
}

// written is rf's configuration as its C line shows it, with the writes
// still on their way (writtenConfig); nil for none. The copy of a room's
// settings and the re-sent configuration are built from it.
func (rt *runtime) written(rf cube.RFAddress) *cube.DeviceConfig {
	c := rt.client.Snapshot().Config(rf)
	if c == nil {
		return nil
	}
	return overlaid(c, func(t cube.ThermostatConfig) cube.ThermostatConfig { return rt.writtenConfig(rf, t) })
}

// overlaid is c with its settings as apply leaves them.
func overlaid(c *cube.DeviceConfig, apply func(cube.ThermostatConfig) cube.ThermostatConfig) *cube.DeviceConfig {
	out := *c
	switch {
	case c.Thermostat != nil:
		t := apply(*c.Thermostat)
		out.Thermostat = &t
	case c.Wall != nil:
		w := *c.Wall
		t := apply(cube.ThermostatConfig{ComfortTemp: w.ComfortTemp, EcoTemp: w.EcoTemp, MaxSetpoint: w.MaxSetpoint,
			MinSetpoint: w.MinSetpoint, TempOffset: w.TempOffset, WindowOpenTemp: w.WindowOpenTemp, BoostMinutes: w.BoostMinutes,
			BoostValvePct: w.BoostValvePct, WeekProgram: w.WeekProgram})
		w.ComfortTemp, w.EcoTemp, w.MaxSetpoint, w.MinSetpoint = t.ComfortTemp, t.EcoTemp, t.MaxSetpoint, t.MinSetpoint
		w.TempOffset, w.WindowOpenTemp = t.TempOffset, t.WindowOpenTemp
		w.BoostMinutes, w.BoostValvePct, w.WeekProgram = t.BoostMinutes, t.BoostValvePct, t.WeekProgram
		out.Wall = &w
	}
	return &out
}

// onWay is what rf has not shown of the writes to it, for an answer that
// shows the values written (written, which settles the writes first):
// pending names the fields still on their way, a copy's or a repair's
// among them, unconfirmed those past their write's deadline that nothing
// newer is bringing, and state holds the values of the pending ones the L
// entry shows, the key lock and the display mode. Each list is sorted and
// names a field once.
func (rt *runtime) onWay(rf cube.RFAddress) (pending, unconfirmed []string, state map[string]any) {
	cfg := rt.client.Snapshot().Config(rf)
	c := &rt.confirms
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.onWayLocked(cfg, rf)
}

// valueOnWay says whether a write of field is on its way to rf, and the
// value it brings (nil where rf holds no such field): both from one read
// of the writes, so that a confirmation arriving between two reads cannot
// be taken for another value.
func (rt *runtime) valueOnWay(rf cube.RFAddress, field string) (value any, onWay bool) {
	cfg := rt.client.Snapshot().Config(rf)
	c := &rt.confirms
	c.mu.Lock()
	defer c.mu.Unlock()
	c.expireLocked()
	c.settleLocked(cfg, rf)
	pending, _, state := c.onWayLocked(cfg, rf)
	if !slices.ContainsFunc(pending, func(p string) bool { return p == field || p == field+".2" }) {
		return nil, false
	}
	if v, ok := state[field]; ok {
		return v, true
	}
	if cfg != nil {
		value, _ = configValue(overlaid(cfg, func(t cube.ThermostatConfig) cube.ThermostatConfig { return c.appliedLocked(cfg, rf, t) }), field)
	}
	return value, true
}

func (c *confirmations) onWayLocked(cfg *cube.DeviceConfig, rf cube.RFAddress) (pending, unconfirmed []string, state map[string]any) {
	state = map[string]any{}
	for _, w := range c.writes {
		fields := w.open[rf]
		if w.late {
			unconfirmed = append(unconfirmed, fields...)
			continue
		}
		pending = append(pending, fields...)
		if !w.byConfig {
			for _, f := range fields {
				state[f] = w.want[f]
			}
		}
	}
	for _, n := range c.sent {
		if n.rf == rf {
			pending = append(pending, missingConfig(cfg, n.want)...)
		}
	}
	slices.Sort(pending)
	slices.Sort(unconfirmed)
	pending, unconfirmed = slices.Compact(pending), slices.Compact(unconfirmed)
	unconfirmed = slices.DeleteFunc(unconfirmed, func(f string) bool { return slices.Contains(pending, f) })
	return pending, unconfirmed, state
}

// expireLocked drops the notes older than pendingTimeout.
func (c *confirmations) expireLocked() {
	now := time.Now()
	c.sent = slices.DeleteFunc(c.sent, func(n sentNote) bool { return now.After(n.at.Add(pendingTimeout)) })
}

// settleLocked ends what a copy or a repair replaced of the writes to rf
// before it, once cfg, its C line's configuration, shows the value the
// copy or the repair sent in its place: the replaced one does not come any
// more. Until then an earlier write stays as it is, one not confirmed
// too, since the device may take neither. A write of the same value is
// left to its own confirmation (judgeConfig).
func (c *confirmations) settleLocked(cfg *cube.DeviceConfig, rf cube.RFAddress) {
	for i, n := range c.sent {
		if n.rf != rf {
			continue
		}
		shown := maps.Clone(n.want)
		for _, f := range missingConfig(cfg, n.want) {
			delete(shown, f)
		}
		replaced := func(want map[string]any) func(string) bool {
			return func(f string) bool {
				v, same := shown[f]
				return sets(shown, f) && !(same && reflect.DeepEqual(v, want[f]))
			}
		}
		for _, o := range c.sent[:i] {
			if o.rf == rf {
				old := replaced(o.want)
				maps.DeleteFunc(o.want, func(f string, _ any) bool { return old(f) })
			}
		}
		c.writes = slices.DeleteFunc(c.writes, func(w *confirmWrite) bool {
			fields, open := w.open[rf]
			if !open || !w.byConfig || w.at.After(n.at) {
				return false
			}
			if fields = slices.DeleteFunc(fields, replaced(w.want)); len(fields) > 0 {
				w.open[rf] = fields
				return false
			}
			delete(w.open, rf)
			return len(w.open) == 0
		})
	}
}

// noteSent holds what the configuration lines of a copy or a repair set,
// for the writes built before the C lines show it (writtenConfig).
func (rt *runtime) noteSent(lines []cube.Message) {
	snap := rt.client.Snapshot()
	c := &rt.confirms
	c.mu.Lock()
	defer c.mu.Unlock()
	c.expireLocked()
	for _, m := range lines {
		rc, err := cube.ParseRadioCommand(m.Data)
		if m.Type != 's' || err != nil {
			continue
		}
		if _, want, ok := configWant(rc); ok {
			rf := rc.Target.RFAddress
			c.sent = append(c.sent, sentNote{rf: rf, at: time.Now(), want: forDevice(snap, rf, want)})
		}
	}
}

// sentValues are what copies and repairs sent to rf and still hold, a
// field's later value over its earlier one; nil for none.
func (rt *runtime) sentValues(rf cube.RFAddress) map[string]any {
	c := &rt.confirms
	c.mu.Lock()
	defer c.mu.Unlock()
	c.expireLocked()
	var out map[string]any
	for _, n := range c.sent {
		if n.rf != rf {
			continue
		}
		if out == nil {
			out = map[string]any{}
		}
		for f := range n.want {
			delete(out, f+".2") // a day sent anew replaces its second part too
		}
		maps.Copy(out, n.want)
	}
	return out
}

// sentUnshown reports whether rf's C line does not show yet everything a
// copy or a repair sent to it: the follow-up waits for that too, though no
// write is reported for it.
func (rt *runtime) sentUnshown(rf cube.RFAddress) bool {
	want := rt.sentValues(rf)
	return len(missingConfig(rt.client.Snapshot().Config(rf), want)) > 0
}

// claimSent reports whether a copy or a repair sent to rf since its last
// follow-up began: the one beginning now is theirs.
func (rt *runtime) claimSent(rf cube.RFAddress) bool {
	c := &rt.confirms
	c.mu.Lock()
	defer c.mu.Unlock()
	claimed := false
	for i := range c.sent {
		if n := &c.sent[i]; n.rf == rf && !n.claimed {
			n.claimed, claimed = true, true
		}
	}
	return claimed
}

// configValue is field's value in c, a device's configuration from its C
// line, a day's programme for a day's field; false where it holds none.
func configValue(c *cube.DeviceConfig, field string) (any, bool) {
	if c == nil {
		return nil, false
	}
	if name, ok := strings.CutPrefix(field, cfgProgram); ok {
		var day cube.Weekday
		if day.UnmarshalText([]byte(strings.TrimSuffix(name, ".2"))) != nil {
			return nil, false
		}
		switch {
		case c.Thermostat != nil:
			return c.Thermostat.WeekProgram[day], true
		case c.Wall != nil:
			return c.Wall.WeekProgram[day], true
		}
		return nil, false
	}
	if t := c.Thermostat; t != nil {
		v, ok := map[string]any{cfgComfort: t.ComfortTemp, cfgEco: t.EcoTemp, cfgMax: t.MaxSetpoint, cfgMin: t.MinSetpoint,
			cfgOffset: t.TempOffset, cfgWindowTemp: t.WindowOpenTemp, cfgWindowMins: t.WindowOpenMins, cfgBoostMins: t.BoostMinutes,
			cfgBoostValve: t.BoostValvePct, cfgDecalcDay: t.DecalcDay, cfgDecalcHour: t.DecalcHour, cfgMaxValve: t.MaxValvePct,
			cfgValveOffset: t.ValveOffsetPct}[field]
		return v, ok
	}
	if w := c.Wall; w != nil {
		v, ok := map[string]any{cfgComfort: w.ComfortTemp, cfgEco: w.EcoTemp, cfgMax: w.MaxSetpoint, cfgMin: w.MinSetpoint,
			cfgOffset: w.TempOffset, cfgWindowTemp: w.WindowOpenTemp, cfgBoostMins: w.BoostMinutes, cfgBoostValve: w.BoostValvePct}[field]
		return v, ok
	}
	return nil, false
}

// missingConfig are the fields of want that c, a C line's configuration,
// does not show, in order; every field without one.
func missingConfig(c *cube.DeviceConfig, want map[string]any) []string {
	var out []string
	for _, f := range slices.Sorted(maps.Keys(want)) {
		v, ok := configValue(c, f)
		switch p, part := want[f].(cube.DayProgramPart); {
		case !ok:
			out = append(out, f)
		case part:
			if day, _ := v.(cube.DayProgram); !p.Shown(day) {
				out = append(out, f)
			}
		case v != want[f]:
			out = append(out, f)
		}
	}
	return out
}

// configShown is what c, a C line's configuration, shows of fields, as
// the API names the values.
func configShown(c *cube.DeviceConfig, fields []string) map[string]any {
	out := map[string]any{}
	for _, f := range fields {
		v, ok := configValue(c, f)
		if !ok {
			continue
		}
		if d, isDay := v.(cube.Weekday); isDay {
			v = d.String()
		}
		out[f] = v
	}
	return out
}

// combineAnswers is the answer of two writes as one: pending where
// either is, "" for neither.
func combineAnswers(a, b string) string {
	switch {
	case a == confirmPending || b == confirmPending:
		return confirmPending
	case a == "":
		return b
	}
	return a
}

// configConfirm starts confirming the configuration lines the Cube took
// for rf by its C line, one write of each kind: the presets and valve
// settings as config, the days as program. It returns the answer, ""
// where no line is one the C line confirms. Before is rf's configuration
// from before the write: where each line decodes, it held every value
// already, the C line still does and no configuration write to rf is
// open, the write changes nothing, and its follow-up ends early.
func (rt *runtime) configConfirm(ctx context.Context, rf cube.RFAddress, lines []cube.Message, target string, room uint8, before *cube.DeviceConfig) string {
	snap := rt.client.Snapshot()
	awaited := rt.confirms.awaitsConfig(rf) // before this write replaces them
	nothing := len(lines) > 0
	byWhat := map[string]map[string]any{}
	for _, m := range lines {
		c, err := cube.ParseRadioCommand(m.Data)
		if err != nil || m.Type != 's' {
			nothing = false
			continue
		}
		what, want, ok := configWant(c)
		if !ok {
			nothing = false
			continue
		}
		want = forDevice(snap, rf, want)
		if len(want) == 0 || len(missingConfig(before, want)) > 0 {
			nothing = false
		}
		if byWhat[what] == nil {
			byWhat[what] = map[string]any{}
		}
		maps.Copy(byWhat[what], want)
	}
	answer := ""
	for _, what := range slices.Sorted(maps.Keys(byWhat)) {
		if want := byWhat[what]; len(want) > 0 {
			w := &confirmWrite{what: what, byConfig: true, target: target, room: room, source: "api", command: commandOf(ctx), want: want}
			answer = combineAnswers(answer, rt.beginConfirm(w, []cube.RFAddress{rf}))
		}
	}
	if nothing && !awaited && answer == confirmConfirmed {
		rt.follow.changesNothing(rf)
	}
	return answer
}

// proxyConfigConfirm starts confirming a LAN proxy client's configuration
// radiogram whose payload decodes, by the C line of each device it
// reaches: each visible thermostat of the room for a room-flagged one. A
// device whose C line shows it already, with no configuration write to it
// open, is one it changes nothing for, whose follow-up ends early
// (changesNothing).
func (rt *runtime) proxyConfigConfirm(c cube.RadioCommand) {
	what, want, ok := configWant(c)
	if !ok {
		return
	}
	devices, target, room := []cube.RFAddress{c.Target.RFAddress}, "device:"+c.Target.RFAddress.String(), uint8(0)
	if c.Target.Room {
		radiators, walls := roomThermostats(rt, c.Target.RoomID)
		devices, target, room = append(radiators, walls...), roomTarget(c.Target.RoomID), c.Target.RoomID
	}
	snap := rt.client.Snapshot()
	for _, rf := range devices {
		if w := forDevice(snap, rf, want); len(w) > 0 {
			awaited := rt.confirms.awaitsConfig(rf) // before this write replaces them
			answer := rt.beginConfirm(&confirmWrite{what: what, byConfig: true, target: target, room: room, source: "proxy", want: w}, []cube.RFAddress{rf})
			if !awaited && answer == confirmConfirmed {
				rt.follow.changesNothing(rf)
			}
		}
	}
}

// configCheck is how a device's C line compared with the configuration
// writes to it: expected, some were open and not yet judged; waiting,
// some of those are still not shown; failed, the last re-read judged some
// not confirmed. The events are the lines to emit, made from late and due
// (configEvents).
type configCheck struct {
	expected, waiting, failed bool
	events                    []event
	late, due                 []confirmReport
}

// checkConfig compares the open configuration writes to rf with its C
// line, at a re-read of the follow-up and at each config event: a write
// it shows is done, with a line at info where it was not confirmed
// before; at the follow-up's last re-read (end) the rest are not
// confirmed, a warning each.
func (s *Server) checkConfig(rt *runtime, rf cube.RFAddress, end bool) configCheck {
	out := s.judgeConfig(rt, rf, end)
	s.configEvents(rt, &out)
	return out
}

// judgeConfig is checkConfig without the events, which configEvents makes
// once the follow-up's lock is released (followUpStep holds it here).
func (s *Server) judgeConfig(rt *runtime, rf cube.RFAddress, end bool) configCheck {
	snap := rt.client.Snapshot()
	c := &rt.confirms
	var out configCheck
	var late, due []confirmReport
	c.mu.Lock()
	c.settleLocked(snap.Config(rf), rf)
	c.writes = slices.DeleteFunc(c.writes, func(w *confirmWrite) bool {
		fields, open := w.open[rf]
		if !open || !w.byConfig {
			return false
		}
		out.expected = out.expected || !w.late
		if m := w.missingOf(snap, rf, fields, cubeSpan{}); len(m) > 0 { // a configuration has no time
			w.open[rf] = m
			switch {
			case w.late:
			case end:
				w.late, out.failed = true, true
				due = append(due, report(w, rf))
			default:
				out.waiting = true
			}
			return false
		}
		if w.late {
			late = append(late, report(w, rf))
		}
		delete(w.open, rf)
		w.shown++
		return len(w.open) == 0
	})
	c.mu.Unlock()
	out.late, out.due = late, due
	return out
}

// configEvents makes the lines of what judgeConfig judged.
func (s *Server) configEvents(rt *runtime, out *configCheck) {
	for _, r := range out.due {
		out.events = append(out.events, s.unconfirmed(rt, r))
	}
	for _, r := range out.late {
		out.events = append(out.events, s.confirmedLate(rt, r))
	}
	out.late, out.due = nil, nil
}
