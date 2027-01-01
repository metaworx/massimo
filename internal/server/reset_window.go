// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The window in which a LAN proxy's client may send a: to a Cube, its
// factory reset (AP ProxyLimits, Block 3): outside it the proxy does not
// pass a: on. A holder of factory.reset opens it for a few seconds, as
// pairing mode is opened; the first a: the Cube answers with A: closes
// it (D10-A), and while one a: waits for its answer another is refused.
// It is kept in memory, so a restart closes it. The window, the Cube's
// serial and that no restore or settings run goes are asked again when
// the a:'s turn in the queue has come. The maintenance mode closes it:
// while the mode is on, none is opened and no client's a: passes.

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"strings"
	"sync"
	"time"

	"go.metaworx.ch/massimo/internal/cubelan"
	"go.metaworx.ch/massimo/internal/engine"
	"go.metaworx.ch/massimo/internal/proxy"
	"go.metaworx.ch/massimo/internal/store"
)

// How long a factory reset's window is open: the default, where the
// request names none, and the longest.
const (
	defaultResetWindow = 60 * time.Second
	maxResetWindow     = 300 * time.Second
)

// proxyResetLockWait is how long a proxy client's a: waits for the
// Cube's structure and configuration locks before it is refused.
const proxyResetLockWait = 2 * time.Second

// The actions of the change lines that a proxy client's a: writes, with
// who opened the window: the Cube answered A:, or it did not. And that
// of a window closed, DELETE's in audit.go, which the maintenance mode
// writes too.
const (
	actionResetClosed     = "cube.reset_window.close"
	actionResetAccepted   = "cube.reset_window.accepted"
	actionResetUnanswered = "cube.reset_window.unanswered"
)

// resetGate is a Cube's factory reset: its window for the proxy's
// clients, and the a: that waits for the Cube's answer.
type resetGate struct {
	mu    sync.Mutex
	until time.Time
	// by is who opened the window, real who did where an integration
	// acted for them; both 0 for no user.
	by, real int64
	// gen counts the closings, so that an a: claimed before one does not
	// pass in a window opened after it.
	gen uint64
	// asking says that an a: is under way, sending that its turn has
	// come: it is on its way to the Cube and cannot be taken back.
	asking, sending bool
	now             func() time.Time // time.Now where nil
}

func (g *resetGate) clock() time.Time {
	if g.now != nil {
		return g.now()
	}
	return time.Now()
}

// open opens the window for d, or starts it anew.
func (g *resetGate) open(d time.Duration, by, real int64) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.until, g.by, g.real = g.clock().Add(d), by, real
}

// close closes the window.
func (g *resetGate) close() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.gen, g.until = g.gen+1, time.Time{}
}

// shut closes the window and reports whether it was open.
func (g *resetGate) shut() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	open := g.clock().Before(g.until)
	g.gen, g.until = g.gen+1, time.Time{}
	return open
}

// state is the window as the API answers it: whether it is open, then
// until when and for how many seconds, a started one counted, and
// sending while an a: is on its way to the Cube.
func (g *resetGate) state() map[string]any {
	g.mu.Lock()
	defer g.mu.Unlock()
	st := map[string]any{"open": false}
	if left := g.until.Sub(g.clock()); left > 0 {
		st = map[string]any{"open": true, "seconds": int(math.Ceil(left.Seconds())), "until": g.until.UTC().Format(time.RFC3339)}
	}
	if g.sending {
		st["sending"] = true
	}
	return st
}

// claimWindow takes the window for a proxy client's a:: ok with the
// window's generation and who opened it, else why not beyond that no
// window is open.
func (g *resetGate) claimWindow() (gen uint64, by, real int64, why string, ok bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.clock().Before(g.until) {
		return 0, 0, 0, "", false
	}
	if g.asking {
		return 0, 0, 0, proxy.ResetWaiting, false
	}
	g.asking = true
	return g.gen, g.by, g.real, "", true
}

// send marks the window's a: as on its way, where it is still under way
// and its window of generation gen still open.
func (g *resetGate) send(gen uint64) bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if !g.asking || gen != g.gen || !g.clock().Before(g.until) {
		return false
	}
	g.sending = true
	return true
}

// claim takes the Cube for the server's own a:, which needs no window;
// false while another a: is under way.
func (g *resetGate) claim() bool {
	g.mu.Lock()
	defer g.mu.Unlock()
	if g.asking {
		return false
	}
	g.asking = true
	return true
}

// sendOwn marks the server's own a: as on its way, where it is still
// under way: one withdrawn and answered meanwhile is not.
func (g *resetGate) sendOwn() {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.sending = g.asking
}

