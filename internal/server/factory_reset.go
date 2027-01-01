// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// A Cube's factory reset from the server (AP ProxyLimits, Block 3; D9,
// D13-A): a: is sent through the queue, and the reset is reported as
// accepted only where the Cube answers A:. It needs no window, which is
// the proxy's clients' (reset_window.go).

import (
	"errors"
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// factoryResetTimeout bounds a factory reset's request.
const factoryResetTimeout = 30 * time.Second

// actionResetNotConfirmed is the action of the change line of a factory
// reset that was sent and not answered with A:.
const actionResetNotConfirmed = "cube.factory_reset.unanswered"

// notSameCube is the refusal where sameCube said no: found is "" where no
// Cube is connected, else the other Cube's serial.
func (rt *runtime) notSameCube(found string) error {
	if found == "" {
		return refuse(http.StatusServiceUnavailable, codeCubeNotConnected)
	}
	return refuse(http.StatusConflict, codeCubeResetWrongCube, found, rt.cubeSerial())
}

// factoryReset handles POST …/factory-reset.
func (s *Server) factoryReset(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	if !rt.client.Connected() {
		return refuse(http.StatusServiceUnavailable, codeCubeNotConnected)
	}
	if found, ok := rt.sameCube(); !ok {
		return rt.notSameCube(found)
	}
	if !rt.reset.claim() {
		return refuse(http.StatusConflict, codeCubeResetRunning)
	}
	accepted := false
	defer func() { rt.reset.answered(accepted) }()
	ctx, cancel := writeContext(r, factoryResetTimeout)
	defer cancel()
	release, err := s.holdForReset(ctx, rt)
	if err != nil {
		return err
	}
	// Asked again at its turn: the address may be another Cube's by then.
	found := ""
	res := rt.sendWrite(ctx, engine.Command{Priority: engine.PriorityHigh, Lines: []cube.Message{{Type: 'a'}},
		Wanted: func() bool {
			sn, ok := rt.sameCube()
			if found = sn; ok {
				rt.reset.sendOwn()
			}
			return ok
		}})
	sent, ok := resetOutcome(res)
	accepted = ok
	if !sent {
		release()
		if errors.Is(res.Err, engine.ErrUnwanted) {
			return rt.notSameCube(found)
		}
		return refuse(http.StatusBadGateway, codeCubeResetNotSent, res.Err)
	}
	if accepted {
		s.endCubeContents(rt)
	}
	rt.afterReset(release)
	if !accepted {
		var by, real int64
		if p := principalOf(r); p.named() {
			by, real = p.user.ID, p.realUserID()
		}
		s.emitBy(rt, event{Kind: "change", Source: "config", Time: time.Now(), userID: by, realUserID: real,
			Summary: map[string]any{"action": actionResetNotConfirmed, "target": "cube:" + rt.cubeSerial()}})
		reason := "no A: from the Cube"
		if res.Err != nil {
			reason = res.Err.Error()
		}
		return refuse(http.StatusBadGateway, codeCubeResetNotConfirmed, reason)
	}
	writeJSON(w, http.StatusOK, map[string]any{"accepted": true})
	return nil
}
