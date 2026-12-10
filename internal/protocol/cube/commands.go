// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cube

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"
)

// Simple line commands.
var (
	CmdList            = Message{Type: 'l'} // request a fresh L message
	CmdQuit            = Message{Type: 'q'} // close the connection cleanly
	CmdGetNTP          = Message{Type: 'f'} // request the F message
	CmdCancelInclusion = Message{Type: 'x'} // stop pairing mode
)

// MaxInclusion is the longest pairing mode a Cube keeps: it reads only
// the low byte of n:'s four hex digits, so that n:012c (300 s) lasts
// 44 s (firmware 1.1.3, 2026-11-14; docs/cube-protocol.md, "Pairing a
// device, as the original software does it").
const MaxInclusion = 255 * time.Second

// CmdInclusion starts pairing mode for timeout in whole seconds, as four
// hex digits like the original software; a longer timeout is sent as
// MaxInclusion. A zero timeout sends n: without a time, which other
// implementations read as "no timeout"; what the Cube does with it is
// not verified.
func CmdInclusion(timeout time.Duration) Message {
	if timeout <= 0 {
		return Message{Type: 'n'}
	}
	return Message{Type: 'n', Data: fmt.Sprintf("%04x", int(min(timeout, MaxInclusion).Seconds()))}
}

// CmdConfig asks the Cube for one device's C line, as the original
// software does after pairing a device ("c:0a010e", docs/cube-protocol.md,
// "Pairing a device, as the original software does it").
func CmdConfig(rf RFAddress) Message { return Message{Type: 'c', Data: rf.String()} }

// CmdSetNTP sets the Cube's NTP servers.
func CmdSetNTP(servers ...string) Message {
	return Message{Type: 'f', Data: strings.Join(servers, ",")}
}

// CmdSetPortalURL points the Cube's portal client at url, e.g.
// "http://192.168.1.10:8080". This changes persistent Cube configuration.
func CmdSetPortalURL(url string) Message { return Message{Type: 'u', Data: url} }

// CmdSetPortalInterval controls the Cube's own connection to the portal
// URL. The original software sends 0 to enable polling after a successful
// portal login and -1 to disable it; other values have not been observed.
// The second field is always 0. Format: two 32-bit values as 8 hex digits.
func CmdSetPortalInterval(interval int32) Message {
	return Message{Type: 'i', Data: fmt.Sprintf("%08x,%08x", uint32(interval), 0)}
}

// CmdEncrypt asks the Cube to encrypt data with its portal key (AES-128-CBC).
func CmdEncrypt(data []byte) Message { return Message{Type: 'e', Data: b64.EncodeToString(data)} }

// CmdDecrypt asks the Cube to decrypt data with its portal key.
func CmdDecrypt(data []byte) Message { return Message{Type: 'd', Data: b64.EncodeToString(data)} }

// WakeupScope selects the target of a wakeup command.
type WakeupScope byte

const (
	WakeupAll    WakeupScope = 'A'
	WakeupRoom   WakeupScope = 'G'
	WakeupDevice WakeupScope = 'D'
)

// CmdWakeup keeps devices listening, which makes subsequent commands
// faster. target is a room id (WakeupRoom) or a radio address
// (WakeupDevice) and is ignored for WakeupAll.
//
// The docs read the example "1e" as 30 seconds, so the value is taken as
// seconds; measured on hardware (2026-11-26 and 27, firmware 1.1.3,
// docs/cube-protocol.md), a room's wakeup kept a device listening about
// a minute, whatever the value from 05 to 1e, and a device's woke a
// device in no room, answered A:.
func CmdWakeup(seconds uint8, scope WakeupScope, target string) Message {
	if scope == WakeupAll {
		return Message{Type: 'z', Data: fmt.Sprintf("%02x,A", seconds)}
	}
	return Message{Type: 'z', Data: fmt.Sprintf("%02x,%c,%s", seconds, scope, target)}
}

// CmdDeleteDevices removes devices from the Cube's memory.
func CmdDeleteDevices(force bool, addrs ...RFAddress) Message {
	var raw []byte
	for _, a := range addrs {
		b := a.Bytes()
		raw = append(raw, b[:]...)
	}
	f := 0
	if force {
		f = 1
	}
	return Message{Type: 't', Data: fmt.Sprintf("%02x,%d,%s", len(addrs), f, b64.EncodeToString(raw))}
}