// answered ends an a:; one the Cube answered with A: closes the window.
func (g *resetGate) answered(accepted bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	g.asking, g.sending = false, false
	if accepted {
		g.gen, g.until = g.gen+1, time.Time{}
	}
}

// closeResetWindows closes every Cube's open window for the maintenance
// mode, each a change line of its Cube's log as a close by hand is, with
// who switched the mode on; both 0 where the server only read that it is
// on.
func (s *Server) closeResetWindows(by, real int64) {
	for _, rt := range s.runtimes() {
		if rt.reset.shut() {
			s.emitBy(rt, event{Kind: "change", Source: "config", Time: time.Now(), userID: by, realUserID: real,
				Summary: map[string]any{"action": actionResetClosed, "target": "cube:" + rt.cubeSerial()}})
		}
	}
}

// maintenanceHolds reports whether the maintenance mode keeps a proxy
// client's a: back, and closes the windows where it is on. The store is
// read here, not left to the tick: the command line switches the mode on
// beside the server. A store that cannot be read holds the a: back and
// closes nothing.
func (s *Server) maintenanceHolds(ctx context.Context) bool {
	if s.opts.Store == nil {
		return false
	}
	m, err := s.opts.Store.Maintenance(ctx)
	if err != nil && !errors.Is(err, store.ErrMaintenanceValue) {
		logFailed(ctx, s.log, slog.LevelError, "proxy: maintenance mode not read; the factory reset is not passed on", err)
		return true
	}
	if m.On {
		s.closeResetWindows(0, 0)
	}
	return m.On
}

// sameCube reports whether the Cube connected is the runtime's: its
// greeting's serial the one the runtime is known by. An address given to
// another Cube would else take that Cube's reset. found is the greeting's,
// "" with false where no Cube is connected.
func (rt *runtime) sameCube() (found string, ok bool) {
	h := rt.client.Snapshot().Hello()
	if h == nil || !rt.client.Connected() {
		return "", false
	}
	sn := rt.cubeSerial()
	return h.Serial, sn != "" && strings.EqualFold(h.Serial, sn)
}

// otherSerial refuses a run where the Cube that answers greets with another
// serial than the one configured for it, which the run would wait for.
// None connected, or no serial known, refuses nothing; the letters' case
// does not count.
func (rt *runtime) otherSerial() error {
	found, ok := rt.sameCube()
	if ok || found == "" || rt.cubeSerial() == "" {
		return nil
	}
	return refuse(http.StatusConflict, codeCubeOtherSerial, found, rt.cubeSerial())
}

// otherCube reports whether the Cube connected is another than the one the
// run is of: the runtime's, and for a restore the backup's. Where none is
// connected it is not another. Nothing of a run is sent to such a Cube.
func (rt *runtime) otherCube(run *configRun) bool {
	found, ok := rt.sameCube()
	if found == "" {
		return false
	}
	if !ok && rt.cubeSerial() != "" {
		return true
	}
	return run.restore != nil && run.restore.file != nil && !strings.EqualFold(run.restore.file.Cube.Serial, found)
}

// holdForReset keeps everything that rewrites the Cube out while it is
// reset: it refuses while a restore or a settings run is going, and takes
// the structure lock, then the configuration lock, which release gives
// back.
func (s *Server) holdForReset(ctx context.Context, rt *runtime) (release func(), err error) {
	going := func() error {
		// A run the store alone holds yet counts too.
		id, err := s.lockedBy(ctx, rt)
		switch {
		case err != nil:
			return storeFail(err)
		case rt.restoring() != nil: // a restore is a run too
			return refuse(http.StatusConflict, codeRestoreRunning)
		case id != "":
			return refuse(http.StatusConflict, codeConfigRunRunning)
		}
		return nil
	}
	if err := going(); err != nil {
		return nil, err
	}
	unlockStructure, err := s.lockForRestore(ctx, rt, "factory reset")
	if err != nil {
		return nil, err
	}
	unlockConfig, err := rt.lockConfig(ctx)
	if err != nil {
		unlockStructure()
		return nil, err
	}
	release = func() { unlockConfig(); unlockStructure() }
	if err := going(); err != nil {
		release()
		return nil, err
	}
	return release, nil
}

// afterReset reads the Cube again after an a: went to it, ahead of what
// waits, so that nothing goes on with what the Cube held before, and
// releases the locks once that read is over: the Cube read, the read given
// up, as of a silent Cube, or the runtime ended, whose drained queue
// resolves nothing enqueued afterwards.
func (rt *runtime) afterReset(release func()) {
	t := rt.queue.Enqueue(engine.Command{Priority: engine.PriorityHigh, Reconnect: true})
	gone := rt.stopped()
	go func() {
		select {
		case <-t.Done():
		case <-gone:
		}
		release()
	}()
}

