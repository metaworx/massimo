// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/notify"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/view"
)

// The event stream's ids and its replay (docs/api-v1.md, "GET …/events").
//
// Every event a Cube's runtime publishes gets the next number of the
// runtime's sequence, and the stream writes it as the event's id,
// "<epoch>-<seq>": the epoch names the runtime's start, so an id from
// before a restart is told apart. The runtime keeps its last replaySize
// events in a ring; a client that reconnects with the last id it read
// gets the events after it that it may see, and one whose id the ring no
// longer holds gets a "resync" event and the current state, as at a
// first connection. A subscriber that cannot keep up is ended instead
// of losing events silently, and its reconnection resumes.

// replaySize is how many of a Cube's events the ring keeps for a
// reconnecting stream: about a quarter of an hour of a busy house.
const replaySize = 1024

// subscriber is an event stream's subscription: whose it is, for a
// user's notifications, and gone, closed when the stream fell behind and
// must end.
type subscriber struct {
	user int64
	// kind is the stream's view of the devices (?devices=).
	kind view.Kind
	// audit says the subscriber may see the events only a user with
	// audit sees (sign-ins, lockouts). audit, holds and withheld are
	// taken when the stream opens and again at each keep-alive, from the
	// principal it is let in as then, under the runtime's subsMu.
	audit bool
	// bound marks a stream through an integration: it gets a notification
	// only where its chain holds every capability the notification needs
	// (event.needs), notifications and a kind's own; holds are those of
	// them its chain holds (heldNeeds). Any other stream gets what its user
	// holds, which each delivery asks (notifiable), less what withheld
	// takes.
	bound bool
	holds map[string]bool
	// withheld are the capabilities a limited session lacks for want of its
	// second factor (principal.withheld): it gets no notification that
	// needs one of them.
	withheld map[string]bool
	// told are the kinds of notification the ring replays to a stream
	// not through an integration that resumes (since), asked of
	// notifiable as it opens, as each delivery asks: "" for every kind
	// outside notifyNeeds, and each kind of notifyNeeds. A user who lost
	// notifications is replayed none of those published before (AP
	// IntegrationLeftovers, D9-A).
	told map[string]bool
	gone chan struct{}
	// goneOnce, where the subscribers of a merged stream share one gone,
	// makes the close happen once whichever Cube's subscriber falls behind
	// first; nil for a subscriber of its own.
	goneOnce *sync.Once
	// part names the Cube of a merged stream's subscriber, which each event
	// it gets is stamped with (stamp); "" for a Cube's own stream.
	part string
	// rooms and uids are those of a subscriber of an apartment's
	// stream, for one Cube of it (apartment_events.go): rooms the numbers
	// of the held rooms, which sees keeps events of and no others (nil for
	// a Cube's own stream, which sees all), uids the rooms' uuids, which
	// give the numbers anew where the Cube renumbers (refreshRooms). Both
	// are under the runtime's subsMu.
	rooms map[uint8]bool
	uids  []string
	// notices says that the apartment's stream of a scoped caller carries
	// the caller's own notifications of the held rooms (AP Apartments v1.5,
	// Block 11, item 5); until is the scope's until, at and after which
	// sees drops an event (item 2). Both are set before the subscription
	// and not changed.
	notices bool
	// first marks the stream's first Cube's subscriber, which alone carries
	// the notification of the user's own account (second_factor), a copy of
	// which every runtime publishes
	first bool
	until time.Time
}

// refreshRooms gives the subscriber of an apartment's stream the numbers
// its rooms have now, by their uids; the room numbers of a Cube are read
// from info. subsMu must be held.
func (sub *subscriber) refreshRooms(info map[uint8]view.RoomInfo) {
	if sub.rooms == nil {
		return
	}
	rooms := make(map[uint8]bool, len(sub.uids))
	for n, ri := range info {
		if slices.Contains(sub.uids, ri.UID) {
			rooms[n] = true
		}
	}
	sub.rooms = rooms
}

// aptKinds are the kinds of event an apartment's stream carries, those of
// a room and its devices; a kind not in the list is dropped, so that one
// added later does not leak a Cube's own facts (AP Apartments v1.4,
// Block 7b). mismatch, device_returned and device_replaces are left out:
// they name a second room, or a predecessor, which belong to the Cube's
// own view.
var aptKinds = map[string]bool{
	"state": true, "change": true, "config": true, "battery": true, "unconfirmed": true,
	"disagree": true, "drift": true, "clock": true, "wall_reset": true,
	"error_reset": true, "error_watch": true, "command": true,
	"device_revived": true, "device_forgotten": true,
	// a settings run's, without a summary for a scoped reader: they say
	// that something changed, and the page reads the run
	"config_run": true, "config_run_room": true,
}

