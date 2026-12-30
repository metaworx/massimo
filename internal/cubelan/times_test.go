// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubelan

import (
	"encoding/base64"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// entry is an L line with one radiator thermostat entry for 0a010d:
// valid, manual, setpoint and valve as given, measured temperature in
// tenths (0 = not reported).
func entry(setpoint float64, valve int, actualTenths int) cube.Message {
	return entryIn(cube.ModeManual, setpoint, valve, actualTenths)
}

// entryIn is entry in the mode given.
func entryIn(mode cube.Mode, setpoint float64, valve int, actualTenths int) cube.Message {
	return entryOf(0x12, mode, setpoint, valve, actualTenths)
}

// entryOf is entryIn with the flags given: 0x12 valid and initialized,
// 0x02 out of date, 0 neither.
func entryOf(flags byte, mode cube.Mode, setpoint float64, valve int, actualTenths int) cube.Message {
	b := []byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, flags, byte(mode), byte(valve), byte(setpoint * 2), byte(actualTenths >> 8), byte(actualTenths), 0}
	return cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(b)}
}

// listedFirst is the fixture's L line with the entry of e, one of
// entry's, in place of its first, which is 0a010d's.
func listedFirst(list, e cube.Message) cube.Message {
	raw, _ := base64.StdEncoding.DecodeString(list.Data)
	mine, _ := base64.StdEncoding.DecodeString(e.Data)
	list.Data = base64.StdEncoding.EncodeToString(append(mine, raw[12:]...))
	return list
}

func TestStateTimes(t *testing.T) {
	t.Parallel()
	lines := cubewatch.Greeting(t)
	t0 := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	s := newSnapshot()
	for _, m := range lines {
		if err := s.Apply(m, t0); err != nil {
			t.Fatal(err)
		}
	}
	if s.Since() != t0 {
		t.Fatalf("since %v", s.Since())
	}
	// Not reported yet: a time for the entry, none for values.
	tm, ok := s.Times(0x0a010d)
	if !ok || tm.Changed != t0 || len(tm.Fields) != 0 {
		t.Fatalf("before the report %+v %v", tm, ok)
	}
	t1 := t0.Add(time.Hour)
	s.Apply(entry(21, 30, 205), t1)
	tm, _ = s.Times(0x0a010d)
	for _, k := range []string{"mode", "setpoint", "valve_pct", "actual_temp", "battery_low"} {
		if tm.Fields[k] != t1 {
			t.Errorf("%s at %v", k, tm.Fields[k])
		}
	}
	// The same entry again moves nothing.
	t2 := t1.Add(time.Hour)
	s.Apply(entry(21, 30, 205), t2)
	if tm, _ = s.Times(0x0a010d); tm.Changed != t1 || tm.Fields["setpoint"] != t1 {
		t.Fatalf("repeated entry %+v", tm)
	}
	// The valve moves and the temperature is not reported: only the
	// valve is new; the measured temperature stays, with its time.
	t3 := t2.Add(time.Hour)
	s.Apply(entry(21, 50, 0), t3)
	tm, _ = s.Times(0x0a010d)
	if tm.Changed != t3 || tm.Fields["valve_pct"] != t3 || tm.Fields["setpoint"] != t1 || tm.Fields["mode"] != t1 {
		t.Fatalf("valve change %+v", tm)
	}
	if st, _ := s.State(0x0a010d); st.ActualTemp == nil || *st.ActualTemp != 20.5 || tm.Fields["actual_temp"] != t1 {
		t.Fatalf("the last temperature is not kept: %+v at %v", st.ActualTemp, tm.Fields["actual_temp"])
	}
	// A reconnect keeps the times of unchanged values.
	s.beginGreeting()
	for _, m := range lines {
		if m.Type != 'L' {
			s.Apply(m, t3.Add(time.Hour))
		}
	}
	s.Apply(listedFirst(lines[len(lines)-1], entry(21, 50, 0)), t3.Add(time.Hour))
	if tm, _ = s.Times(0x0a010d); tm.Changed != t3 || tm.Fields["valve_pct"] != t3 {
		t.Fatalf("after the reconnect %+v", tm)
	}
	if _, ok := s.Times(0xabcdef); ok {
		t.Fatal("times for an unknown device")
	}
}