// ParseDeleteDevices decodes the data of a t: command, as a client of
// the LAN proxy sends it: the force flag and the devices to delete.
func ParseDeleteDevices(data string) (force bool, addrs []RFAddress, err error) {
	f := strings.SplitN(data, ",", 3)
	if len(f) != 3 {
		return false, nil, fmt.Errorf("t: want count,force,addresses, got %q", data)
	}
	n, err := strconv.ParseUint(f[0], 16, 8)
	if err != nil {
		return false, nil, fmt.Errorf("t: bad count %q", f[0])
	}
	raw, err := b64.DecodeString(f[2])
	if err != nil {
		return false, nil, fmt.Errorf("t: bad addresses: %w", err)
	}
	if len(raw) != 3*int(n) {
		return false, nil, fmt.Errorf("t: count %d but %d address bytes", n, len(raw))
	}
	for i := 0; i < len(raw); i += 3 {
		addrs = append(addrs, RFAddressFromBytes(raw[i:i+3]))
	}
	return f[1] == "1", addrs, nil
}

// cubeEpoch is the reference point of the v command's clock value.
var cubeEpoch = time.Date(2000, 1, 1, 0, 0, 0, 0, time.UTC)

// CubeTime formats t as the v: command expects: seconds since
// 2000-01-01 00:00 UTC as 8 hex digits.
func CubeTime(t time.Time) string {
	return fmt.Sprintf("%08x", uint32(t.UTC().Sub(cubeEpoch)/time.Second))
}

// CmdSetTimeZone sets the Cube's daylight-saving rules (winter rule first).
// This is what the original software sends when the time zone changes; the
// Cube takes the time itself from NTP. Verified on hardware (reply A:).
func CmdSetTimeZone(winter, summer TimeZoneRule) (Message, error) {
	w, err := winter.Encode()
	if err != nil {
		return Message{}, err
	}
	s, err := summer.Encode()
	if err != nil {
		return Message{}, err
	}
	return Message{Type: 'v', Data: b64.EncodeToString(append(w, s...))}, nil
}

// CmdSetTime is CmdSetTimeZone with the clock value appended, as shown in
// the community protocol docs. The original software 1.4.6 builds the same
// form (MaxLocalApi.setCubeTime: lowercase hex, unpadded, only above 0) but
// was never seen sending it. Verified on the test Cube on 2026-11-27
// (firmware 1.1.3, docs/cube-protocol.md), with the 2000 epoch and the 8
// digits here: the Cube answered A:, its H line showed the time set, and
// on its own it then used 15 points of its duty cycle within a minute for
// its two devices, after which the wall thermostat showed the new time.
// Whether the radiator thermostat, which shows no clock, took it was not
// seen.
func CmdSetTime(winter, summer TimeZoneRule, now time.Time) (Message, error) {
	m, err := CmdSetTimeZone(winter, summer)
	if err != nil {
		return Message{}, err
	}
	if now.Before(cubeEpoch) {
		return Message{}, fmt.Errorf("time %s out of range", now)
	}
	m.Data += "," + CubeTime(now)
	return m, nil
}

// CmdResetError clears the communication error (the error flag) of
// devices. The original software sends it right before a radio command
// to a device whose last radiogram failed. The Cube answers with an S
// line. Verified on hardware.
func CmdResetError(addrs ...RFAddress) Message {
	var raw []byte
	for _, a := range addrs {
		b := a.Bytes()
		raw = append(raw, b[:]...)
	}
	return Message{Type: 'r', Data: fmt.Sprintf("%02x,%s", len(addrs), b64.EncodeToString(raw))}
}

// ParseResetError decodes the data of an r: command, as CmdResetError
// builds it and the original software sends it: the devices it resets.
func ParseResetError(data string) ([]RFAddress, error) {
	n, b, ok := strings.Cut(strings.TrimSpace(data), ",")
	if !ok {
		return nil, fmt.Errorf("r: want count,addresses, got %q", data)
	}
	count, err := strconv.ParseUint(n, 16, 8)
	if err != nil {
		return nil, fmt.Errorf("r: bad count %q", n)
	}
	raw, err := b64.DecodeString(b)
	if err != nil {
		return nil, fmt.Errorf("r: bad addresses: %w", err)
	}
	if len(raw) != 3*int(count) {
		return nil, fmt.Errorf("r: count %d but %d address bytes", count, len(raw))
	}
	var addrs []RFAddress
	for i := 0; i < len(raw); i += 3 {
		addrs = append(addrs, RFAddressFromBytes(raw[i:i+3]))
	}
	return addrs, nil
}

