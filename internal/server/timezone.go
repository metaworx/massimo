// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The server's time zone (AP Apartments v1.4, Block 4, D51-E; docs/store.md
// section 5, docs/api-v1.md "Settings"): the setting server.time_zone
// (store.TimeZoneKey), a zone's name Go loads or a fixed offset, which the
// apartments' stays are read in where an apartment names no zone of its own.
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
// setting changes to a value that is not named again.
//
// The Cube's last time-zone rules are kept beside, for the apartments'
// check (noteCubeZone, store.NoteCubeZone).

import (
	"context"
	"encoding/json"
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
	was, _ := s.zoneTold(ctx)
	s.initTimeZoneFrom(ctx, was, 0)
}

// zoneTold is the value of the setting the warning was last told, the box's
// own record (store.TimeZoneToldKey), and whether there is one.
func (s *Server) zoneTold(ctx context.Context) (string, bool) {
	st := s.opts.Store
	if st == nil {
		return "", false
	}
	raw, ok, _ := st.Setting(ctx, store.TimeZoneToldKey)
	var v string
	if !ok || json.Unmarshal(raw, &v) != nil {
		return "", false
	}
	return v, true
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
		// A change the running server did not see (massimo store restore,
		// an edit while it was stopped) is told now, from the value the
		// warning was last told; a store with no record yet only gets one.
		var cur string
		if json.Unmarshal(raw, &cur) != nil {
			return
		}
		told, known := s.zoneTold(ctx)
		switch {
		case !known:
			s.zoneRecord(ctx, cur)
		case told != cur:
			s.zoneChanged(told, cur, 0, "changed")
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
// value says nothing.
func (s *Server) zoneChanged(from, to string, by int64, occasion string) {
	defer s.zoneRecord(context.Background(), to)
	if from == to && occasion != "created" {
		return
	}
	if from != "" && !store.ZoneNamed(from) {
		s.logServer(systemEvent("time_zone_ok", by, map[string]any{"zone": to}))
	}
	if !store.ZoneNamed(to) {
		ev := systemEvent("time_zone", by, map[string]any{"zone": to, "occasion": occasion})
		ev.Level = "warn"
		s.logServer(ev)
	}
}

// zoneRecord keeps to as the value the warning was told last, the box's own
// record, which no restore replaces.
func (s *Server) zoneRecord(ctx context.Context, to string) {
	st := s.opts.Store
	if st == nil || st.ReadOnly() {
		return
	}
	if err := st.SetSetting(ctx, store.TimeZoneToldKey, to); err != nil {
		s.log.Warn("store: the server's time zone's record not written", "error", err)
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
