// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cube

// A Cube's two time-zone rules against a zone of the zone database (AP
// Apartments v1.6, D75-A): the rules a zone needs, and where the two
// differ. A rule begins on a month's last such weekday at a full hour, by
// the clock until then, so that not every zone has rules.

import (
	"slices"
	"time"
)

// ruleYears is how far ahead a zone's rules are made and proven: a month's
// last Sunday and its fourth one look the same in most years, not in all.
const ruleYears = 10

// ZoneDifference is a time during which a Cube's rules give another offset
// from UTC than a zone.
type ZoneDifference struct {
	// From is when it begins, Until when it ends or becomes another, zero
	// where it holds to the end of the time looked at.
	From, Until time.Time
	// Ahead is how far the Cube is ahead of the zone in that time, negative
	// behind.
	Ahead time.Duration
}

// FirstZoneDifference is the first time in [from, to) during which the
// rules of c have another offset from UTC than loc; false where they agree
// all the way.
func FirstZoneDifference(c CubeConfig, loc *time.Location, from, to time.Time) (ZoneDifference, bool) {
	var d ZoneDifference
	found := false
	// Both are constant between their own switches, so from, the zone's
	// changes and the rules' switches are all the instants to look at.
	for _, at := range zoneInstants(c, loc, from, to) {
		_, off := at.In(loc).Zone()
		ahead := c.Offset(at) - time.Duration(off)*time.Second
		switch {
		case !found && ahead != 0:
			d, found = ZoneDifference{From: at, Ahead: ahead}, true
		case found && ahead != d.Ahead:
			d.Until = at
			return d, true
		}
	}
	return d, found
}

// zoneInstants are from, and the instants after it and before to at which
// the offset of loc or of c's rules can change, in their order.
func zoneInstants(c CubeConfig, loc *time.Location, from, to time.Time) []time.Time {
	out := append([]time.Time{from}, zoneBounds(loc, from, to)...)
	w, s := c.Winter, c.Summer
	winter, summer := time.Duration(w.OffsetSeconds)*time.Second, time.Duration(s.OffsetSeconds)*time.Second
	if w.Month != 0 && s.Month != 0 && winter != summer {
		for y := from.UTC().Year() - 1; y <= to.UTC().Year()+1; y++ {
			// the switches, and the year's begin, at which Offset takes
			// the next year's
			newYear := time.Date(y, 1, 1, 0, 0, 0, 0, time.UTC).Add(-winter)
			for _, at := range []time.Time{s.switchAt(y, winter), w.switchAt(y, summer), newYear} {
				if at.After(from) && at.Before(to) {
					out = append(out, at)
				}
			}
		}
	}
	slices.SortFunc(out, time.Time.Compare)
	return out
}

// zoneBounds are the instants after from and before to at which a period of
// loc ends (time.Time.ZoneBounds): each change of its offset among them.
func zoneBounds(loc *time.Location, from, to time.Time) []time.Time {
	var out []time.Time
	for t := from; t.Before(to); {
		_, end := t.In(loc).ZoneBounds()
		switch {
		case end.IsZero():
			return out
		case !end.After(t): // never seen; the loop must advance
			t = t.Add(24 * time.Hour)
			continue
		case end.Before(to):
			out = append(out, end)
		}
		t = end
	}
	return out
}

// ZoneRulesOf makes the winter and summer rules a Cube gets for loc, those
// the original software 1.4.6 writes for every European zone: summer's from
// March's last Sunday at hour 2 with the summer offset, winter's from
// October's at hour 3. Only where they are known to be right: where loc's
// offset changes at Europe's instants, 01:00 UTC on those two Sundays, and
// at no others, or does not change, for ten years from from on; false
// otherwise. A zone with no change gets its one name and offset in both.
// What a Cube's firmware makes of the hour outside Central Europe, where
// the local clock's differs, is not known (docs/cube-protocol.md).
func ZoneRulesOf(loc *time.Location, from time.Time) (winter, summer TimeZoneRule, ok bool) {
	to := from.AddDate(ruleYears, 0, 0)
	_, first := from.In(loc).Zone()
	winter = TimeZoneRule{Month: uint8(time.October), Hour: 3, OffsetSeconds: int32(first)}
	summer = TimeZoneRule{Month: uint8(time.March), Hour: 2, OffsetSeconds: int32(first)}
	type change struct {
		at            int64 // Unix seconds
		before, after int
	}
	var changes []change
	low, high := first, first
	for _, at := range zoneBounds(loc, from, to) {
		_, before := at.Add(-time.Second).In(loc).Zone()
		_, after := at.In(loc).Zone()
		if before != after {
			changes = append(changes, change{at.Unix(), before, after})
			low, high = min(low, after), max(high, after)
		}
	}
	if len(changes) == 0 {
		winter.Name = ruleName(from.In(loc))
		summer.Name = winter.Name
		return winter, summer, true
	}
	// Europe's instants, which the proof wants the zone to change at, each
	// of them and no other
	europe := [2]TimeZoneRule{{Month: uint8(time.March), Hour: 1}, {Month: uint8(time.October), Hour: 1}}
	var want []change
	for y := from.UTC().Year(); y <= to.UTC().Year(); y++ {
		for i, r := range europe {
			at := r.switchAt(y, 0)
			if !at.After(from) || !at.Before(to) {
				continue
			}
			c, rule := change{at.Unix(), low, high}, &summer
			if i == 1 {
				c, rule = change{at.Unix(), high, low}, &winter
			}
			want = append(want, c)
			rule.Name, rule.OffsetSeconds = ruleName(at.In(loc)), int32(c.after)
		}
	}
	if !slices.Equal(changes, want) {
		return TimeZoneRule{}, TimeZoneRule{}, false
	}
	return winter, summer, true
}

// SameRules says whether c's rules are winter's and summer's in what a Cube
// acts on: month, weekday, hour and offset, the names aside.
func (c CubeConfig) SameRules(winter, summer TimeZoneRule) bool {
	winter.Name, summer.Name = c.Winter.Name, c.Summer.Name
	return c.Winter == winter && c.Summer == summer
}

// ruleName is the abbreviation of t's zone, as far as a rule holds it.
func ruleName(t time.Time) string {
	name, _ := t.Zone()
	return name[:min(len(name), 5)]
}
