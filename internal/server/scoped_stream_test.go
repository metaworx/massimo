// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/push"
	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/storekit"
)

// The apartment's stream for a scoped principal (AP Apartments v1.5, Block
// 11): it ends at the scope's until, sends nothing at or after it, resumes
// nothing across stays, carries the user's own notifications of its rooms
// and keeps the serial and the names of other users out. The apartment
// "casa" of the view rig holds room 1 and 3 of the first Cube and room 2 of
// the second; "other" holds room 2 of the first.

const lodgerN = "lodger-n"

// scopedStreamRig is a view rig on a clock the test moves, with a guest role
// that holds notifications and a guest, gina, in casa from an hour ago to an
// hour ahead.
func scopedStreamRig(t *testing.T) (viewRig, *testkit.Clock, store.User, string) {
	t.Helper()
	return scopedStreamRigWith(t, nil)
}

// scopedStreamRigWith is scopedStreamRig with the server's options changed.
func scopedStreamRigWith(t *testing.T, tweak func(*Options)) (viewRig, *testkit.Clock, store.User, string) {
	t.Helper()
	clock := testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
	v := startViewRigWith(t, clock, tweak)
	v.keepAliveByTest()
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: lodgerN, Capabilities: []string{"read", "setpoint", "lock", "preferences", "notifications"}}, 0); err != nil {
		t.Fatal(err)
	}
	gina, key := v.guest(t, "gina", lodgerN, 0)
	v.stayBetween(t, clock, "casa", gina.Name, -1, 1)
	return v, clock, gina, key
}

// sendAt is a "change" of room 1 of the first Cube with the number n, at the
// clock plus d; a scoped stream drops the summary, so the number is the
// command's too (nOf).
func (v viewRig) sendAt(clock *testkit.Clock, d time.Duration, n int) {
	ev := nEvent("change", 1, "", n, clock.Now().Add(d))
	ev.Command = int64(n)
	v.rt.send(ev)
}

// checkStripped sends an event that names the house on the stream and checks
// that a scoped subscriber's copy has neither the serials nor the names of who
// started it; it returns the cursor after it.
func checkStripped(t *testing.T, v viewRig, clock *testkit.Clock, w aptStream, c testkit.Cursor) testkit.Cursor {
	t.Helper()
	u := &eventUser{Name: "someone", DisplayName: "Someone Else"}
	ev := nEvent("change", 1, "", 7, clock.Now())
	ev.Command = 7
	ev.SetBy = setByProxy
	ev.Serial, ev.CubeSerial, ev.By, ev.EffectiveUser, ev.RealUser = "MEQ0000001", "KEQ0000100", u, u, u
	v.rt.send(ev)
	// by its time: a proxy's change keeps neither number
	at := clock.Now().Format(time.RFC3339Nano)
	e, after := w.Await(t, c, "the event that names the house", func(e testkit.Event) bool { return e.Kind == "change" && dataOf(t, e)["time"] == at })
	var m map[string]json.RawMessage
	if err := json.Unmarshal([]byte(e.Data), &m); err != nil {
		t.Fatal(err)
	}
	// a proxy's change reads "other" (AP Apartments v1.6, Block 19 item 2)
	if string(m["set_by"]) != `"other"` {
		t.Errorf("a proxy's change: %s", e.Data)
	}
	for _, k := range []string{"serial", "cube_serial", "by", "effective_user", "real_user", "command", "summary"} {
		if _, has := m[k]; has {
			t.Errorf("a scoped subscriber's event has %q: %s", k, e.Data)
		}
	}
	if strings.Contains(e.Data, "MEQ0000001") || strings.Contains(e.Data, "KEQ0000100") || strings.Contains(e.Data, "Someone") {
		t.Errorf("a scoped subscriber's event names the house: %s", e.Data)
	}
	return after
}

// checkReplayDrops checks that the ring's replay drops an event at or after the
// subscriber's until, as the live path does.
func checkReplayDrops(t *testing.T, v viewRig) {
	t.Helper()
	until := time.Now().Add(time.Hour)
	v.rt.subsMu.Lock()
	from := v.rt.streamID(v.rt.seq)
	v.rt.subsMu.Unlock()
	for i, at := range []time.Time{until.Add(-time.Minute), until, until.Add(time.Minute)} {
		v.rt.send(nEvent("change", 1, "", i+1, at))
	}
	sub := &subscriber{rooms: map[uint8]bool{1: true}, until: until}
	v.rt.subsMu.Lock()
	evs, ok := v.rt.since(from, sub)
	v.rt.subsMu.Unlock()
	if !ok || len(evs) != 1 || evs[0].Summary["n"] != 1 {
		t.Errorf("the replay: %v %d events", ok, len(evs))
	}
}