// Radio command codes used in s messages: the radiogram types
// (RadiogramType) Massimo sends, as the byte of the frame's header.
const (
	RFSetTemperature  = byte(RadiogramControlMode)
	RFSetWeekProgram  = byte(RadiogramConfigWeekTemperatureProfile)
	RFSetTemperatures = byte(RadiogramConfigTemperatures)
	RFSetValveConfig  = byte(RadiogramConfigValveFunctions)
	RFAddLinkPartner  = byte(RadiogramAddLinkPartner)
	RFRemoveLink      = byte(RadiogramRemoveLinkPartner)
	RFSetGroupAddress = byte(RadiogramSetGroupAddress)
	RFRemoveGroup     = byte(RadiogramRemoveGroupAddress)
	RFLockControls    = byte(RadiogramLockManualControls)
	RFSetDisplayMode  = byte(RadiogramSwitchDisplaySetPointActual)
)

// Target addresses a radio command to a single device or to a room.
type Target struct {
	RFAddress RFAddress // device address; ignored by devices for room commands
	RoomID    uint8
	Room      bool // address all devices of the room
}

func (t Target) header(cmd byte) []byte {
	flags := byte(0x00)
	if t.Room {
		flags = 0x04
	}
	a := t.RFAddress.Bytes()
	return []byte{0x00, flags, cmd, 0, 0, 0, a[0], a[1], a[2], t.RoomID}
}

func send(payload []byte) Message { return Message{Type: 's', Data: b64.EncodeToString(payload)} }

// RadioCommand is an s: command: the radio command code
// (RFSetTemperature and the others), whom it addresses, and the payload
// after the header, which its methods decode.
type RadioCommand struct {
	Command byte
	Target  Target
	Payload []byte
}

// ParseRadioCommand decodes the header of an s: command's data, as a
// client of the LAN proxy sends it, and keeps the payload after it.
func ParseRadioCommand(data string) (RadioCommand, error) {
	raw, err := b64.DecodeString(strings.TrimSpace(data))
	if err != nil {
		return RadioCommand{}, fmt.Errorf("s: %w", err)
	}
	if len(raw) < 10 {
		return RadioCommand{}, fmt.Errorf("s: %d bytes, want a header of 10", len(raw))
	}
	return RadioCommand{Command: raw[2], Target: Target{RFAddress: RFAddressFromBytes(raw[6:9]), RoomID: raw[9], Room: raw[1]&0x04 != 0},
		Payload: append([]byte(nil), raw[10:]...)}, nil
}

// SetTemperature is what a 0x40 radio command sets: the mode, the
// setpoint, and a vacation's end.
type SetTemperature struct {
	Mode Mode
	// Setpoint is 0 for auto without a temperature: the device follows
	// its week programme.
	Setpoint float64
	Until    Until // ModeVacation only
}

// SetTemperature decodes a 0x40 command's payload, as CmdSetTemperature
// builds it.
func (c RadioCommand) SetTemperature() (SetTemperature, error) {
	p := c.Payload
	if c.Command != RFSetTemperature || len(p) < 1 {
		return SetTemperature{}, fmt.Errorf("s: not a set temperature command (0x%02x, %d bytes)", c.Command, len(p))
	}
	st := SetTemperature{Mode: Mode(p[0] >> 6), Setpoint: DecodeTemp(p[0] & 0x3f)}
	if st.Mode == ModeVacation {
		if len(p) < 4 {
			return SetTemperature{}, fmt.Errorf("s: vacation without its end (%d bytes)", len(p))
		}
		y, m, d := decodeUntilDate(p[1], p[2])
		st.Until = Until{Year: y, Month: m, Day: d, Minutes: int(p[3]&0x3f) * 30}
	}
	return st, nil
}

