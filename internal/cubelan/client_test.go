// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubelan

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"os"
	"strings"
	"sync"
	"sync/atomic"
	"syscall"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// events is the watch of a client's events: made before its Run, it
// sees each one, and the test reads Events no more.
func events(t *testing.T, c *Client) *testkit.Watch[Event] {
	return testkit.ChanWatch(t, c.Events(), eventText)
}

// eventText is an event as a failure shows it: its kind, with its
// device, cause and error where it has them.
func eventText(e Event) string {
	s := e.Kind.String()
	if e.Device != 0 {
		s += " " + e.Device.String()
	}
	if e.Cause != "" {
		s += " cause=" + e.Cause
	}
	if e.Err != nil {
		s += ": " + e.Err.Error()
	}
	return s
}

// kind returns a match for an event of kind k.
func kind(k EventKind) func(Event) bool {
	return func(e Event) bool { return e.Kind == k }
}

// caughtUp waits until evs holds every event c had sent out at the call
// (Client.EventCounts): a ChanWatch takes the events in a goroutine of
// its own, so a count of it right after an action can miss an event
// still in the channel; after caughtUp it holds them all.
func caughtUp(t *testing.T, c *Client, evs *testkit.Watch[Event]) {
	t.Helper()
	if _, sent := c.EventCounts(); sent > 0 {
		evs.Await(t, 0, fmt.Sprintf("the client's event %d", sent), func(e Event) bool { return e.Seq() >= sent })
	}
}

// closed is a condition that holds once ch is closed, as a channel of
// Changed is at its change: the cond of a wait of the kit.
func closed(ch <-chan struct{}) func() bool {
	return func() bool {
		select {
		case <-ch:
			return true
		default:
			return false
		}
	}
}

// changedUntil waits through Changed alone until cond holds of the
// client's state, as Changed says a caller does: it takes the channel,
// reads the state, and waits for the channel's close. A change the
// client does not tell leaves it waiting, and fails the test after the
// kit's wait, scaled, with the state it found.
func changedUntil(t *testing.T, c *Client, what string, cond func() bool) {
	t.Helper()
	wait := testkit.Scale(testkit.Wait)
	deadline := time.After(wait)
	for {
		ch := c.Changed()
		if cond() {
			return
		}
		select {
		case <-ch:
		case <-deadline:
			t.Fatalf("%s waiting through Changed for %s: connected %v, lost %v", testkit.TimedOut(wait), what, c.Connected(), c.Lost())
		}
	}
}

func TestClientGreetingAndSnapshot(t *testing.T) {
	t.Parallel()
	_, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr})
	go c.Run(ctx)

	testkit.Ready(t, c)
	s := c.Snapshot()
	if s.Hello() == nil || s.Hello().Serial != "KEQ0000100" {
		t.Fatalf("hello: %+v", s.Hello())
	}
	if len(s.Metadata().Rooms) != 6 || len(s.Devices()) != 6 {
		t.Fatalf("metadata: %d rooms, %d devices", len(s.Metadata().Rooms), len(s.Devices()))
	}
	if cfg := s.Config(0x0a010d); cfg == nil || cfg.Thermostat == nil || cfg.Thermostat.ComfortTemp != 21.5 {
		t.Fatalf("config: %+v", cfg)
	}
	if st, ok := s.State(0x0a010d); !ok || st.Valid {
		t.Fatalf("state: %+v %v", st, ok)
	}

	// The snapshot can be rendered back into the same lines.
	lines := s.Lines()
	orig := cubewatch.Greeting(t)
	if len(lines) != len(orig) {
		t.Fatalf("lines: got %d want %d", len(lines), len(orig))
	}
	for i := range orig {
		if lines[i].String() != orig[i].String() {
			t.Errorf("line %d differs:\n got %s\nwant %s", i, lines[i], orig[i])
		}
	}
}

func TestClientSendAndPoll(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, PollInterval: 50 * time.Millisecond})
	go c.Run(ctx)
	testkit.Ready(t, c)

	// A radio command gets an S reply.
	m, _ := cube.CmdSetTemperature(cube.Target{RFAddress: 0x0a010d, RoomID: 6, Room: true}, 19, cube.ModeManual, cube.Until{})
	res, err := c.SendRadio(ctx, m)
	if err != nil || res.Discarded || res.FreeMemorySlots != 0x31 {
		t.Fatalf("send: %+v %v", res, err)
	}
	// NTP round trip.
	if _, err := c.Send(ctx, cube.CmdSetNTP("a.example", "b.example")); err != nil {
		t.Fatal(err)
	}
	reply, err := c.Send(ctx, cube.CmdGetNTP)
	if err != nil || reply.Data != "a.example,b.example" {
		t.Fatalf("ntp: %v %v", reply, err)
	}
	// Polling sends l commands.
	lines := cubewatch.Lines(srv)
	_, next := lines.Await(t, 0, "a poll", cubewatch.Type('l'))
	lines.Await(t, next, "a second poll", cubewatch.Type('l'))
}

func TestClientReconnects(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	var mu sync.Mutex
	current := addr
	dial := func(ctx context.Context, _ string) (net.Conn, error) {
		mu.Lock()
		a := current
		mu.Unlock()
		return (&net.Dialer{}).DialContext(ctx, "tcp", a)
	}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Dialer: dial})
	evs := events(t, c)
	go c.Run(ctx)
	testkit.Ready(t, c)
	_, at := evs.Await(t, 0, "the connection", kind(EventConnected))

	// Kill the server side; the client must notice and reconnect to the
	// replacement server.
	srv2, addr2 := cubewatch.Start(t)
	mu.Lock()
	current = addr2
	mu.Unlock()
	srv.Close()
	_, at = evs.Await(t, at, "the loss", kind(EventDisconnected))
	evs.Await(t, at, "the connection to the new server", kind(EventConnected))
	if srv2.Connections() != 1 {
		t.Fatalf("want 1 connection on the new server, got %d", srv2.Connections())
	}
}

func TestReconnectRefreshesTheSnapshot(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr})
	evs := events(t, c)
	go c.Run(ctx)
	testkit.Ready(t, c)
	// A device the Cube no longer has (deleted by another client, say)
	// lingers in the snapshot until the next greeting.
	gone, ok := c.Snapshot().ConfigLine(0x0a010d)
	if !ok {
		t.Fatal("no C line for 0a010d")
	}
	raw, err := base64.StdEncoding.DecodeString(gone.Data[7:])
	if err != nil {
		t.Fatal(err)
	}
	raw[1], raw[2], raw[3] = 0x0a, 0x0b, 0x0c
	c.ApplyLocal(cube.Message{Type: 'C', Data: "0a0b0c," + base64.StdEncoding.EncodeToString(raw)})
	if c.Snapshot().Config(0x0a0b0c) == nil {
		t.Fatal("extra device not applied")
	}
	rctx, rcancel := context.WithTimeout(ctx, testkit.Scale(5*time.Second))
	defer rcancel()
	if err := c.Reconnect(rctx); err != nil {
		t.Fatal(err)
	}
	if srv.Connections() != 2 {
		t.Fatalf("connections %d", srv.Connections())
	}
	if c.Snapshot().Config(0x0a0b0c) != nil {
		t.Fatal("device the greeting no longer lists kept")
	}
	for _, rf := range c.Snapshot().Devices() {
		if rf == 0x0a0b0c {
			t.Fatal("device still listed")
		}
	}
	if c.Snapshot().Config(0x0a010d) == nil {
		t.Fatal("real device dropped")
	}
	// No disconnected event for a reconnect on purpose: one would come
	// before the reconnect's connected event.
	reconnected := func(e Event) bool { return e.Kind == EventConnected && e.Cause == CauseReconnect }
	evs.Never(t, 0, "a disconnected event", kind(EventDisconnected), evs.Seen(0, reconnected))
}

// The client's greeting flag is still set while a greeting's L line is
// applied: a boost first seen in a reconnect's greeting has no mode
// before it, one a poll brings has (AP SetpointModes v1.0, Block 2).
func TestBoostFirstSeenInAGreeting(t *testing.T) {
	t.Parallel()
	const polled, greeted cube.RFAddress = 0x0a010d, 0x0a010a
	srv, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr})
	go c.Run(ctx)
	testkit.Ready(t, c)
	set := func(rf cube.RFAddress, mode string) {
		t.Helper()
		reported := true
		if err := srv.SetState(rf, fakecube.State{Reported: &reported, Mode: &mode}); err != nil {
			t.Fatal(err)
		}
	}
	reconnect := func() {
		t.Helper()
		rctx, rcancel := context.WithTimeout(ctx, testkit.Scale(5*time.Second))
		defer rcancel()
		if err := c.Reconnect(rctx); err != nil {
			t.Fatal(err)
		}
	}
	before := func(rf cube.RFAddress, want string) {
		t.Helper()
		st, _ := c.Snapshot().State(rf)
		tm, _ := c.Snapshot().Times(rf)
		if st.Mode != cube.ModeBoost || tm.ModeBeforeBoost != want {
			t.Errorf("%s: %s with %q before, want a boost with %q", rf, st.Mode, tm.ModeBeforeBoost, want)
		}
	}
	set(polled, "auto")
	set(greeted, "auto")
	reconnect()
	set(polled, "boost")
	if _, err := c.Send(ctx, cube.CmdList); err != nil {
		t.Fatal(err)
	}
	before(polled, "auto")
	set(greeted, "boost")
	reconnect()
	before(greeted, "")
	before(polled, "auto")
}