// The greeting's lines arrive one after the other, the L line last; its
// values still carry exactly the time of the first line, the Cube's
// observed_since, while a later L line carries its own time.
func TestFirstDeviceListCarriesObservedSince(t *testing.T) {
	t.Parallel()
	lines := cubewatch.Greeting(t)
	t0 := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	s := newSnapshot()
	s.beginGreeting()
	at := t0
	for _, m := range lines {
		if m.Type == 'L' {
			// 0a010d, the first entry, as reported, so that it has values.
			m = listedFirst(m, entry(21, 30, 205))
		}
		if _, err := s.apply(m, at); err != nil {
			t.Fatal(err)
		}
		at = at.Add(300 * time.Microsecond)
	}
	if s.Since() != t0 {
		t.Fatalf("since %v", s.Since())
	}
	withValues := 0
	for rf := range s.states {
		tm, ok := s.Times(rf)
		if !ok || tm.Changed != t0 {
			t.Errorf("%s changed at %v", rf, tm.Changed)
		}
		for k, v := range tm.Fields {
			if v != t0 {
				t.Errorf("%s %s at %v", rf, k, v)
			}
		}
		if len(tm.Fields) > 0 {
			withValues++
		}
	}
	if withValues == 0 {
		t.Fatal("the fixture has no device with values")
	}
	t1 := t0.Add(time.Hour)
	s.Apply(entry(21, 50, 205), t1)
	if tm, _ := s.Times(0x0a010d); tm.Changed != t1 || tm.Fields["valve_pct"] != t1 || tm.Fields["setpoint"] != t0 {
		t.Fatalf("later device list %+v", tm)
	}
}

// A thermostat keeps its last measured temperature and its time while its
// entries report none, on vacation too, until a new one comes; a device
// forgotten forgets it.
func TestLastTemperatureKept(t *testing.T) {
	t.Parallel()
	t0 := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	s := newSnapshot()
	lines := cubewatch.Greeting(t)
	for _, m := range lines {
		s.Apply(m, t0)
	}
	actual := func() (*float64, time.Time) {
		st, _ := s.State(0x0a010d)
		tm, _ := s.Times(0x0a010d)
		return st.ActualTemp, tm.Fields["actual_temp"]
	}
	t1 := t0.Add(time.Hour)
	s.Apply(entry(21, 30, 0), t1)
	if v, _ := actual(); v != nil {
		t.Fatalf("a temperature before any was reported: %v", *v)
	}
	t2 := t1.Add(time.Hour)
	s.Apply(entry(21, 30, 198), t2)
	// Vacation: the bytes carry the end date, 2027-01-06 10:00.
	vac := []byte{0x0b, 0x0a, 0x01, 0x0d, 0x09, 0x12, 0x02, 30, 30, 0x06, 0x1b, 20}
	s.Apply(cube.Message{Type: 'L', Data: base64.StdEncoding.EncodeToString(vac)}, t2.Add(time.Hour))
	st, _ := s.State(0x0a010d)
	if v, at := actual(); v == nil || *v != 19.8 || at != t2 || st.Mode != cube.ModeVacation || st.Until == nil {
		t.Fatalf("on vacation: %v at %v, %+v", v, at, st)
	}
	t4 := t2.Add(3 * time.Hour)
	s.Apply(entry(21, 30, 211), t4)
	if v, at := actual(); v == nil || *v != 21.1 || at != t4 {
		t.Fatalf("a new value: %v at %v", v, at)
	}
	s.Apply(entry(21, 40, 0), t4.Add(time.Hour))
	if v, at := actual(); v == nil || *v != 21.1 || at != t4 {
		t.Fatalf("kept after the new value: %v at %v", v, at)
	}
	s.Forget(0x0a010d)
	if _, ok := s.lastTemp[0x0a010d]; ok {
		t.Fatal("a forgotten device's temperature is kept")
	}
}