// A scoped user's stream ends where its scope's until is, by a timer on the
// server's clock, and sends no event at or after it, though the timer has not
// run yet; the ticket of a Cube's stream is no route of it; what names the
// house stays off its events.
func TestScopedStreamEndsAtUntilAndSendsNothingAfter(t *testing.T) {
	t.Parallel()
	v, clock, _, key := scopedStreamRig(t)
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	if code, text := callAPI(t, v.ts, "POST", "/api/v1/cubes/KEQ0000100/events/ticket", key, ""); !muxNotFound(code, text) {
		t.Errorf("a Cube's ticket for a scoped user: %d %s", code, text)
	}
	w := v.openApt(t, key, "", "")
	_, _, c := aptBurst(t, w, 0, p1, p2)
	c = checkStripped(t, v, clock, w, c)
	v.sendAt(clock, 59*time.Minute, 1) // before until: sent
	v.sendAt(clock, time.Hour, 2)      // at until: not
	v.sendAt(clock, 2*time.Hour, 3)    // after: not
	v.sendAt(clock, 10*time.Minute, 4) // sent
	w.Await(t, c, "the last kept event", func(e testkit.Event) bool { return nOf(t, e) == 4 })
	var got []int
	for _, e := range w.Since(c, nil) {
		if n := nOf(t, e); n != 0 {
			got = append(got, n)
		}
	}
	if len(got) != 2 || got[0] != 1 || got[1] != 4 {
		t.Errorf("the events sent %v, want 1 and 4: none at or after until", got)
	}
	if w.Ended() {
		t.Fatal("the stream ended before its until")
	}
	clock.Add(time.Hour)
	testkit.Eventually(t, "the stream ended by the timer", w.Ended)
	if w.Err() != nil {
		t.Errorf("the stream was cut, not ended: %v", w.Err())
	}
}

// A write that moves the scope's until and keeps its rooms ends the stream,
// whose timer and bound were fixed at its opening: here a stay shortened, at
// the keep-alive (a zone moved ends it at once: the next test). The client
// opens a new stream with the new until.
func TestScopedStreamEndsWhenItsUntilMoves(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	w := v.openApt(t, key, "", "")
	v.keepAlive("nothing changed", []eventStream{w}, nil)
	// the stay shortened to ten minutes: the same rooms, an earlier until
	var stay, starts string
	if err := storekit.Raw(t, v.st).QueryRowContext(t.Context(), `SELECT uuid, starts_local FROM apartment_users WHERE user_uuid = ?`, gina.UUID).Scan(&stay, &starts); err != nil {
		t.Fatal(err)
	}
	newEnd := clock.Now().Add(10 * time.Minute).In(zurich).Format(store.LocalLayout)
	if _, err := v.st.SetStay(t.Context(), "casa", gina.Name, stay, starts, newEnd, 0); err != nil {
		t.Fatal(err)
	}
	v.keepAlive("the stay was shortened", nil, []eventStream{w})
}

// The apartment's zone, then the server's, each ends a stream at once.
func TestScopedStreamEndsWhenAZoneMoves(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ what, path, body string }{
		{"the apartment's zone", "/api/v1/apartments/casa", `{"time_zone":"Europe/Lisbon"}`},
		{"the server's zone", "/api/v1/settings", `{"server.time_zone":"Europe/Lisbon"}`},
	} {
		v, _, _, key := scopedStreamRig(t)
		w := v.openApt(t, key, "", "")
		v.keepAlive("before "+c.what, []eventStream{w}, nil)
		if code, text := callAPI(t, v.ts, "PUT", c.path, "secret", c.body); code != 200 {
			t.Fatalf("%s: %d %s", c.what, code, text)
		}
		testkit.Eventually(t, "the stream ended by the nudge of "+c.what, w.Ended)
	}
}

// A write that narrows the scope ends the stream at the keep-alive: the
// guest's stay in casa ends, with its stay in another apartment going on.
func TestScopedStreamEndsWhenItsScopeIsNarrowed(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	other := v.stayBetween(t, clock, "other", gina.Name, -1, 1)
	w := v.openApt(t, key, "", "")
	v.keepAlive("nothing changed", []eventStream{w}, nil)
	if _, _, err := v.st.EndStay(t.Context(), "other", gina.Name, other.ID, false, 0); err != nil {
		t.Fatal(err)
	}
	v.keepAlive("the stay of the other apartment ended", nil, []eventStream{w})
}

// A cursor from an earlier stay does not replay what the rooms did between
// two stays: the scoped stream is a resync of each Cube, whatever cursor the
// client sends, and the ring's events are not written. The guest has two
// stays with a gap between them, the cursor is a real one from the first,
// and the gap's events are in the ring. The ring's replay drops an event at or
// after a subscriber's until, as the live path does.
func TestScopedStreamResumesNothingAcrossStays(t *testing.T) {
	t.Parallel()
	clock := testkit.NewClock(time.Date(2026, 7, 10, 10, 0, 0, 0, time.UTC))
	v := startViewRigAt(t, clock)
	v.keepAliveByTest()
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: lodgerN, Capabilities: []string{"read", "preferences", "notifications"}}, 0); err != nil {
		t.Fatal(err)
	}
	gina, key := v.guest(t, "gina", lodgerN, 0)
	v.stayBetween(t, clock, "casa", gina.Name, -3, -2) // the first stay, over
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	// a real cursor of the first stay's time, from an unscoped stream of the same Cubes
	un := v.openApt(t, v.keeper, "", "")
	_, cursor, c := aptBurst(t, un, 0, p1, p2)
	// the gap
	v.sendAt(clock, -90*time.Minute, 11)
	v.sendAt(clock, -80*time.Minute, 12)
	un.Await(t, c, "the gap's last event", func(e testkit.Event) bool { return nOf(t, e) == 12 })
	v.stayBetween(t, clock, "casa", gina.Name, -1, 1) // the second stay holds now
	w := openAptStream(t, v.ts, "casa", key, "", cursor)
	_, after := w.Await(t, 0, "both Cubes' state", func(e testkit.Event) bool { return e.ID == "2" })
	v.sendAt(clock, 5*time.Minute, 13)
	w.Await(t, after, "the live event", func(e testkit.Event) bool { return nOf(t, e) == 13 })
	resyncs := 0
	for _, e := range w.Since(0, nil) {
		switch n := nOf(t, e); {
		case e.Kind == "resync":
			resyncs++
		case n == 11 || n == 12:
			t.Errorf("the gap's event %d was replayed", n)
		}
	}
	if resyncs != 2 {
		t.Errorf("%d resyncs, want one for each Cube", resyncs)
	}
	checkReplayDrops(t, v)
}