func TestConnectedFollowsTheConnection(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr})
	if c.Connected() {
		t.Fatal("connected before Run")
	}
	evs := events(t, c)
	go c.Run(ctx)
	_, at := evs.Await(t, 0, "the connection", kind(EventConnected))
	if !c.Connected() || c.Snapshot().Metadata() == nil {
		t.Fatal("not connected after the greeting")
	}
	srv.Close()
	evs.Await(t, at, "the loss", kind(EventDisconnected))
	if c.Connected() {
		t.Fatal("still connected after the cube went away")
	}
}

func TestClientWaitsForItsAddress(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	// Every dial is recorded: one without an address would go to
	// another port than the fake's, which counts no connection for it.
	var mu sync.Mutex
	var dialled []string
	dial := func(ctx context.Context, a string) (net.Conn, error) {
		mu.Lock()
		dialled = append(dialled, a)
		mu.Unlock()
		return (&net.Dialer{}).DialContext(ctx, "tcp", a)
	}
	c := New(Options{Dialer: dial})
	evs := events(t, c)
	go c.Run(ctx)
	// Built by hand, not through Never: no end exists, a client without an
	// address waits silently. A dial it made meanwhile comes before the one to
	// the address, so that the dials checked once connected hold it.
	time.Sleep(100 * time.Millisecond)
	if c.Address() != "" {
		t.Fatalf("an address without SetAddress: %q", c.Address())
	}
	if !c.SetAddress(addr) || c.SetAddress(addr) {
		t.Fatal("SetAddress did not report the change once")
	}
	evs.Await(t, 0, "the connection", kind(EventConnected))
	mu.Lock()
	got := append([]string(nil), dialled...)
	mu.Unlock()
	if len(got) != 1 || got[0] != addr || srv.Connections() != 1 {
		t.Fatalf("dials %q and %d connections, want one dial, to %s", got, srv.Connections(), addr)
	}
	if got := New(Options{Addr: "10.0.0.1"}).Address(); got != "10.0.0.1:62910" {
		t.Fatalf("default port: %q", got)
	}
}

// ForgetDevice drops a deleted device from the snapshot, its metadata
// entry included, and says so once with a device_forgotten event; the
// other devices stay.
func TestForgetDevice(t *testing.T) {
	t.Parallel()
	_, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr})
	evs := events(t, c)
	go c.Run(ctx)
	_, at := evs.Await(t, 0, "the connection", kind(EventConnected))
	const rf cube.RFAddress = 0x0a010d
	c.ForgetDevice(rf)
	e, again := evs.Await(t, at, "the device forgotten", kind(EventForgotten))
	if e.Device != rf || e.Kind.String() != "device_forgotten" {
		t.Fatalf("event %+v", e)
	}
	s := c.Snapshot()
	if _, ok := s.State(rf); ok || s.Config(rf) != nil {
		t.Fatal("config or state kept")
	}
	for _, d := range s.Devices() {
		if d == rf {
			t.Fatal("still among the devices")
		}
	}
	for _, d := range s.Metadata().Devices {
		if d.RFAddress == rf {
			t.Fatal("still in the metadata")
		}
	}
	if len(s.Devices()) != 5 || s.Config(0x0a010a) == nil {
		t.Fatalf("the other devices: %v", s.Devices())
	}
	l, ok := s.DeviceListLine()
	if !ok {
		t.Fatal("no L line")
	}
	states, err := cube.ParseDeviceList(l.Data, map[cube.RFAddress]cube.DeviceType{})
	if err != nil || len(states) != 5 {
		t.Fatalf("L line %s: %d entries, %v", l, len(states), err)
	}
	for _, st := range states {
		if st.RFAddress == rf {
			t.Fatal("still in the L line")
		}
	}
	c.ForgetDevice(rf)
	// The Cube's next device list, which still has it, does not bring it
	// back; a C line for it does, and its state follows.
	if _, err := c.Send(ctx, cube.CmdList); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.State(rf); ok {
		t.Fatal("the device list brought the forgotten device back")
	}
	line, err := c.Send(ctx, cube.Message{Type: 'c', Data: rf.String()})
	if err != nil || line.Type != 'C' {
		t.Fatalf("c: %s %v", line, err)
	}
	// The second ForgetDevice's event would have come before the C line's.
	evs.Never(t, again, "a second event for a device already forgotten", kind(EventForgotten), evs.Seen(again, kind(EventConfig)))
	c.ApplyLocal(line)
	if _, err := c.Send(ctx, cube.CmdList); err != nil {
		t.Fatal(err)
	}
	if _, ok := s.State(rf); !ok || s.Config(rf) == nil {
		t.Fatal("not back after its C line")
	}
}

// The event of a forgotten device carries what the snapshot knew of it
// before it was dropped: its type, serial, name and room from the room
// and device list; and the serial finds the device until then, in any
// case (AP Logging v1.1, Block 1).
func TestForgetDeviceCarriesLastView(t *testing.T) {
	t.Parallel()
	_, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr})
	evs := events(t, c)
	go c.Run(ctx)
	_, at := evs.Await(t, 0, "the connection", kind(EventConnected))
	const rf cube.RFAddress = 0x0a010d
	s := c.Snapshot()
	var want cube.DeviceMeta
	for _, d := range s.Metadata().Devices {
		if d.RFAddress == rf {
			want = d
		}
	}
	if want.Serial == "" || want.Name == "" {
		t.Fatalf("the greeting's entry for %s: %+v", rf, want)
	}
	if got := s.Serial(rf); got != want.Serial {
		t.Fatalf("Serial(%s) = %q, want %q", rf, got, want.Serial)
	}
	if got, ok := s.BySerial(strings.ToLower(want.Serial)); !ok || got != rf {
		t.Fatalf("BySerial(%q) = %s %v", want.Serial, got, ok)
	}
	c.ForgetDevice(rf)
	e, at := evs.Await(t, at, "the device forgotten", kind(EventForgotten))
	if e.Gone == nil {
		t.Fatal("no Gone on the event")
	}
	if g := *e.Gone; g.Type != want.Type || g.Serial != want.Serial || g.Name != want.Name || g.RoomID != want.RoomID {
		t.Fatalf("Gone %+v, want the list's %+v", g, want)
	}
	if got := s.Serial(rf); got != "" {
		t.Fatalf("Serial after Forget: %q", got)
	}
	if _, ok := s.BySerial(want.Serial); ok {
		t.Fatal("BySerial finds a forgotten device")
	}

	// A removal writes the room and device list without the device
	// first, then forgets it: the event still names it.
	const other cube.RFAddress = 0x0a010a
	md := *s.Metadata()
	var kept []cube.DeviceMeta
	var was cube.DeviceMeta
	for _, d := range md.Devices {
		if d.RFAddress == other {
			was = d
			continue
		}
		kept = append(kept, d)
	}
	md.Devices = kept
	cmds, err := cube.WriteMetadataCommands(&md)
	if err != nil {
		t.Fatal(err)
	}
	c.ApplyMetadataWrite(cmds)
	for _, d := range s.Metadata().Devices {
		if d.RFAddress == other {
			t.Fatal("the list written without the device still names it")
		}
	}
	c.ForgetDevice(other)
	e, _ = evs.Await(t, at, "the other device forgotten", kind(EventForgotten))
	if e.Device != other || e.Gone == nil || e.Gone.Name != was.Name || e.Gone.Serial != was.Serial || e.Gone.RoomID != was.RoomID {
		t.Fatalf("after the list without it: %+v, want %+v", e.Gone, was)
	}
}

