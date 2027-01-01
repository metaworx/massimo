// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The server's time zone (AP Apartments v1.4, Block 4, D51-E; docs/store.md
// section 5, docs/api-v1.md, "GET and PUT /api/v1/settings"): the setting
// server.time_zone (store.TimeZoneKey), a zone's name Go loads or a fixed
// offset, which the apartments' stays are read in where an apartment names
// no zone of its own.
// Go's zone database is embedded (time/tzdata), so that any host, Windows
// included, loads any name, and a test needs no zoneinfo.
//
// The setting is written once, at the first start that finds none, with the
// system's own value (initTimeZone): the IANA name of the system's zone
// (TZ, a path through its links, /etc/localtime, on Windows the registry's
// key name mapped by CLDR's table, windowszones.go); where no name is found,
// the system's current fixed offset, "+02:00". Later starts never overwrite
// it.
//
// A zone that is UTC, a fixed offset or a short name (GMT, Etc/*, CET,
// EST5EDT) names no place, so the server cannot know the place's rules,
// summer time among them: the log gets a time_zone line at warn, once per
// occasion, the creation or a change to such a value, not at each start. It is settled by a change to a named
// zone (a time_zone_ok line, as a settle rule) or by a holder of settings
// (POST /api/v1/log/alerts/{id}/settle); a settle by hand stands until the
// setting changes to a value that is not named again. The box's record of
// the warning (store.TimeZoneToldKey, alert_told.go) is stored before the
// line, and a line the log lost is told again.
//
// The Cube's last time-zone rules are kept beside, for the apartments'
// check (noteCubeZone, store.NoteCubeZone).

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	_ "time/tzdata" // the zone database in every binary and every test
)

// The kinds of the log lines of the warning.
const (
	kindTimeZone   = "time_zone"
	kindTimeZoneOK = "time_zone_ok"
)

// The lines of serve's log for the warning and the line that settles it.
const (
	timeZoneMessage = "the server's time zone is UTC, an offset or a short name such as CET, which name no place: " +
		"the server cannot know the place's rules, summer time among them; set a named zone such as Europe/Zurich"
	timeZoneOKMessage = "the server's time zone's warning settled"
)

// systemZoneName is the name of the system's zone that Go loads, "" where
// none is found: systemZoneFrom of TZ, /etc/localtime and the registry. A
// variable for the tests.
var systemZoneName = func() string { return systemZoneFrom(os.Getenv("TZ"), localtimePath, systemZoneKey()) }

// systemZoneFrom is the name of the system's zone from TZ (a zone's name, or
// a path, through its links, into a zoneinfo directory), the link localtime
// and, on Windows, the registry's key name of the zone (key); "" where none
// of them gives a name Go loads.
func systemZoneFrom(tz, localtime, key string) string {
	if tz = strings.TrimPrefix(strings.TrimSpace(tz), ":"); tz != "" {
		if name := zoneOfFile(tz); name != "" {
			return name
		}
		if _, err := store.ParseZone(tz); err == nil {
			return tz
		}
	}
	if name := zoneOfFile(localtime); name != "" {
		return name
	}
	if name, ok := windowsZones[key]; ok {
		return name
	}
	return ""
}

// zoneOfFile is the zone's name a path leads to: it follows the path's
// links, one at a time, until one is into a zoneinfo directory, whose rest
// is the name ("" where none is). It stops at the first such path, not at
// the file the links end at, which may be another name of the same zone.
func zoneOfFile(p string) string {
	for i := 0; i < 8 && p != ""; i++ {
		if name := zoneOfPath(filepath.ToSlash(p)); name != filepath.ToSlash(p) {
			return name
		}
		l, err := os.Readlink(p)
		if err != nil {
			return ""
		}
		if !filepath.IsAbs(l) {
			l = filepath.Join(filepath.Dir(p), l)
		}
		p = l
	}
	return ""
}

// fixedOffsetName is an offset from UTC in seconds as a zone, "+02:00".
func fixedOffsetName(seconds int) string {
	sign := "+"
	if seconds < 0 {
		sign, seconds = "-", -seconds
	}
	m := (seconds + 30) / 60
	return fmt.Sprintf("%s%02d:%02d", sign, m/60%24, m%60)
}

// systemZone is the zone the setting starts from, and the default it goes
// back to: the system's own, the name of its zone where Go loads one, else
// its current fixed offset.
func (s *Server) systemZone() string {
	name := systemZoneName()
	if s.opts.systemZone != nil {
		name = s.opts.systemZone()
	}
	if _, err := store.ParseZone(name); err == nil {
		return strings.TrimSpace(name)
	}
	off := func() int { _, o := time.Now().Zone(); return o }
	if s.opts.systemOffset != nil {
		off = s.opts.systemOffset
	}
	return fixedOffsetName(off())
}