// Which values' times are a change from an earlier value made by
// someone (StateTimes.Changes, AP RoomMajority D3-A): not a first
// sighting, nor a value back after the entry had none, nor the mode and
// setpoint with which a boost ends or a holiday ends at its until; a
// holiday left by hand before its end is. Fields' times are the same
// either way.
func TestStateTimesChanges(t *testing.T) {
	t.Parallel()
	const rf cube.RFAddress = 0x0a010d
	s := newSnapshot()
	state := func(mode cube.Mode, set float64, until *cube.Until) cube.DeviceState {
		return cube.DeviceState{RFAddress: rf, Type: cube.DeviceRadiatorThermostat, Valid: true, Mode: mode, Setpoint: &set, Until: until}
	}
	var last cube.DeviceState
	had, n := false, 0
	note := func(st cube.DeviceState, at time.Time) StateTimes {
		n++
		st.Raw = []byte{byte(n)} // an entry that differs from the one before
		s.noteTimesLocked(last, had, st, at)
		last, had = st, true
		tm, _ := s.Times(rf)
		return tm
	}
	// want checks the changes of the values named, and the time of
	// those that are a change.
	want := func(step string, tm StateTimes, at time.Time, changes map[string]bool) {
		t.Helper()
		for k, c := range changes {
			if tm.Changes[k] != c {
				t.Errorf("%s: %s a change %v, want %v (%+v)", step, k, tm.Changes[k], c, tm.Changes)
			}
			if c && tm.Fields[k] != at {
				t.Errorf("%s: %s at %v, want %v", step, k, tm.Fields[k], at)
			}
		}
	}
	// ended checks which of the values named ended by themselves.
	ended := func(step string, tm StateTimes, is map[string]bool) {
		t.Helper()
		for k, e := range is {
			if tm.Ended[k] != e {
				t.Errorf("%s: %s ended by itself %v, want %v (%+v)", step, k, tm.Ended[k], e, tm.Ended)
			}
		}
	}
	t0 := time.Date(2026, 11, 23, 8, 0, 0, 0, time.Local)
	at := func(h int) time.Time { return t0.Add(time.Duration(h) * time.Hour) }
	tm := note(state(cube.ModeManual, 21, nil), at(0))
	want("the first sighting", tm, at(0), map[string]bool{"mode": false, "setpoint": false, "valve_pct": false})
	if tm.Fields["mode"] != at(0) || tm.Fields["setpoint"] != at(0) {
		t.Fatalf("a first sighting's times: %+v", tm.Fields)
	}
	want("a setpoint set", note(state(cube.ModeManual, 22, nil), at(1)), at(1), map[string]bool{"mode": false, "setpoint": true})
	want("auto set", note(state(cube.ModeAuto, 22, nil), at(2)), at(2), map[string]bool{"mode": true})
	want("a boost pressed", note(state(cube.ModeBoost, 22, nil), at(3)), at(3), map[string]bool{"mode": true})
	tm = note(state(cube.ModeAuto, 22, nil), at(4))
	want("the boost's end", tm, at(4), map[string]bool{"mode": false})
	ended("the boost's end", tm, map[string]bool{"mode": true, "setpoint": false})
	if tm.Fields["mode"] != at(4) {
		t.Fatalf("the boost's end moved no time: %+v", tm.Fields)
	}
	end := cube.UntilFromTime(at(6))
	want("a holiday set", note(state(cube.ModeVacation, 15, &end), at(5)), at(5), map[string]bool{"mode": true, "setpoint": true, "until": false})
	tm = note(state(cube.ModeAuto, 21, nil), at(6).Add(2*time.Minute))
	want("the holiday's end at its until", tm, at(6), map[string]bool{"mode": false, "setpoint": false})
	ended("the holiday's end", tm, map[string]bool{"mode": true, "setpoint": true})
	if _, ok := tm.Changes["until"]; ok {
		t.Fatalf("an until gone keeps its change: %+v", tm.Changes)
	}
	later := cube.UntilFromTime(at(30))
	note(state(cube.ModeVacation, 15, &later), at(7))
	want("a holiday left by hand", note(state(cube.ModeManual, 20, nil), at(8)), at(8), map[string]bool{"mode": true, "setpoint": true})
	tm = note(cube.DeviceState{RFAddress: rf, Type: cube.DeviceRadiatorThermostat}, at(9)) // the Cube restarted
	if len(tm.Fields) != 0 || len(tm.Changes) != 0 {
		t.Fatalf("an entry without values: %+v", tm)
	}
	want("values back", note(state(cube.ModeManual, 19, nil), at(10)), at(10), map[string]bool{"mode": false, "setpoint": false})

	// A boost whose entry shows another setpoint ends with the one from
	// before it: no one's; a boost ended by turning the wheel to a new
	// setpoint is a change.
	want("a boost pressed again", note(state(cube.ModeBoost, 30, nil), at(11)), at(11), map[string]bool{"mode": true, "setpoint": true})
	want("its end at the setpoint from before", note(state(cube.ModeManual, 19, nil), at(12)), at(12), map[string]bool{"mode": false, "setpoint": false})
	note(state(cube.ModeBoost, 19, nil), at(13))
	tm = note(state(cube.ModeManual, 24, nil), at(14))
	want("a boost ended at the wheel", tm, at(14), map[string]bool{"mode": false, "setpoint": true})
	ended("a boost ended at the wheel", tm, map[string]bool{"mode": true, "setpoint": false})
	ended("a value changed by hand", note(state(cube.ModeManual, 23, nil), at(14)), map[string]bool{"mode": true, "setpoint": false})

	// With the Cube's time known, a holiday's end is read on its clock,
	// here 2026-11-03 19:51 at the H line, the host's clock days later:
	// a holiday whose end has passed for the host but not for the Cube
	// is left by hand; one whose end has passed for the Cube ends by
	// itself.
	s.hello, s.helloAt = &cube.Hello{CubeDate: "2026-11-03", CubeTime: "19:51"}, at(15)
	hostPast := cube.Until{Year: 2026, Month: 11, Day: 20, Minutes: 12 * 60}
	note(state(cube.ModeVacation, 15, &hostPast), at(15))
	want("a holiday left before its end on the Cube's clock", note(state(cube.ModeManual, 20, nil), at(16)), at(16), map[string]bool{"mode": true, "setpoint": true})
	cubePast := cube.Until{Year: 2026, Month: 11, Day: 3, Minutes: 22 * 60}
	note(state(cube.ModeVacation, 15, &cubePast), at(17))
	want("a holiday's end on the Cube's clock", note(state(cube.ModeAuto, 21, nil), at(18)), at(18), map[string]bool{"mode": false, "setpoint": false})
}

