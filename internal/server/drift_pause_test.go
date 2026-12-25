// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// startPause is a driftRig whose C lines are re-read after follow.
func startPause(t *testing.T, follow ...time.Duration) *driftRig {
	return startDrift(t, nil, func(o *Options) {
		o.FollowUpDelays, o.FollowUpReconnectGap, o.confirmWithin = follow, time.Hour, 400*time.Millisecond
	})
}

// differ has room 2 differ by hand, and runs the checks over 25 minutes.
func (r *driftRig) differ() {
	r.t.Helper()
	r.set(0x0a0204, "manual", 21)
	r.set(0x0a0205, "manual", 21)
	r.set(0x0a0206, "manual", 18)
	r.rt.pumpSync(r.t)
	r.check()
	r.clock.add(11 * time.Minute)
	r.check()
	r.clock.add(11 * time.Minute)
	r.check()
}

// A device that does not take a configuration write does not end the
// checks of its room's setpoint: once the write is reported as not
// confirmed they run again, and it stays reported.
func TestUnconfirmedConfigDoesNotPause(t *testing.T) {
	t.Parallel()
	for name, w := range map[string][2]string{
		"settings":  {"/devices/0a0205/config", `{"comfort_temp":23.5}`},
		"programme": {"/devices/0a0205/program", mondayBody},
		"key lock":  {"/devices/0a0205/lock", `{"locked":true}`},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startPause(t, shortFollow...)
			r.fc.SetDeaf(0x0a0205, true)
			putOnTheWay(t, r.rig, w[0], w[1])
			waitUnconfirmed(t, r.ts, "not_confirmed")
			sent := r.lines.Mark()
			r.differ()
			if got := r.outcomes("disagree"); !slices.Equal(got, []string{"differ", "resent"}) {
				t.Errorf("the room's checks: %v", got)
			}
			if got := r.radioSince(sent); len(got) != 1 || got[0] != setpointLine(t, 0x0a0204, 2, 21, cube.ModeManual) {
				t.Errorf("sent %v", got)
			}
			if c := r.rt.confirms.device(0x0a0205); c == nil || c.State != "unconfirmed" {
				t.Errorf("the write not confirmed: %+v", c)
			}
		})
	}
}

// While a configuration write is on its way the checks still wait.
func TestPendingConfigPauses(t *testing.T) {
	t.Parallel()
	r := startPause(t, time.Hour)
	r.fc.SetDeaf(0x0a0205, true)
	putOnTheWay(t, r.rig, "/devices/0a0205/config", `{"comfort_temp":23.5}`)
	r.differ()
	if got := r.outcomes("disagree"); len(got) != 0 {
		t.Errorf("the room's checks: %v", got)
	}
}