// holdsRoom reports whether an apartment's stream shows the event: no
// line that counts further ones to a scoped caller (summary.more, as the
// windows of its log, store.LogWindow); of a
// kind of a room and its devices, resolved to one of the held rooms
// (markRoom). A Cube's own stream shows every event. The Cube's own
// events and the server's are none of them. A Cube offline or back (scopedCubeKinds) goes
// to its Cube's subscriber where it holds a room (AP Apartments v1.5, Block 11,
// D63-B). A notification is routed only
// to a scoped caller's stream (notices): one with a Cube to that Cube's
// subscriber where it resolves to a held room (markRoom), one with none to the
// stream's first Cube's subscriber alone (the user's own account's; where
// that Cube's runtime goes, the keep-alive ends the stream within 30 s and
// push still carries it); the Cube's own stream carries them for the others
// (AP Apartments v1.5, Block 11, item 5).
func (sub *subscriber) holdsRoom(ev event) bool {
	if sub.rooms == nil {
		return true
	}
	if n := ev.Notification; n != nil {
		// routing only: what a scoped user is told is decided by scopeTold,
		// before the event is published (deliverNotification)
		if n.Cube == "" {
			return sub.notices && sub.first && ev.Kind == "notification"
		}
		if scopedCubeKinds[n.Kind] {
			// a Cube-level notification, once per Cube: to that Cube's
			// subscriber where the apartment holds a room of the scope on it
			// by the store (uids, from aptMembers), not by the rooms the Cube
			// has sent since the server started (AP Apartments v1.5, Block
			// 11, D63-B)
			return sub.notices && ev.Kind == "notification" && ev.ofCube && len(sub.uids) > 0
		}
		return sub.notices && ev.Kind == "notification" && ev.inRoom != 0 && sub.rooms[ev.inRoom]
	}
	if sub.notices && ev.Summary["more"] != nil {
		return false
	}
	if ev.Kind == "config_run" {
		// of no one room: shown where the run has one of the held rooms
		return !ev.server && slices.ContainsFunc(ev.runRooms, func(n uint8) bool { return sub.rooms[n] })
	}
	return aptKinds[ev.Kind] && !ev.server && ev.inRoom != 0 && sub.rooms[ev.inRoom]
}

// sees reports whether the subscriber gets an event published for user
// (0 for every subscriber). A scoped caller's stream gets none from the
// scope's until on (AP Apartments v1.5, Block 11, item 2), so that nothing
// is sent in the gap before the stream's timer ends it; the replay asks the
// same.
func (sub *subscriber) sees(ev event, user int64) bool {
	if !sub.until.IsZero() && !ev.Time.Before(sub.until) {
		return false
	}
	return (user == 0 || sub.user == user) && (!ev.audit || sub.audit) && (!sub.bound || sub.holdsAll(ev.needs)) && !sub.lacks(ev.needs) && sub.shows(ev) && sub.holdsRoom(ev)
}

// replays reports whether the ring's event ev goes to sub as it resumes,
// beside sees: a notification to a stream not through an integration
// only where its user is told that kind (told); any other event as sees
// has it.
func (sub *subscriber) replays(ev event) bool {
	if ev.Notification == nil || sub.bound {
		return true
	}
	kind := ev.Notification.Kind
	if _, ok := notifyNeeds[kind]; !ok {
		kind = ""
	}
	return sub.told[kind]
}

// lacks reports whether one of needs is withheld from the stream's
// session for want of its second factor.
func (sub *subscriber) lacks(needs []string) bool {
	return slices.ContainsFunc(needs, func(c string) bool { return sub.withheld[c] })
}

// holdsAll reports whether a bound stream's chain holds every capability
// of needs (holds).
func (sub *subscriber) holdsAll(needs []string) bool {
	for _, c := range needs {
		if !sub.holds[c] {
			return false
		}
	}
	return true
}

// shows reports whether the stream's view shows the device an event is
// of: a virtual wall thermostat's or a real wall thermostat's.
func (sub *subscriber) shows(ev event) bool {
	kind := sub.kind
	if kind == "" {
		kind = view.KindDefault
	}
	switch {
	case ev.virtual:
		return view.Shown(kind, ev.wallRoom)
	case ev.realWall:
		return kind != view.KindVirtual
	}
	return true
}

// published is an event in the replay ring, with the user it is for (0
// for every subscriber).
type published struct {
	user int64
	ev   event
}

// newEpoch names a runtime's start for its stream ids.
func newEpoch() string {
	return strconv.FormatInt(time.Now().UnixNano(), 36)
}

// streamID is the id the stream writes for an event of the runtime.
func (rt *runtime) streamID(seq uint64) string {
	return rt.epoch + "-" + strconv.FormatUint(seq, 10)
}

// publish numbers an event, keeps it for replay and hands it to the
// Cube's stream subscribers: to every one for user 0, else to that
// user's alone.
func (rt *runtime) publish(ev event, user int64) {
	rt.markRealWall(&ev)
	rt.subsMu.Lock()
	defer rt.subsMu.Unlock()
	rt.publishLocked(ev, user)
}

// markRealWall marks an event of a real wall thermostat that the pump's
// device events did not mark, such as a mismatch of its configuration,
// so that the view virtual leaves it out as it does the device's state.
func (rt *runtime) markRealWall(ev *event) {
	if ev.virtual || ev.realWall || ev.Device == "" {
		return
	}
	if rf, err := cube.ParseRFAddress(ev.Device); err == nil {
		ev.realWall = realWall(rt.client.Snapshot(), rf)
	}
}

