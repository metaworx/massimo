// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"net"
	"slices"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// room2Flagged is room 2 as a room write addresses it.
var room2Flagged = cube.Target{RFAddress: 0x0a0204, RoomID: 2, Room: true}

// startProxied is startDrift with a LAN proxy listener, whose address it
// returns.
func startProxied(t *testing.T, edit ...func(*Options)) (*driftRig, string) {
	t.Helper()
	var ports testkit.Ports
	addr := ports.Hold(t)
	edit = append(edit, func(o *Options) { o.Proxy, o.ProxyListen = []ProxyListener{{Addr: addr}}, ports.Listen })
	return startDrift(t, nil, edit...), addr
}

// holdRows holds the store's write lock by another connection until the
// function returned is called: a command's row is not written while it
// is held, for the 5 s the store waits for it.
func holdRows(t *testing.T, r *driftRig) (release func()) {
	t.Helper()
	conn, err := storekit.Raw(t, r.st).Conn(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if _, err := conn.ExecContext(t.Context(), "BEGIN IMMEDIATE"); err != nil {
		t.Fatal(err)
	}
	return func() {
		if _, err := conn.ExecContext(t.Context(), "ROLLBACK"); err != nil {
			t.Error(err)
		}
		conn.Close()
	}
}

// proxyAhead has a proxy client send a room setpoint of 23 °C to room 2
// while the test holds the queue (release), and holds the write of the
// command's row, and with it the follow-up of the write, until the
// function returned is called. It returns the line sent.
func proxyAhead(t *testing.T, r *driftRig, addr string) (line string, answered func()) {
	t.Helper()
	conn, replies := proxyClient(t, addr)
	line = cubewatch.SetTemperature(t, room2Flagged, 23, cube.ModeManual, cube.Until{})
	asked, before := time.Now(), underWay(r.rt, 2)
	sendLine(t, conn, line)
	testkit.Eventually(t, "the proxy client's write in the queue", func() bool {
		return r.rt.queue.Pending(func(c engine.Command) bool { return c.Passthrough })
	})
	if !r.rt.confirms.askedSince(2, asked) || underWay(r.rt, 2) != before+1 {
		t.Errorf("queued without its note: %d under way", underWay(r.rt, 2))
	}
	rows := holdRows(t, r)
	return line, func() {
		t.Helper()
		rows()
		if m, err := replies.Read(); err != nil || m.Type != 'S' {
			t.Fatalf("the proxy client's write answered %v %v", m, err)
		}
		testkit.Eventually(t, "the write no longer under way", func() bool { return underWay(r.rt, 2) == 0 })
	}
}

func sendLine(t *testing.T, conn net.Conn, line string) {
	t.Helper()
	if _, err := conn.Write([]byte(strings.TrimSuffix(line, "\r\n") + "\r\n")); err != nil {
		t.Fatal(err)
	}
}

func underWay(rt *runtime, room uint8) int {
	rt.confirms.mu.Lock()
	defer rt.confirms.mu.Unlock()
	return rt.confirms.underWay[room]
}

// ripe has room 2 differ by hand long enough that the next check sends
// for it.
func (r *driftRig) ripe() {
	r.t.Helper()
	r.set(0x0a0206, "manual", 18)
	r.check()
	r.clock.add(11 * time.Minute)
	r.check()
	r.clock.add(11 * time.Minute)
}

// checkQueued runs a check and returns once its command for room 2 waits
// in the queue; ended waits for the check's end.
func (r *driftRig) checkQueued() (ended func()) {
	r.t.Helper()
	r.checkable(nil)
	checked := make(chan struct{})
	go func() {
		defer close(checked)
		r.s.roomChecks(r.t.Context(), r.rt)
	}()
	testkit.Eventually(r.t, "the room check's command in the queue", func() bool {
		return r.rt.queue.Pending(func(c engine.Command) bool { return c.Key == "roomcheck:room:2" })
	})
	return func() {
		r.t.Helper()
		testkit.Eventually(r.t, "the check's end", func() bool {
			select {
			case <-checked:
				return true
			default:
				return false
			}
		})
	}
}

// notSentFor checks that the room check's command was dropped as why,
// nothing sent but want, and the room's day free.
func (r *driftRig) notSentFor(why string, from testkit.Cursor, want ...string) {
	r.t.Helper()
	last := r.newest("disagree")
	if got := r.outcomes("disagree"); !slices.Equal(got, []string{"differ", "not_resent"}) || summaryText(&last, "why") != why {
		r.t.Fatalf("the room checks: %v, %+v, want not_resent as %s", got, last, why)
	}
	if got := r.radioSince(from); !slices.Equal(got, want) {
		r.t.Fatalf("sent %v, want %v", got, want)
	}
	if r.dayTaken(2) {
		r.t.Fatal("the dropped command took the room's day")
	}
}

// resendQueued has a room setpoint to room 2 that 0a0205 does not take
// reported as not confirmed, its re-send held in the queue.
func resendQueued(t *testing.T, r *driftRig) (release func()) {
	t.Helper()
	r.fc.SetDeaf(0x0a0205, true)
	if code, out := do(t, r.ts, "PUT", room2, `{"mode":"manual","temp":22}`); code != 200 || out["confirmation"] != "pending" {
		t.Fatalf("room setpoint: %d %v", code, out)
	}
	sentBefore(r.rt, 2, 30*time.Minute)
	release = r.occupyQueue()
	r.dueNow(2)
	r.waitOutcome("not_confirmed", 1)
	testkit.Eventually(t, "the re-send in the queue", func() bool {
		return r.rt.queue.Pending(func(c engine.Command) bool { return c.Key == resendKey(2) })
	})
	return release
}

// A LAN proxy client's setpoint is noted before it is queued: a room
// check's command and a re-send that wait behind it are dropped, also
// while the write of the client's command row is not done.
func TestProxySetpointDropsAQueuedRoomCommand(t *testing.T) {
	t.Parallel()
	t.Run("the check's command", func(t *testing.T) {
		t.Parallel()
		r, addr := startProxied(t)
		r.ripe()
		release := r.occupyQueue()
		sent := r.lines.Mark()
		ended := r.checkQueued()
		line, answered := proxyAhead(t, r, addr)
		release()
		ended()
		answered()
		r.notSentFor(whySuperseded, sent, line)
	})
	t.Run("the re-send", func(t *testing.T) {
		t.Parallel()
		r, addr := startProxied(t, resendOptions(time.Hour, time.Millisecond))
		release := resendQueued(t, r)
		sent := r.lines.Mark()
		line, answered := proxyAhead(t, r, addr)
		release()
		// The log is written once the store is free again: the re-send
		// has had its turn by then.
		testkit.Eventually(t, "the re-send's turn", func() bool {
			return !r.rt.queue.Pending(func(c engine.Command) bool { return c.Key == resendKey(2) })
		})
		answered()
		if ev := r.waitOutcome("not_resent", 1); ev.Summary["why"] != whySuperseded {
			t.Fatalf("not re-sent: %+v", ev)
		}
		if got := r.radioSince(sent); !slices.Equal(got, []string{line}) {
			t.Fatalf("sent %v, want the proxy client's write alone, %s", got, line)
		}
	})
}

// A check that decides once a proxy client's write has left the queue,
// its confirmation not yet registered, leaves the room out (D12-A).
func TestProxyWriteUnderWayLeavesTheRoomOut(t *testing.T) {
	t.Parallel()
	r, addr := startProxied(t)
	r.fc.SetDeaf(0x0a0206, true) // it goes on differing
	r.ripe()
	release := r.occupyQueue()
	sent := r.lines.Mark()
	line, answered := proxyAhead(t, r, addr)
	release()
	testkit.Eventually(t, "the proxy client's write at the Cube", func() bool { return len(r.radioSince(sent)) == 1 })
	r.checkWhile(2, leftOutConfirming)
	if got := r.radioSince(sent); !slices.Equal(got, []string{line}) {
		t.Fatalf("sent %v, want the proxy client's write alone, %s", got, line)
	}
	answered()
}

// A room check's command and a re-send that wait in the queue are
// dropped where a thermostat is turned by hand meanwhile, the re-send
// also for a member that had not shown the write.
func TestQueuedRoomCommandDroppedForATurnByHand(t *testing.T) {
	t.Parallel()
	t.Run("the check's command", func(t *testing.T) {
		t.Parallel()
		r := startDrift(t, nil)
		r.ripe()
		release := r.occupyQueue()
		sent := r.lines.Mark()
		ended := r.checkQueued()
		r.set(0x0a0204, "manual", 25)
		release()
		ended()
		r.notSentFor(whyChanged, sent)
	})
	t.Run("the re-send", func(t *testing.T) {
		t.Parallel()
		r := startDrift(t, nil, resendOptions(time.Hour, time.Millisecond))
		release := resendQueued(t, r)
		sent := r.lines.Mark()
		r.set(0x0a0205, "manual", 25)
		release()
		if ev := r.waitOutcome("not_resent", 1); ev.Summary["why"] != whyChanged {
			t.Fatalf("not re-sent: %+v", ev)
		}
		if got := r.radioSince(sent); len(got) != 0 {
			t.Fatalf("sent %v over the turn by hand", got)
		}
	})
}

// A room check's temperature in auto that waits while a switch point
// passes is not sent. The fake Cube's clock starts at 19:00, the members'
// programme switching at 19:30: the check decides at 19:22 of its clock,
// its command waiting until 19:31.
func TestQueuedRoomCommandDroppedAtASwitchPoint(t *testing.T) {
	t.Parallel()
	r := startDrift(t, func(g []cube.Message) []cube.Message {
		return withCubeTime(t, radiatorLines(t, evening...)(g), "1300")
	})
	if code, out := do(t, r.ts, "PUT", room2, `{"mode":"auto","temp":19}`); code != 200 {
		t.Fatalf("room setpoint: %d %v", code, out)
	}
	r.waitSetting(0x0a0205, "auto", 19)
	r.confirmed(2)
	r.ripe()
	release := r.occupyQueue()
	sent := r.lines.Mark()
	ended := r.checkQueued()
	r.clock.add(9 * time.Minute)
	release()
	ended()
	r.notSentFor(whySwitched, sent)
}

// What turns a room's thermostat by hand against a command that waits:
// a value other than it showed and than the command sets; not the
// command's own, and not the programme's change at a switch point.
func TestRoomSeenTurned(t *testing.T) {
	t.Parallel()
	want := setpointWant(cube.SetTemperature{Mode: cube.ModeManual, Setpoint: 22})
	for name, c := range map[string]struct {
		change func(r *driftRig)
		turned bool
	}{
		"nothing":                  {change: func(*driftRig) {}},
		"another temperature":      {change: func(r *driftRig) { r.set(0x0a0205, "manual", 25) }, turned: true},
		"what the command sets":    {change: func(r *driftRig) { r.set(0x0a0205, "manual", 22) }},
		"the programme's switch":   {change: func(r *driftRig) { autoAt(r.t, r.rig, 0x0a0205, 21) }},
		"auto off the programme":   {change: func(r *driftRig) { autoAt(r.t, r.rig, 0x0a0205, 24) }, turned: true},
		"the programme by hand on": {change: func(r *driftRig) { r.set(0x0a0205, "manual", 21) }, turned: true},
	} {
		t.Run(name, func(t *testing.T) {
			t.Parallel()
			r := startDrift(t, radiatorLines(t, evening...))
			autoAt(t, r.rig, 0x0a0205, 17)
			// Decided at 19:21, the fake Cube's clock at 19:51.
			seen := seenOf(r.rt.client.Snapshot(), time.Now().Add(-30*time.Minute), []cube.RFAddress{0x0a0205})
			c.change(r)
			if got := seen.turned(r.rt.client.Snapshot(), want); got != c.turned {
				t.Fatalf("turned %v, want %v", got, c.turned)
			}
		})
	}
}
