// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The wakeups on demand of a Cube's rooms and devices (AP ClockWakeup
// v1.1, Block 2; docs/api-v1.md, "Wakeups"), under the capability repair
// (D1-A): a wakeup serves a diagnosis and costs radio time. Each is one
// z: line through the Cube's queue, held by its duty-cycle and
// memory-slot holds as every radio command is. A wakeup keeps the
// devices it reaches listening for about a minute, whatever its value
// (docs/cube-protocol.md), so that what follows reaches them at once;
// one line of a fixed cost, it has no preview and no plan, as the
// repairs have. Its answer is what the Cube says of the line, A:, and
// the budget the Cube last reported: an A: carries none, and a wakeup
// says nothing of who heard it.

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
)

// wakeupDuration is the value of a wakeup on demand: always 1e, the
// queue's and the original software's (D3-A), since the value does not
// set how long the devices listen.
const wakeupDuration = 0x1e

// wakeupTimeout bounds a wakeup's request, its wait in the queue's holds
// included, as a single command's write is bounded; a wakeup still
// waiting then is taken out of the queue (cubeio.Writer.Do), since a
// late one helps nobody.
const wakeupTimeout = 2 * time.Minute

// wakeRoom wakes the devices whose C line names a room of the Cube's
// list: z:1e,G,<room>.
func (s *Server) wakeRoom(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	room, _, err := s.visibleRoom(rt, r)
	if err != nil {
		return err
	}
	line := cube.CmdWakeup(wakeupDuration, cube.WakeupRoom, fmt.Sprintf("%02x", room.ID))
	return s.wake(w, r, rt, engine.Command{Key: fmt.Sprintf("wakeup:room:%d", room.ID), RoomID: room.ID, Lines: []cube.Message{line}})
}

// wakeDevice wakes one device of the Cube, whatever room its C line
// names, none included: z:1e,D,<rf>. A virtual wall thermostat is no
// device of the Cube (wake its room), nor is the Cube itself.
func (s *Server) wakeDevice(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	name := r.PathValue("rf")
	if room, ok := virtualOf(rt, name); ok {
		return fail(http.StatusBadRequest, "the virtual wall thermostat of room %d is no device of the Cube: wake its room", room.ID)
	} else if roomAlias.MatchString(name) {
		return noAliasRoom(name)
	}
	rf, c, err := s.visibleDevice(rt, r)
	if err != nil {
		return err
	}
	if c.Type == cube.DeviceCube {
		return fail(http.StatusBadRequest, "device %s is the Cube itself", rf)
	}
	line := cube.CmdWakeup(wakeupDuration, cube.WakeupDevice, rf.String())
	return s.wake(w, r, rt, engine.Command{Key: "wakeup:device:" + rf.String(), Target: rf, Lines: []cube.Message{line}})
}

// wake sends a wakeup's command through the queue, as a step of the
// request's command, and answers whether the Cube accepted its line,
// with the line and the budget.
func (s *Server) wake(w http.ResponseWriter, r *http.Request, rt *runtime, cmd engine.Command) error {
	cmd.Priority = engine.PriorityHigh
	ctx, cancel := context.WithTimeout(r.Context(), wakeupTimeout)
	defer cancel()
	res := rt.writerOf(ctx).Do(ctx, cmd)
	if err := s.commandError(rt, res, 0); err != nil {
		return err
	}
	accepted := len(res.Replies) == 1 && res.Replies[0].Type == 'A'
	writeJSON(w, http.StatusOK, map[string]any{"ok": true, "accepted": accepted, "line": cmd.Lines[0].String(), "budget": res.Budget})
	return nil
}