// notificationsOf are the notifications a stream got from the mark on.
func notificationsOf(w aptStream, from testkit.Cursor) []notify.Notification {
	var out []notify.Notification
	for _, e := range w.Since(from, testkit.Kind("notification")) {
		out = append(out, notificationOf(e))
	}
	return out
}

// toldOn are the notifications that each of streams, open streams of the user,
// got from the mark on, once all that the test has delivered to the user are
// written: it delivers one more, of the user's own account (second_factor,
// which every stream of the user carries once), waits for it on each stream
// and leaves it out; the test delivers none of that kind itself. A stream's
// queue keeps its order, so that nothing delivered before comes after it. A
// keep-alive (rig.keepAlive) says no such thing: a stream that has both an
// event queued and the question of a keep-alive takes either first.
func (r *rig) toldOn(userID int64, from testkit.Cursor, streams ...aptStream) [][]notify.Notification {
	r.t.Helper()
	last := func(n notify.Notification) bool { return n.Kind == notify.KindSecondFactor }
	r.s.deliverNotification(userID, notify.Notification{Kind: notify.KindSecondFactor, Time: r.s.now(), URL: "/"})
	told := make([][]notify.Notification, len(streams))
	for i, w := range streams {
		w.Await(r.t, from, fmt.Sprintf("the last notification delivered, on stream %d", i+1), func(e testkit.Event) bool {
			return e.Kind == "notification" && last(notificationOf(e))
		})
		told[i] = slices.DeleteFunc(notificationsOf(w, from), last)
	}
	return told
}

func kindsOf(ns []notify.Notification) string {
	var kinds []string
	for _, n := range ns {
		kinds = append(kinds, n.Kind)
	}
	return strings.Join(kinds, " ")
}

// The apartment's stream carries the user's own notifications of its rooms,
// of the kinds a scoped user is told (scopedKinds, and second_factor): one of
// a room outside the scope, one of a Cube that holds none of her rooms, one of a kind that
// is dropped, and another user's are not sent; the Cube's serial and the
// device's are left out; one of the user's own account comes once, though two
// Cubes are open; an unscoped user's apartment stream carries none; and what
// is not told leaves no notification line in the server's log. A user in two apartments
// gets the rooms of the one it has open.
func TestScopedStreamCarriesItsOwnNotifications(t *testing.T) {
	t.Parallel()
	var logs *testkit.Watch[testkit.Record]
	v, clock, gina, key := scopedStreamRigWith(t, func(o *Options) { o.Logger, logs = testkit.LogWatch(slog.LevelInfo) })
	otto, _ := v.guest(t, "otto", lodgerN, 0)
	v.stayBetween(t, clock, "casa", otto.Name, -1, 1)
	v.stayBetween(t, clock, "other", gina.Name, -1, 1) // gina is in two apartments
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	if _, err := v.st.AddRole(t.Context(), store.Role{Key: "keeper-n", Capabilities: []string{"read", "apartments", "notifications"}}, 0); err != nil {
		t.Fatal(err)
	}
	kim, kimKey := v.guest(t, "kim", "keeper-n", 0)
	w := v.openApt(t, key, "", "")
	_, _, c := aptBurst(t, w, 0, p1, p2)
	kw := v.openApt(t, kimKey, "", "")
	_, _, kc := aptBurst(t, kw, 0, p1, p2)
	n := func(kind, cube string, room int) notify.Notification {
		return notify.Notification{Kind: kind, Cube: cube, Room: room, Serial: "MEQ0000001", Device: "0a0102",
			Values: map[string]any{"minutes": 5}, Time: clock.Now(), URL: "/"}
	}
	d := v.s.deliverNotification
	d(gina.ID, n(notify.KindWindowOpen, "KEQ0000100", 2))  // a room of the other apartment, in gina's scope: not on casa's stream
	d(gina.ID, n(notify.KindWindowOpen, "KEQ0000300", 1))  // a room that is in no apartment of hers
	d(gina.ID, n(notify.KindCubeOffline, "KEQ0000100", 0)) // a Cube that holds a room of hers: told, once (D63-B)
	d(gina.ID, n(notify.KindCubeOffline, "KEQ0000400", 0)) // the dark Cube holds a room of her other apartment: told, not on casa's stream
	d(gina.ID, n(notify.KindCubeOffline, "KEQ0000500", 0)) // a Cube the server does not serve: not told
	d(gina.ID, n(notify.KindPaired, "KEQ0000100", 1))      // a kind that is not told, of a room of the scope
	d(gina.ID, n(notify.KindCubeOnline, "KEQ0000300", 0))  // the second Cube holds a room of hers too: told
	d(gina.ID, n(notify.KindUpdate, "", 0))                // a kind that names no room
	d(gina.ID, n(notify.KindServerBackupFailed, "", 0))    // a kind its role lacks the capability for
	d(otto.ID, n(notify.KindWindowOpen, "KEQ0000100", 1))  // another user's
	d(gina.ID, n(notify.KindSecondFactor, "", 0))          // its own account's
	d(kim.ID, n(notify.KindWindowOpen, "KEQ0000100", 1))   // an unscoped user's
	d(gina.ID, n(notify.KindWindowOpen, "KEQ0000100", 1))  // kept
	d(gina.ID, n(notify.KindFrost, "KEQ0000300", 2))       // kept, of the second Cube
	w.Await(t, c, "the last kept notification", func(e testkit.Event) bool {
		return e.Kind == "notification" && notificationOf(e).Kind == notify.KindFrost
	})
	v.keepAlive("after the deliveries", []eventStream{w, kw}, nil)
	got := notificationsOf(w, c)
	if want := "cube_offline cube_online second_factor window_open frost"; kindsOf(got) != want {
		t.Errorf("the kinds told %s, want %s", kindsOf(got), want)
	}
	for _, g := range got {
		if g.Cube != "" || g.Serial != "" {
			t.Errorf("a notification names the Cube or the device's serial: %+v", g)
		}
	}
	if got := notificationsOf(kw, kc); len(got) != 0 {
		t.Errorf("an unscoped user's apartment stream got %v", got)
	}
	// the server's log has a line of each notification told, and none of what
	// is not: the deliveries above were made on this goroutine, so the lines
	// are all there is
	var told []string
	for _, l := range logs.Since(0, func(r testkit.Record) bool { return r.Msg == "notification" && r.Attrs["user"] == gina.Name }) {
		told = append(told, l.Attrs["kind"])
	}
	// the first is the room of her other apartment, and the second cube_offline the dark Cube's, her other apartment's: told by push and not on casa's stream
	if want := "window_open cube_offline cube_offline cube_online second_factor window_open frost"; strings.Join(told, " ") != want {
		t.Errorf("the notification lines of gina: %v, want %s", told, want)
	}
}