// zoneSetting is the setting server.time_zone as it is stored, "" where it
// is not.
func (s *Server) zoneSetting(ctx context.Context) string {
	if st := s.opts.Store; st != nil {
		if raw, ok, _ := st.Setting(ctx, store.TimeZoneKey); ok {
			var v string
			if json.Unmarshal(raw, &v) == nil {
				return v
			}
		}
	}
	return ""
}

// zoneRestored tells what a restore left of the setting, as a PUT does
// (zoneChanged): was is its value before. A restore that left none writes
// the system's, as the first start does.
func (s *Server) zoneRestored(ctx context.Context, was string, by int64) {
	now := s.zoneSetting(ctx)
	switch {
	case now == "":
		s.initTimeZoneFrom(ctx, was, by)
	case now != was:
		s.zoneChanged(was, now, by, "changed")
	}
}

// initTimeZone writes the setting at the first start that finds none, and
// tells it, a warning where the zone is not named.
func (s *Server) initTimeZone(ctx context.Context) {
	rec, _, err := s.zoneTold(ctx)
	if err != nil {
		s.log.Warn("store: the server's time zone's record not read", "error", err)
		return
	}
	s.initTimeZoneFrom(ctx, rec.Zone, 0)
}

// zoneToldRecord is the box's own record of the warning (store.TimeZoneToldKey):
// the value of the setting it was last told, and the alert's state (the
// record of alert_told.go); an object. A record of the form before, the
// value alone as a string, reads as that value with the state "open".
type zoneToldRecord struct {
	Zone  string `json:"zone"`
	State string `json:"state,omitempty"`
	// Occasion is the occasion of the line told, for a line told again.
	Occasion string `json:"occasion,omitempty"`
}

// zoneTold reads the record, and whether there is one.
func (s *Server) zoneTold(ctx context.Context) (zoneToldRecord, bool, error) {
	st := s.opts.Store
	if st == nil {
		return zoneToldRecord{}, false, nil
	}
	raw, ok, err := st.Setting(ctx, store.TimeZoneToldKey)
	if err != nil || !ok {
		return zoneToldRecord{}, false, err
	}
	var zone string
	if json.Unmarshal(raw, &zone) == nil {
		return zoneToldRecord{Zone: zone, State: toldOpen}, true, nil
	}
	var rec zoneToldRecord
	if json.Unmarshal(raw, &rec) != nil {
		return zoneToldRecord{}, false, nil
	}
	return rec, true, nil
}

// zoneSetTold stores the record.
func (s *Server) zoneSetTold(ctx context.Context, rec zoneToldRecord) error {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return nil
	}
	return st.SetSetting(ctx, store.TimeZoneToldKey, rec)
}

// zoneSettledByHand records that a holder of settings settled the warning,
// before its settled line is written (settleLogAlert), under s.settleMu.
func (s *Server) zoneSettledByHand(ctx context.Context) error {
	rec, _, err := s.zoneTold(ctx)
	if err != nil {
		return err
	}
	if rec.Zone == "" {
		rec.Zone = s.zoneSetting(ctx)
	}
	rec.State = toldSettled
	return s.zoneSetTold(ctx, rec)
}

// initTimeZoneFrom is initTimeZone where the setting had the value was
// before (a restore that left none), whose warning it settles.
func (s *Server) initTimeZoneFrom(ctx context.Context, was string, by int64) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return
	}
	raw, ok, err := st.Setting(ctx, store.TimeZoneKey)
	if err != nil {
		s.log.Warn("store: the server's time zone not read", "error", err)
		return
	}
	if ok {
		// A change the running server did not see (massimo server restore,
		// an edit while it was stopped) is told now, from the value the
		// warning was last told; a store with no record yet only gets one.
		var cur string
		if json.Unmarshal(raw, &cur) != nil {
			return
		}
		told, known, err := s.zoneTold(ctx)
		if err != nil {
			s.log.Warn("store: the server's time zone's record not read", "error", err)
			return
		}
		switch {
		case !known:
			if err := s.zoneSetTold(ctx, zoneToldRecord{Zone: cur}); err != nil {
				s.log.Warn("store: the server's time zone's record not written", "error", err)
			}
		case told.Zone != cur:
			s.zoneChanged(told.Zone, cur, 0, "changed")
		default:
			s.zoneAlert(ctx) // a line the log lost is told again
		}
		return
	}
	name := s.systemZone()
	if err := st.SetSetting(ctx, store.TimeZoneKey, name); err != nil {
		s.log.Warn("store: the server's time zone not written", "error", err)
		return
	}
	s.log.Info("the server's time zone set from the system's", "zone", name)
	s.zoneChanged(was, name, by, "created")
}