// Locked decodes a 0x80 command's payload, as CmdLockControls builds
// it: true locks the device's buttons.
func (c RadioCommand) Locked() (bool, error) {
	if c.Command != RFLockControls || len(c.Payload) < 1 {
		return false, fmt.Errorf("s: not a lock command (0x%02x, %d bytes)", c.Command, len(c.Payload))
	}
	return c.Payload[0]&0x01 != 0, nil
}

// DisplayActual decodes a 0x82 command's payload, as CmdSetDisplayActual
// builds it: true shows the measured temperature.
func (c RadioCommand) DisplayActual() (bool, error) {
	if c.Command != RFSetDisplayMode || len(c.Payload) < 1 {
		return false, fmt.Errorf("s: not a display command (0x%02x, %d bytes)", c.Command, len(c.Payload))
	}
	return c.Payload[0]&0x04 != 0, nil
}

// Temperatures decodes a 0x11 command's payload, as CmdSetTemperatures
// builds it.
func (c RadioCommand) Temperatures() (TemperatureSettings, error) {
	p := c.Payload
	if c.Command != RFSetTemperatures || len(p) < 7 {
		return TemperatureSettings{}, fmt.Errorf("s: not a temperatures command (0x%02x, %d bytes)", c.Command, len(p))
	}
	return TemperatureSettings{Comfort: DecodeTemp(p[0]), Eco: DecodeTemp(p[1]), Max: DecodeTemp(p[2]), Min: DecodeTemp(p[3]),
		Offset: DecodeTemp(p[4]) - 3.5, WindowOpen: DecodeTemp(p[5]), WindowOpenMinutes: int(p[6]) * 5}, nil
}

// ValveSettings decodes a 0x12 command's payload, as CmdSetValveConfig
// builds it; the percentages are read as a C line reads them.
func (c RadioCommand) ValveSettings() (ValveSettings, error) {
	p := c.Payload
	if c.Command != RFSetValveConfig || len(p) < 4 {
		return ValveSettings{}, fmt.Errorf("s: not a valve command (0x%02x, %d bytes)", c.Command, len(p))
	}
	boost := int(p[0]>>5) * 5
	if p[0]>>5 == 7 {
		boost = 60
	}
	return ValveSettings{BoostMinutes: boost, BoostValvePct: int(p[0]&0x1f) * 5, DecalcDay: Weekday(p[1] >> 5), DecalcHour: int(p[1] & 0x1f),
		MaxValvePct: pctFrom255(p[2]), ValveOffsetPct: pctFrom255(p[3])}, nil
}

// DayProgramPart is the part of a day's programme that one 0x10 command
// carries: the first telegram's points from 0, a long day's second from
// 7, the padding left out; Last says that it ends the day, with the 24:00
// point.
type DayProgramPart struct {
	Day    Weekday
	From   int
	Points DayProgram
	Last   bool
}

// DayProgram decodes a 0x10 command's payload, as CmdSetDayProgram
// builds it.
func (c RadioCommand) DayProgram() (DayProgramPart, error) {
	p := c.Payload
	if c.Command != RFSetWeekProgram || len(p) < 3 {
		return DayProgramPart{}, fmt.Errorf("s: not a day programme command (0x%02x, %d bytes)", c.Command, len(p))
	}
	part := DayProgramPart{Day: Weekday(p[0] & 0x0f)}
	if part.Day > Friday {
		return DayProgramPart{}, fmt.Errorf("s: day programme of weekday %d", part.Day)
	}
	if p[0]&0x10 != 0 {
		part.From = 7
	}
	for off := 1; off+1 < len(p) && !part.Last; off += 2 {
		sp := decodeSwitchPoint(uint16(p[off])<<8 | uint16(p[off+1]))
		part.Points = append(part.Points, sp)
		part.Last = sp.Until >= 24*60
	}
	return part, nil
}

// Shown reports whether day, a day's programme as a C line holds it,
// holds the part: its points in their place, and nothing after them
// where the part ends the day.
func (p DayProgramPart) Shown(day DayProgram) bool {
	end := p.From + len(p.Points)
	if len(day) < end || p.Last && len(day) != end {
		return false
	}
	return slices.Equal(day[p.From:end], p.Points)
}

