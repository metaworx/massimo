// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/roomorder"
)

// The week programme's tag (docs/api-v1.md, "The programme's tag"): an
// editor that read a programme sends its tag back with its write, and a
// programme changed since, in another client or at a device, is refused
// with 412 instead of being overwritten unseen. The tag covers every
// thermostat of the room, since a room's programme is its members' and a
// write to one of them changes the room. A programme written and not yet in
// the devices' configurations, which the server re-reads a few minutes
// after a write, counts as written: the room shows it, marked pending,
// under its own tag.

// pendingTimeout is how long a written programme counts as written
// without the devices' configurations showing it; then the server shows
// what they show.
const pendingTimeout = 10 * time.Minute

// pendingPrograms is the programmes written and not yet confirmed, by
// device.
type pendingPrograms struct {
	mu  sync.Mutex
	set map[cube.RFAddress]pendingProgram
	// cfg is each thermostat's configuration as its last config event
	// had it, for what the next one changed.
	cfg map[cube.RFAddress]cube.DeviceConfig
}

type pendingProgram struct {
	prog  cube.WeekProgram
	until time.Time
}

// note records the programme a write leaves a device with: its current
// one with the days written replaced.
func (p *pendingPrograms) note(rf cube.RFAddress, prog cube.WeekProgram) {
	p.mu.Lock()
	defer p.mu.Unlock()
	if p.set == nil {
		p.set = map[cube.RFAddress]pendingProgram{}
	}
	p.set[rf] = pendingProgram{prog: prog, until: time.Now().Add(pendingTimeout)}
}

// programOf is a device's week programme as the server shows it: the
// one written where it is still on its way, else its configuration's;
// pending says which. A configuration that shows the written programme,
// or a write older than pendingTimeout, ends the pending one; the latter's
// entry is left to the follow-up, which checks as it drops it
// (dropLapsed). The configuration is read under the lock that ends the
// entry: one read before it, and kept past another call's ending of the
// entry on a newer configuration, would show the old programme as no
// longer pending.
func (rt *runtime) programOf(rf cube.RFAddress) (prog cube.WeekProgram, pending, ok bool) {
	p := &rt.programs
	p.mu.Lock()
	defer p.mu.Unlock()
	c := rt.client.Snapshot().Config(rf)
	switch {
	case c == nil:
		return prog, false, false
	case c.Thermostat != nil:
		prog = c.Thermostat.WeekProgram
	case c.Wall != nil:
		prog = c.Wall.WeekProgram
	default:
		return prog, false, false
	}
	if w, had := p.set[rf]; had {
		switch {
		case samePrograms(w.prog, prog):
			delete(p.set, rf)
		case time.Now().Before(w.until):
			return w.prog, true, true
		}
	}
	return prog, false, true
}

// samePrograms reports whether two week programmes hold the same points.
func samePrograms(a, b cube.WeekProgram) bool { return reflect.DeepEqual(a, b) }

// withDays is a week programme with the days of a write's body replaced.
func withDays(prog cube.WeekProgram, body []byte) cube.WeekProgram {
	var days cube.WeekProgram
	if json.Unmarshal(body, &days) != nil {
		return prog
	}
	var given map[string]json.RawMessage
	json.Unmarshal(body, &given)
	out := prog
	for d := cube.Saturday; d <= cube.Friday; d++ {
		if _, ok := given[strings.ToLower(d.String())]; ok {
			out[d] = days[d]
		}
	}
	return out
}

// roomProgram is a room's week programme as the API shows it: each day
// decided over the room's thermostats by the one order (programOfRoom),
// with its source, the tag over every member's, whether one is still on
// its way, and whether the members' programmes are the same.
type roomProgram struct {
	members    []cube.RFAddress
	source     cube.RFAddress
	prog       cube.WeekProgram
	etag       string
	pending    bool
	consistent bool
	// next is when a temporary temperature ends next (roomorder.NextSwitch):
	// the day's next change of prog's temperature, else the midnight that
	// ends the day, "YYYY-MM-DD HH:MM" of the Cube's clock, and cubeNow that
	// clock as the answer is made, "YYYY-MM-DD HH:MM:SS"; a room's answer
	// alone sets them (writeRoomProgram), "" where unknown.
	next, cubeNow string
	// differing are the days on which the thermostats the Cube holds a
	// valid state for have different programmes, a written one counted as
	// written; nil but for a room's (programOfRoom).
	differing []string
}

