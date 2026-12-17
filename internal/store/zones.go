// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package store

// Time zones (AP Apartments v1.4, Block 4, D51-E; docs/store.md section
// 5): the server's own zone, the setting server.time_zone, the zone an
// apartment may name for itself, and the local date-times of the stays,
// which carry no zone and are read in the apartment's zone as it is at each
// check; and the Cube's last time-zone rules, which the apartments' zone
// check reads (cubes.tz_rules, migration 0302).

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// TimeZoneKey is the setting of the server's time zone: a zone's name Go
// loads ("Europe/Zurich") or a fixed offset ("+01:00"). The apartments
// without a zone of their own read their stays in it. The server writes
// it once, at the first start that finds none, from the system's zone.
const TimeZoneKey = "server.time_zone"

// TimeZoneToldKey is the box's own record of the value of TimeZoneKey that
// the server's warning about an unnamed zone was last told (timezone.go
// in the server), with the warning's state: a JSON object {"zone", "state",
// "occasion"}, the state "open" from the line's raise, "settled" once a
// person settled it, none otherwise (the form before was the zone's name
// alone, which reads as the state "open"). No restore replaces it, as none
// replaces keys.warning, so that a change the running server did not see, a
// restore by the command line or an edit while it was stopped, is found at
// the next start by comparing the two.
const TimeZoneToldKey = "server.time_zone_told"

// ProxyApartmentsToldKey is the box's own record of the shared-LAN alert
// (the log's proxy_apartments, AP Apartments v1.4, Block 8): a string, "open"
// from the line's raise, "settled" once a person settled it, none (the setting
// removed) once the server settled it because the condition ended. A restart
// with it "settled" says nothing and with it "open" says nothing while a line
// is open, and raises again where the log lost the line. No restore replaces
// it, as none replaces TimeZoneToldKey.
const ProxyApartmentsToldKey = "server.proxy_apartments_told"

// LocalLayout is the form of a stay's local date-time: to the minute, with
// no zone.
const LocalLayout = "2006-01-02T15:04"

var fixedOffset = regexp.MustCompile(`^([+-])(0[0-9]|1[0-9]|2[0-3]):([0-5][0-9])$`)

// namedZone is the form of an IANA name of an area and a location.
var namedZone = regexp.MustCompile(`^[A-Za-z][A-Za-z_]*/[A-Za-z0-9_+-]+(/[A-Za-z0-9_+-]+)*$`)

// ErrBadZone is a zone that is neither a name Go loads nor a fixed offset.
var ErrBadZone = errors.New("store: bad time zone")

// zoneCache holds the zones ParseZone loaded, by their trimmed names: a
// *time.Location is immutable, and time.LoadLocation parses a file at each
// call, which a read of the apartments would do for each one (a Pi 1 is
// slow at it).
var zoneCache sync.Map

// ParseZone reads a zone: a name Go's zone database loads, or a fixed
// offset from UTC as +01:00 or -05:30. Local and the empty name are no
// zone.
func ParseZone(name string) (*time.Location, error) {
	name = strings.TrimSpace(name)
	if loc, ok := zoneCache.Load(name); ok {
		return loc.(*time.Location), nil
	}
	loc, err := parseZone(name)
	if err == nil {
		zoneCache.Store(name, loc)
	}
	return loc, err
}

// parseZone is ParseZone without the cache.
func parseZone(name string) (*time.Location, error) {
	if m := fixedOffset.FindStringSubmatch(name); m != nil {
		secs := (atoi(m[2])*60 + atoi(m[3])) * 60
		if m[1] == "-" {
			secs = -secs
		}
		return time.FixedZone(name, secs), nil
	}
	if name == "" || strings.EqualFold(name, "local") {
		return nil, fmt.Errorf("%w: %q: a name such as Europe/Zurich, or an offset such as +01:00", ErrBadZone, name)
	}
	loc, err := time.LoadLocation(name)
	if err != nil {
		return nil, fmt.Errorf("%w: %q: a name such as Europe/Zurich, or an offset such as +01:00", ErrBadZone, name)
	}
	return loc, nil
}