// Push is filtered by the scope at each send, the call's own: a stay that
// ends between two sends takes the second; a kind that names no room of the
// scope is not sent; the message of a scoped user has no Cube serial or device
// serial.
func TestPushFollowsTheScopeAtEachSend(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	svc := pushService(t, v.ts)
	if code, text := callAPI(t, v.ts, "POST", "/api/v1/me/push", key, svc.Subscription("/send/gina", "phone")); code != 201 {
		t.Fatalf("subscribe: %d %s", code, text)
	}
	subs, err := v.st.PushSubscriptions(t.Context(), gina.ID)
	if err != nil || len(subs) != 1 {
		t.Fatalf("subscriptions: %v %v", subs, err)
	}
	mine := notify.Notification{Kind: notify.KindWindowOpen, Cube: "KEQ0000100", Room: 1, Serial: "MEQ0000001",
		Values: map[string]any{"minutes": 5}, Time: clock.Now(), URL: "/"}
	theirs := mine
	theirs.Room = 2 // a room of another apartment
	paired := mine
	paired.Kind, paired.Room = notify.KindPaired, 0 // a Cube's, and no kind of hers
	if !v.s.admitPush(t.Context(), subs[0], mine) {
		t.Error("the first send, in the stay, is refused")
	}
	if v.s.admitPush(t.Context(), subs[0], theirs) || v.s.admitPush(t.Context(), subs[0], paired) {
		t.Error("a room outside the scope, or a Cube's notification, is sent")
	}
	v.s.deliverNotification(gina.ID, theirs)
	v.s.deliverNotification(gina.ID, mine)
	testkit.Eventually(t, "the push", func() bool { return len(svc.Received()) >= 1 })
	got := svc.Received()
	if len(got) != 1 || got[0].Err != nil {
		t.Fatalf("the pushes: %+v", got)
	}
	var m notify.Notification
	if err := json.Unmarshal(got[0].Message, &m); err != nil || m.Kind != notify.KindWindowOpen || m.Cube != "" || m.Serial != "" {
		t.Errorf("a scoped user's push: %s %v", got[0].Message, err)
	}
	// the stay ends between two sends
	clock.Add(2 * time.Hour)
	if v.s.admitPush(t.Context(), subs[0], mine) {
		t.Error("the second send, after the stay's end, is made")
	}
}

