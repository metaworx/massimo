// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubeio

import (
	"errors"
	"strings"
	"testing"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// A parked device is named by its serial and its type's English word,
// both radiator thermostats "thermostat"; a type without a word
// (ErrNoParkWord) and a name over 255 bytes are refused.
func TestParkedName(t *testing.T) {
	t.Parallel()
	for typ, want := range map[cube.DeviceType]string{
		cube.DeviceRadiatorThermostat:     "KEQ0000000 thermostat",
		cube.DeviceRadiatorThermostatPlus: "KEQ0000000 thermostat",
		cube.DeviceWallThermostat:         "KEQ0000000 wall thermostat",
		cube.DeviceShutterContact:         "KEQ0000000 window contact",
		cube.DeviceEcoSwitch:              "KEQ0000000 eco button",
	} {
		if got, err := ParkedName("KEQ0000000", typ); err != nil || got != want {
			t.Errorf("%s: %q %v, want %q", typ, got, err, want)
		}
	}
	if _, err := ParkedName("KEQ0000000", cube.DeviceCube); !errors.Is(err, ErrNoParkWord) {
		t.Errorf("the Cube itself: %v, want ErrNoParkWord", err)
	}
	if _, err := ParkedName(strings.Repeat("K", 245), cube.DeviceRadiatorThermostat); err == nil || errors.Is(err, ErrNoParkWord) {
		t.Errorf("a name of 256 bytes: %v, want refused for its length", err)
	}
	if got, err := ParkedName(strings.Repeat("K", 244), cube.DeviceRadiatorThermostat); err != nil || len(got) != 255 {
		t.Errorf("a name of 255 bytes: %d %v", len(got), err)
	}
}
