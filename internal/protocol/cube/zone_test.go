// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cube

import (
	"encoding/binary"
	"testing"
	"time"
	_ "time/tzdata"
)

func loadZone(t testing.TB, name string) *time.Location {
	t.Helper()
	loc, err := time.LoadLocation(name)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

var zoneTestFrom = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

// rule is a rule of a month's last Sunday.
func rule(name string, month time.Month, hour uint8, offset time.Duration) TimeZoneRule {
	return TimeZoneRule{Name: name, Month: uint8(month), Hour: hour, OffsetSeconds: int32(offset / time.Second)}
}

var (
	cetWinter = rule("CET", time.October, 3, time.Hour)
	cetSummer = rule("CEST", time.March, 2, 2*time.Hour)
	zurich    = CubeConfig{Winter: cetWinter, Summer: cetSummer}
)

func TestZoneRulesOf(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		zone           string
		winter, summer TimeZoneRule // zero for not possible
	}{
		{"Europe/Zurich", cetWinter, cetSummer},
		// the hours of the original software, whatever the local clock's
		{"Europe/London", rule("GMT", time.October, 3, 0), rule("BST", time.March, 2, time.Hour)},
		{"Europe/Lisbon", rule("WET", time.October, 3, 0), rule("WEST", time.March, 2, time.Hour)},
		// the zone database calls Dublin's winter the daylight saving
		{"Europe/Dublin", rule("GMT", time.October, 3, 0), rule("IST", time.March, 2, time.Hour)},
		{"Europe/Helsinki", rule("EET", time.October, 3, 2*time.Hour), rule("EEST", time.March, 2, 3*time.Hour)},
		{"Asia/Tokyo", rule("JST", time.October, 3, 9*time.Hour), rule("JST", time.March, 2, 9*time.Hour)},
		{"Europe/Istanbul", rule("+03", time.October, 3, 3*time.Hour), rule("+03", time.March, 2, 3*time.Hour)},
		// changes at other instants than Europe's
		{"America/New_York", TimeZoneRule{}, TimeZoneRule{}},
		{"Asia/Beirut", TimeZoneRule{}, TimeZoneRule{}},
		{"Australia/Lord_Howe", TimeZoneRule{}, TimeZoneRule{}},
	} {
		winter, summer, ok := ZoneRulesOf(loadZone(t, c.zone), zoneTestFrom)
		if want := c.winter.Name != ""; ok != want || winter != c.winter || summer != c.summer {
			t.Errorf("%s: %v %+v %+v, want %+v %+v", c.zone, ok, winter, summer, c.winter, c.summer)
		}
	}
}

// Morocco's summer time paused for Ramadan, whose date no rule holds; from
// 2025, since later versions of the zone database end it in 2026.
func TestZoneRulesOfCasablanca(t *testing.T) {
	t.Parallel()
	if w, s, ok := ZoneRulesOf(loadZone(t, "Africa/Casablanca"), time.Date(2025, 1, 1, 0, 0, 0, 0, time.UTC)); ok {
		t.Fatalf("%+v %+v", w, s)
	}
}

// FirstZoneDifference looks at a few instants only; an hour by hour
// comparison over ten years, of the rules it makes and of others, finds
// the same first difference.
func TestFirstZoneDifferenceAgainstEveryHour(t *testing.T) {
	t.Parallel()
	hour0 := zurich
	hour0.Summer.Hour = 0
	south := CubeConfig{Winter: rule("NZST", time.April, 3, 12*time.Hour), Summer: rule("NZDT", time.September, 2, 13*time.Hour)}
	from := zoneTestFrom.Truncate(time.Hour)
	to := from.AddDate(10, 0, 0)
	for _, zone := range []string{"Europe/Zurich", "Europe/London", "America/New_York", "Africa/Casablanca", "Pacific/Auckland", "Asia/Tokyo"} {
		loc := loadZone(t, zone)
		for name, c := range map[string]CubeConfig{"CET": zurich, "hour 0": hour0, "south": south, "none": {Winter: cetWinter}} {
			var want ZoneDifference
			for at := from; at.Before(to); at = at.Add(time.Hour) {
				_, off := at.In(loc).Zone()
				ahead := c.Offset(at) - time.Duration(off)*time.Second
				if want.From.IsZero() && ahead != 0 {
					want = ZoneDifference{From: at, Ahead: ahead}
				} else if !want.From.IsZero() && ahead != want.Ahead {
					want.Until = at
					break
				}
			}
			got, ok := FirstZoneDifference(c, loc, from, to)
			if ok != !want.From.IsZero() || !got.From.Equal(want.From) || !got.Until.Equal(want.Until) || got.Ahead != want.Ahead {
				t.Errorf("%s, rules %s: %v %+v, every hour %+v", zone, name, ok, got, want)
			}
		}
	}
}