// programTag is the tag of a list of programmes, in their order.
func programTag(progs []cube.WeekProgram) string {
	raw, _ := json.Marshal(progs)
	sum := sha256.Sum256(raw)
	return "p" + hex.EncodeToString(sum[:8])
}

// programOfRoom is a room's programme as the API shows it
// (RoomMajority.D19-A): each day what more than half of the room's
// thermostats have, else the first of the room's order's (its master,
// its wall thermostat, its radiator thermostats), one out of date passed
// over while every thermostat has reported since the Cube's restart and
// another is not out of date (roomConfig), each member's
// programme as programOf shows it, a written one still on its way
// counted as written. Its source is the first of the order whose week is
// the room's, else the first of the order. The tag covers every
// member's programme, in the members' order (radiator thermostats
// first): a change of any member changes it, the room's programme
// changed or not, as a write to the room would overwrite it, while a
// change of who decides the room's programme alone (a member passed over
// or back, another master), which no one made to a programme, leaves it
// and refuses no write. False where the room has no thermostat.
func (rt *runtime) programOfRoom(room uint8) (roomProgram, bool) {
	radiators, walls := roomThermostats(rt, room)
	rp := roomProgram{members: append(radiators, walls...), consistent: true}
	var progs []cube.WeekProgram
	own := map[cube.RFAddress]cube.WeekProgram{}
	for _, rf := range rp.members {
		prog, pending, ok := rt.programOf(rf)
		if !ok {
			continue
		}
		if len(progs) > 0 && !samePrograms(progs[0], prog) {
			rp.consistent = false
		}
		progs = append(progs, prog)
		own[rf] = prog
		rp.pending = rp.pending || pending
	}
	if len(progs) == 0 {
		return rp, false
	}
	snap := rt.client.Snapshot()
	s, order, ok := rt.roomConfig(room, func(rf cube.RFAddress) *cube.DeviceConfig { return withProgram(snap.Config(rf), own[rf]) })
	if !ok || len(order) == 0 {
		return rp, false
	}
	rp.prog, rp.source = s.Program, order[0]
	for _, rf := range order {
		if prog, ok := own[rf]; ok && samePrograms(prog, s.Program) {
			rp.source = rf
			break
		}
	}
	rp.etag = programTag(progs)
	rp.differing = []string{}
	var reporting []cube.WeekProgram
	for _, rf := range rp.members {
		if prog, ok := own[rf]; ok && !roomorder.Dead(snap, rf) {
			reporting = append(reporting, prog)
		}
	}
	for _, d := range []cube.Weekday{cube.Monday, cube.Tuesday, cube.Wednesday, cube.Thursday, cube.Friday, cube.Saturday, cube.Sunday} {
		if slices.ContainsFunc(reporting, func(p cube.WeekProgram) bool { return !slices.Equal(p[d], reporting[0][d]) }) {
			rp.differing = append(rp.differing, strings.ToLower(d.String()))
		}
	}
	return rp, true
}

// withProgram is a thermostat's configuration c with prog as its week
// programme, as one written and still on its way counts (programOf); c
// itself for another device's, or where prog is empty.
func withProgram(c *cube.DeviceConfig, prog cube.WeekProgram) *cube.DeviceConfig {
	if c == nil || samePrograms(prog, cube.WeekProgram{}) {
		return c
	}
	cp := *c
	switch {
	case c.Thermostat != nil:
		t := *c.Thermostat
		t.WeekProgram = prog
		cp.Thermostat = &t
	case c.Wall != nil:
		w := *c.Wall
		w.WeekProgram = prog
		cp.Wall = &w
	}
	return &cp
}

// programOfDevice is a device's programme as the API shows it: a room
// member's tag is its room's, since a write to the room or to another
// member changes it too; a device in no room has its own.
func (rt *runtime) programOfDevice(rf cube.RFAddress, c *cube.DeviceConfig) (roomProgram, bool) {
	if c.RoomID != 0 {
		if rp, ok := rt.programOfRoom(c.RoomID); ok {
			prog, pending, _ := rt.programOf(rf)
			rp.source, rp.prog, rp.pending, rp.differing = rf, prog, pending, nil
			return rp, true
		}
	}
	prog, pending, ok := rt.programOf(rf)
	if !ok {
		return roomProgram{}, false
	}
	return roomProgram{members: []cube.RFAddress{rf}, source: rf, prog: prog, etag: programTag([]cube.WeekProgram{prog}), pending: pending, consistent: true}, true
}

