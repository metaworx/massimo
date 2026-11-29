// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cube

import (
	"bytes"
	"errors"
	"os"
	"strings"
	"testing"
)

// A command to radio address 000000 as a device is refused; a room's
// radio command carrying 000000 and every command to another device
// pass.
func TestCheckZero(t *testing.T) {
	setTemp := func(tg Target) Message {
		m, err := CmdSetTemperature(tg, 21, ModeManual, Until{})
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
	cases := []struct {
		name    string
		m       Message
		refused bool
	}{
		{"setpoint to 000000", setTemp(Target{RFAddress: ZeroAddress}), true},
		{"setpoint to a room, 000000 with the room flag", setTemp(Target{RFAddress: ZeroAddress, RoomID: 1, Room: true}), false},
		{"setpoint to a device", setTemp(Target{RFAddress: 0x0a0101}), false},
		{"lock 000000", CmdLockControls(Target{RFAddress: ZeroAddress}, true), true},
		{"link 000000 as a partner", CmdLinkPartner(Target{RFAddress: 0x0a0101}, true, ZeroAddress, DeviceWallThermostat), true},
		{"unlink 000000 as a partner", CmdLinkPartner(Target{RFAddress: 0x0a0101}, false, ZeroAddress, DeviceWallThermostat), true},
		{"link a partner", CmdLinkPartner(Target{RFAddress: 0x0a0101}, true, 0x0a0102, DeviceWallThermostat), false},
		{"group of 000000", CmdSetGroup(ZeroAddress, 1, true), true},
		{"delete 000000", CmdDeleteDevices(true, ZeroAddress), true},
		{"delete 000000 among others", CmdDeleteDevices(false, 0x0a0101, ZeroAddress), true},
		{"delete a device", CmdDeleteDevices(true, 0x0a0101), false},
		{"reset 000000's error", CmdResetError(0x0a0101, ZeroAddress), true},
		{"reset a device's error", CmdResetError(0x0a0101), false},
		{"wake 000000", CmdWakeup(30, WakeupDevice, "000000"), true},
		{"wake all", CmdWakeup(30, WakeupAll, ""), false},
		{"wake a room", CmdWakeup(30, WakeupRoom, "01"), false},
		{"list", CmdList, false},
	}
	for _, c := range cases {
		err := CheckZero(c.m)
		if got := errors.Is(err, ErrZeroAddress); got != c.refused {
			t.Errorf("%s (%s): refused %v, want %v", c.name, c.m, got, c.refused)
		}
	}
}

// zeroRecord is the C line one of the owner's Cubes sends for radio
// address 000000 (firmware 1.1.3, docs/cube-protocol.md), as its
// greeting held it on 2026-11-29.
const zeroRecord = "testdata/cube-fw0113-zero-record.txt"

// The C line at 000000 is a wall thermostat's record in size, all zero
// but its length byte and the last three, and it is refused as no
// device's configuration, not as a Cube's come short.
func TestConfigZeroRecord(t *testing.T) {
	raw, err := os.ReadFile(zeroRecord)
	if err != nil {
		t.Fatal(err)
	}
	msgs, err := SplitLines(string(raw))
	if err != nil || len(msgs) != 1 || msgs[0].Type != 'C' {
		t.Fatalf("%s: want one C line, got %v (%v)", zeroRecord, msgs, err)
	}
	addr, enc, _ := strings.Cut(msgs[0].Data, ",")
	if addr != ZeroAddress.String() {
		t.Fatalf("C line for %s, want 000000", addr)
	}
	b, err := b64.DecodeString(enc)
	if err != nil {
		t.Fatal(err)
	}
	want := make([]byte, wallWeekProgram+WeekProgramSize+3)
	want[0] = 0xce
	copy(want[0xcc:], []byte{0x07, 0x18, 0x30})
	if !bytes.Equal(b, want) {
		t.Fatalf("payload, %d bytes:\n% x\nwant %d bytes:\n% x", len(b), b, len(want), want)
	}
	c, err := ParseConfig(msgs[0].Data)
	if !errors.Is(err, ErrZeroAddress) {
		t.Fatalf("the record at 000000: %+v, %v; want ErrZeroAddress", c, err)
	}
	if want := "C: radio address 000000 is no device (207 bytes)"; err.Error() != want {
		t.Fatalf("error %q, want %q", err, want)
	}
}
