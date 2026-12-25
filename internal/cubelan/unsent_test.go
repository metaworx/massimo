// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package cubelan

import (
	"context"
	"errors"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// A command that finds no connection was not written, and says so; it is
// ErrNotConnected all the same.
func TestSendMarksACommandNotWritten(t *testing.T) {
	t.Parallel()
	c := New(Options{Addr: "192.0.2.1:62910"})
	for _, m := range []cube.Message{cube.CmdList, cube.CmdResetError(0x0a0101)} {
		_, err := c.Send(context.Background(), m)
		if !Unsent(err) || !errors.Is(err, ErrNotConnected) || err.Error() != ErrNotConnected.Error() {
			t.Errorf("%c: %v, unsent %v", m.Type, err, Unsent(err))
		}
	}
	if Unsent(ErrNotConnected) || Unsent(nil) {
		t.Error("a bare ErrNotConnected says nothing of the write")
	}
}

// A command whose connection ends under the wait for its reply was
// written: it is not marked, so that its fate stays unknown.
func TestSendDoesNotMarkAWrittenCommand(t *testing.T) {
	t.Parallel()
	srv, lines, c, ctx := startTurnClient(t, Options{ReplyTimeout: testkit.Scale(5 * time.Second)})
	srv.SetSilent(true)
	from := lines.Mark()
	ch := sendAsync(ctx, c, cube.CmdGetNTP)
	lines.Await(t, from, "the f: read", cubewatch.Type('f'))
	srv.Drop()
	if s := outcome(t, "the f:", ch); !errors.Is(s.err, ErrNotConnected) || Unsent(s.err) {
		t.Errorf("%v, unsent %v", s.err, Unsent(s.err))
	}
}