// Send returns once an L or C reply is in the snapshot, also when the
// reader is slow to apply it, so that a read right after sees the reply:
// each reply is held read and not yet applied, and Send waits.
func TestSendReturnsWithTheReplyApplied(t *testing.T) {
	t.Parallel()
	_, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr})
	// An L or C line waits at the gate, while the test holds it, before it
	// goes into the snapshot.
	var gate testkit.Gate
	c.beforeApply = func(m cube.Message) {
		if m.Type == 'L' || m.Type == 'C' {
			gate.Pass()
		}
	}
	evs := events(t, c)
	go c.Run(ctx)
	_, at := evs.Await(t, 0, "the connection", kind(EventConnected))
	const rf cube.RFAddress = 0x0a010d
	c.ForgetDevice(rf)
	evs.Await(t, at, "the device forgotten", kind(EventForgotten))
	s := c.Snapshot()
	if s.Config(rf) != nil {
		t.Fatal("config kept after ForgetDevice")
	}
	// send sends m and holds its reply unapplied: a Send that does not wait
	// for the apply returns meanwhile, within the time given it from then.
	send := func(m cube.Message) sent {
		t.Helper()
		release := gate.Hold()
		t.Cleanup(release)
		done := sendAsync(ctx, c, m)
		gate.Held(t, "the reply read, not yet applied")
		if testkit.Within(100*time.Millisecond, func() bool { return len(done) == 1 }) {
			t.Fatalf("%c: Send returned before its reply was applied", m.Type)
		}
		release()
		return outcome(t, string(m.Type), done)
	}
	if got := send(cube.Message{Type: 'c', Data: rf.String()}); got.err != nil || got.reply.Type != 'C' {
		t.Fatalf("c: %s %v", got.reply, got.err)
	}
	if s.Config(rf) == nil {
		t.Fatal("Send returned before its C reply was in the snapshot")
	}
	if got := send(cube.CmdList); got.err != nil {
		t.Fatal(got.err)
	}
	if _, ok := s.State(rf); !ok {
		t.Fatal("Send returned before its L reply was in the snapshot")
	}
}

// A line ApplyLocal folds in while a command waits for its reply answers
// no Send: a c: waiting for one device's C line returns that line as the
// Cube sends it, not the C line of another device applied meanwhile (AP
// RereadOnce v1.0, Block 2).
func TestApplyLocalAnswersNoSend(t *testing.T) {
	t.Parallel()
	srv, lines, c, ctx := startTurnClient(t, Options{ReplyTimeout: testkit.Scale(testkit.Wait)})
	const applied, asked cube.RFAddress = 0x0a010a, 0x0a010d
	line, ok := c.Snapshot().ConfigLine(applied)
	if !ok {
		t.Fatalf("no C line of %s", applied)
	}
	// The fake holds the c: unanswered until it speaks again.
	srv.SetSilent(true)
	from := lines.Mark()
	waiting := sendAsync(ctx, c, cube.Message{Type: 'c', Data: asked.String()})
	lines.Await(t, from, "the c: read", cubewatch.Type('c'))
	c.ApplyLocal(line)
	// The line's address and type, as a failure shows a reply.
	head := func(m cube.Message) string {
		rf, _, _ := strings.Cut(m.Data, ",")
		return string(m.Type) + ":" + rf
	}
	select {
	case s := <-waiting:
		t.Fatalf("the c: of %s returned at the apply of %s's C line: %s %v", asked, applied, head(s.reply), s.err)
	default:
	}
	srv.SetSilent(false)
	s := outcome(t, "the c: of "+asked.String(), waiting)
	if s.err != nil || head(s.reply) != "C:"+asked.String() {
		t.Fatalf("the c: of %s returned %s %v, want its own C line", asked, head(s.reply), s.err)
	}
}

// A t: naming several devices is answered with an A line for each, and
// Send returns only after the last, so that the next command's reply is
// its own and not a late A of the deletion.
func TestSendWaitsForEveryAOfADelete(t *testing.T) {
	t.Parallel()
	_, addr := cubewatch.Start(t, func(fc *fakecube.Server) { fc.ReplyGap = 100 * time.Millisecond })
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr})
	go c.Run(ctx)
	testkit.Ready(t, c)
	del := cube.CmdDeleteDevices(true, 0x0a0108, 0x0a0109, 0x0a010b)
	start := time.Now()
	if _, err := c.Send(ctx, del); err != nil {
		t.Fatal(err)
	}
	// Built by hand, not through Scale: a lower bound against the fake's
	// ReplyGap of 100 ms between the three A lines, so a slow runner can only
	// make took longer.
	if took := time.Since(start); took < 180*time.Millisecond {
		t.Fatalf("Send of a t: for three devices returned after %s, before the Cube's third A", took)
	}
}

// goneFake is a fake Cube that is gone from the start: paused, so that a
// dial to its address is refused until its Resume, while its port stays
// held for it (fakecube's Pause).
func goneFake(t *testing.T) (*fakecube.Server, string) {
	t.Helper()
	srv, addr := cubewatch.Start(t)
	srv.Pause()
	return srv, addr
}

// A new address, as discovery finds it after a DHCP lease, is dialled at
// once, not after the backoff the failed dials to the old one built up.
// The backoff is a minute from the first failed dial, far longer than
// the test waits for the connection.
func TestSetAddressCutsTheBackoffShort(t *testing.T) {
	t.Parallel()
	_, addr := cubewatch.Start(t)
	_, gone := goneFake(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: gone, Backoff: time.Minute, Logger: logger})
	evs := events(t, c)
	go c.Run(ctx)
	logs.Await(t, 0, "the failed dial to the old address", connLost) // the client waits a minute now
	c.SetAddress(addr)
	evs.Await(t, 0, "the connection to the new address", kind(EventConnected))
}

// Reconnect while the client is between connections dials at once and
// waits for the greeting, rather than failing with ErrNotConnected. The
// backoff is a minute from the first failed dial, far longer than the
// test waits for the reconnect.
func TestReconnectWhileDisconnected(t *testing.T) {
	t.Parallel()
	srv, addr := goneFake(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Backoff: time.Minute, Logger: logger})
	go c.Run(ctx)
	logs.Await(t, 0, "the failed dial", connLost) // the client waits a minute now
	if err := srv.Resume(); err != nil {
		t.Fatal(err)
	}
	rctx, stop := context.WithTimeout(ctx, testkit.Scale(testkit.Wait))
	defer stop()
	if err := c.Reconnect(rctx); err != nil {
		t.Fatalf("Reconnect while disconnected: %v", err)
	}
	if !c.Connected() {
		t.Fatal("not connected after Reconnect")
	}
}

// A re-read c: sent while the greeting is still coming takes one of its
// C lines as its reply; that line is applied all the same, so the
// device it describes is still there when the greeting ends.
func TestGreetingCLineAnsweringASend(t *testing.T) {
	t.Parallel()
	greeting := cubewatch.Greeting(t)
	server, client := net.Pipe()
	defer server.Close()
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: "192.0.2.10:62910", Dialer: func(context.Context, string) (net.Conn, error) { return client, nil }})
	go c.Run(ctx)
	var first cube.RFAddress
	for _, m := range greeting {
		if m.Type == 'C' && first == 0 {
			cfg, err := cube.ParseConfig(m.Data)
			if err != nil {
				t.Fatal(err)
			}
			first = cfg.RFAddress
		}
	}
	go func() {
		for _, m := range greeting {
			if m.Type != 'C' && m.Type != 'L' {
				server.Write([]byte(m.Wire()))
			}
		}
	}()
	// The re-read goes out mid-greeting and the Cube's first C answers it.
	// The connection is open once the client has its pipe, its greeting not
	// complete; the Send, which waits for its reply, is in a goroutine.
	testkit.Eventually(t, "the connection to be open", c.isConnected, testkit.Every(time.Millisecond))
	replied := make(chan error, 1)
	go func() {
		_, err := c.Send(ctx, cube.Message{Type: 'c', Data: first.String()})
		replied <- err
	}()
	r := cube.NewReader(server)
	server.SetReadDeadline(time.Now().Add(testkit.Scale(testkit.Wait)))
	for {
		m, err := r.Read()
		if err != nil {
			t.Fatalf("waiting for the re-read: %v", err)
		}
		if m.Type == 'c' {
			break
		}
	}
	server.SetReadDeadline(time.Time{})
	go func() {
		for _, m := range greeting {
			if m.Type == 'C' || m.Type == 'L' {
				server.Write([]byte(m.Wire()))
			}
		}
		for { // the rest the client sends
			if _, err := r.Read(); err != nil {
				return
			}
		}
	}()
	select {
	case err := <-replied:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("the re-read sent mid-greeting got no reply")
	}
	testkit.Ready(t, c)
	if c.Snapshot().Config(first) == nil {
		t.Fatalf("device %s dropped at the end of the greeting", first)
	}
}