// The mode a device had before its boost (StateTimes.ModeBeforeBoost)
// is the entry's right before it, kept while the boost goes on; it is
// not known where no valid state was right before, or where the boost is
// first seen in a greeting, during whose L line the snapshot's greeting
// flag is still set (AP SetpointModes v1.0, Block 2).
func TestModeBeforeBoost(t *testing.T) {
	t.Parallel()
	const rf cube.RFAddress = 0x0a010d
	lines := cubewatch.Greeting(t)
	t0 := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	auto, manual := entryIn(cube.ModeAuto, 21, 0, 0), entryIn(cube.ModeManual, 21, 0, 0)
	holiday, boost := entryIn(cube.ModeVacation, 21, 0, 0), entryIn(cube.ModeBoost, 21, 80, 0)
	// An entry neither valid nor initialized, as after a Cube restart,
	// and one out of date, its values the last report's.
	invalid := entryOf(0, cube.ModeAuto, 0, 0, 0)
	outOfDate := entryOf(0x02, cube.ModeManual, 21, 0, 0)
	// A greeting with e as 0a010d's entry, or a device list by itself.
	greet := func(e cube.Message) []cube.Message {
		out := append([]cube.Message(nil), lines...)
		out[len(out)-1] = listedFirst(out[len(out)-1], e)
		return out
	}
	for name, c := range map[string]struct {
		greeted []cube.Message // 0a010d's entry in each greeting
		lists   []cube.Message // then each device list by itself
		want    string
	}{
		"from auto":                        {lists: []cube.Message{auto, boost}, want: "auto"},
		"from manual":                      {lists: []cube.Message{manual, boost}, want: "manual"},
		"from a holiday":                   {lists: []cube.Message{holiday, boost}, want: "vacation"},
		"a boost seen first":               {lists: []cube.Message{boost}},
		"a second boost keeps the first":   {lists: []cube.Message{auto, boost, entryIn(cube.ModeBoost, 21, 60, 0)}, want: "auto"},
		"a later boost takes its own":      {lists: []cube.Message{auto, boost, manual, boost}, want: "manual"},
		"an invalid entry between":         {lists: []cube.Message{auto, boost, invalid, boost}},
		"an invalid entry before":          {lists: []cube.Message{auto, invalid, boost}},
		"an out-of-date entry before":      {lists: []cube.Message{auto, outOfDate, boost}, want: "manual"},
		"out of date at its first sight":   {lists: []cube.Message{outOfDate, boost}, want: "manual"},
		"first seen in a greeting":         {greeted: []cube.Message{auto, boost}},
		"the boost goes on into one":       {greeted: []cube.Message{auto}, lists: []cube.Message{boost}, want: "auto"},
		"a boost from a greeting's manual": {greeted: []cube.Message{manual}, lists: []cube.Message{boost}, want: "manual"},
	} {
		s := newSnapshot()
		apply := func(m cube.Message) {
			if err := s.Apply(m, t0); err != nil {
				t.Fatalf("%s: %v", name, err)
			}
		}
		for _, e := range c.greeted {
			s.beginGreeting()
			for _, m := range greet(e) {
				apply(m)
			}
		}
		for _, m := range c.lists {
			apply(m)
		}
		if tm, ok := s.Times(rf); !ok || tm.ModeBeforeBoost != c.want {
			t.Errorf("%s: %q before the boost, want %q (%v)", name, tm.ModeBeforeBoost, c.want, ok)
		}
		// A greeting while the boost goes on keeps what its beginning gave.
		if st, _ := s.State(rf); st.Mode == cube.ModeBoost {
			s.beginGreeting()
			for _, m := range greet(entryIn(cube.ModeBoost, 21, 40, 0)) {
				apply(m)
			}
			if tm, _ := s.Times(rf); tm.ModeBeforeBoost != c.want {
				t.Errorf("%s: %q after a greeting in the boost, want %q", name, tm.ModeBeforeBoost, c.want)
			}
		}
	}
}