// A summer rule at hour 0, as a Cube held it: two hours ahead of time in
// March, and nothing else in the year.
func TestFirstZoneDifferenceHourZero(t *testing.T) {
	t.Parallel()
	c := zurich
	c.Summer.Hour = 0
	loc := loadZone(t, "Europe/Zurich")
	to := zoneTestFrom.AddDate(1, 0, 0)
	d, ok := FirstZoneDifference(c, loc, zoneTestFrom, to)
	begin := time.Date(2027, 3, 27, 23, 0, 0, 0, time.UTC) // 2027-03-28T00:00+01:00
	if !ok || !d.From.Equal(begin) || !d.Until.Equal(begin.Add(2*time.Hour)) || d.Ahead != time.Hour {
		t.Fatalf("%v %+v", ok, d)
	}
	if d, ok := FirstZoneDifference(c, loc, d.Until, to); ok {
		t.Fatalf("a second difference: %+v", d)
	}
}

// A Cube wrong all year is wrong from the start, without an end until the
// difference changes; one that holds to the end has no Until.
func TestFirstZoneDifferenceAllYear(t *testing.T) {
	t.Parallel()
	loc := loadZone(t, "Europe/Zurich")
	gmt := CubeConfig{Winter: rule("GMT", time.October, 2, 0), Summer: rule("BST", time.March, 1, time.Hour)}
	d, ok := FirstZoneDifference(gmt, loc, zoneTestFrom, zoneTestFrom.AddDate(1, 0, 0))
	if !ok || !d.From.Equal(zoneTestFrom) || !d.Until.IsZero() || d.Ahead != -time.Hour {
		t.Fatalf("%v %+v", ok, d)
	}
}

// ruledZone is a zone that has only a POSIX rule, such as a TZif file's
// last line gives the years to come: no zone of the database south of the
// equator changes on last weekdays both times.
func ruledZone(t *testing.T, rule string) *time.Location {
	t.Helper()
	// version 2, no transitions, one local time type, "ABC" at UTC
	block := append([]byte("TZif2"), make([]byte, 15)...)
	for _, n := range []uint32{0, 0, 0, 0, 1, 4} { // isutc, isstd, leap, time, type, char counts
		block = binary.BigEndian.AppendUint32(block, n)
	}
	block = append(block, 0, 0, 0, 0, 0, 0, 'A', 'B', 'C', 0)
	data := append(append(append([]byte{}, block...), block...), "\n"+rule+"\n"...)
	loc, err := time.LoadLocationFromTZData("Test/South", data)
	if err != nil {
		t.Fatal(err)
	}
	return loc
}

// A southern zone changes at other instants than Europe's; a Cube's southern
// rules are read as such all the same, whose summer spans the new year.
func TestSouthernRules(t *testing.T) {
	t.Parallel()
	loc := ruledZone(t, "<-03>3<-02>,M9.5.0/0,M3.5.0/0")
	if w, s, ok := ZoneRulesOf(loc, zoneTestFrom); ok {
		t.Fatalf("%+v %+v", w, s)
	}
	c := CubeConfig{Winter: rule("-03", time.March, 0, -3*time.Hour), Summer: rule("-02", time.September, 0, -2*time.Hour)}
	if got := c.Offset(zoneTestFrom); got != -2*time.Hour {
		t.Fatalf("at the new year %v, want summer's", got)
	}
	// wrong rules: the same at another hour
	c.Summer.Hour = 2
	d, differ := FirstZoneDifference(c, loc, zoneTestFrom, zoneTestFrom.AddDate(1, 0, 0))
	if !differ || d.Ahead != -time.Hour || d.Until.Sub(d.From) != 2*time.Hour || d.From.Month() != time.September {
		t.Fatalf("%v %+v", differ, d)
	}
}

// Names aside, the rules are the same where month, weekday, hour and offset
// are.
func TestSameRules(t *testing.T) {
	t.Parallel()
	c := zurich
	w, s := cetWinter, cetSummer
	w.Name, s.Name = "MEZ", "MESZ"
	if !c.SameRules(w, s) {
		t.Error("other names")
	}
	s.Hour = 0
	if c.SameRules(w, s) {
		t.Error("another hour")
	}
}

// A zone that changes on Europe's Sundays at other hours, as Europe/Chisinau
// did before the zone database of 2026: no rules.
func TestZoneRulesOfAtOtherHours(t *testing.T) {
	t.Parallel()
	if w, s, ok := ZoneRulesOf(ruledZone(t, "EET-2EEST,M3.5.0,M10.5.0/3"), zoneTestFrom); ok {
		t.Fatalf("%+v %+v", w, s)
	}
}

// A change that no rule holds: at a half hour.
func TestZoneRulesOfAtAHalfHour(t *testing.T) {
	t.Parallel()
	loc := ruledZone(t, "<+01>-1<+02>,M3.5.0/2:30,M10.5.0/3")
	if w, s, ok := ZoneRulesOf(loc, zoneTestFrom); ok {
		t.Fatalf("%+v %+v", w, s)
	}
}

func BenchmarkZoneDifference(b *testing.B) {
	loc := loadZone(b, "Europe/Zurich")
	c := zurich
	c.Summer.Hour = 0
	b.Run("a year", func(b *testing.B) {
		for b.Loop() {
			FirstZoneDifference(c, loc, zoneTestFrom, zoneTestFrom.AddDate(0, 0, 366))
		}
	})
	b.Run("rules of the zone", func(b *testing.B) {
		for b.Loop() {
			ZoneRulesOf(loc, zoneTestFrom)
		}
	})
}
