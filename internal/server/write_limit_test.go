// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

import (
	"context"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan/fakecube"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/testkit"
	"go.metaworx.ch/massimo/internal/testkit/cubewatch"
)

// Writes whose time runs out, or whose client goes away, before the queue
// has sent them (AP ConfigWrites v1.0, Block 1).

// putUntil makes a PUT whose request ends after d, as a handler's own
// time limit ends it, and returns the answer.
func putUntil(t *testing.T, r *rig, d time.Duration, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	ctx, cancel := context.WithTimeout(t.Context(), d)
	defer cancel()
	rec := httptest.NewRecorder()
	// Built by hand, not through do: its context ends as the handler's own limit does.
	req := httptest.NewRequest("PUT", path, strings.NewReader(body)).WithContext(ctx)
	req.RemoteAddr = "127.0.0.1:1" // the open server answers its local network alone
	r.ts.Config.Handler.ServeHTTP(rec, req)
	return rec
}

// A write answered command_timed_out while the queue still held it for
// free memory slots is not sent afterwards.
func TestTimedOutWriteIsNotSentLater(t *testing.T) {
	t.Parallel()
	for _, c := range []struct{ name, path, body string }{
		{"room config", "/rooms/2/config", `{"comfort_temp":23.5}`},
		{"device config", "/devices/0a0204/config", `{"comfort_temp":23.5}`},
		{"room program", "/rooms/2/program", `{"monday":[{"temp":17,"until":"24:00"}]}`},
		{"room setpoint", "/rooms/2/setpoint", `{"mode":"manual","temp":23}`},
		{"lock", "/devices/0a0204/lock", `{"locked":true}`},
	} {
		for _, behind := range []bool{false, true} {
			name := c.name + ", held itself"
			if behind {
				name = c.name + ", waiting behind one held"
			}
			t.Run(name, func(t *testing.T) {
				t.Parallel()
				r := startServer(t, confirming(time.Hour, 0, time.Hour),
					withFake(func(fc *fakecube.Server) { fc.SetFreeSlots(2) }),
					editOptions(func(o *Options) { o.Queue.SlotWait = testkit.Scale(time.Second) }))
				// The first radio command learns the budget: 2 slots free.
				r.rt.queue.Enqueue(engine.Command{Lines: []cube.Message{setpointLine2(t)}}).Wait(t.Context())
				from := r.lines.Mark()
				if behind {
					r.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Lines: []cube.Message{setpointLine2(t)}})
				}
				rec := putUntil(t, r, testkit.Scale(200*time.Millisecond), confirmBase+c.path, c.body)
				if rec.Code != 502 || !strings.Contains(rec.Body.String(), "command_timed_out") {
					t.Fatalf("answer: %d %s", rec.Code, rec.Body)
				}
				// A plain command after it: once the Cube has it, the write
				// would have gone.
				r.rt.queue.Enqueue(engine.Command{Priority: engine.PriorityLow, Lines: []cube.Message{cube.CmdGetNTP}}).Wait(t.Context())
				sent := r.lines.Since(from, cubewatch.Type('s'))
				if behind {
					sent = sent[1:]
				}
				if len(sent) != 0 {
					t.Fatalf("answered %d %s, and sent afterwards: %v", rec.Code, strings.TrimSpace(rec.Body.String()), sent)
				}
			})
		}
	}
}

// A write the queue has begun to send as its time runs out is answered
// with the Cube's result, not as timed out.
func TestWriteBeingSentIsAnsweredWithItsResult(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0, time.Hour), withFake(func(fc *fakecube.Server) {
		fc.DiscardIf = func(m cube.Message) bool {
			if m.Type == 's' {
				time.Sleep(testkit.Scale(500 * time.Millisecond)) // the Cube answers late
			}
			return false
		}
	}))
	from := r.lines.Mark()
	rec := putUntil(t, r, testkit.Scale(200*time.Millisecond), confirmBase+"/rooms/2/setpoint", `{"mode":"manual","temp":23}`)
	if sent := r.lines.Count(from, cubewatch.Type('s')); rec.Code != 200 || sent != 1 {
		t.Fatalf("%d lines sent, answered %d %s", sent, rec.Code, rec.Body)
	}
}

// A write whose client goes away while the queue holds it is sent within
// its time, and confirmed.
func TestWriteOutlivesItsClient(t *testing.T) {
	t.Parallel()
	r := startServer(t, confirming(time.Hour, 0, time.Hour),
		withFake(func(fc *fakecube.Server) { fc.SetFreeSlots(2) }),
		editOptions(func(o *Options) { o.Queue.SlotWait = testkit.Scale(500 * time.Millisecond) }))
	release := r.fc.HoldApply()
	t.Cleanup(release)
	r.rt.queue.Enqueue(engine.Command{Lines: []cube.Message{setpointLine2(t)}}).Wait(t.Context())
	from := r.lines.Mark()
	ctx, leave := context.WithCancel(t.Context())
	gone := make(chan struct{})
	go func() {
		defer close(gone)
		// Built by hand, not through do: its client goes away before the answer.
		req, _ := http.NewRequestWithContext(ctx, "PUT", r.ts.URL+confirmBase+"/rooms/2/config", strings.NewReader(`{"comfort_temp":23.5}`))
		if resp, err := http.DefaultClient.Do(req); err == nil {
			resp.Body.Close()
		}
	}()
	testkit.Eventually(t, "the write in the queue", func() bool {
		return r.rt.queue.Pending(func(c engine.Command) bool { return c.Key == "config:room:2" })
	})
	leave()
	<-gone
	r.lines.AwaitN(t, from, "the write's three lines", 3, cubewatch.Type('s'))
	testkit.Eventually(t, "the write being confirmed", func() bool { return openWrites(r.rt) == 3 })
}