// The client's log records the tests look for, in a log watch at Debug
// (testkit.LogWatch).
var (
	attemptFailed = testkit.MsgAt(slog.LevelDebug, "cube connection attempt failed")
	connLost      = testkit.MsgAt(slog.LevelWarn, "cube connection lost")
	reEstablished = testkit.MsgAt(slog.LevelInfo, "cube connection re-established")
	cubeConnected = testkit.MsgAt(slog.LevelInfo, "cube connected")
	stillDown     = testkit.MsgAt(slog.LevelWarn, "cube still unreachable")
	pollFailed    = testkit.MsgAt(slog.LevelWarn, "poll failed")
	holdEnded     = testkit.MsgAt(slog.LevelWarn, "cube held connection ended")
)

// A Cube that goes away is reported once, however often the client
// retries, and its return once, with how long it was down; the next
// loss is reported again.
func TestALostCubeIsReportedOnce(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Backoff: 10 * time.Millisecond, Logger: logger})
	evs := events(t, c)
	go c.Run(ctx)
	_, at := evs.Await(t, 0, "first greeting", kind(EventConnected))

	srv.Pause()
	logs.AwaitN(t, 0, "three failed retries", 3, attemptFailed)
	if err := srv.Resume(); err != nil {
		t.Fatal(err)
	}
	_, at = evs.Await(t, at, "greeting after the loss", kind(EventConnected))
	// The client logs the return before the event (AP LostOrder).
	if n := logs.Count(0, connLost); n != 1 {
		t.Errorf("%d cube connection lost lines, want 1", n)
	}
	if n := evs.Count(0, kind(EventDisconnected)); n != 1 {
		t.Errorf("%d disconnected events, want 1", n)
	}
	if back := logs.Since(0, reEstablished); len(back) != 1 || back[0].Attrs["down_for"] == "" {
		t.Errorf("re-established lines: %q", back)
	}
	if n := logs.Count(0, cubeConnected); n != 1 {
		t.Errorf("%d cube connected lines, want the first connection's only", n)
	}
	if n := logs.Count(0, stillDown); n != 0 {
		t.Errorf("%d reminders within a day", n)
	}

	srv.Close()
	evs.Await(t, at, "second disconnected event", kind(EventDisconnected))
	if n := logs.Count(0, connLost); n != 2 {
		t.Errorf("%d cube connection lost lines after the second loss, want 2", n)
	}
}

// Lost holds from the loss Run reports to the next complete greeting;
// a deliberate Reconnect is none.
func TestLostFromALossToTheNextGreeting(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Backoff: 10 * time.Millisecond})
	if c.Lost() {
		t.Fatal("lost before Run")
	}
	evs := events(t, c)
	go c.Run(ctx)
	_, at := evs.Await(t, 0, "first greeting", kind(EventConnected))
	if c.Lost() {
		t.Fatal("lost after the greeting")
	}

	// Lost is read all through the Reconnect, which ends the check: the
	// Reconnect runs in a goroutine, and the test is where it reads.
	reconnected := make(chan error, 1)
	go func() { reconnected <- c.Reconnect(ctx) }()
	var reconnectErr error
	over := false
	testkit.Never(t, "lost during a deliberate reconnect", c.Lost, func() bool {
		select {
		case reconnectErr = <-reconnected:
			over = true
		default:
		}
		return over
	}, testkit.Every(100*time.Microsecond))
	if reconnectErr != nil {
		t.Fatal(reconnectErr)
	}

	// The reconnect's greeting, then the loss: the event follows Lost.
	_, at = evs.Await(t, at, "the reconnect's greeting", kind(EventConnected))
	srv.Pause()
	testkit.Eventually(t, "the loss", c.Lost)
	_, at = evs.Await(t, at, "the disconnected event", kind(EventDisconnected))
	if n := evs.Count(0, kind(EventDisconnected)); n != 1 {
		t.Errorf("%d disconnected events, want 1", n)
	}
	if err := srv.Resume(); err != nil {
		t.Fatal(err)
	}
	evs.Await(t, at, "the greeting after the loss", kind(EventConnected))
	if c.Lost() || !c.Connected() {
		t.Errorf("after the greeting: lost %v, connected %v", c.Lost(), c.Connected())
	}
}

// LostSince is zero until the first loss, the loss's time from the loss
// to the next greeting, zero again from that greeting, and a new, later
// time at the next loss (AP ChangeRaces v1.0, Block 1, D1-A). Between
// the waits the fake is paused or greets, and nothing else changes the
// state: the client's dials to a paused fake fail without a change.
func TestLostSinceFromALossToTheNextGreeting(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Backoff: 10 * time.Millisecond})
	if s := c.LostSince(); !s.IsZero() {
		t.Fatalf("lost since %v before Run", s)
	}
	go c.Run(ctx)
	changedUntil(t, c, "the first greeting", c.Connected)
	if s := c.LostSince(); !s.IsZero() {
		t.Fatalf("lost since %v after the first greeting", s)
	}

	before := time.Now()
	srv.Pause()
	changedUntil(t, c, "the loss", c.Lost)
	first := c.LostSince()
	testkit.Between(t, "the loss", first, before, time.Now(), 0)

	if err := srv.Resume(); err != nil {
		t.Fatal(err)
	}
	changedUntil(t, c, "the greeting after the loss", func() bool { return c.Connected() && !c.Lost() })
	if s := c.LostSince(); !s.IsZero() {
		t.Fatalf("lost since %v after the greeting after the loss", s)
	}

	srv.Pause()
	changedUntil(t, c, "the second loss", c.Lost)
	if second := c.LostSince(); !second.After(first) {
		t.Errorf("lost since %v at the second loss, want a time after the first loss's %v", second, first)
	}
}

// A Cube that answers nothing, as one whose cable is out, is lost after
// two unanswered polls, long before the read deadline of three polls and
// 30 s, and connected again once it answers.
func TestSilentCubeIsLostAfterTwoPolls(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, PollInterval: 200 * time.Millisecond, ReplyTimeout: 100 * time.Millisecond, Backoff: 10 * time.Millisecond, Logger: logger})
	evs := events(t, c)
	go c.Run(ctx)
	_, at := evs.Await(t, 0, "first greeting", kind(EventConnected))

	srv.SetSilent(true)
	testkit.Eventually(t, "the loss", c.Lost)
	if lost := logs.Since(0, connLost); len(lost) != 1 || !strings.Contains(lost[0].Attrs["error"], "2 polls in a row") {
		t.Errorf("cube connection lost lines: %q", lost)
	}
	srv.SetSilent(false)
	evs.Await(t, at, "the greeting after the loss", kind(EventConnected))
	if n := evs.Count(0, kind(EventDisconnected)); n != 1 {
		t.Errorf("%d disconnected events, want 1", n)
	}
}

// holdLost is a log handler that holds the first "cube connection lost"
// record until release is closed, and drops every other.
type holdLost struct {
	once    *sync.Once
	held    chan struct{}
	release chan struct{}
}

func (h holdLost) Enabled(context.Context, slog.Level) bool { return true }
func (h holdLost) WithAttrs([]slog.Attr) slog.Handler       { return h }
func (h holdLost) WithGroup(string) slog.Handler            { return h }
func (h holdLost) Handle(_ context.Context, r slog.Record) error {
	if r.Message == "cube connection lost" {
		h.once.Do(func() { close(h.held); <-h.release })
	}
	return nil
}

// A loss is reported in the order Lost promises: while the warning is
// being written, Lost is false and no EventDisconnected is sent; after
// it, both follow (AP LostOrder).
func TestLostAfterItsWarning(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	h := holdLost{once: new(sync.Once), held: make(chan struct{}), release: make(chan struct{})}
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Backoff: 10 * time.Millisecond, Logger: slog.New(h)})
	go c.Run(ctx)
	testkit.Eventually(t, "first greeting", c.Connected)

	srv.Close()
	select {
	case <-h.held:
	case <-time.After(testkit.Scale(10 * time.Second)):
		close(h.release)
		t.Fatal("no cube connection lost warning")
	}
	lost := c.Lost()
	var disconnected int
	for drained := false; !drained; {
		select {
		case e := <-c.Events():
			if e.Kind == EventDisconnected {
				disconnected++
			}
		default:
			drained = true
		}
	}
	close(h.release)
	if lost || disconnected != 0 {
		t.Errorf("while the warning is written: lost %v, %d disconnected events", lost, disconnected)
	}
	testkit.Eventually(t, "the loss after the warning", c.Lost)
}