// A greeting, and the first device list after a hold, keep the mode
// before the boost seen only while it can still be that boost: more than
// the longest boost after it was first seen it is another, the same
// bytes as before too. A device list of a connection that never stopped
// is of the same boost. A boost such a line shows first has no mode
// before it, one the list after it shows has (AP SetpointModes v1.0,
// Block 2).
func TestModeBeforeAnotherBoost(t *testing.T) {
	t.Parallel()
	const rf cube.RFAddress = 0x0a010d
	lines := cubewatch.Greeting(t)
	t0 := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	auto, manual := entryIn(cube.ModeAuto, 21, 0, 0), entryIn(cube.ModeManual, 21, 0, 0)
	boost, other := entryIn(cube.ModeBoost, 21, 80, 0), entryIn(cube.ModeBoost, 21, 60, 0)
	const (
		list    = iota // a device list of the connection
		greeted        // a new connection's greeting
		held           // the first device list after a hold began
	)
	type step struct {
		how   int
		at    time.Duration
		entry cube.Message
	}
	from := []step{{list, 0, auto}, {list, 0, boost}}
	for name, c := range map[string]struct {
		steps []step
		want  string
	}{
		"a greeting within the longest":       {[]step{{greeted, 59 * time.Minute, boost}}, "auto"},
		"a greeting past it":                  {[]step{{greeted, 61 * time.Minute, boost}}, ""},
		"a greeting past it, the entry moved": {[]step{{greeted, 61 * time.Minute, other}}, ""},
		"after a hold within it":              {[]step{{held, 59 * time.Minute, boost}}, "auto"},
		"after a hold past it":                {[]step{{held, 61 * time.Minute, boost}}, ""},
		"after a hold past it, moved":         {[]step{{held, 61 * time.Minute, other}}, ""},
		"a list past it":                      {[]step{{list, 61 * time.Minute, other}}, "auto"},
		"seen first after a hold":             {[]step{{list, 0, manual}, {held, time.Minute, boost}}, ""},
		"seen in the second list after one":   {[]step{{held, 0, manual}, {list, time.Minute, boost}}, "manual"},
	} {
		s := newSnapshot()
		for _, st := range append(append([]step(nil), from...), c.steps...) {
			msgs := []cube.Message{listedFirst(lines[len(lines)-1], st.entry)}
			switch st.how {
			case greeted:
				s.beginGreeting()
				msgs = append(append([]cube.Message(nil), lines[:len(lines)-1]...), msgs...)
			case held:
				s.noteHold()
			}
			for _, m := range msgs {
				if err := s.Apply(m, t0.Add(st.at)); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
			}
		}
		if tm, ok := s.Times(rf); !ok || tm.ModeBeforeBoost != c.want {
			t.Errorf("%s: %q before the boost, want %q (%v)", name, tm.ModeBeforeBoost, c.want, ok)
		}
	}
}