// endCubeContents ends what the store knows a Cube to hold, its rooms and
// its devices' lives, as a list without them would: on the Cube's A: to an
// a:, whatever the server reads of it next, so that no apartment holds a
// room made after. A list that still names them makes new ones of them.
// The caller holds the locks of holdForReset.
func (s *Server) endCubeContents(rt *runtime) {
	ctx := context.Background()
	if err := s.learnStoreID(ctx, rt); err != nil {
		s.log.Error("rooms and devices not ended after a factory reset", "cube", rt.cubeSerial(), "error", err)
		return
	}
	rt.vwt.sync.Lock()
	err := s.keepRooms(ctx, rt, nil) // logged
	rt.vwt.sync.Unlock()
	if err == nil {
		s.keepDevices(ctx, rt, nil)
	}
}

// resetOutcome is what became of an a:: sent, and answered with A:.
func resetOutcome(res engine.Result) (sent, accepted bool) {
	sent = res.Sent > 0 && !cubelan.Unsent(res.Err)
	accepted = sent && res.Err == nil && len(res.Replies) > 0 && res.Replies[len(res.Replies)-1].Type == 'A'
	return sent, accepted
}

// proxyReset is the proxy's Reset for the Cube: a client's a: passes in
// the open window alone, and its outcome is a line of the Cube's log with
// who opened the window.
func (s *Server) proxyReset(rt *runtime) func(remote string) (*proxy.Reset, string) {
	return func(remote string) (*proxy.Reset, string) {
		if s.maintenanceHolds(context.Background()) {
			return nil, ""
		}
		gen, by, real, why, ok := rt.reset.claimWindow()
		if !ok {
			return nil, why
		}
		if found, ok := rt.sameCube(); !ok {
			rt.reset.answered(false)
			if found == "" {
				return nil, proxy.ResetOffline
			}
			return nil, proxy.ResetWrongCube
		}
		ctx, cancel := context.WithTimeout(context.Background(), proxyResetLockWait)
		defer cancel()
		release, err := s.holdForReset(ctx, rt)
		if err != nil {
			rt.reset.answered(false)
			return nil, proxy.ResetBusy
		}
		return &proxy.Reset{
			Wanted: func() bool {
				_, ok := rt.sameCube()
				return ok && !s.maintenanceHolds(context.Background()) && rt.reset.send(gen)
			},
			Done: func(res engine.Result) {
				sent, accepted := resetOutcome(res)
				rt.reset.answered(accepted)
				if !sent {
					release()
					return
				}
				action := actionResetUnanswered
				if accepted {
					action = actionResetAccepted
					s.endCubeContents(rt)
				}
				rt.afterReset(release)
				s.emitBy(rt, event{Kind: "change", Source: "config", Time: time.Now(), userID: by, realUserID: real,
					Summary: map[string]any{"action": action, "target": "cube:" + rt.cubeSerial(), "remote": remote}})
			},
		}, ""
	}
}

// openResetWindow handles POST …/proxy/reset-window with an optional
// {"seconds": N}.
func (s *Server) openResetWindow(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	var req struct {
		Seconds *int `json:"seconds"`
	}
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil && !errors.Is(err, io.EOF) {
		return fail(http.StatusBadRequest, "bad body: %v", err)
	}
	d := defaultResetWindow
	if req.Seconds != nil {
		// Compared in seconds, since a huge number overflows a Duration.
		if *req.Seconds < 1 || *req.Seconds > int(maxResetWindow.Seconds()) {
			return refuse(http.StatusBadRequest, codeResetWindowSeconds, int(maxResetWindow.Seconds()))
		}
		d = time.Duration(*req.Seconds) * time.Second
	}
	// Only a session the maintenance key opened, or the settings file's
	// key from the box, gets here while the mode is on.
	if s.maintenance(r).On {
		return refuse(http.StatusConflict, codeResetWindowMaintenance)
	}
	var by, real int64
	if p := principalOf(r); p.named() {
		by, real = p.user.ID, p.realUserID()
	}
	rt.reset.open(d, by, real)
	writeJSON(w, http.StatusOK, rt.reset.state())
	return nil
}

// getResetWindow handles GET …/proxy/reset-window.
func (s *Server) getResetWindow(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	writeJSON(w, http.StatusOK, rt.reset.state())
	return nil
}

// closeResetWindow handles DELETE …/proxy/reset-window.
func (s *Server) closeResetWindow(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	rt.reset.close()
	writeJSON(w, http.StatusOK, rt.reset.state())
	return nil
}
