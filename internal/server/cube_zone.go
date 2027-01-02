// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A Cube's time-zone rules against the server's zone (AP Apartments v1.6,
// D75-A). A Cube keeps a winter and a summer rule and counts its local
// time, and so its programmes', by them; nothing else corrects them, since
// "Set the clocks" sends the Cube its own rules back. The Cube's view says
// where they differ from the server's zone (time_zone_mismatch), and POST
// /api/v1/cubes/{sn}/time-zone (capability cubes) sends the rules the zone
// needs, as v: with no time, which the original software sends and the
// Cube answered A: on hardware. The read-back 15 s later (readBackClock)
// brings the rules of the Cube's greeting, which the view and the
// apartments' check then read.

import (
	"context"
	"fmt"
	"net/http"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// ackedRules are the rules of the last v: the Cube answered A: to, and when.
type ackedRules struct {
	mu             sync.Mutex
	winter, summer cube.TimeZoneRule
	at             time.Time // the wall clock, as Snapshot.HelloAt's
}

// tookRules notes that the Cube answered A: to a v: with these rules.
func (rt *runtime) tookRules(winter, summer cube.TimeZoneRule) {
	a := &rt.rulesSet
	a.mu.Lock()
	defer a.mu.Unlock()
	a.winter, a.summer, a.at = winter, summer, time.Now()
}

// rulesHeld is the Cube's configuration as a v: is to be built from it: its
// greeting's, with the rules the Cube took since that greeting, which only
// the read-back will show. Without this, "Set the clocks" before it would
// send the Cube its old rules back. The views and warnings read the greeting
// alone (cubeZone): they say what the Cube showed.
func (rt *runtime) rulesHeld() (cube.CubeConfig, bool) {
	snap := rt.client.Snapshot()
	c, ok := cubeZone(snap)
	if !ok {
		return c, false
	}
	a := &rt.rulesSet
	a.mu.Lock()
	defer a.mu.Unlock()
	if !a.at.IsZero() && !snap.HelloAt().After(a.at) {
		c.Winter, c.Summer = a.winter, a.summer
	}
	return c, true
}

// zoneDiff is the first time during which a Cube's rules differ from a zone,
// as the Cube's and the apartment's time_zone_mismatch show it.
type zoneDiff struct {
	// From is when it begins, now where it holds already; FromLocal the
	// same in the zone, to the minute, with no zone.
	From      time.Time `json:"from"`
	FromLocal string    `json:"from_local"`
	// Until is when it ends or becomes another, absent where it holds to
	// the end of the time looked at.
	Until *time.Time `json:"until,omitempty"`
	// AheadS is how far the Cube is ahead of the zone, in seconds, negative
	// behind.
	AheadS int `json:"ahead_s"`
}

// zoneRules are the rules a zone needs (cube.ZoneRulesOf), made when first
// asked for and kept: a list asks once for all its Cubes.
type zoneRules struct {
	made, fits     bool
	winter, summer cube.TimeZoneRule
}

func (z *zoneRules) of(loc *time.Location, now time.Time) (winter, summer cube.TimeZoneRule, fits bool) {
	if !z.made {
		z.made = true
		z.winter, z.summer, z.fits = cube.ZoneRulesOf(loc, now)
	}
	return z.winter, z.summer, z.fits
}

// firstDiff is the first difference of the Cube's rules c from loc in the
// mismatchDays from now on, and false where they agree: where they give
// loc's offsets by our reading of them, or are the rules z has for loc,
// whose hours a Cube may read otherwise than we do (AP Apartments v1.6,
// D75-A). z is asked only where our reading finds a difference.
func firstDiff(c cube.CubeConfig, loc *time.Location, z *zoneRules, now time.Time) (zoneDiff, bool) {
	now = now.UTC().Truncate(time.Second)
	d, ok := cube.FirstZoneDifference(c, loc, now, now.AddDate(0, 0, mismatchDays))
	if !ok {
		return zoneDiff{}, false
	}
	if winter, summer, fits := z.of(loc, now); fits && c.SameRules(winter, summer) {
		return zoneDiff{}, false
	}
	out := zoneDiff{From: d.From.UTC(), FromLocal: store.FormatLocal(d.From, loc), AheadS: int(d.Ahead / time.Second)}
	if !d.Until.IsZero() {
		u := d.Until.UTC()
		out.Until = &u
	}
	return out, true
}

// cubeZoneMismatch is the Cube's view's time_zone_mismatch.
type cubeZoneMismatch struct {
	TimeZone string `json:"time_zone"`
	zoneDiff
	// Correctable says that a Cube's rules can hold the zone's changes, so
	// that POST …/time-zone can correct them.
	Correctable bool `json:"correctable"`
}

// namedZone is a zone by its name, loc nil where it names no place.
type namedZone struct {
	name  string
	loc   *time.Location
	rules *zoneRules // set with loc
}

// serverNamedZone is the server's zone (the setting server.time_zone, else
// the system's by name) where it names a place (store.ZoneNamed): the zone
// a Cube's rules are held against.
func (s *Server) serverNamedZone(ctx context.Context) (z namedZone, named bool) {
	if st := s.opts.Store; st != nil {
		z.loc, z.name = st.ServerZone(ctx)
	}
	if z.name == "" {
		z.name = s.systemZone()
	}
	if !store.ZoneNamed(z.name) {
		return namedZone{name: z.name}, false
	}
	if z.loc == nil || z.loc == time.Local {
		loc, err := store.ParseZone(z.name)
		if err != nil {
			return namedZone{name: z.name}, false
		}
		z.loc = loc
	}
	z.rules = &zoneRules{}
	return z, true
}

// zoneForViews is serverNamedZone for the Cubes' views, which show nothing
// where the zone names no place: a list reads it once for all its Cubes.
func (s *Server) zoneForViews(ctx context.Context) namedZone {
	z, _ := s.serverNamedZone(ctx)
	return z
}

// zoneMismatchOf is the Cube's time_zone_mismatch against z, nil where its
// rules agree with it, are not known, or z names no place.
func (s *Server) zoneMismatchOf(rules *cube.CubeConfig, z namedZone) *cubeZoneMismatch {
	if rules == nil || z.loc == nil {
		return nil
	}
	d, ok := firstDiff(*rules, z.loc, z.rules, s.cubeClockNow())
	if !ok {
		return nil
	}
	_, _, fits := z.rules.of(z.loc, s.cubeClockNow())
	return &cubeZoneMismatch{TimeZone: z.name, zoneDiff: d, Correctable: fits}
}

// rulesText is a Cube's two rules in plain words, which the audit's change
// line shows as they are.
func rulesText(c cube.CubeConfig) string {
	w, s := c.Winter, c.Summer
	if w.Month == 0 || s.Month == 0 || w.OffsetSeconds == s.OffsetSeconds {
		return w.Name + ", no summer time"
	}
	return fmt.Sprintf("%s/%s, summer time from %s to %s", w.Name, s.Name, ruleText(s), ruleText(w))
}

// ruleText is when a rule begins; a weekday or a month out of range is its
// number.
func ruleText(z cube.TimeZoneRule) string {
	day, month := fmt.Sprint(z.Weekday), fmt.Sprint(z.Month)
	if z.Weekday <= uint8(time.Saturday) {
		day = time.Weekday(z.Weekday).String()
	}
	if z.Month >= uint8(time.January) && z.Month <= uint8(time.December) {
		month = time.Month(z.Month).String()
	}
	return fmt.Sprintf("the last %s of %s %02d:00", day, month, z.Hour)
}

// setCubeTimeZone handles POST /api/v1/cubes/{sn}/time-zone, refused as
// setCubeClock is; 409 cube_zone_not_named while the server's zone names no
// place, 409 cube_zone_unfit where Massimo knows no rules for it; else the
// v: with the rules and no time through the queue, and 200 with whether the
// Cube accepted it. The line is built again as it is sent, so that a hold
// does not send the rules of a zone set before. A: says no more than that
// the Cube took the line: the read-back shows the rules.
func (s *Server) setCubeTimeZone(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	if rt.cubeSerial() == "" {
		return refuse(http.StatusConflict, codeCubeSerialNotKnownYet)
	}
	if rt.client.Address() == "" {
		return refuse(http.StatusConflict, codeCubeAddressNotKnownYet)
	}
	if rt.client.Link().State == cubelan.LinkRebooting {
		return refuse(http.StatusConflict, codeCubeRebooting)
	}
	if _, ok := rt.rulesHeld(); !ok {
		return refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
	}
	zoneCtx := context.WithoutCancel(r.Context())
	// stamp makes the line by the server's zone and the Cube's rules now
	var mu sync.Mutex
	var sent struct {
		zone       string
		old, rules cube.CubeConfig
		line       cube.Message
	}
	stamp := func() (cube.Message, error) {
		z, named := s.serverNamedZone(zoneCtx)
		if !named {
			return cube.Message{}, refuse(http.StatusConflict, codeCubeZoneNotNamed, z.name)
		}
		winter, summer, fits := z.rules.of(z.loc, s.cubeClockNow())
		if !fits {
			return cube.Message{}, refuse(http.StatusConflict, codeCubeZoneUnfit, z.name)
		}
		line, err := cube.CmdSetTimeZone(winter, summer)
		if err != nil {
			// the server's own fault: ZoneRulesOf cuts the names to fit
			return cube.Message{}, fail(http.StatusInternalServerError, "the zone's time-zone rules: %v", err)
		}
		old, _ := rt.rulesHeld()
		mu.Lock()
		defer mu.Unlock()
		sent.zone, sent.old, sent.line = z.name, old, line
		sent.rules = cube.CubeConfig{Winter: winter, Summer: summer}
		return line, nil
	}
	first, err := stamp()
	if err != nil {
		return err
	}
	ctx, cancel := context.WithTimeout(r.Context(), clockTimeout)
	defer cancel()
	// sendWrite waits for a line already being sent, though the request
	// ends: the Cube's answer, not the request, says what is done next
	res := rt.sendWrite(ctx, engine.Command{Key: "time_zone", Priority: engine.PriorityHigh, Lines: []cube.Message{first}, Radio: true,
		// a command held past its request is not sent at the hold's end
		Wanted: func() bool { return ctx.Err() == nil },
		Stamp: func() ([]cube.Message, error) {
			line, err := stamp()
			if err != nil {
				return nil, err
			}
			return []cube.Message{line}, nil
		}})
	if err := s.commandError(rt, res, 0); err != nil {
		return err
	}
	mu.Lock()
	defer mu.Unlock()
	now := s.cubeClockNow()
	shift := int((sent.rules.Offset(now) - sent.old.Offset(now)) / time.Second)
	accepted := len(res.Replies) == 1 && res.Replies[0].Type == 'A'
	if accepted {
		rt.tookRules(sent.rules.Winter, sent.rules.Summer)
		auditChange(r, "time_zone_rules", rulesText(sent.old), rulesText(sent.rules))
		s.readBackClock(rt)
	}
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "accepted": accepted, "line": sent.line.String(), "time_zone": sent.zone,
		"tz_winter": sent.rules.Winter, "tz_summer": sent.rules.Summer, "shift_s": shift, "budget": res.Budget})
	return nil
}