// markRoom sets the room an event resolves to, for the apartment's stream
// (holdsRoom): its own room where the event has one, else a virtual wall
// thermostat's (its state's room, else its serial's), else the room the
// Cube's configuration puts the device in. 0 for none.
func (rt *runtime) markRoom(ev *event) {
	switch {
	case ev.Notification != nil:
		// a notification is of the room its Cube's number names, on that
		// Cube's runtime alone: every runtime carries a copy (streamNotification)
		ev.inRoom = rt.notificationRoom(*ev.Notification)
		ev.ofCube = scopedCubeKinds[ev.Notification.Kind] && strings.EqualFold(ev.Notification.Cube, rt.cubeSerial())
	case ev.room != 0:
		ev.inRoom = ev.room
		// A device's step is of the room the device is in, as its log line
		// is (eventRoom): a move's "move-in" names the room it goes to,
		// whose guests are not told of it before it is there.
		if ev.Source == "queue" && ev.Device != "" {
			if n := rt.deviceRoom(ev.Device); n != 0 {
				ev.inRoom = n
			}
		}
	case ev.virtual:
		switch st := ev.State.(type) {
		case view.Device:
			ev.inRoom = st.RoomID
		case *view.Device:
			if st != nil {
				ev.inRoom = st.RoomID
			}
		}
		if ev.inRoom == 0 {
			var n uint8
			if _, err := fmt.Sscanf(ev.Serial, "VWT%07d", &n); err == nil && view.VirtualSerial(n) == ev.Serial {
				ev.inRoom = n
			}
		}
	case ev.Device != "":
		if rf, err := cube.ParseRFAddress(ev.Device); err == nil {
			if c := rt.client.Snapshot().Config(rf); c != nil {
				if c.RoomID != cube.HiddenRoom {
					ev.inRoom = c.RoomID
				}
			} else if st, ok := ev.State.(view.Device); ok && st.RoomID != cube.HiddenRoom {
				// a device the snapshot has dropped (device_forgotten): the
				// room its state, which the pump took from the snapshot
				// before the drop, says
				ev.inRoom = st.RoomID
			}
		}
	}
}

// notificationRoom is the room of this Cube that the notification is of,
// 0 for none: a notification of another Cube, of no room or of a hidden one.
// Its room's number, else its device's room in the Cube's configuration.
func (rt *runtime) notificationRoom(n notify.Notification) uint8 {
	if !strings.EqualFold(n.Cube, rt.cubeSerial()) {
		return 0
	}
	room := n.Room
	if room == 0 && n.Device != "" {
		if rf, err := cube.ParseRFAddress(n.Device); err == nil {
			if c := rt.client.Snapshot().Config(rf); c != nil {
				room = int(c.RoomID)
			}
		}
	}
	if room <= 0 || room > 255 || uint8(room) == cube.HiddenRoom {
		return 0
	}
	return uint8(room)
}

// publishLocked is publish with subsMu held. A subscriber whose channel
// is full is dropped and told to end, so that it reconnects and resumes
// rather than going on with a gap it cannot see.
func (rt *runtime) publishLocked(ev event, user int64) {
	rt.markRoom(&ev)
	if ev.Kind == "metadata" || ev.Kind == "connected" {
		// a room the Cube deleted drops out of an apartment's stream's set at
		// once, by its uid (the pump synced the rooms before the event; a
		// renumbered room is a new room, which the apartment lost)
		var info map[uint8]view.RoomInfo
		for _, sub := range rt.subs {
			if sub.rooms != nil {
				if info == nil {
					info = rt.roomInfo()
				}
				sub.refreshRooms(info)
			}
		}
	}
	rt.seq++
	ev.seq = rt.seq
	rt.replay = append(rt.replay, published{user: user, ev: ev})
	if len(rt.replay) > replaySize {
		rt.replay = rt.replay[len(rt.replay)-replaySize:]
	}
	for ch, sub := range rt.subs {
		if !sub.sees(ev, user) {
			continue
		}
		select {
		case ch <- sub.stamp(ev):
		default:
			delete(rt.subs, ch)
			sub.end()
		}
	}
}

// since returns the events after the stream id last that sub may see,
// oldest first, and whether the ring still holds all of them: false for
// an id of another epoch, one not issued yet, a malformed one, or one
// whose successors the ring has dropped. subsMu must be held.
func (rt *runtime) since(last string, sub *subscriber) ([]event, bool) {
	epoch, num, ok := strings.Cut(last, "-")
	if !ok || epoch != rt.epoch {
		return nil, false
	}
	seq, err := strconv.ParseUint(num, 10, 64)
	if err != nil || seq > rt.seq {
		return nil, false
	}
	oldest := rt.seq - uint64(len(rt.replay)) + 1 // the ring's first event
	if seq+1 < oldest {
		return nil, false
	}
	var out []event
	for _, p := range rt.replay {
		if p.ev.seq <= seq || !sub.sees(p.ev, p.user) || !sub.replays(p.ev) {
			continue
		}
		out = append(out, sub.stamp(p.ev))
	}
	return out, true
}