func atoi(s string) int {
	n := 0
	for _, c := range s {
		n = n*10 + int(c-'0')
	}
	return n
}

// ZoneNamed says whether a zone is a geographical name, an IANA "Area/
// Location" outside Etc/. UTC, GMT, Etc/*, the fixed offsets and the
// legacy names that name no place (CET, EST5EDT) are not: a zone that is
// not named cannot follow a country's summer time.
func ZoneNamed(name string) bool {
	name = strings.TrimSpace(name)
	return namedZone.MatchString(name) && !strings.HasPrefix(name, "Etc/")
}

// FormatLocal is t as the stays keep a date-time, in loc.
func FormatLocal(t time.Time, loc *time.Location) string { return t.In(loc).Format(LocalLayout) }

// CheckLocal reads a stay's local date-time: YYYY-MM-DDTHH:MM, nothing
// else; it returns it as it is kept.
func CheckLocal(s string) (string, error) {
	s = strings.TrimSpace(s)
	t, err := time.Parse(LocalLayout, s)
	if err != nil || t.Format(LocalLayout) != s {
		return "", fmt.Errorf("%w: %q: a local date and time as 2026-12-24T15:00", ErrBadStay, s)
	}
	return s, nil
}

// LocalInstant is the instant a local date-time (LocalLayout, which is
// well formed) is in loc. A time the zone skips (the hour a change to
// summer time leaves out) is the moment the gap ends; one it has twice (the
// hour a change back repeats) is its first occurrence. Go's time.Date
// leaves both to the implementation, so they are decided here.
func LocalInstant(loc *time.Location, local string) time.Time {
	wall, err := time.Parse(LocalLayout, local)
	if err != nil {
		return time.Time{}
	}
	var first time.Time
	var before time.Time // the reading by the offset before the wall time
	for i, probe := range []time.Duration{-24 * time.Hour, 24 * time.Hour} {
		_, off := wall.Add(probe).In(loc).Zone()
		at := wall.Add(-time.Duration(off) * time.Second)
		if i == 0 {
			before = at
		}
		if at.In(loc).Format(LocalLayout) == local && (first.IsZero() || at.Before(first)) {
			first = at
		}
	}
	if !first.IsZero() {
		return first
	}
	// skipped: the zone's offset is greater after the gap, so the reading
	// by the offset after it is earlier than the gap's end, which is the
	// end of the zone period that reading is in
	_, off := wall.Add(24 * time.Hour).In(loc).Zone()
	early := wall.Add(-time.Duration(off) * time.Second)
	if _, end := early.In(loc).ZoneBounds(); !end.IsZero() {
		return end
	}
	return before
}

// zoneIn reads the zone a stay or an apartment has: the apartment's own,
// else the server's setting, else the system's (time.Local, where the
// setting is somehow missing or does not load). Its name is "" for the
// system's; source is ZoneSourceApartment, ZoneSourceServer or
// ZoneSourceSystem.
func (s *Store) zoneIn(ctx context.Context, q queryer, own string) (loc *time.Location, name, source string) {
	if own = strings.TrimSpace(own); own != "" {
		if loc, err := ParseZone(own); err == nil {
			return loc, own, ZoneSourceApartment
		}
	}
	loc, name = s.serverZone(ctx, q)
	if name == "" {
		return loc, name, ZoneSourceSystem
	}
	return loc, name, ZoneSourceServer
}

// The sources of an apartment's zone.
const (
	ZoneSourceApartment = "apartment"
	ZoneSourceServer    = "server"
	ZoneSourceSystem    = "system"
)

