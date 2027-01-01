// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubeio

import (
	"errors"
	"fmt"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// parkWords are the device types' words in the name of a device parked
// in room 0 by a replacement (AP Apartments v1.2, Block 2a, D24.2): fixed
// English words, written to the Cube's metadata, which every client
// reads, the original software and Home Assistant's maxcube among them;
// the web UI's English type words (type.*), the radiator thermostats'
// shortened to "thermostat".
var parkWords = map[cube.DeviceType]string{
	cube.DeviceRadiatorThermostat:     "thermostat",
	cube.DeviceRadiatorThermostatPlus: "thermostat",
	cube.DeviceWallThermostat:         "wall thermostat",
	cube.DeviceShutterContact:         "window contact",
	cube.DeviceEcoSwitch:              "eco button",
}

// ErrNoParkWord is ParkedName's refusal of a type that has no word for
// a parked name, to errors.Is: a device of it is not parked, only
// removed (AP Apartments v1.2, Block 2a, T12).
var ErrNoParkWord = errors.New("cubeio: no word for a parked name")

// maxMetadataName is the longest name the metadata's encoding takes, one
// length byte (cube.Metadata.Encode).
const maxMetadataName = 255

// ParkedName is the name of a device a replacement takes out of its room
// into room 0 and keeps paired: "<serial> <type word>", as "KEQ0000000
// thermostat". A type without a word is refused (ErrNoParkWord), and so
// is a name over the 255 bytes the metadata holds.
func ParkedName(serial string, typ cube.DeviceType) (string, error) {
	word, ok := parkWords[typ]
	if !ok {
		return "", fmt.Errorf("%w: a %s", ErrNoParkWord, typ)
	}
	name := serial + " " + word
	if len(name) > maxMetadataName {
		return "", fmt.Errorf("cubeio: the parked name of %q is %d bytes, over %d", serial, len(name), maxMetadataName)
	}
	return name, nil
}