// zoneChanged tells a new value of the setting: the open warning of the
// value before is settled by a time_zone_ok line, and a value that is not
// named raises a new one; occasion is "created" or "changed". The same
// value says nothing. The record (alert_told.go) is stored first: where it
// cannot be, nothing is told, and the next start tells it.
func (s *Server) zoneChanged(from, to string, by int64, occasion string) {
	ctx := context.Background()
	s.settleMu.Lock()
	defer s.settleMu.Unlock()
	rec, known, err := s.zoneTold(ctx)
	if err != nil {
		s.log.Warn("store: the server's time zone's record not read", "error", err)
		return
	}
	if from == to && occasion != "created" {
		if !known || rec.Zone == to {
			// no change: the record keeps its state
			rec.Zone = to
			if err := s.zoneSetTold(ctx, rec); err != nil {
				s.log.Warn("store: the server's time zone's record not written", "error", err)
			}
			return
		}
		// the record is of another value: an earlier change was not told
		// (its record could not be written), and this one tells it
		from, occasion = rec.Zone, "changed"
	}
	next := zoneToldRecord{Zone: to}
	unnamedFrom := from != "" && !store.ZoneNamed(from)
	if !store.ZoneNamed(to) {
		next.State, next.Occasion = toldOpen, occasion
	} else if unnamedFrom {
		next.State = toldOpen // zoneAlertLocked settles the warning, a line lost with a crash too
	}
	if err := s.zoneSetTold(ctx, next); err != nil {
		s.log.Warn("store: the server's time zone's record not written", "error", err)
		return
	}
	if !store.ZoneNamed(to) {
		if unnamedFrom {
			s.logServer(systemEvent("time_zone_ok", by, map[string]any{"zone": to}))
		}
		s.zoneRaise(to, by, occasion)
		return
	}
	s.zoneAlertLocked(ctx, by)
}

// zoneRaise writes the warning's line.
func (s *Server) zoneRaise(zone string, by int64, occasion string) {
	ev := systemEvent("time_zone", by, map[string]any{"zone": zone, "occasion": occasion})
	ev.Level = "warn"
	s.logServer(ev)
}

// zoneAlert reads the warning against the setting, as it was told: a line the
// log lost while the zone is still not named is told again, with its
// occasion; a warning whose zone became named, with no line to say it, is
// settled and its state cleared, also an open line that the record says
// nothing of. A setting changed behind the server's back
// is initTimeZoneFrom's.
func (s *Server) zoneAlert(ctx context.Context) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return
	}
	s.settleMu.Lock()
	defer s.settleMu.Unlock()
	s.zoneAlertLocked(context.WithoutCancel(ctx), 0)
}

// zoneAlertLocked is zoneAlert with s.settleMu held; by is who the
// counterpart line names.
func (s *Server) zoneAlertLocked(ctx context.Context, by int64) {
	cur := s.zoneSetting(ctx)
	rec, known, err := s.zoneTold(ctx)
	if err != nil || cur == "" {
		return
	}
	if !store.ZoneNamed(cur) {
		if !known || rec.Zone != cur || rec.State == "" {
			return
		}
		lost, err := s.alertLost(ctx, kindTimeZone, rec.State)
		if err != nil {
			s.log.Warn("log: the time zone alert's lines not read", "error", err)
			return
		}
		if lost {
			s.zoneRaise(cur, by, cmp.Or(rec.Occasion, "changed"))
		}
		return
	}
	open, err := s.openAlertLines(ctx, kindTimeZone)
	if err == nil && len(open) > 0 {
		s.logServer(systemEvent("time_zone_ok", by, map[string]any{"zone": cur}))
	}
	// An open line is settled whatever the record says, since a restore
	// brings one back without it, and a crash can part the two; the record
	// is written only where it says something.
	if err == nil && known && rec.State != "" {
		rec.State, rec.Occasion = "", ""
		err = s.zoneSetTold(ctx, rec)
	}
	if err != nil {
		if !errors.Is(err, errAlertsPending) { // else the next read settles it
			s.log.Warn("log: the time zone alert not settled", "error", err)
		}
	}
}

// noteCubeZone keeps the time-zone rules the Cube's greeting brought, where
// they differ from the stored ones (store.NoteCubeZone).
func (s *Server) noteCubeZone(ctx context.Context, rt *runtime) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return
	}
	z, ok := cubeZone(rt.client.Snapshot())
	serial := rt.cubeSerial()
	if !ok || serial == "" {
		return
	}
	if _, err := st.NoteCubeZone(ctx, serial, store.ZoneRules{Winter: z.Winter, Summer: z.Summer}); err != nil {
		s.log.Warn("store: the cube's time-zone rules not kept", "cube", serial, "error", err)
	}
}
