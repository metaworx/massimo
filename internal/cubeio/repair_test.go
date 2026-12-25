// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubeio

// The configuration a repair re-sends (AP SetpointModes v1.0, Block 3,
// D6-B), over the rooms fixture (roomsSnapshot): in a room of two
// thermostats, the other one's, from either side; in a larger one, the
// room's, the repaired device counted.

import (
	"slices"
	"testing"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// In a room of exactly two thermostats by their C lines, a repair copies
// the other's configuration, whichever of the two is repaired and
// whichever the room's order puts first, so that two that differ can be
// made to match; in a room of three, one silent among them too, the
// room's order and majority decide, the device counted, and no one device
// is copied from.
func TestResendCommandsSource(t *testing.T) {
	t.Parallel()
	monday := cube.DayProgram{{Temp: 19, Until: 1440}}
	comfort := func(rf cube.RFAddress, temp float64) func(*cubelan.Snapshot) {
		return func(s *cubelan.Snapshot) {
			if c := s.Config(rf); c.Wall != nil {
				c.Wall.ComfortTemp = temp
			} else {
				c.Thermostat.ComfortTemp = temp
			}
		}
	}
	// elsewhere gives rf's C line no room, which leaves its room two.
	elsewhere := func(rf cube.RFAddress, then func(*cubelan.Snapshot)) func(*cubelan.Snapshot) {
		return func(s *cubelan.Snapshot) {
			s.Config(rf).RoomID = 0
			then(s)
		}
	}
	for _, c := range []struct {
		name   string
		room   uint8
		dead   []cube.RFAddress
		change func(*cubelan.Snapshot)
		device cube.RFAddress
		source cube.RFAddress
		others int
		temps  float64 // the comfort temperature the repair gives, 0 for nothing to send
		days   []cube.Weekday
	}{
		// Room 2 without 0a0206: its master 0a0204 and 0a0205 are two.
		{"two, the master repaired", 2, nil, elsewhere(0x0a0206, comfort(0x0a0205, 23)), 0x0a0204, 0x0a0205, 1, 23, nil},
		{"two, the other repaired", 2, nil, elsewhere(0x0a0206, comfort(0x0a0205, 23)), 0x0a0205, 0x0a0204, 1, base2(t), nil},
		{"two, a day differs", 2, nil, elsewhere(0x0a0206, func(s *cubelan.Snapshot) { s.Config(0x0a0205).Thermostat.WeekProgram[cube.Monday] = monday }),
			0x0a0204, 0x0a0205, 1, base2(t), []cube.Weekday{cube.Monday}},
		{"two that agree", 2, nil, elsewhere(0x0a0206, func(*cubelan.Snapshot) {}), 0x0a0204, 0x0a0205, 1, 0, nil},
		// Room 1 without 0a0203: the wall thermostat 0a0201, its master,
		// and 0a0202, whose week programme the fixture has differ.
		{"two, the wall thermostat repaired", 1, nil, elsewhere(0x0a0203, comfort(0x0a0202, 23)), 0x0a0201, 0x0a0202, 1, 23,
			[]cube.Weekday{cube.Monday, cube.Tuesday, cube.Wednesday, cube.Thursday, cube.Friday, cube.Saturday, cube.Sunday}},
		// Three, one of them silent: as with three, the master's side of
		// the tie, which the master has already.
		{"three, one silent", 2, []cube.RFAddress{0x0a0206}, comfort(0x0a0205, 23), 0x0a0204, 0, 1, 0, nil},
		// Three: the tie of two against one goes to the two, and the one
		// who differs from the other two alone is the one repaired.
		{"three, the master repaired where it is right", 2, nil, comfort(0x0a0205, 23), 0x0a0204, 0, 2, 0, nil},
		{"three, the one that differs", 2, nil, comfort(0x0a0205, 23), 0x0a0205, 0, 2, base2(t), nil},
		{"three that all differ, the master repaired", 2, nil, func(s *cubelan.Snapshot) {
			comfort(0x0a0205, 23)(s)
			comfort(0x0a0206, 24)(s)
		}, 0x0a0204, 0, 2, 0, nil},
	} {
		snap := roomsSnapshot(t, c.dead...)
		c.change(snap)
		cmds, sent, _, others, err := ResendCommands(snap, c.device, c.room, nil, nil)
		if err != nil {
			t.Fatalf("%s: %v", c.name, err)
		}
		if sent.Source != c.source || others != c.others {
			t.Errorf("%s: copied from %s over %d others, want %s over %d", c.name, sent.Source, others, c.source, c.others)
		}
		if c.temps == 0 {
			if len(cmds) != 0 {
				t.Errorf("%s: %+v, want nothing to send", c.name, cmds)
			}
			continue
		}
		if len(cmds) != 1 || !slices.Equal(sent.Days, c.days) {
			t.Fatalf("%s: %+v days %v, want one command and days %v", c.name, cmds, sent.Days, c.days)
		}
		last := cmds[0].Lines[len(cmds[0].Lines)-1].String()
		from := c.device
		if c.source != 0 {
			from = c.source
		}
		if want := setTemperatures(t, c.device, withComfort(temperatures(snap.Config(from)), c.temps),
			minutesOf(snap, c.room, c.device), ownOffset(snap.Config(c.device))); last != want {
			t.Errorf("%s: sends %s, want %s", c.name, last, want)
		}
	}
}

// base2 is the comfort temperature the fixture's room 2 thermostats have.
func base2(t *testing.T) float64 {
	t.Helper()
	return roomsSnapshot(t).Config(0x0a0204).Thermostat.ComfortTemp
}

// withComfort is temps with another comfort temperature.
func withComfort(temps Temperatures, comfort float64) Temperatures {
	temps.Comfort = comfort
	return temps
}

// minutesOf are the window-open minutes a re-sent 0x11 keeps for rf: its
// own, a wall thermostat's those of the room's radiator thermostats.
func minutesOf(snap *cubelan.Snapshot, room uint8, rf cube.RFAddress) int {
	if c := snap.Config(rf); c.Thermostat != nil {
		return c.Thermostat.WindowOpenMins
	}
	return RoomRadiator(snap, room, rf).WindowOpenMins
}