// A mode sent to a device that it does not show yet is the one a boost
// beginning meanwhile keeps (NoteSentMode), until the write's window is
// over, the device shows it, or a report shows a mode neither reported
// nor sent before; a boost sent while the device still reports an earlier
// one takes it at once. The rules of a greeting and a hold stand (AP
// SetpointModes v1.4, Block 7).
func TestModeBeforeBoostSent(t *testing.T) {
	t.Parallel()
	const rf cube.RFAddress = 0x0a010d
	const window = 5 * time.Minute
	lines := cubewatch.Greeting(t)
	t0 := time.Date(2026, 11, 5, 8, 0, 0, 0, time.UTC)
	auto, manual := entryIn(cube.ModeAuto, 21, 0, 0), entryIn(cube.ModeManual, 21, 0, 0)
	holiday, boost := entryIn(cube.ModeVacation, 21, 0, 0), entryIn(cube.ModeBoost, 21, 80, 0)
	invalid := entryOf(0, cube.ModeAuto, 0, 0, 0)
	const (
		list    = iota // a device list of the connection
		greeted        // a new connection's greeting
		held           // the first device list after a hold began
		sent           // a mode sent
	)
	type step struct {
		how   int
		at    time.Duration
		entry cube.Message
		mode  cube.Mode
	}
	seen := func(e cube.Message) step { return step{how: list, entry: e} }
	send := func(m cube.Mode) step { return step{how: sent, mode: m} }
	late := func(d time.Duration, st step) step { st.at = d; return st }
	toManual, toAuto, toBoost := send(cube.ModeManual), send(cube.ModeAuto), send(cube.ModeBoost)
	greetedBoost := step{how: greeted, entry: boost}
	for name, c := range map[string]struct {
		steps []step
		want  string
	}{
		"sent, not shown":                    {[]step{seen(auto), toManual, seen(boost)}, "manual"},
		"a holiday sent":                     {[]step{seen(auto), send(cube.ModeVacation), seen(boost)}, "vacation"},
		"a boost sent keeps it":              {[]step{seen(auto), toManual, toBoost, seen(boost)}, "manual"},
		"an invalid entry between":           {[]step{seen(auto), toManual, seen(invalid), seen(auto), seen(boost)}, "manual"},
		"an invalid entry right before":      {[]step{seen(auto), toManual, seen(invalid), seen(boost)}, "manual"},
		"at the window's end":                {[]step{seen(auto), toManual, late(window, seen(boost))}, "manual"},
		"past the window":                    {[]step{seen(auto), toManual, late(window+time.Second, seen(boost))}, "auto"},
		"a third mode reported":              {[]step{seen(auto), toManual, seen(holiday), seen(boost)}, "vacation"},
		"the old mode after a third":         {[]step{seen(auto), toManual, seen(holiday), seen(auto), seen(boost)}, "auto"},
		"shown, then the old one":            {[]step{seen(auto), toManual, seen(manual), seen(auto), seen(boost)}, "auto"},
		"shown already":                      {[]step{seen(auto), toAuto, seen(manual), seen(boost)}, "manual"},
		"the second of two, neither shown":   {[]step{seen(holiday), toManual, toAuto, seen(boost)}, "auto"},
		"two, the first shown":               {[]step{seen(auto), toManual, toAuto, seen(manual), seen(boost)}, "auto"},
		"two, both shown, then set":          {[]step{seen(auto), toManual, toAuto, seen(manual), seen(auto), seen(manual), seen(boost)}, "manual"},
		"two, the first's window over":       {[]step{seen(auto), toManual, late(window+time.Minute, toAuto), late(window+time.Minute, seen(manual)), late(window+time.Minute, seen(boost))}, "manual"},
		"a boost sent in a boost":            {[]step{seen(auto), seen(boost), toManual, toBoost}, "manual"},
		"a mode sent in a boost alone":       {[]step{seen(auto), seen(boost), toManual}, "auto"},
		"a mode sent in a boost that ends":   {[]step{seen(auto), seen(boost), toManual, seen(auto), seen(boost)}, "manual"},
		"a boost sent in a boost, too late":  {[]step{seen(auto), seen(boost), toManual, late(window+time.Second, toBoost)}, "auto"},
		"a boost seen first in a greeting":   {[]step{seen(auto), toManual, {how: greeted, entry: boost}}, ""},
		"a boost seen first after a hold":    {[]step{seen(auto), toManual, {how: held, entry: boost}}, ""},
		"sent to a device not heard of yet":  {[]step{toManual, seen(auto), seen(boost)}, "auto"},
		"a later boost takes what was shown": {[]step{seen(auto), toManual, seen(boost), seen(manual), seen(auto), seen(boost)}, "auto"},
		// The 60 minutes count from the latest boost sent in the one shown.
		"sent and boosted again, greeted": {[]step{seen(auto), seen(boost), late(50*time.Minute, toManual), late(50*time.Minute, toBoost), late(62*time.Minute, greetedBoost)}, "manual"},
		"boosted again, greeted":          {[]step{seen(auto), seen(boost), late(50*time.Minute, toBoost), late(62*time.Minute, greetedBoost)}, "auto"},
		"boosted again, greeted too late": {[]step{seen(auto), seen(boost), late(50*time.Minute, toBoost), late(111*time.Minute, greetedBoost)}, ""},
		// No mode before the write: the first other one reported is it.
		"sent with no state, the old one":  {[]step{seen(auto), seen(invalid), toManual, seen(auto), seen(boost)}, "manual"},
		"sent with no state, then a third": {[]step{seen(auto), seen(invalid), toManual, seen(auto), seen(holiday), seen(boost)}, "vacation"},
		"sent with no state, shown":        {[]step{seen(auto), seen(invalid), toManual, seen(manual), seen(auto), seen(boost)}, "auto"},
	} {
		s := newSnapshot()
		for _, st := range c.steps {
			at := t0.Add(st.at)
			if st.how == sent {
				s.NoteSentMode(rf, st.mode, at, at.Add(window))
				continue
			}
			msgs := []cube.Message{listedFirst(lines[len(lines)-1], st.entry)}
			switch st.how {
			case greeted:
				s.beginGreeting()
				msgs = append(append([]cube.Message(nil), lines[:len(lines)-1]...), msgs...)
			case held:
				s.noteHold()
			}
			for _, m := range msgs {
				if err := s.Apply(m, at); err != nil {
					t.Fatalf("%s: %v", name, err)
				}
			}
		}
		if tm, ok := s.Times(rf); !ok || tm.ModeBeforeBoost != c.want {
			t.Errorf("%s: %q before the boost, want %q (%v)", name, tm.ModeBeforeBoost, c.want, ok)
		}
	}
}
