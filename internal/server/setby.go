// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Who or what changed a setpoint (AP SetpointHistory v1.2, Block 3): the
// source of a device's state event whose mode, setpoint or holiday end
// changed, decided by the pump when it sees the change, and stored with
// the row (set_by). The sources are those of a request: a user's, a LAN
// proxy client's and the server's own (asked.go). A change that no
// record explains has none; what nobody sent is Block 4's.

import (
	"context"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/view"
)

// setpointSource is who asked for the setpoint change that the state
// event ev of e shows; false where ev shows none, or nothing explains it.
func (s *Server) setpointSource(rt *runtime, e cubelan.Event, ev *event) (askedBy, bool) {
	dv, ok := ev.State.(view.Device)
	if !ok || e.Kind != cubelan.EventState || dv.State == nil {
		return askedBy{}, false
	}
	if c := rt.client.Snapshot().Config(e.Device); c == nil || !c.Type.IsThermostat() {
		return askedBy{}, false
	}
	// The values that changed and are there now: an end that left with the
	// holiday's mode asks nothing.
	var changed []string
	for _, f := range askedFields {
		if c, ok := ev.Changes[f]; ok && c.To != nil {
			changed = append(changed, f)
		}
	}
	if len(changed) == 0 {
		return askedBy{}, false
	}
	st := askedState{mode: dv.State.Mode, setpoint: dv.State.Setpoint, until: dv.State.Until}
	// Block 4's comparison with the last known value has to run before
	// claim: a state that comes back unchanged (from none) is otherwise
	// claimed by a request for its value. From none alone does not tell
	// it: a request to a device without a current state shows so too.
	// Block 4's rules for what nobody sent follow where claim has none.
	return rt.asked.claim(e.Device, changed, st)
}

// setBy puts a setpoint change's source on its event: the users as By,
// EffectiveUser and RealUser, a proxy client's address and how it was
// asked in the summary.
func (s *Server) setBy(ctx context.Context, source askedBy, ev *event) {
	ev.SetBy = source.by
	ev.userID, ev.realUserID = source.userID, source.realUserID
	for key, v := range map[string]string{"remote": source.remote, "via": source.via} {
		if v == "" {
			continue
		}
		if ev.Summary == nil {
			ev.Summary = map[string]any{}
		}
		ev.Summary[key] = v
	}
	s.nameUser(ctx, ev)
}
