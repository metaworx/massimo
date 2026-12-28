// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

// Package cubeio holds the writes to a Cube that take more than one
// step: a metadata write that is mirrored into the snapshot because the
// Cube does not echo it, a configuration write followed by a re-read of
// the device's C line, a move of a device to another room, and the
// merge that keeps hidden devices in a client's metadata write. The API,
// the LAN proxy and the restore planner use them, so the snapshot stays
// in step with the Cube the same way whichever of them wrote.
package cubeio

import (
	"context"
	"fmt"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/view"
)

// Writer sends commands to one Cube through its queue and keeps the
// client's snapshot in step with what was written.
type Writer struct {
	Client *cubelan.Client
	Queue  *engine.Queue
	// ID names the request the writes belong to (engine.Command.ID);
	// a command that has none takes it.
	ID string
	// Asked says who asks for the writes (engine.Command.Asked); a
	// command that says none takes it.
	Asked any
	// Stopped, when set, is the context of what the writes are passed on
	// for, such as a proxy listener's. Once it has ended, a command that
	// already runs is waited for and its result returned, not the
	// context's error.
	Stopped context.Context
}

// MetadataCommand builds the command that writes md (rooms, names and
// room membership) to the Cube, at high priority and coalesced with any
// other waiting metadata write.
func MetadataCommand(md *cube.Metadata) (engine.Command, error) {
	lines, err := cube.WriteMetadataCommands(md)
	if err != nil {
		return engine.Command{}, fmt.Errorf("metadata: %w", err)
	}
	return engine.Command{Key: "metadata", Priority: engine.PriorityHigh, Lines: lines}, nil
}

// Do runs cmd through the queue. When it succeeded, a metadata write (m:
// lines) is mirrored into the snapshot, and the configuration of each
// device in reread is read back from the Cube. A command still waiting
// when ctx ends is taken out of the queue; one that runs by then is
// left to finish, and a metadata write of it is mirrored once it did;
// with Stopped ended, Do waits for it instead.
func (w Writer) Do(ctx context.Context, cmd engine.Command, reread ...cube.RFAddress) engine.Result {
	res, _ := w.run(ctx, cmd)
	if res.Err != nil {
		return res
	}
	if isMetadataWrite(cmd.Lines) {
		w.Client.ApplyMetadataWrite(cmd.Lines)
	}
	for _, rf := range reread {
		w.Reread(ctx, rf)
	}
	return res
}

// run enqueues cmd and waits for it. When ctx ends first, the command
// is withdrawn while it still waits (withdrawn reports that it was); one
// that runs already is left to finish, its metadata write mirrored then,
// or is waited for where Stopped has ended.
func (w Writer) run(ctx context.Context, cmd engine.Command) (res engine.Result, withdrawn bool) {
	if cmd.ID == "" {
		cmd.ID = w.ID
	}
	if cmd.Asked == nil {
		cmd.Asked = w.Asked
	}
	t := w.Queue.Enqueue(cmd)
	// Not Ticket.Wait, whose context error does not say whether the
	// ticket's result was taken.
	select {
	case res = <-t.Done():
		return res, false
	case <-ctx.Done():
		res = engine.Result{Err: ctx.Err()}
	}
	if w.Queue.Withdraw(t, res.Err) {
		return res, true
	}
	if w.Stopped != nil && w.Stopped.Err() != nil {
		return <-t.Done(), false
	}
	if isMetadataWrite(cmd.Lines) {
		go func() {
			if late := <-t.Done(); late.Err == nil {
				w.Client.ApplyMetadataWrite(cmd.Lines)
			}
		}()
	}
	return res, false
}

// WriteMetadata writes md to the Cube and mirrors it into the snapshot.
// The error is set only when md cannot be encoded; the outcome of the
// write is in the result.
func (w Writer) WriteMetadata(ctx context.Context, md *cube.Metadata) (engine.Result, error) {
	cmd, err := MetadataCommand(md)
	if err != nil {
		return engine.Result{}, err
	}
	return w.Do(ctx, cmd), nil
}

// Reread asks the Cube for a device's C line, usually after a
// configuration write, as a step of the writer's request (ID). The
// client's Send, through which the queue sends the c:, applies the
// answer to the snapshot and emits its events before the queue returns
// it, a device the snapshot did not know included; Reread applies
// nothing itself, which would emit them twice. Failures are ignored:
// the write itself succeeded, and the copy catches up on the next
// connection.
func (w Writer) Reread(ctx context.Context, rf cube.RFAddress) {
	w.Queue.Enqueue(engine.Command{ID: w.ID, Lines: []cube.Message{cube.CmdConfig(rf)}}).Wait(ctx)
}

func isMetadataWrite(lines []cube.Message) bool {
	if len(lines) == 0 {
		return false
	}
	for _, l := range lines {
		if l.Type != 'm' {
			return false
		}
	}
	return true
}

// KeepHidden puts the hidden devices of cur, and the rooms they are in,
// back into write, a metadata write from a client that never saw them,
// so that the write cannot remove them from the Cube. It returns how
// many devices it added.
func KeepHidden(write, cur *cube.Metadata, hidden view.Hidden) int {
	have := map[cube.RFAddress]bool{}
	for _, d := range write.Devices {
		have[d.RFAddress] = true
	}
	rooms := map[uint8]bool{}
	for _, r := range write.Rooms {
		rooms[r.ID] = true
	}
	added := 0
	for _, d := range cur.Devices {
		if !hidden[d.RFAddress] || have[d.RFAddress] {
			continue
		}
		write.Devices = append(write.Devices, d)
		added++
		if d.RoomID != 0 && !rooms[d.RoomID] {
			for _, r := range cur.Rooms {
				if r.ID == d.RoomID {
					write.Rooms = append(write.Rooms, r)
					rooms[r.ID] = true
				}
			}
		}
	}
	return added
}