// CmdSetTemperature sets setpoint and mode. For ModeVacation, until must be
// set; for ModeAuto a zero temperature lets the device follow its week program.
//
// Addressing, as observed on hardware: a device that belongs to a room
// must be addressed as its room (room flag and id; the Cube discards a
// direct command to a room member), which is also what the original
// software sends. A device outside any room takes flags 0 and room 0.
// SetpointTarget builds the right one.
func CmdSetTemperature(t Target, temp float64, mode Mode, until Until) (Message, error) {
	if !t.Room && t.RoomID != 0 {
		return Message{}, fmt.Errorf("set temperature: a device in room %d must be addressed as the room (Room=true)", t.RoomID)
	}
	var v uint8
	if !(mode == ModeAuto && temp == 0) {
		var err error
		if v, err = EncodeTemp(temp); err != nil {
			return Message{}, err
		}
	}
	p := append(t.header(RFSetTemperature), v|byte(mode)<<6)
	if mode == ModeVacation {
		if until.IsZero() {
			return Message{}, fmt.Errorf("vacation mode needs an end time")
		}
		u, err := encodeUntil(until)
		if err != nil {
			return Message{}, err
		}
		p = append(p, u...)
	}
	return send(p), nil
}

// SetpointTarget addresses a set-temperature command for a device: its
// room when it has one, the device itself otherwise.
func SetpointTarget(rf RFAddress, room uint8) Target {
	return Target{RFAddress: rf, RoomID: room, Room: room != 0}
}

// CmdSetDayProgram writes the switch points of one weekday. Programs with
// more than 7 points need two telegrams: the first carries points 1 to 7,
// the second points 8 to 13, marked with bit 4 (0x10) of the day byte. Each
// is padded with its last point, the first to 7 and the second to 6, as
// the original software 1.4.6 builds them
// (SetRoomWeekTemperatureProfile.createDayPartSpec). The long form was
// verified on hardware on 2026-11-15 (Cube firmware 1.1.3): the device's C
// line held all 8 points of a test day.
func CmdSetDayProgram(t Target, day Weekday, prog DayProgram) ([]Message, error) {
	if day > Friday {
		return nil, fmt.Errorf("invalid weekday %d", day)
	}
	if err := prog.Validate(); err != nil {
		return nil, err
	}
	words := make([]uint16, len(prog))
	for i, p := range prog {
		words[i], _ = encodeSwitchPoint(p) // validated above
	}
	build := func(dayByte byte, w []uint16) Message {
		p := append(t.header(RFSetWeekProgram), dayByte)
		for _, v := range w {
			p = append(p, byte(v>>8), byte(v))
		}
		return send(p)
	}
	first := words[:min(7, len(words))]
	for len(first) < 7 {
		first = append(first, first[len(first)-1])
	}
	out := []Message{build(byte(day), first)}
	if len(words) > 7 {
		second := append([]uint16(nil), words[7:]...)
		for len(second) < 6 {
			second = append(second, second[len(second)-1])
		}
		out = append(out, build(byte(day)|0x10, second))
	}
	return out, nil
}

// TemperatureSettings are the preset temperatures of a thermostat.
type TemperatureSettings struct {
	Comfort, Eco, Max, Min float64
	Offset                 float64 // -3.5 .. +3.5 °C
	WindowOpen             float64
	WindowOpenMinutes      int // multiple of 5
}

// CmdSetTemperatures writes the preset temperatures (radio command 0x11).
func CmdSetTemperatures(t Target, s TemperatureSettings) (Message, error) {
	p := t.header(RFSetTemperatures)
	for _, c := range []float64{s.Comfort, s.Eco, s.Max, s.Min} {
		v, err := EncodeTemp(c)
		if err != nil {
			return Message{}, err
		}
		p = append(p, v)
	}
	if s.Offset < -3.5 || s.Offset > 3.5 || s.Offset*2 != float64(int(s.Offset*2)) {
		return Message{}, fmt.Errorf("offset %.1f: must be a multiple of 0.5 between -3.5 and 3.5", s.Offset)
	}
	p = append(p, uint8((s.Offset+3.5)*2))
	w, err := EncodeTemp(s.WindowOpen)
	if err != nil {
		return Message{}, err
	}
	if s.WindowOpenMinutes < 0 || s.WindowOpenMinutes > 255*5 || s.WindowOpenMinutes%5 != 0 {
		return Message{}, fmt.Errorf("window open duration %d min: must be a multiple of 5", s.WindowOpenMinutes)
	}
	return send(append(p, w, byte(s.WindowOpenMinutes/5))), nil
}

