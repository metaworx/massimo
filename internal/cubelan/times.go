// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubelan

import (
	"fmt"
	"slices"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// StateTimes says how old a device's state values are. The Cube repeats
// every value in each L line and keeps no times itself, so the times
// are those at which the snapshot saw a value appear: a value that
// changed, or that was there when the server first connected. A device
// that reports the same value again leaves its time alone, and a time
// from the first connection means the value may be older. A reconnect
// keeps the times of values that did not change.
type StateTimes struct {
	// Changed is when the device's L entry last changed in any way: the
	// closest a client gets to the device's last transmission. The Cube
	// writes a new setpoint into the entry when the device acknowledges a
	// set-temperature command, not before.
	Changed time.Time
	// Fields is, per value (named as in the API's state object: mode,
	// setpoint, actual_temp, valve_pct, window_open, until, battery_low,
	// error, failed_radiogram, link_error, panel_locked, display_actual),
	// when its current value appeared. Only the values the device has are
	// present.
	Fields map[string]time.Time
	// Changes is, per value of Fields, whether its time is that of a
	// change from an earlier value the snapshot saw for the device, and
	// not one the device made by itself: false for a value's first
	// sighting (a new device's, one there when the server first
	// connected, an entry's that got its values late or got them back
	// after it had none); for the mode with which a boost ends, and its
	// setpoint where that is the one from before the boost; and for the
	// mode, setpoint and until with which a holiday ends at its until
	// (AP RoomMajority, D3-A: a change made at a device is the newest
	// wish, and these are no one's). Fields' times are the same either
	// way.
	Changes map[string]bool
	// Ended is, per value of Fields, whether it is one the device set by
	// itself as its current value appeared: the mode with which a boost
	// ends, and its setpoint where that is the one from before the boost
	// (or that is not known); the mode, setpoint and until with which a
	// holiday ends at its until. Changes is false for these too, as it is
	// for a value's first sighting; Ended tells the two apart. A boost
	// left early by a press at the device reads as ended too: the entry
	// does not tell it.
	Ended map[string]bool
	// ModeBeforeBoost is the mode the device had when its boost began,
	// named as Fields' mode is: auto, manual or vacation. A mode sent to
	// the device that it does not show yet (NoteSentMode) is that mode;
	// else the entry right before the boost gives it, one out of date
	// too, with its last report's mode. It is "" where neither says one,
	// or where the snapshot saw the boost first in a connection's greeting
	// or after a hold, neither of which says when it began, and where one
	// of those finds a boost longer than the longest after the one seen
	// began, which is then another (AP SetpointModes v1.0, Block 2; v1.4,
	// Block 7). Outside a boost it says nothing.
	ModeBeforeBoost string
	// ReportedBeforeBoost is the mode the device's entry showed as the
	// boost began, named as Fields' mode is. It differs from
	// ModeBeforeBoost where a mode sent was not shown yet, and the device
	// then began its boost in the one or the other: nothing tells whether
	// it took the write (BoostBeganIn). It is "" where the entry said
	// none, and where the snapshot did not see the boost begin.
	ReportedBeforeBoost string

	// sent is the mode last sent to the device that it may not show yet.
	sent sentMode

	// boostFrom is the setpoint from before the device's boost, as
	// stateValues renders it, and boostKnown whether it is known.
	boostFrom  string
	boostKnown bool
	// boostSeen is when the snapshot first saw the device's boost.
	boostSeen time.Time
}

// sentMode is a mode a write sent to a device, kept while the device may
// not show it yet: a device's mode lags the write. The zero value is none.
type sentMode struct {
	mode  string    // named as Fields' mode is
	until time.Time // the end of the write's confirmation window
	// known are the modes the device reported or was sent before: a report
	// of another one is a change made elsewhere. "" among them stands for
	// the mode before the write, where its entry then had none.
	known []string
}

// BoostBeganIn reports whether the device's boost may have begun in mode,
// named as Fields' mode is and not "": the one its entry showed, or one
// sent to it that it did not show yet.
func (t StateTimes) BoostBeganIn(mode string) bool {
	return mode == t.ModeBeforeBoost || mode == t.ReportedBeforeBoost
}

// openAt reports whether there is one, its window not over at now.
func (m sentMode) openAt(now time.Time) bool { return m.mode != "" && !now.After(m.until) }

// report drops m where the device's reported mode, was before and is now,
// changes to the one sent, which it shows then, or to one not known,
// which was set elsewhere; but the first such one, where the mode before
// the write is still open, is that mode. A boost, and an entry without a
// mode, say neither.
func (m *sentMode) report(was, is string) {
	if m.mode == "" || is == was || is == "" || is == cube.ModeBoost.String() {
		return
	}
	open := slices.Index(m.known, "")
	switch {
	case is == m.mode:
	case slices.Contains(m.known, is):
		return
	case open >= 0:
		m.known[open] = is
		return
	}
	*m = sentMode{}
}

// NoteSentMode notes that a write the Cube took at at sent rf mode, which
// rf has until until, the end of the write's confirmation window, to show.
// A boost that begins before it does keeps mode as the one before it
// (StateTimes.ModeBeforeBoost). A boost sent keeps what was noted, and
// where rf still reports an earlier boost, so that no entry will show this
// one begin, it takes that mode at once, and the longest boost counts from
// at (AP SetpointModes v1.4, Block 7). A device without an entry is passed
// over.
func (s *Snapshot) NoteSentMode(rf cube.RFAddress, mode cube.Mode, at, until time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	t, ok := s.times[rf]
	if !ok {
		return
	}
	shows, open := stateValues(s.states[rf])["mode"], t.sent.openAt(at)
	if mode == cube.ModeBoost {
		if shows == cube.ModeBoost.String() {
			t.boostSeen = at
			if open {
				t.ModeBeforeBoost = t.sent.mode
			}
		}
		return
	}
	var known []string
	switch {
	case open:
		known = append(slices.Clone(t.sent.known), t.sent.mode)
		if shows != "" { // an entry without a mode adds nothing to these
			known = append(known, shows)
		}
	case shows == mode.String(): // shown already
		t.sent = sentMode{}
		return
	default:
		known = []string{shows}
	}
	if shows == cube.ModeBoost.String() {
		known = append(known, t.ModeBeforeBoost) // the boost ends in it
	}
	slices.Sort(known)
	t.sent = sentMode{mode: mode.String(), until: until, known: slices.Compact(known)}
}

// holidayGrace is how far after the moment a holiday's end may lie for
// the holiday's leaving to count as its end by its until: the devices
// keep the end in half hours, and their clock may be a little ahead of
// the Cube's, or of this host's where the Cube's is not known.
const holidayGrace = 30 * time.Minute

// longestBoost is the longest boost time a thermostat can be configured
// with.
const longestBoost = 60 * time.Minute

// holidayOver reports whether a holiday's end has passed at the Cube's
// time at now (cubeClockLocked), or at this host's local time where the
// Cube's is not known, within holidayGrace.
func (s *Snapshot) holidayOver(until cube.Until, now time.Time) bool {
	if cubeNow, ok := s.cubeClockLocked(now); ok {
		return !until.Time(time.UTC).After(cubeNow.Add(holidayGrace))
	}
	return !until.Time(time.Local).After(now.Add(holidayGrace))
}

// noOnes reports whether the value k, now v, is one the device set by
// itself between old and st, seen at now, with s.mu held: the mode with
// which a boost ends, and its setpoint where it is the one from before
// the boost (or that is not known), since a person who ends a boost by
// turning the wheel sets another; the mode, setpoint and until with
// which a holiday ends at its until.
func (s *Snapshot) noOnes(t *StateTimes, old, st cube.DeviceState, k, v string, now time.Time) bool {
	switch {
	case old.Mode == st.Mode:
		return false
	case old.Mode == cube.ModeBoost:
		return k == "mode" || k == "setpoint" && (!t.boostKnown || v == t.boostFrom)
	case old.Mode == cube.ModeVacation && old.Until != nil && s.holidayOver(*old.Until, now):
		return k == "mode" || k == "setpoint" || k == "until"
	}
	return false
}

// stateValues renders the values of a state for comparison, keyed by
// their API names; an entry without valid state has none, but for one
// out of date, whose values are its last report's and keep their times.
func stateValues(st cube.DeviceState) map[string]string {
	v := map[string]string{}
	if !st.Valid && !st.OutOfDate {
		return v
	}
	v["mode"] = st.Mode.String()
	v["battery_low"] = fmt.Sprint(st.BatteryLow)
	v["error"] = fmt.Sprint(st.Error)
	if st.FailedRadiogram != nil {
		v["failed_radiogram"] = st.FailedRadiogram.String()
	}
	v["link_error"] = fmt.Sprint(st.LinkError)
	v["panel_locked"] = fmt.Sprint(st.PanelLocked)
	if st.Setpoint != nil {
		v["setpoint"] = fmt.Sprint(*st.Setpoint)
	}
	if st.ActualTemp != nil {
		v["actual_temp"] = fmt.Sprint(*st.ActualTemp)
	}
	if st.ValvePct != nil {
		v["valve_pct"] = fmt.Sprint(*st.ValvePct)
	}
	if st.WindowOpen != nil {
		v["window_open"] = fmt.Sprint(*st.WindowOpen)
	}
	if st.Until != nil {
		v["until"] = st.Until.String()
	}
	if st.DisplayActual != nil {
		v["display_actual"] = fmt.Sprint(*st.DisplayActual)
	}
	return v
}

// noteTimesLocked updates the times of a device from its previous
// state (had says whether there was one) to its new one.
func (s *Snapshot) noteTimesLocked(old cube.DeviceState, had bool, st cube.DeviceState, now time.Time) {
	t, ok := s.times[st.RFAddress]
	if !ok {
		t = &StateTimes{Fields: map[string]time.Time{}, Changes: map[string]bool{}, Ended: map[string]bool{}}
		s.times[st.RFAddress] = t
	}
	// A greeting's entry, or the first after a hold, may be of a boost
	// the snapshot did not see begin, the same bytes as before included.
	unseen := s.greeting || s.held
	if unseen && st.Mode == cube.ModeBoost && now.Sub(t.boostSeen) > longestBoost {
		t.ModeBeforeBoost, t.ReportedBeforeBoost = "", ""
	}
	if had && ok && sameState(old, st) {
		return
	}
	t.Changed = now
	var before map[string]string
	if had {
		before = stateValues(old)
	}
	after := stateValues(st)
	for k, v := range after {
		if _, seen := t.Fields[k]; !seen || before[k] != v {
			t.Fields[k] = now
			_, earlier := before[k]
			ended := s.noOnes(t, old, st, k, v, now)
			t.Changes[k] = seen && earlier && !ended
			t.Ended[k] = had && ended
		}
	}
	if st.Mode == cube.ModeBoost && (!had || old.Mode != cube.ModeBoost) {
		t.boostFrom, t.boostKnown = before["setpoint"], had && before["setpoint"] != ""
	}
	// From before, not old.Mode: an invalid entry reads as auto there.
	// A boost that goes on keeps what its beginning gave.
	if st.Mode == cube.ModeBoost && before["mode"] != cube.ModeBoost.String() {
		t.ModeBeforeBoost, t.ReportedBeforeBoost, t.boostSeen = before["mode"], before["mode"], now
		if t.sent.openAt(now) {
			t.ModeBeforeBoost = t.sent.mode
		}
		if unseen {
			t.ModeBeforeBoost, t.ReportedBeforeBoost = "", ""
		}
	}
	t.sent.report(before["mode"], after["mode"])
	for k := range t.Fields {
		if _, ok := after[k]; !ok {
			delete(t.Fields, k)
			delete(t.Changes, k)
			delete(t.Ended, k)
		}
	}
}

// Times returns the times of a device's state values, or false when the
// Cube sent no state for it.
func (s *Snapshot) Times(rf cube.RFAddress) (StateTimes, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	t, ok := s.times[rf]
	if !ok {
		return StateTimes{}, false
	}
	cp := StateTimes{Changed: t.Changed, Fields: make(map[string]time.Time, len(t.Fields)), Changes: make(map[string]bool, len(t.Changes)),
		Ended: make(map[string]bool, len(t.Ended)), ModeBeforeBoost: t.ModeBeforeBoost, ReportedBeforeBoost: t.ReportedBeforeBoost}
	for k, v := range t.Fields {
		cp.Fields[k] = v
	}
	for k, v := range t.Changes {
		cp.Changes[k] = v
	}
	for k, v := range t.Ended {
		cp.Ended[k] = v
	}
	return cp, true
}

// Since is when the snapshot first heard from the Cube: a time equal to
// it in StateTimes means the value was already there and may be older.
func (s *Snapshot) Since() time.Time {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.since
}

// keptTemp is a thermostat's last measured temperature and when it
// appeared.
type keptTemp struct {
	value float64
	at    time.Time
}

// keepTempLocked gives a thermostat's entry that reports no measured
// temperature its last one, and reports whether it did. A radiator
// thermostat sends its temperature only now and then, and its entry
// carries 0 in between; on vacation those bytes hold the end date. The
// last value stays, with the time it appeared, until a new one comes:
// its age says how old it is.
func (s *Snapshot) keepTempLocked(st *cube.DeviceState) bool {
	if !st.Valid || st.ActualTemp != nil || !st.Type.IsThermostat() {
		return false
	}
	k, ok := s.lastTemp[st.RFAddress]
	if !ok {
		return false
	}
	v := k.value
	st.ActualTemp = &v
	return true
}

// noteTempLocked records a thermostat's measured temperature after its
// times were noted: a kept one keeps the time it first appeared, a
// reported one becomes the one to keep.
func (s *Snapshot) noteTempLocked(st cube.DeviceState, kept bool) {
	t := s.times[st.RFAddress]
	switch {
	case kept && t != nil:
		t.Fields["actual_temp"] = s.lastTemp[st.RFAddress].at
	case st.ActualTemp != nil && t != nil:
		s.lastTemp[st.RFAddress] = keptTemp{value: *st.ActualTemp, at: t.Fields["actual_temp"]}
	}
}