// A scoped user's notification carries the labels of its device and room, not
// the raw names the Cube sent, in stream and in push (AP Apartments v1.5,
// Block 11).
func TestScopedNotificationsCarryTheLabels(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	svc := pushService(t, v.ts)
	if code, text := callAPI(t, v.ts, "POST", "/api/v1/me/push", key, svc.Subscription("/send/gina", "phone")); code != 201 {
		t.Fatalf("subscribe: %d %s", code, text)
	}
	dev := v.roomDevice(t, v.rt, 1)
	life := v.lifeOf(t, v.rt, dev.RFAddress)
	if _, _, err := v.st.SetLabel(t.Context(), store.LabelDevice, life.ID, "", "Bedside", 0); err != nil {
		t.Fatal(err)
	}
	if _, _, err := v.st.SetLabel(t.Context(), store.LabelRoom, v.rt.roomRow(1), "", "Sleeping", 0); err != nil {
		t.Fatal(err)
	}
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	w := v.openApt(t, key, "", "")
	_, _, c := aptBurst(t, w, 0, p1, p2)
	v.s.deliverNotification(gina.ID, notify.Notification{Kind: notify.KindWindowOpen, Cube: "KEQ0000100", Room: 1, RoomName: "Raw room", Device: dev.RFAddress,
		DeviceName: "Raw device", Serial: "MEQ0000001", Time: clock.Now(), URL: "/"})
	e, _ := w.Await(t, c, "the notification", testkit.Kind("notification"))
	if n := notificationOf(e); n.DeviceName != "Bedside" || n.RoomName != "Sleeping" {
		t.Errorf("the stream's names: %q in %q", n.DeviceName, n.RoomName)
	}
	testkit.Eventually(t, "the push", func() bool { return len(svc.Received()) == 1 })
	var m notify.Notification
	if err := json.Unmarshal(svc.Received()[0].Message, &m); err != nil || m.DeviceName != "Bedside" || m.RoomName != "Sleeping" {
		t.Errorf("the push's names: %s %v", svc.Received()[0].Message, err)
	}
	// a device and a room the Cube sent no name for get their labels as well
	_, c = w.Await(t, c, "the first notification", testkit.Kind("notification"))
	v.s.deliverNotification(gina.ID, notify.Notification{Kind: notify.KindFrost, Cube: "KEQ0000100", Room: 1, Device: dev.RFAddress,
		Serial: "MEQ0000001", Time: clock.Now(), URL: "/"})
	e, _ = w.Await(t, c, "the notification without names", testkit.Kind("notification"))
	if n := notificationOf(e); n.DeviceName != "Bedside" || n.RoomName != "Sleeping" {
		t.Errorf("the stream's names where the Cube sent none: %q in %q", n.DeviceName, n.RoomName)
	}
}

// cubeLevel is a Cube-level notification as the rules make it: the Cube, no room
// and no device, with the minutes and the Cube's own serial in the fields a
// scoped user's copy must lose.
func cubeLevel(kind, cube string, at time.Time) notify.Notification {
	return notify.Notification{Kind: kind, Cube: cube, Serial: "MEQ0000001", Values: map[string]any{"minutes": 10}, Time: at, URL: "/"}
}

// A Cube offline or back is told to a scoped user for a Cube that holds a room
// of its scope, shaped without the Cube and its serial, in push and for the
// user's other deliverers as on the stream; for a Cube that holds none, and
// once the stay has ended, it is not (AP Apartments v1.5, Block 11, D63-B).
// The scope's own rooms decide, as the store has them, not as the Cube has sent
// them since the server started: otto stays in another apartment, whose rooms
// are on the first Cube and on the dark one, which never connected; the second
// Cube holds none of them.
func TestCubeKindsAreToldForACubeHoldingARoom(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	otto, _ := v.guest(t, "otto", lodgerN, 0)
	v.stayBetween(t, clock, "other", otto.Name, -1, 1)
	at := func(kind, cube string) notify.Notification { return cubeLevel(kind, cube, clock.Now()) }
	for _, c := range []struct {
		who  store.User
		kind string
		cube string
		want bool
	}{
		{gina, notify.KindCubeOffline, "KEQ0000100", true}, {gina, notify.KindCubeOnline, "KEQ0000300", true},
		{gina, notify.KindCubeOffline, "KEQ0000400", false}, {gina, notify.KindCubeOffline, "KEQ0000900", false},
		{otto, notify.KindCubeOffline, "KEQ0000100", true}, {otto, notify.KindCubeOffline, "KEQ0000300", false},
		{otto, notify.KindCubeOffline, "KEQ0000400", true},
		{gina, notify.KindCubeFound, "KEQ0000100", false}, {gina, notify.KindUpdate, "KEQ0000100", false},
	} {
		if got := v.s.scopeToldTo(t.Context(), c.who.ID, at(c.kind, c.cube)); got != c.want {
			t.Errorf("%s told %s of %s: %v, want %v", c.who.Name, c.kind, c.cube, got, c.want)
		}
	}
	svc := pushService(t, v.ts)
	if code, text := callAPI(t, v.ts, "POST", "/api/v1/me/push", key, svc.Subscription("/send/gina", "phone")); code != 201 {
		t.Fatalf("subscribe: %d %s", code, text)
	}
	subs, err := v.st.PushSubscriptions(t.Context(), gina.ID)
	if err != nil || len(subs) != 1 {
		t.Fatalf("subscriptions: %v %v", subs, err)
	}
	if n, ok := v.s.admitShaped(t.Context(), subs[0], at(notify.KindCubeOffline, "KEQ0000100")); !ok || n.Cube != "" || n.Serial != "" || n.Values["minutes"] != 10 {
		t.Errorf("a Cube offline by push: %+v %v", n, ok)
	}
	if v.s.admitPush(t.Context(), subs[0], at(notify.KindCubeOffline, "KEQ0000900")) {
		t.Error("a Cube that is not served is sent by push")
	}
	clock.Add(2 * time.Hour)
	if v.s.admitPush(t.Context(), subs[0], at(notify.KindCubeOffline, "KEQ0000100")) {
		t.Error("a Cube offline is sent by push after the stay's end")
	}
}