// writeProgram answers a GET of a programme: its days, the source, the
// tag in the body and in the ETag header, pending, program_consistent,
// for a room's, differing_days and, where rp has them, next_switch and
// cube_now.
func writeProgram(w http.ResponseWriter, rp roomProgram) error {
	days, err := json.Marshal(rp.prog)
	if err != nil {
		return fail(http.StatusInternalServerError, "week programme of %s: %v", rp.source, err)
	}
	var out map[string]any
	json.Unmarshal(days, &out)
	out["source"] = rp.source.String()
	out["etag"] = rp.etag
	out["pending"] = rp.pending
	out["program_consistent"] = rp.consistent
	if rp.next != "" {
		out["next_switch"] = rp.next
	}
	if rp.cubeNow != "" {
		out["cube_now"] = rp.cubeNow
	}
	if rp.differing != nil {
		out["differing_days"] = rp.differing
	}
	w.Header().Set("ETag", quoteTag(rp.etag))
	writeJSON(w, http.StatusOK, out)
	return nil
}

// checkIfMatch refuses a write whose If-Match names another tag than the
// current one with 412 and program_changed, carrying the current tag; a
// write without it is unconditional, "*" matches any.
func checkIfMatch(r *http.Request, current string) error {
	h := strings.TrimSpace(r.Header.Get("If-Match"))
	if h == "" || h == "*" {
		return nil
	}
	for _, t := range strings.Split(h, ",") {
		t = strings.TrimSpace(t)
		t = strings.TrimPrefix(t, "W/")
		if strings.Trim(t, `"`) == current {
			return nil
		}
	}
	he := refuse(http.StatusPreconditionFailed, codeProgramChanged).(*httpError)
	he.etag = current
	return he
}

// quoteTag is a tag as the ETag header carries it.
func quoteTag(t string) string { return `"` + t + `"` }

// configChanged says what of a thermostat's configuration its new C line
// changed against the one the runtime saw before: program and temps
// (the presets, boost and valve settings), with the programme's tag
// where it changed; nothing for a device's first one.
func (rt *runtime) configChanged(rf cube.RFAddress) ([]string, string) {
	c := rt.client.Snapshot().Config(rf)
	if c == nil || c.Thermostat == nil && c.Wall == nil {
		return nil, ""
	}
	p := &rt.programs
	p.mu.Lock()
	if p.cfg == nil {
		p.cfg = map[cube.RFAddress]cube.DeviceConfig{}
	}
	old, had := p.cfg[rf]
	p.cfg[rf] = *c
	p.mu.Unlock()
	if !had {
		return nil, ""
	}
	progOf := func(c cube.DeviceConfig) (cube.WeekProgram, any) {
		if c.Thermostat != nil {
			t := *c.Thermostat
			prog := t.WeekProgram
			t.WeekProgram = cube.WeekProgram{}
			return prog, t
		}
		w := *c.Wall
		prog := w.WeekProgram
		w.WeekProgram, w.DisplayActual, w.Extra = cube.WeekProgram{}, nil, nil
		return prog, w
	}
	op, ot := progOf(old)
	np, nt := progOf(*c)
	var changed []string
	etag := ""
	if !samePrograms(op, np) {
		changed = append(changed, "program")
		if rp, ok := rt.programOfDevice(rf, c); ok {
			etag = rp.etag
		}
	}
	if !reflect.DeepEqual(ot, nt) {
		changed = append(changed, "temps")
	}
	return changed, etag
}

// publishVirtualConfig announces a member's changed configuration as a
// config event of its room's virtual wall thermostat too, for a client
// that follows the room by it.
func (s *Server) publishVirtualConfig(rt *runtime, rf cube.RFAddress, changed []string, etag string) {
	c := rt.client.Snapshot().Config(rf)
	if c == nil || c.RoomID == 0 {
		return
	}
	md := rt.client.Snapshot().Metadata()
	if md == nil {
		return
	}
	room, ok := rt.hidden().Room(md, c.RoomID)
	if !ok {
		return
	}
	d := s.virtualDetail(rt, room)
	_, walls := roomThermostats(rt, room.ID)
	ev := event{Kind: "config", Device: d.RFAddress, Serial: d.Serial, Source: "device", Level: "info", Time: time.Now(),
		Changed: changed, Etag: etag, virtual: true, wallRoom: len(walls) > 0}
	rt.subsMu.Lock()
	rt.publishLocked(ev, 0)
	rt.subsMu.Unlock()
}