// Changed is closed at the first greeting, at the end of the connection
// when the Cube goes, at the loss Run reports after it, and at the
// greeting once the Cube is back; a channel taken after a change stays
// open while the Cube stays away. The loss's warning is held
// (holdLost): while it is written, the connection's end has closed the
// channel and Lost has not, and Lost closes the next one after it.
func TestChangedAtTheGreetingTheLossAndTheReturn(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	var dials atomic.Int64
	dial := func(ctx context.Context, a string) (net.Conn, error) {
		dials.Add(1)
		return (&net.Dialer{}).DialContext(ctx, "tcp", a)
	}
	h := holdLost{once: new(sync.Once), held: make(chan struct{}), release: make(chan struct{})}
	release := sync.OnceFunc(func() { close(h.release) })
	t.Cleanup(release) // a test that fails below leaves Run in the warning otherwise
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Dialer: dial, Backoff: 10 * time.Millisecond, Logger: slog.New(h)})
	ch := c.Changed()
	go c.Run(ctx)
	testkit.Eventually(t, "Changed at the first greeting", closed(ch))
	if !c.Connected() || c.Lost() {
		t.Fatalf("at the first greeting: connected %v, lost %v", c.Connected(), c.Lost())
	}

	ch = c.Changed()
	srv.Pause()
	select {
	case <-h.held:
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("no cube connection lost warning")
	}
	// Run is in the warning: the session's end is behind it, Lost and
	// everything after it are not, and nothing else changes the state.
	if ended := closed(ch)(); !ended || c.Connected() || c.Lost() {
		t.Fatalf("while the warning is written: Changed closed %v, connected %v, lost %v", ended, c.Connected(), c.Lost())
	}
	ch = c.Changed()
	if closed(ch)() {
		t.Fatal("Changed closed again while the warning is written")
	}
	release()
	testkit.Eventually(t, "Changed at the loss", closed(ch))
	if !c.Lost() || c.Connected() {
		t.Fatalf("at the loss: lost %v, connected %v", c.Lost(), c.Connected())
	}

	// The client dials on, and every attempt fails: refused on Linux,
	// ended before the greeting elsewhere (fakecube's Pause), where the
	// session's end finds Connected false already.
	ch = c.Changed()
	tried := dials.Load()
	testkit.Never(t, "Changed while the Cube stays away", closed(ch), func() bool { return dials.Load() >= tried+3 })
	if err := srv.Resume(); err != nil {
		t.Fatal(err)
	}
	testkit.Eventually(t, "Changed at the greeting after the loss", closed(ch))
	if !c.Connected() {
		t.Fatal("not connected at the greeting's change")
	}
	changedUntil(t, c, "Lost cleared by the greeting", func() bool { return !c.Lost() })
	if !c.Connected() {
		t.Error("not connected after the greeting")
	}
}

// A deliberate Reconnect closes Changed twice: at the end of the old
// connection, Connected false, and at the new greeting, Connected true.
// Lost stays false throughout, and no loss is warned of. The fake holds
// the new greeting (SetSilent), so that the state between the two is
// seen and nothing else changes it.
func TestChangedTwiceThroughAReconnect(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Backoff: 10 * time.Millisecond, Logger: logger})
	go c.Run(ctx)
	// Ready is closed once the channel Reconnect waits on is the next
	// greeting's; since the greeting stores Connected and swaps the
	// channel under c.mu, a Reconnect at Connected's change waits for
	// the next greeting too (TestReconnectAtAGreetingWaitsForTheNext).
	testkit.Ready(t, c)

	ch := c.Changed()
	srv.SetSilent(true)
	done := make(chan error, 1)
	go func() { done <- c.Reconnect(ctx) }()
	testkit.Eventually(t, "Changed at the old connection's end", closed(ch))
	if c.Connected() || c.Lost() {
		t.Fatalf("between the connections: connected %v, lost %v", c.Connected(), c.Lost())
	}
	// The client dials again at once, and the new connection waits for
	// its greeting: nothing changes meanwhile.
	ch = c.Changed()
	testkit.Never(t, "Changed before the new greeting", closed(ch), func() bool { return srv.Connections() >= 2 })
	if c.Lost() {
		t.Fatal("lost while the client connects again")
	}
	srv.SetSilent(false)
	testkit.Eventually(t, "Changed at the new greeting", closed(ch))
	if !c.Connected() || c.Lost() {
		t.Fatalf("at the new greeting: connected %v, lost %v", c.Connected(), c.Lost())
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Reconnect: %v", err)
		}
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("Reconnect did not return after the new greeting")
	}
	// Run warns of a loss before it dials again, and so before the
	// greeting Reconnect returned at; Lost follows the warning.
	logs.HasNot(t, 0, "a loss warned of through the reconnect", connLost)
	if n := srv.Connections(); n != 2 {
		t.Errorf("%d connections, want 2", n)
	}
}

// A Reconnect started at the moment Connected turns true, as by a
// caller that saw Connected or woke at Changed, returns only at the
// greeting of the connection it brings: by then the fake has counted
// the second connection, and Connected is true from its greeting (AP
// ChangeRaces v1.0, Block 2, D2-A). The greeting's hook (atGreeting)
// starts the Reconnect and gives it every chance to take this
// greeting's channel: where c.mu is free at the greeting, as it was
// before the fix, the hook waits until the Reconnect has read the
// channel, and at the second greeting until a Reconnect that took the
// first one's has returned. Where the greeting holds c.mu, no Reconnect
// reads the channel, or returns, before the greeting has swapped it.
func TestReconnectAtAGreetingWaitsForTheNext(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Backoff: 10 * time.Millisecond})
	done := make(chan error, 1)
	second := make(chan struct{}) // closed by the second greeting's hook
	var greetings atomic.Int64
	var returned, early atomic.Bool
	// whereFree waits until cond holds, the kit's wait at most, where
	// c.mu is free at the greeting; where the greeting holds it, nothing
	// cond waits for can happen, and it goes on at once. It runs in the
	// client's reader, and takes c.mu only where it is free.
	whereFree := func(cond func() bool) {
		if c.mu.TryLock() {
			c.mu.Unlock()
			testkit.Within(testkit.Wait, cond)
		}
	}
	c.atGreeting = func() {
		switch greetings.Add(1) {
		case 1:
			go func() {
				err := c.Reconnect(ctx)
				returned.Store(true)
				done <- err
			}()
			// Reconnect marks reconnecting once it has read the channel
			// it waits on, and holds c.mu while it reads it.
			whereFree(c.reconnecting.Load)
		case 2:
			whereFree(returned.Load)
			early.Store(returned.Load())
			close(second)
		}
	}
	go c.Run(ctx)

	select {
	case <-second:
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("no second greeting")
	}
	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Reconnect: %v", err)
		}
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("Reconnect did not return after the second greeting")
	}
	if early.Load() {
		t.Error("Reconnect returned before the greeting of the connection it brought")
	}
	// Nothing changes the state after the second greeting: the fake has
	// counted the connection, and Connected is still its greeting's.
	if n, g := srv.Connections(), greetings.Load(); n != 2 || g != 2 || !c.Connected() {
		t.Errorf("after the Reconnect: %d connections, %d greetings, connected %v, want 2, 2 and true", n, g, c.Connected())
	}
}

// closeSignal is a connection that closes closed once it has been
// closed itself: a test sees through it when the client closes it.
type closeSignal struct {
	net.Conn
	once   sync.Once
	closed chan struct{}
}

// Close closes the connection, and then closed.
func (s *closeSignal) Close() error {
	err := s.Conn.Close()
	s.once.Do(func() { close(s.closed) })
	return err
}

// greetingDropped is the client's line of a greeting it read after its
// connection's end, which completes nothing.
var greetingDropped = testkit.MsgAt(slog.LevelDebug, "cube greeting after the connection's end, dropped")

// errNoMoreDials is the refusal of a test's dialer.
var errNoMoreDials = errors.New("the test's dialer: no more connections")

// lateGreeting is a client one of whose connections gets its greeting as
// its session ends (AP ChangeRaces, Blocks 3 and 4): the first one (run),
// or the one after a loss (runAfterALoss). The reader is held at that
// greeting's L (beforeApply), before the greeting completes, until the
// client closes the connection, while the session ends at its two
// unanswered polls; at the close, atClose runs in the reader, still held.
// Short polls end the session at its two unanswered ones; no hold, which
// a session ending before its greeting would not begin anyway. The reply
// timeout is that of a connection that must stay up
// (testkit.LiveReplyTimeout; AP ChangeRaces v1.2, Block 5, D8-A; AP
// SteadyTests, Block 48): the connection before the loss and the one a
// Reconnect brings must, and two answers a slow runner delays past a
// short timeout would end one.
type lateGreeting struct {
	c    *Client
	srv  *fakecube.Server
	logs *testkit.Watch[testkit.Record] // the client's log, Debug included
	evs  *testkit.Watch[Event]
	// armed is set once the next L a reader reads is the one to hold it
	// at; holding is set as a reader is held there, and stays set; held
	// is closed then.
	armed, holding atomic.Bool
	held           chan struct{}
	// last is the latest connection dialled; late is the one whose
	// greeting is held, set as the reader is held.
	last, late atomic.Pointer[closeSignal]
	laterDials atomic.Int64 // the dials asked for once the reader was held
}