// serverZone is the setting server.time_zone read; time.Local and "" where
// it is not set or does not load.
func (s *Store) serverZone(ctx context.Context, q queryer) (*time.Location, string) {
	var v string
	if err := q.QueryRowContext(ctx, `SELECT value FROM settings WHERE key = ? AND deleted_at IS NULL`, TimeZoneKey).Scan(&v); err != nil {
		return time.Local, ""
	}
	var name string
	if json.Unmarshal([]byte(v), &name) != nil {
		return time.Local, ""
	}
	loc, err := ParseZone(name)
	if err != nil {
		if _, seen := s.zoneWarned.LoadOrStore(name, true); !seen { // once per value, not at each read
			s.log.Warn("store: the server's time zone does not load, the system's applies", "key", TimeZoneKey, "value", name)
		}
		return time.Local, ""
	}
	return loc, name
}

// ServerZone is the server's time zone as the setting gives it, with its
// name; "" and time.Local where the setting is not set.
func (s *Store) ServerZone(ctx context.Context) (*time.Location, string) {
	return s.serverZone(ctx, s.db)
}

// ZoneRules are the winter and summer rules of a Cube's time zone, as its
// greeting last brought them: the Cube's TimeZoneRule form, as JSON.
type ZoneRules struct {
	Winter cube.TimeZoneRule `json:"winter"`
	Summer cube.TimeZoneRule `json:"summer"`
}

// Config is the rules as the Cube's own configuration reads them.
func (z ZoneRules) Config() cube.CubeConfig {
	return cube.CubeConfig{Winter: z.Winter, Summer: z.Summer}
}

// Names is the rules' names, "CET/CEST": the winter's and the summer's, one
// where they are the same.
func (z ZoneRules) Names() string {
	if z.Winter.Name == z.Summer.Name || z.Summer.Name == "" {
		return z.Winter.Name
	}
	return z.Winter.Name + "/" + z.Summer.Name
}

// CubeZoneRules returns the rules a Cube's last greeting brought; false for
// a Cube that has none stored (or no live row).
func (s *Store) CubeZoneRules(ctx context.Context, serial string) (ZoneRules, bool, error) {
	var text string
	err := s.db.QueryRowContext(ctx, `SELECT tz_rules FROM cubes WHERE serial = ? AND deleted_at IS NULL`, NormalSerial(serial)).Scan(&text)
	if errors.Is(err, sql.ErrNoRows) {
		return ZoneRules{}, false, nil
	}
	if err != nil {
		return ZoneRules{}, false, fmt.Errorf("store: cube %s: %w", serial, err)
	}
	return parseZoneRules(text)
}

func parseZoneRules(text string) (ZoneRules, bool, error) {
	if text == "" {
		return ZoneRules{}, false, nil
	}
	var z ZoneRules
	if err := json.Unmarshal([]byte(text), &z); err != nil {
		return ZoneRules{}, false, fmt.Errorf("store: a Cube's time-zone rules: %w", err)
	}
	return z, true, nil
}

// NoteCubeZone records the time-zone rules a Cube's greeting brought. As
// the discovery columns they are written only when they differ from what
// the row holds, and the row's version, updated_at and origin stay: they
// are what the Cube said last, not a change by a user or a node. A Cube
// without a live row keeps none. It reports whether it wrote.
func (s *Store) NoteCubeZone(ctx context.Context, serial string, z ZoneRules) (bool, error) {
	if err := s.writable(); err != nil {
		return false, err
	}
	b, err := json.Marshal(z)
	if err != nil {
		return false, fmt.Errorf("store: cube %s: %w", serial, err)
	}
	// compared here, not in SQL, as the discovery columns are; the text is
	// canonical, so equal rules are equal texts
	var was string
	err = s.db.QueryRowContext(ctx, `SELECT tz_rules FROM cubes WHERE serial = ? AND deleted_at IS NULL`, NormalSerial(serial)).Scan(&was)
	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, fmt.Errorf("store: cube %s: %w", serial, err)
	}
	if was == string(b) {
		return false, nil
	}
	if _, err := s.db.ExecContext(ctx, `UPDATE cubes SET tz_rules = ? WHERE serial = ? AND deleted_at IS NULL`, string(b), NormalSerial(serial)); err != nil {
		return false, fmt.Errorf("store: cube %s: %w", serial, err)
	}
	return true, nil
}