// A user in two apartments that hold rooms on one Cube gets a Cube offline once
// on each stream, that of each apartment: the Cube's subscriber of a stream
// carries it, and never on a stream whose apartment has no room on that Cube
// (the second Cube's, here, on the other apartment's stream); a Cube the server
// has not reached since it started (the dark one, whose room "other" holds) is
// told as any, the rooms being the store's; the Cube and its serial are stripped (AP Apartments v1.5, Block 11, D63-B).
func TestCubeKindComesOncePerStream(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	v.stayBetween(t, clock, "other", gina.Name, -1, 1)
	casa := v.openApt(t, key, "", "")
	other := openAptStream(t, v.ts, "other", key, "", "")
	v.keepAlive("both streams are open", []eventStream{casa, other}, nil)
	at := func(kind, cube string) notify.Notification { return cubeLevel(kind, cube, clock.Now()) }
	dark := at(notify.KindCubeOffline, "KEQ0000400") // never connected since the server started; "other" holds a room on it
	dark.Values = map[string]any{"minutes": 20}
	v.s.deliverNotification(gina.ID, dark)
	v.s.deliverNotification(gina.ID, at(notify.KindCubeOffline, "KEQ0000100"))
	v.s.deliverNotification(gina.ID, at(notify.KindCubeOnline, "KEQ0000300"))
	told := v.toldOn(gina.ID, 0, casa, other)
	if got := kindsOf(told[0]); got != "cube_offline cube_online" {
		t.Errorf("casa's stream was told %q, want each once", got)
	}
	// the other apartment's stream: the dark Cube's, whose rooms the server has
	// not learned (the store has them), and the first Cube's, once each
	var minutes []any
	for _, n := range told[1] {
		minutes = append(minutes, n.Values["minutes"])
	}
	if got := kindsOf(told[1]); got != "cube_offline cube_offline" || len(minutes) != 2 || !slices.Contains(minutes, any(20.0)) || !slices.Contains(minutes, any(10.0)) {
		t.Errorf("the other apartment's stream was told %q %v, want the dark Cube's and the first Cube's, once each", got, minutes)
	}
	for _, n := range slices.Concat(told...) {
		if n.Cube != "" || n.Serial != "" {
			t.Errorf("a Cube's notification names the Cube or the serial: %+v", n)
		}
	}
}

// A Cube offline goes to a stream by the store's rooms of its apartment on that
// Cube, not by the rooms the Cube has sent: casa's room numbers on the first
// Cube, dropped by a metadata event, leave the stream's held rooms empty until
// its keep-alive ends it, and the notification of that Cube still comes on it,
// once, as the apartment's rooms are there (AP Apartments v1.5, Block 11, D63-B).
func TestCubeKindRoutesByTheStoresRooms(t *testing.T) {
	t.Parallel()
	v, clock, gina, key := scopedStreamRig(t)
	v.stayBetween(t, clock, "other", gina.Name, -1, 1)
	casa := v.openApt(t, key, "", "")
	other := openAptStream(t, v.ts, "other", key, "", "")
	v.keepAlive("open", []eventStream{casa, other}, nil)
	v.rt.vwt.mu.Lock()
	delete(v.rt.vwt.info, 1)
	delete(v.rt.vwt.info, 3)
	v.rt.vwt.mu.Unlock()
	v.rt.send(event{Kind: "metadata", Source: "cube", Time: clock.Now()})
	testkit.Eventually(t, "casa's subscriber of the first Cube holds no room", func() bool {
		v.rt.subsMu.Lock()
		defer v.rt.subsMu.Unlock()
		for _, sub := range v.rt.subs {
			if sub.rooms != nil && len(sub.rooms) == 0 && len(sub.uids) > 0 {
				return true
			}
		}
		return false
	})
	v.s.deliverNotification(gina.ID, cubeLevel(notify.KindCubeOffline, "KEQ0000100", clock.Now()))
	if got := kindsOf(v.toldOn(gina.ID, 0, casa)[0]); got != "cube_offline" {
		t.Errorf("casa's stream, whose rooms on the first Cube the Cube has not sent, was told %q, want it once", got)
	}
}

// A subscription made through an integration for a user linked to a scoped
// user is sent by the chain's scope, read at the send (admitPush, the
// integration's branch): a room of the scope, and a Cube offline of a Cube that
// holds one, with the Cube's serial left out; a room outside it, a Cube that
// holds none of its rooms and a kind that is not hers not at all; and once the
// stay has ended no room and no Cube, with the user's own account's
// second_factor still sent.
func TestPushThroughAnIntegrationFollowsTheChainsScope(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	st := v.st
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
	anna := linkedToAnna(t, v.s, key, i)
	v.stayBetween(t, clock, "casa", anna.Name, -1, 1)
	svc := pushService(t, v.ts)
	subscribeThrough(t, v.s, key, haAnna, svc, "/send/ha", "the subscription through the integration")
	subs, err := st.PushSubscriptions(t.Context(), anna.ID)
	if err != nil || len(subs) != 1 || subs[0].IdentityID == 0 {
		t.Fatalf("the subscriptions: %+v %v", subs, err)
	}
	sub := subs[0]
	room := notify.Notification{Kind: notify.KindWindowOpen, Cube: "KEQ0000100", Room: 1, Serial: "MEQ0000001", Time: clock.Now(), URL: "/"}
	theirs, paired := room, room
	theirs.Room = 2
	paired.Kind, paired.Room = notify.KindPaired, 0 // a Cube's, and no kind of hers
	second := notify.Notification{Kind: notify.KindSecondFactor, Time: clock.Now(), URL: "/"}
	if n, ok := v.s.admitShaped(t.Context(), sub, room); !ok || n.Serial != "" || n.Cube != "" {
		t.Errorf("a room of the scope through the integration: %+v %v", n, ok)
	}
	offline := cubeLevel(notify.KindCubeOffline, "KEQ0000100", clock.Now())
	if n, ok := v.s.admitShaped(t.Context(), sub, offline); !ok || n.Serial != "" || n.Cube != "" || n.Values["minutes"] != 10 {
		t.Errorf("a Cube holding a room of the scope through the integration: %+v %v", n, ok)
	}
	if v.s.admitPush(t.Context(), sub, theirs) || v.s.admitPush(t.Context(), sub, paired) ||
		v.s.admitPush(t.Context(), sub, cubeLevel(notify.KindCubeOffline, "KEQ0000400", clock.Now())) {
		t.Error("a room outside the scope, a Cube that holds none of its rooms, or a kind that is not hers, is sent through the integration")
	}
	clock.Add(2 * time.Hour)
	if v.s.admitPush(t.Context(), sub, offline) {
		t.Error("a Cube offline is sent through the integration after the stay ended")
	}
	if v.s.admitPush(t.Context(), sub, room) {
		t.Error("a room notification is sent through the integration after the stay ended")
	}
	if !v.s.admitPush(t.Context(), sub, second) {
		t.Error("the user's own second_factor is not sent through the integration")
	}
}