// ValveSettings configures boost, decalcification and valve limits.
type ValveSettings struct {
	BoostMinutes   int // 0, 5, 10 … 30, or 60
	BoostValvePct  int // multiple of 5
	DecalcDay      Weekday
	DecalcHour     int
	MaxValvePct    int
	ValveOffsetPct int
}

// CmdSetValveConfig writes valve settings (radio command 0x12).
func CmdSetValveConfig(t Target, s ValveSettings) (Message, error) {
	var dur int
	switch {
	case s.BoostMinutes == 60:
		dur = 7
	case s.BoostMinutes >= 0 && s.BoostMinutes <= 30 && s.BoostMinutes%5 == 0:
		dur = s.BoostMinutes / 5
	default:
		return Message{}, fmt.Errorf("boost duration %d min: must be 0..30 in steps of 5, or 60", s.BoostMinutes)
	}
	if s.BoostValvePct < 0 || s.BoostValvePct > 100 || s.BoostValvePct%5 != 0 {
		return Message{}, fmt.Errorf("boost valve %d%%: must be 0..100 in steps of 5", s.BoostValvePct)
	}
	if s.DecalcDay > Friday || s.DecalcHour < 0 || s.DecalcHour > 23 {
		return Message{}, fmt.Errorf("invalid decalcification time")
	}
	for _, v := range []int{s.MaxValvePct, s.ValveOffsetPct} {
		if v < 0 || v > 100 {
			return Message{}, fmt.Errorf("valve percentage %d out of range", v)
		}
	}
	p := append(t.header(RFSetValveConfig),
		byte(dur<<5|s.BoostValvePct/5),
		byte(s.DecalcDay)<<5|byte(s.DecalcHour),
		pctTo255(s.MaxValvePct),
		pctTo255(s.ValveOffsetPct))
	return send(p), nil
}

// CmdLinkPartner links (add=true) or unlinks a partner device, e.g. a
// shutter contact or wall thermostat to a radiator thermostat.
func CmdLinkPartner(t Target, add bool, partner RFAddress, partnerType DeviceType) Message {
	cmd := byte(RFRemoveLink)
	if add {
		cmd = RFAddLinkPartner
	}
	a := partner.Bytes()
	return send(append(t.header(cmd), a[0], a[1], a[2], byte(partnerType)))
}

// CmdSetGroup assigns (0x22) or removes (0x23) a device's group, the
// room its C line names in byte 5 of its payload. Both are confirmed on
// the test Cube (firmware 1.1.3, 2026-11-26, docs/cube-protocol.md):
// 0x22 sets the byte to room, also a room the Cube's room and device list
// does not have, once the device heard it; 0x23 sets it to 0 where room
// is the room the byte names, and naming another room the device refuses
// it: the byte stays, and the Cube sets the device's error flag with
// 0x23 as the radiogram that failed. A room's wakeup reaches only the
// devices whose C line names the room: a device in no group, or in
// another, hears these only after a wakeup of its own (WakeupDevice).
func CmdSetGroup(dev RFAddress, room uint8, remove bool) Message {
	cmd := byte(RFSetGroupAddress)
	if remove {
		cmd = RFRemoveGroup
	}
	return send(append(Target{RFAddress: dev}.header(cmd), room))
}

// CmdLockControls locks (true) or unlocks (false) the buttons of a
// thermostat, the "Kindersicherung/Bediensperre" that the device shows
// as "LoC". Radiogram 0x80 is listed by the original software, which
// never sends it; the one-byte payload mirrors 0x82. Both directions
// are verified on radiator thermostats (firmware 22).
func CmdLockControls(t Target, locked bool) Message {
	v := byte(0)
	if locked {
		v = 0x01
	}
	return send(append(t.header(RFLockControls), v))
}

// CmdSetDisplayActual makes a wall thermostat show the measured (true) or
// the set temperature (false).
func CmdSetDisplayActual(t Target, actual bool) Message {
	v := byte(0)
	if actual {
		v = 0x04
	}
	return send(append(t.header(RFSetDisplayMode), v))
}