// newLateGreeting makes the client; the test sets its other hooks, then
// calls run or runAfterALoss. atClose, where set, runs in the held reader
// once the client has closed the held connection. later is asked before
// each dial once the reader was held: an error refuses it, nil dials the
// fake.
func newLateGreeting(t *testing.T, atClose func(*Client), later func() error) *lateGreeting {
	t.Helper()
	srv, addr := cubewatch.Start(t)
	lg := &lateGreeting{srv: srv, held: make(chan struct{})}
	dial := func(ctx context.Context, a string) (net.Conn, error) {
		if lg.holding.Load() {
			lg.laterDials.Add(1)
			if err := later(); err != nil {
				return nil, err
			}
		}
		conn, err := (&net.Dialer{}).DialContext(ctx, "tcp", a)
		if err != nil {
			return nil, err
		}
		s := &closeSignal{Conn: conn, closed: make(chan struct{})}
		lg.last.Store(s)
		return s, nil
	}
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	c := New(Options{Addr: addr, Dialer: dial, PollInterval: testkit.QuickPollInterval, ReplyTimeout: testkit.LiveReplyTimeout(),
		Backoff: 10 * time.Millisecond, Hold: -1, Logger: logger})
	// Once armed, the first L is the greeting's to hold, on the latest
	// connection dialled, since Run dials no other before its session has
	// ended, which waits for the reader. It is held until the client
	// closes that connection, the kit's wait at most, so that a session
	// that does not end fails the test rather than hangs it.
	c.beforeApply = func(m cube.Message) {
		if m.Type != 'L' || !lg.armed.Load() || !lg.holding.CompareAndSwap(false, true) {
			return
		}
		conn := lg.last.Load()
		lg.late.Store(conn)
		close(lg.held)
		select {
		case <-conn.closed:
			if atClose != nil {
				atClose(c)
			}
		case <-time.After(testkit.Scale(testkit.Wait)):
		}
	}
	lg.c, lg.logs, lg.evs = c, logs, events(t, c)
	return lg
}

// start runs the client until the test ends.
func (lg *lateGreeting) start(t *testing.T) {
	t.Helper()
	ctx, cancel := context.WithCancel(context.Background())
	t.Cleanup(cancel)
	go lg.c.Run(ctx)
}

// awaitHeld returns once the reader is held.
func (lg *lateGreeting) awaitHeld(t *testing.T) {
	t.Helper()
	select {
	case <-lg.held:
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("the L of the greeting to hold not read within the wait")
	}
}

// run starts the client and returns once the reader is held at the first
// connection's greeting.
func (lg *lateGreeting) run(t *testing.T) {
	t.Helper()
	lg.armed.Store(true)
	lg.start(t)
	lg.awaitHeld(t)
}

// runAfterALoss starts the client, loses its first connection, once
// greeted, at the fake's Pause, and returns once the reader is held at
// the greeting of the connection after the loss: lost is that loss's time
// (LostSince), and at the events' cursor after its event.
func (lg *lateGreeting) runAfterALoss(t *testing.T) (lost time.Time, at testkit.Cursor) {
	t.Helper()
	lg.start(t)
	_, at = lg.evs.Await(t, 0, "the first greeting", kind(EventConnected))
	lg.srv.Pause()
	_, at = lg.evs.Await(t, at, "the first loss", kind(EventDisconnected))
	lost = lg.c.LostSince()
	if lost.IsZero() {
		t.Fatal("no time of the first loss")
	}
	// The first session's reader returned before Run reported its loss,
	// since the session's end waits for it: an L from now on is a later
	// connection's. While the fake is paused, no connection greets.
	lg.armed.Store(true)
	if err := lg.srv.Resume(); err != nil {
		t.Fatal(err)
	}
	lg.awaitHeld(t)
	return lost, at
}

// A session that ends while its greeting's L is being read leaves the
// client disconnected, and the greeting completes nothing (AP
// ChangeRaces v1.0, Block 3, D3-A; v1.1, Block 4, D5-A). The session's
// end takes the connection away and closes it before it waits for the
// reader, which then finds its connection gone: no Connected, no Ready,
// no connected line or event, only its Debug line. Run, told of no
// greeting, reports the loss of the first connection; Connected stays
// false while the client dials again, which the test's dialer refuses.
func TestAGreetingAsTheSessionEndsLeavesItDisconnected(t *testing.T) {
	t.Parallel()
	lg := newLateGreeting(t, nil, func() error { return errNoMoreDials })
	c := lg.c
	lg.run(t)

	lg.evs.Await(t, 0, "the loss after the session's end", kind(EventDisconnected))
	testkit.Never(t, "Connected after the session's end", c.Connected, func() bool { return lg.laterDials.Load() >= 2 })
	if !c.Lost() {
		t.Error("not lost after the session's end")
	}
	// The reader logged and sent all it did before the end, which waits
	// for it, and so before the loss.
	caughtUp(t, c, lg.evs)
	lg.evs.HasNot(t, 0, "the late greeting's event", kind(EventConnected))
	lg.logs.HasNot(t, 0, "the late greeting's line", func(r testkit.Record) bool { return cubeConnected(r) || reEstablished(r) })
	if n := lg.logs.Count(0, greetingDropped); n != 1 {
		t.Errorf("%d lines of a dropped greeting, want 1", n)
	}
	select {
	case <-c.Ready():
		t.Error("ready after a greeting of a connection gone")
	default:
	}
}

// A Send as a session ends, once the client has closed the connection,
// answers ErrNotConnected (AP ChangeRaces v1.1, Block 4, D5-A): the end
// took the connection away before it closed it. The reader is held
// meanwhile, so that the end, which waits for it, is not over; the Send
// runs in it, at the close.
func TestASendAsTheSessionEndsIsNotConnected(t *testing.T) {
	t.Parallel()
	sent := make(chan error, 1)
	lg := newLateGreeting(t, func(c *Client) {
		ctx, cancel := context.WithTimeout(context.Background(), testkit.Scale(testkit.Wait))
		defer cancel()
		_, err := c.Send(ctx, cube.CmdList)
		sent <- err
	}, func() error { return errNoMoreDials })
	lg.run(t)
	select {
	case err := <-sent:
		if !errors.Is(err, ErrNotConnected) {
			t.Errorf("Send as the session ends: %v, want ErrNotConnected", err)
		}
	case <-time.After(testkit.Scale(testkit.Wait)):
		t.Fatal("no Send at the connection's close")
	}
}

// A Reconnect as a session ends, once the client has closed the
// connection, returns only at the greeting of a later connection (AP
// ChangeRaces v1.1, Block 4, D5-A): the end took the connection away,
// so the Reconnect dials at once and waits for the next greeting, and
// the late greeting of the closed connection completes nothing. At the
// close, the held reader starts the Reconnect and goes on once it has
// taken the channel it waits on: it marks reconnecting, or wakes Run's
// dial, after it read it. Where a late greeting completes, as before the
// fix, the later dial waits until the Reconnect has returned, so that
// its return comes before any later greeting.
func TestAReconnectAsTheSessionEndsWaitsForALaterGreeting(t *testing.T) {
	t.Parallel()
	done := make(chan error, 1)
	var returned, lateDone, laterGreeted, laterAtReturn atomic.Bool
	lg := newLateGreeting(t, func(c *Client) {
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), testkit.Scale(2*testkit.Wait))
			defer cancel()
			err := c.Reconnect(ctx)
			laterAtReturn.Store(laterGreeted.Load())
			returned.Store(true)
			done <- err
		}()
		testkit.Within(testkit.Wait, func() bool { return c.reconnecting.Load() || len(c.wake) > 0 })
	}, func() error {
		if lateDone.Load() {
			testkit.Within(testkit.Wait, returned.Load)
		}
		return nil
	})
	c := lg.c
	// At each greeting that completes, c.mu held: the held connection's is
	// the late one.
	c.atGreeting = func() {
		if c.conn == net.Conn(lg.late.Load()) {
			lateDone.Store(true)
		} else {
			laterGreeted.Store(true)
		}
	}
	lg.run(t)

	select {
	case err := <-done:
		if err != nil {
			t.Fatalf("Reconnect: %v", err)
		}
	case <-time.After(testkit.Scale(2 * testkit.Wait)):
		t.Fatal("Reconnect did not return")
	}
	if !laterAtReturn.Load() {
		t.Error("Reconnect returned before the greeting of a later connection")
	}
	if lateDone.Load() {
		t.Error("the late greeting of the closed connection completed")
	}
	if n := lg.srv.Connections(); n != 2 || !c.Connected() {
		t.Errorf("after the Reconnect: %d connections, connected %v, want 2 and true", n, c.Connected())
	}
}