// An apartment stream through an integration is scoped by the chain, whatever
// the linked user's own scope is: with the linked user pia unscoped and the
// identity's own user in a stay in casa, the stream is told the kinds the
// scope keeps, as push is, and not a release or a device paired (the gate of
// deliverNotification reads pia's nil scope; the stream's write decides by the
// scope it was admitted with, AP Apartments v1.5, Block 11).
func TestChainScopedStreamIsToldOnlyWhatItsScopeKeeps(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	st := v.st
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
	pia, err := st.AddUser(t.Context(), store.User{Name: "pia", Role: store.RoleManager}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	actsAs(t, v.s, key, haAnna, LevelControl)
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, "secret", `{"user":"pia"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	own := ownUserOf(t, st, i, haAnna)
	v.stayBetween(t, clock, "casa", own.Name, -1, 1)
	opts := []testkit.RequestOption{testkit.WithoutContentType(), testkit.OpenBody(), testkit.WithHeaders(as(haAnna, LevelView))}
	resp, _ := testkit.Request(t, v.ts.URL, "GET", "/api/v1/apartments/casa/events", key, "", opts...)
	if resp.StatusCode != 200 {
		resp.Body.Close()
		t.Fatalf("the stream through the integration: %d", resp.StatusCode)
	}
	w := testkit.StreamWatch(t, resp.Body)
	p1, p2 := mustPart(t, v, "KEQ0000100"), mustPart(t, v, "KEQ0000300")
	_, _, c := aptBurst(t, w, 0, p1, p2)
	n := func(kind, cube string, room int) notify.Notification {
		return notify.Notification{Kind: kind, Cube: cube, Room: room, Serial: "MEQ0000001", Device: "0a0102",
			Values: map[string]any{"version": "9.9.9"}, Time: clock.Now(), URL: "/"}
	}
	v.s.deliverNotification(pia.ID, n(notify.KindUpdate, "", 0))
	v.s.deliverNotification(pia.ID, n(notify.KindPaired, "KEQ0000100", 1))
	v.s.deliverNotification(pia.ID, n(notify.KindCubeOffline, "KEQ0000100", 0))
	v.s.deliverNotification(pia.ID, n(notify.KindFrost, "KEQ0000100", 1))
	w.Await(t, c, "frost", func(e testkit.Event) bool {
		return e.Kind == "notification" && notificationOf(e).Kind == notify.KindFrost
	})
	if got := kindsOf(notificationsOf(w, c)); got != "cube_offline frost" {
		t.Errorf("the kinds told on a chain-scoped stream: %q, want cube_offline frost", got)
	}
}

// A subscription made through an integration for an unscoped linked user,
// whose own user for the identity then takes a guest role, has the empty set
// for its chain's scope (as TestIntegrationCallTakesTheIntersection builds
// it). The gate of deliverNotification reads the linked user's nil scope and
// lets the notification through, so admitShaped's integration branch is the
// only guard: no room notification is sent, and second_factor is, shaped.
func TestPushThroughAnIntegrationWhoseOwnUserIsAGuest(t *testing.T) {
	t.Parallel()
	v, clock, _, _ := scopedStreamRig(t)
	st := v.st
	i, key := registerHA(t, st, []string{"read", "preferences", "notifications"})
	pia, err := st.AddUser(t.Context(), store.User{Name: "pia", Role: store.RoleManager}, "", 0)
	if err != nil {
		t.Fatal(err)
	}
	actsAs(t, v.s, key, haAnna, LevelControl)
	if code, text := callAPI(t, v.ts, "PUT", "/api/v1/integrations/"+i.UUID+"/users/"+haAnna, "secret", `{"user":"pia"}`); code != 200 {
		t.Fatalf("the link: %d %s", code, text)
	}
	svc := pushService(t, v.ts)
	subscribeThrough(t, v.s, key, haAnna, svc, "/send/ha", "the subscription through the integration")
	subs, err := st.PushSubscriptions(t.Context(), pia.ID)
	if err != nil || len(subs) != 1 || subs[0].IdentityID == 0 {
		t.Fatalf("the subscriptions: %+v %v", subs, err)
	}
	sub := subs[0]
	room := notify.Notification{Kind: notify.KindWindowOpen, Cube: "KEQ0000100", Room: 1, Serial: "MEQ0000001", Time: clock.Now(), URL: "/"}
	second := notify.Notification{Kind: notify.KindSecondFactor, Time: clock.Now(), URL: "/"}
	if !v.s.admitPush(t.Context(), sub, room) {
		t.Fatal("a room notification through the integration for an unscoped user is refused")
	}
	own := ownUserOf(t, st, i, haAnna)
	// the built-in guest holds no notifications: a guest role that does
	if _, err := st.AddRole(t.Context(), store.Role{Key: "guest-n", Guest: true, Capabilities: []string{"read", "notifications"}}, 0); err != nil {
		t.Fatal(err)
	}
	if _, err := st.UpdateUser(t.Context(), own.Name, func(u *store.User) error { u.Role = "guest-n"; return nil }, 0); err != nil {
		t.Fatalf("a guest role for an integration's user: %v", err)
	}
	if !v.s.scopeToldTo(t.Context(), pia.ID, room) {
		t.Fatal("the gate of deliverNotification reads a scope for the linked user, which is unscoped")
	}
	if v.s.admitPush(t.Context(), sub, room) {
		t.Error("a room notification is sent through an integration whose own user is a guest, the chain's scope being empty")
	}
	if n, ok := v.s.admitShaped(t.Context(), sub, second); !ok || n.Cube != "" || n.Serial != "" {
		t.Errorf("second_factor through the integration: %+v %v", n, ok)
	}
}

// A Deliverer of the server (an app that embeds it) gets nothing of a room
// outside the user's scope, nor of a kind that names no room, and of what it
// is given for a scoped user it is given the notification as the scope shapes
// it, without the Cube's serial and with the apartment's names: the check of
// deliverNotification is its only guard, and it stands before the log's line,
// which the test reads, made on the goroutine of the call, to see that nothing
// was handed over.
func TestDeliverersGetOnlyWhatTheScopeKeeps(t *testing.T) {
	t.Parallel()
	var mu sync.Mutex
	var got []notify.Notification
	var logs *testkit.Watch[testkit.Record]
	v, clock, gina, _ := scopedStreamRigWith(t, func(o *Options) {
		o.Logger, logs = testkit.LogWatch(slog.LevelInfo)
		o.Deliverers = []push.Deliverer{push.Local(func(user int64, n notify.Notification) {
			mu.Lock()
			defer mu.Unlock()
			got = append(got, n)
		})}
	})
	dev := v.roomDevice(t, v.rt, 1)
	life := v.lifeOf(t, v.rt, dev.RFAddress)
	if _, _, err := v.st.SetLabel(t.Context(), store.LabelDevice, life.ID, "", "Bedside", 0); err != nil {
		t.Fatal(err)
	}
	at := func(kind string, room int, device string) notify.Notification {
		return notify.Notification{Kind: kind, Cube: "KEQ0000100", Room: room, Device: device, DeviceName: "Raw device", Serial: "MEQ0000001", Time: clock.Now(), URL: "/"}
	}
	v.s.deliverNotification(gina.ID, at(notify.KindWindowOpen, 2, "out"))                          // outside the scope
	v.s.deliverNotification(gina.ID, at(notify.KindPaired, 0, "off"))                              // a kind that is not told
	v.s.deliverNotification(gina.ID, cubeLevel(notify.KindCubeOffline, "KEQ0000100", clock.Now())) // a Cube that holds a room of hers (D63-B), as a real one: no device or names
	v.s.deliverNotification(gina.ID, at(notify.KindWindowOpen, 1, dev.RFAddress))
	lines := logs.Since(0, func(r testkit.Record) bool { return r.Msg == "notification" })
	if len(lines) != 2 || lines[0].Attrs["kind"] != notify.KindCubeOffline || lines[1].Attrs["kind"] != notify.KindWindowOpen {
		t.Errorf("the notification lines, written before any deliverer is started: %+v", lines)
	}
	testkit.Eventually(t, "the deliverer", func() bool {
		mu.Lock()
		defer mu.Unlock()
		return len(got) >= 2
	})
	mu.Lock()
	defer mu.Unlock()
	if len(got) != 2 {
		t.Fatalf("the deliverer got %+v, want the Cube's and the room of the scope alone", got)
	}
	slices.SortFunc(got, func(a, b notify.Notification) int { return strings.Compare(a.Kind, b.Kind) })
	if got[0].Kind != notify.KindCubeOffline || got[1].Kind != notify.KindWindowOpen || got[1].Device != dev.RFAddress {
		t.Fatalf("the deliverer got %+v, want the Cube's and the room of the scope alone", got)
	}
	for _, n := range got {
		if n.Cube != "" || n.Serial != "" {
			t.Errorf("the deliverer's notification names the Cube or the serial: %+v", n)
		}
	}
	if got[1].DeviceName != "Bedside" {
		t.Errorf("the deliverer's device name: %q, want the label", got[1].DeviceName)
	}
	if got[0].DeviceName != "" || got[0].RoomName != "" || got[0].Device != "" {
		t.Errorf("the deliverer's Cube offline names a device or a room: %+v", got[0])
	}
}
