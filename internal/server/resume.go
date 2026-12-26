// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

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
}

// sees reports whether the subscriber gets an event published for user
// (0 for every subscriber).
func (sub *subscriber) sees(ev event, user int64) bool {
	return (user == 0 || sub.user == user) && (!ev.audit || sub.audit) && (!sub.bound || sub.holdsAll(ev.needs)) && !sub.lacks(ev.needs) && sub.shows(ev)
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

// publishLocked is publish with subsMu held. A subscriber whose channel
// is full is dropped and told to end, so that it reconnects and resumes
// rather than going on with a gap it cannot see.
func (rt *runtime) publishLocked(ev event, user int64) {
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
		out = append(out, p.ev)
	}
	return out, true
}