// write answers ErrNotConnected for a connection closed after it took
// it, as by a session's end, a Reconnect or a reboot (AP ChangeRaces
// v1.1, Block 4, D5-A): to its caller, that is no connection. The cause
// is kept beside it (v1.2, Block 5, D6-B).
func TestWriteToAClosedConnectionIsNotConnected(t *testing.T) {
	t.Parallel()
	ln := testkit.Listen(t)
	conn, err := net.DialTimeout("tcp", ln.Addr().String(), testkit.Scale(testkit.Wait))
	if err != nil {
		t.Fatal(err)
	}
	conn.Close()
	c := New(Options{})
	c.mu.Lock()
	c.conn = conn
	c.mu.Unlock()
	if err := c.write(cube.CmdList); !errors.Is(err, ErrNotConnected) || !errors.Is(err, net.ErrClosed) {
		t.Errorf("write to a closed connection: %v, want ErrNotConnected and net.ErrClosed", err)
	}
}

// failingWrite is a connection whose Write fails with cause, as a
// socket's does, in a net.OpError. write calls nothing else of it but
// SetWriteDeadline.
type failingWrite struct {
	net.Conn
	cause error
}

func (failingWrite) SetWriteDeadline(time.Time) error { return nil }

func (f failingWrite) Write([]byte) (int, error) {
	return 0, &net.OpError{Op: "write", Net: "tcp", Err: f.cause}
}

// A write that fails answers ErrNotConnected and keeps the cause, and so
// does the Send whose write it is (AP ChangeRaces v1.2, Block 5, D6-B):
// on a connection the Cube reset, on a broken pipe, and on one the kernel
// gave up on, whose ETIMEDOUT is a timeout, but not the write's own
// deadline.
func TestAFailedWriteIsNotConnected(t *testing.T) {
	t.Parallel()
	for _, errno := range []syscall.Errno{syscall.ECONNRESET, syscall.EPIPE, syscall.ETIMEDOUT} {
		c := New(Options{})
		c.mu.Lock()
		c.conn = failingWrite{cause: os.NewSyscallError("write", errno)}
		c.mu.Unlock()
		if err := c.write(cube.CmdList); !errors.Is(err, ErrNotConnected) || !errors.Is(err, errno) {
			t.Errorf("write failing with %q: %v, want ErrNotConnected and the cause", errno, err)
		}
		if _, err := c.Send(context.Background(), cube.CmdList); !errors.Is(err, ErrNotConnected) || !errors.Is(err, errno) {
			t.Errorf("Send whose write fails with %q: %v, want ErrNotConnected and the cause", errno, err)
		}
	}
}

// shortWrite is a connection whose Write fails after it took a byte.
type shortWrite struct{ failingWrite }

func (s shortWrite) Write(b []byte) (int, error) {
	_, err := s.failingWrite.Write(b)
	return 1, err
}

// A write that fails with no byte out marks its command as not written;
// one that fails part way through does not.
func TestAFailedWriteIsUnsentWithNoByteOut(t *testing.T) {
	t.Parallel()
	failing := failingWrite{cause: os.NewSyscallError("write", syscall.EPIPE)}
	for conn, unsent := range map[net.Conn]bool{failing: true, shortWrite{failing}: false} {
		c := New(Options{})
		c.mu.Lock()
		c.conn = conn
		c.mu.Unlock()
		if err := c.write(cube.CmdList); Unsent(err) != unsent || !errors.Is(err, ErrNotConnected) {
			t.Errorf("%T: %v, unsent %v, want %v", conn, err, Unsent(err), unsent)
		}
	}
}

// pastDeadline is a connection whose write deadline has passed as soon as
// it is set, whatever time it is given: its Write fails as one that ran
// into its deadline.
type pastDeadline struct{ net.Conn }

func (p pastDeadline) SetWriteDeadline(time.Time) error {
	return p.Conn.SetWriteDeadline(time.Unix(1, 0))
}

// A write that runs into its own deadline keeps its error, and is not
// ErrNotConnected: the connection is not known to be gone (AP ChangeRaces
// v1.2, Block 5, D6-B).
func TestAWriteThatMeetsItsDeadlineKeepsItsError(t *testing.T) {
	t.Parallel()
	conn, far := net.Pipe()
	defer conn.Close()
	defer far.Close()
	c := New(Options{})
	c.mu.Lock()
	c.conn = pastDeadline{conn}
	c.mu.Unlock()
	if err := c.write(cube.CmdList); !errors.Is(err, os.ErrDeadlineExceeded) || errors.Is(err, ErrNotConnected) {
		t.Errorf("write that met its deadline: %v, want os.ErrDeadlineExceeded and not ErrNotConnected", err)
	}
}

// A session after a loss that ends while its greeting's L is being read
// leaves the Cube lost from the first loss (AP ChangeRaces v1.0, Block
// 3, D3-A; v1.1, Block 4, D5-A). The first session is greeted, and lost
// at the fake's Pause; in the next, the reader is held at its greeting's
// L until the client closes the connection, as the session ends at its
// two unanswered polls (lateGreeting). The end has taken the connection
// away first, so the greeting completes nothing: Lost is not cleared,
// Run is told of no greeting and reports no new loss, and the Cube stays
// lost since the first loss, with its time, as it never came back for
// the client. Connected stays false, and both stay so while the client
// dials again, which the test's dialer refuses. A greeting completed
// there would have cleared Lost, and a loss after it would have a time
// of its own.
func TestAGreetingAsTheSessionEndsAfterALossLeavesItLost(t *testing.T) {
	t.Parallel()
	lg := newLateGreeting(t, nil, func() error { return errNoMoreDials })
	c := lg.c
	first, at := lg.runAfterALoss(t)
	// Run has handled the session's end once it dials again.
	testkit.Eventually(t, "a dial after the session's end", func() bool { return lg.laterDials.Load() >= 1 })
	if since := c.LostSince(); !c.Lost() || !since.Equal(first) || c.Connected() {
		t.Fatalf("after the session's end: lost %v since %v, connected %v; want lost since the first loss, %v, not connected",
			c.Lost(), since, c.Connected(), first)
	}
	testkit.Never(t, "the Cube back while the client dials again", func() bool { return !c.Lost() || !c.LostSince().Equal(first) || c.Connected() },
		func() bool { return lg.laterDials.Load() >= 3 })
	// The reader logged and sent all it did before the end, which waits
	// for it, and so before Run's dial: the greeting's Debug line, and no
	// event of a greeting or of a second loss.
	if n := lg.logs.Count(0, greetingDropped); n != 1 {
		t.Errorf("%d lines of a dropped greeting, want 1", n)
	}
	caughtUp(t, c, lg.evs)
	lg.evs.HasNot(t, at, "an event of the late greeting, or of a loss after it", func(e Event) bool {
		return e.Kind == EventConnected || e.Kind == EventDisconnected
	})
}

// A channel of Changed taken after a change stays open while nothing
// changes: the Cube answers its polls, and the client handles their L
// lines, as it handled the greeting's, without a change.
func TestChangedStaysOpenWhileNothingChanges(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, PollInterval: 20 * time.Millisecond})
	go c.Run(ctx)
	changedUntil(t, c, "the first greeting", c.Connected)
	ch := c.Changed()
	lines := cubewatch.Lines(srv)
	from := lines.Mark()
	// A poll is written once the one before it got its reply, which the
	// client reads only after it handled the line before in full: by the
	// fourth poll, two answers have been handled in full.
	testkit.Never(t, "Changed while the Cube answers its polls", closed(ch), func() bool {
		return lines.Count(from, cubewatch.Type('l')) >= 4
	})
	if !c.Connected() || c.Lost() {
		t.Errorf("while the Cube answers: connected %v, lost %v", c.Connected(), c.Lost())
	}
}

// One poll the Cube answers late, or not at all, followed by one it
// answers, keeps the connection.
func TestOneMissedPollKeepsTheConnection(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, PollInterval: 200 * time.Millisecond, ReplyTimeout: testkit.LiveReplyTimeout(), Backoff: 10 * time.Millisecond, Logger: logger})
	evs := events(t, c)
	go c.Run(ctx)
	evs.Await(t, 0, "first greeting", kind(EventConnected))

	lines := cubewatch.Lines(srv)
	held := lines.Mark()
	srv.SetSilent(true)
	lines.Await(t, held, "a poll held", cubewatch.Type('l'))
	logs.Await(t, 0, "the poll missed", pollFailed)
	srv.SetSilent(false)
	more := lines.Mark()
	lines.AwaitN(t, more, "two polls more", 2, cubewatch.Type('l'))
	caughtUp(t, c, evs)
	if n := evs.Count(0, kind(EventDisconnected)); c.Lost() || n != 0 || srv.Connections() != 1 {
		t.Errorf("lost %v, %d disconnected events, %d connections", c.Lost(), n, srv.Connections())
	}
}

// Polls the Cube leaves unanswered while pairing runs count nothing,
// since whether the Cube answers l: then is unconfirmed; once pairing
// ends they do.
func TestSilentCubeWhilePairingIsKept(t *testing.T) {
	t.Parallel()
	srv, addr := cubewatch.Start(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, PollInterval: testkit.QuickPollInterval, ReplyTimeout: 30 * time.Millisecond, Backoff: 10 * time.Millisecond, Logger: logger})
	evs := events(t, c)
	go c.Run(ctx)
	evs.Await(t, 0, "first greeting", kind(EventConnected))

	if err := c.StartInclusion(time.Minute); err != nil {
		t.Fatal(err)
	}
	srv.SetSilent(true)
	logs.AwaitN(t, 0, "three missed polls", 3, pollFailed)
	caughtUp(t, c, evs)
	if n := evs.Count(0, kind(EventDisconnected)); c.Lost() || n != 0 {
		t.Fatalf("while pairing runs: lost %v, %d disconnected events", c.Lost(), n)
	}
	c.EndInclusion()
	testkit.Eventually(t, "the loss once pairing ended", c.Lost)
}

// A Cube never reached since the start is reported once, at the first
// failed attempt, and the first greeting says it is back.
func TestAnUnreachableCubeIsReportedOnce(t *testing.T) {
	t.Parallel()
	srv, addr := goneFake(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Backoff: 10 * time.Millisecond, Logger: logger})
	evs := events(t, c)
	go c.Run(ctx)
	logs.AwaitN(t, 0, "four failed retries", 4, attemptFailed)
	if lost := logs.Since(0, connLost); len(lost) != 1 || lost[0].Attrs["retry_in"] == "" {
		t.Errorf("cube connection lost lines: %q", lost)
	}

	if err := srv.Resume(); err != nil {
		t.Fatal(err)
	}
	evs.Await(t, 0, "greeting", kind(EventConnected))
	// The client logs the return before the event (AP LostOrder).
	if n := evs.Count(0, kind(EventDisconnected)); n != 1 {
		t.Errorf("%d disconnected events, want 1", n)
	}
	if n := logs.Count(0, connLost); n != 1 {
		t.Errorf("%d cube connection lost lines, want 1", n)
	}
	if n := logs.Count(0, reEstablished); n != 1 {
		t.Errorf("%d re-established lines, want 1", n)
	}
	if n := logs.Count(0, cubeConnected); n != 0 {
		t.Errorf("%d cube connected lines after a loss", n)
	}
}

// A Cube that stays unreachable is warned of again every RemindEvery,
// with how long it has been down, and without another event.
func TestAReminderWhileTheCubeStaysDown(t *testing.T) {
	t.Parallel()
	_, addr := goneFake(t)
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Backoff: 10 * time.Millisecond, RemindEvery: 100 * time.Millisecond, Logger: logger})
	evs := events(t, c)
	go c.Run(ctx)
	logs.AwaitN(t, 0, "two reminders", 2, stillDown)
	for _, r := range logs.Since(0, stillDown) {
		if r.Attrs["down_for"] == "" {
			t.Errorf("reminder without down_for: %s", r)
		}
	}
	if n := logs.Count(0, connLost); n != 1 {
		t.Errorf("%d cube connection lost lines, want 1", n)
	}
	evs.Await(t, 0, "disconnected event", kind(EventDisconnected))
	if n := evs.Count(0, kind(EventDisconnected)); n != 1 {
		t.Errorf("%d disconnected events, want 1", n)
	}
}

// A deliberate Reconnect whose dial then fails is a loss like any
// other: reported once, and its end once.
func TestAFailedReconnectIsALoss(t *testing.T) {
	t.Parallel()
	_, addr := cubewatch.Start(t)
	var refuse atomic.Bool
	dial := func(ctx context.Context, a string) (net.Conn, error) {
		if refuse.Load() {
			return nil, errors.New("refused by the test")
		}
		return (&net.Dialer{}).DialContext(ctx, "tcp", a)
	}
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	c := New(Options{Addr: addr, Dialer: dial, Backoff: 10 * time.Millisecond, Logger: logger})
	evs := events(t, c)
	go c.Run(ctx)
	_, at := evs.Await(t, 0, "first greeting", kind(EventConnected))

	refuse.Store(true)
	// Built by hand, not through Scale: the Reconnect with every dial refused
	// runs until this context ends, a window the product waits out; a slow
	// runner fits fewer dials into it, and the AwaitN below waits for the
	// two failed retries anyway.
	rctx, stop := context.WithTimeout(ctx, 200*time.Millisecond)
	defer stop()
	if err := c.Reconnect(rctx); err == nil {
		t.Fatal("Reconnect succeeded with every dial refused")
	}
	logs.AwaitN(t, 0, "two failed retries", 2, attemptFailed)
	refuse.Store(false)
	evs.Await(t, at, "greeting after the reconnect", kind(EventConnected))
	if n := logs.Count(0, testkit.MsgAt(slog.LevelInfo, "cube reconnecting")); n != 1 {
		t.Errorf("%d cube reconnecting lines, want 1", n)
	}
	if n := logs.Count(0, connLost); n != 1 {
		t.Errorf("%d cube connection lost lines, want 1", n)
	}
	if n := evs.Count(0, kind(EventDisconnected)); n != 1 {
		t.Errorf("%d disconnected events, want 1", n)
	}
	if n := logs.Count(0, reEstablished); n != 1 {
		t.Errorf("%d re-established lines, want 1", n)
	}
}

// Send's error for a command the Cube did not answer in time is
// ErrReplyTimeout to errors.Is, wrapped too, its own text naming the
// reply and the command; no other error is.
func TestReplyTimeoutIsErrReplyTimeout(t *testing.T) {
	t.Parallel()
	err := error(&replyTimeout{want: 'L', cmd: 'l', after: 2 * time.Second})
	if !errors.Is(err, ErrReplyTimeout) || !errors.Is(fmt.Errorf("wakeup: %w", err), ErrReplyTimeout) {
		t.Errorf("%v is not ErrReplyTimeout", err)
	}
	if err.Error() != "cubelan: no L reply to l command within 2s" {
		t.Errorf("text %q", err.Error())
	}
	if errors.Is(ErrBusy, ErrReplyTimeout) || errors.Is(err, ErrBusy) {
		t.Error("ErrBusy and a reply timeout taken for each other")
	}
}

// DialNow asks Run to end its wait before the next dial, and does not ask
// for a Cube that is connected or whose connection is held. It can still
// leave a wake behind: one sent while a dial that succeeds is under way
// stays for the wait after the next loss.
func TestDialNow(t *testing.T) {
	t.Parallel()
	for _, c := range []struct {
		name         string
		online, held bool
		woken        int
	}{{"not connected", false, false, 1}, {"connected", true, false, 0}, {"held", false, true, 0}} {
		cl := New(Options{})
		cl.online.Store(c.online)
		cl.held.Store(c.held)
		cl.DialNow()
		if got := len(cl.wake); got != c.woken {
			t.Errorf("%s: %d wakes, want %d", c.name, got, c.woken)
		}
	}
}

// A wait that a wake ended does not double the backoff: searches asked for
// one after another leave the next automatic dial where it was.
func TestAWakeDoesNotDoubleTheBackoff(t *testing.T) {
	t.Parallel()
	logger, logs := testkit.LogWatch(slog.LevelDebug)
	// Past the test's end unscaled, under the minute where doubling stops.
	const backoff = 50 * time.Second
	c := New(Options{Addr: "192.0.2.1", Backoff: backoff, Logger: logger,
		Dialer: func(context.Context, string) (net.Conn, error) { return nil, errors.New("refused") }})
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	go func() { defer close(done); c.Run(ctx) }()
	t.Cleanup(func() { cancel(); <-done })
	_, from := logs.Await(t, 0, "the loss", testkit.Contains("cube connection lost"))
	var rec testkit.Record
	for range 3 {
		c.DialNow()
		rec, from = logs.Await(t, from, "the attempt after the wake", testkit.Contains("cube connection attempt failed"))
	}
	if got := rec.Attrs["retry_in"]; got != backoff.String() {
		t.Errorf("after three wakes the next dial is in %s, want %s", got, backoff)
	}
}
