// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The proxy switches (AP Apartments v1.4, Block 8, part 8a): the setting
// proxy.enabled and the Cube's own proxy_enabled. A Cube's proxy
// listener runs only where both are on; a listener a switch stops is
// kept as a plan, the ProxyListener it ran with (address, discovery
// serial, the -proxy-serial override), and turning the switches on
// starts it again from that plan, never derived anew from the Cube's row.
// Where -proxy fixes the listeners (Options.ProxyFixed) the switches are
// stored and show their fixed_by, and stop nothing (P5): the command
// line decides, and a start without -proxy takes the switches.
//
// The locks: proxySwitchMu serialises everything that plans, starts or
// stops a listener for a switch, an address change or an added Cube, and
// is taken before proxyMu, which guards s.proxies and s.proxyPlans and
// is never held across a stop (stopProxies waits for the listener's
// port). removeCube, which holds neither of the first, marks the runtime
// removed and drops its plans under proxyMu, so that no start follows.

import (
	"context"

	"go.metaworx.ch/massimo/internal/store"
)

// proxyFixedByFlag is what fixes the proxy listeners instead of the
// switches where the command line gave them.
const proxyFixedByFlag = "-proxy"

// The values of a Cube's proxy_stopped and a listener's stopped_by: the
// switch that keeps the listener stopped.
const (
	proxyStoppedServer = "server" // the setting proxy.enabled
	proxyStoppedCube   = "cube"   // the Cube's own proxy_enabled
)

// proxyPlan is a listener a Cube is meant to have, running or not.
type proxyPlan struct {
	rt *runtime
	pl ProxyListener
}

// proxyFixedBy returns what fixes the listeners, "" where nothing does.
func (s *Server) proxyFixedBy() string {
	if s.opts.ProxyFixed {
		return proxyFixedByFlag
	}
	return ""
}

// proxyAllowed reports whether the Cube's listener may run: both
// switches on, or -proxy deciding.
func (s *Server) proxyAllowed(rt *runtime) bool {
	return s.opts.ProxyFixed || !s.proxyDisabled.Load() && !rt.config().ProxyOff
}

// planProxy keeps pl as the Cube's listener (replacing the plan of the
// same address) and starts it where both switches allow; it reports
// whether it listens now. A Cube removeCube has begun to remove gets no
// plan. The caller holds s.proxySwitchMu.
func (s *Server) planProxy(rt *runtime, pl ProxyListener) bool {
	s.proxyMu.Lock()
	if rt.removed {
		s.proxyMu.Unlock()
		s.log.Info("proxy listener not started: its cube is no longer served", "addr", pl.Addr, "serial", rt.cubeSerial())
		return false
	}
	kept := s.proxyPlans[:0]
	for _, p := range s.proxyPlans {
		if p.rt != rt || p.pl.Addr != pl.Addr {
			kept = append(kept, p)
		}
	}
	s.proxyPlans = append(kept, proxyPlan{rt: rt, pl: pl})
	s.proxyMu.Unlock()
	if !s.proxyAllowed(rt) {
		s.log.Info("cube proxy kept stopped by a switch", "addr", pl.Addr, "serial", rt.cubeSerial(), "stopped_by", s.proxyStoppedBy(rt))
		return false
	}
	return s.startProxyOn(rt, pl)
}

// dropProxyPlans forgets a runtime's plans; its listeners, where they
// run, are stopped by stopProxies.
func (s *Server) dropProxyPlans(rt *runtime) {
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	s.dropProxyPlansLocked(rt)
}

// dropProxyPlansLocked is dropProxyPlans with s.proxyMu held.
func (s *Server) dropProxyPlansLocked(rt *runtime) {
	kept := s.proxyPlans[:0]
	for _, p := range s.proxyPlans {
		if p.rt != rt {
			kept = append(kept, p)
		}
	}
	clear(s.proxyPlans[len(kept):])
	s.proxyPlans = kept
}

// proxiesPlannedBesides reports whether a Cube other than rt has a
// planned listener, running or stopped.
func (s *Server) proxiesPlannedBesides(rt *runtime) bool {
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	for _, p := range s.proxyPlans {
		if p.rt != rt {
			return true
		}
	}
	return false
}

// proxyStoppedBy says which switch keeps a Cube's planned listener
// stopped: "server", "cube", or "" where none does (it runs, or the
// Cube has none, or -proxy decides).
func (s *Server) proxyStoppedBy(rt *runtime) string {
	if s.proxyAllowed(rt) {
		return ""
	}
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	for _, p := range s.proxyPlans {
		if p.rt == rt {
			if s.proxyDisabled.Load() {
				return proxyStoppedServer
			}
			return proxyStoppedCube
		}
	}
	return ""
}

// applyProxySwitches brings the listeners of rt, or of every Cube where
// rt is nil, in line with the switches.
func (s *Server) applyProxySwitches(rt *runtime) {
	s.proxySwitchMu.Lock()
	defer s.proxySwitchMu.Unlock()
	s.applyProxySwitchesLocked(rt)
}

// applyProxySwitchesLocked is applyProxySwitches with s.proxySwitchMu
// held: where both switches are on, the planned listeners that do not
// run are started from their plans; where one is off, those that run are
// stopped, their plans kept. -proxy leaves them as they are. The
// shared-LAN alert is read again after it (proxy_alert.go).
func (s *Server) applyProxySwitchesLocked(rt *runtime) {
	s.applyProxySwitchesQuiet(rt)
	s.proxyAlert(context.Background(), proxyAlertSwitch)
}

// applyProxySwitchesQuiet is applyProxySwitchesLocked without the alert.
func (s *Server) applyProxySwitchesQuiet(rt *runtime) {
	if s.opts.ProxyFixed {
		return
	}
	rts := []*runtime{rt}
	if rt == nil {
		rts = s.runtimes()
	}
	for _, rt := range rts {
		s.proxyMu.Lock()
		var plans []ProxyListener
		running := map[string]bool{}
		for _, p := range s.proxyPlans {
			if p.rt == rt {
				plans = append(plans, p.pl)
			}
		}
		for _, pr := range s.proxies {
			if pr.rt == rt {
				running[pr.pl.Addr] = true
			}
		}
		s.proxyMu.Unlock()
		if !s.proxyAllowed(rt) {
			if len(running) > 0 {
				s.stopProxies(rt)
			}
			continue
		}
		for _, pl := range plans {
			if !running[pl.Addr] {
				s.startProxyOn(rt, pl)
			}
		}
	}
}

// setProxySwitch applies the setting proxy.enabled as the store holds it
// once proxySwitchMu is held, not as the request that wrote it said: two
// opposite writes, or a restore between a write and its apply, then leave
// the listeners as the stored switch is. Where -proxy fixes the listeners
// nothing stops.
func (s *Server) setProxySwitch(ctx context.Context) {
	s.proxySwitchMu.Lock()
	defer s.proxySwitchMu.Unlock()
	s.loadProxySwitch(ctx)
	s.applyProxySwitchesLocked(nil)
}

// loadProxySwitch reads the setting proxy.enabled from the store; the
// default, and a setting that cannot be read, is on.
func (s *Server) loadProxySwitch(ctx context.Context) {
	st := s.opts.Store
	if st == nil {
		return
	}
	on, ok, err := st.SettingBool(ctx, store.ProxyEnabledKey)
	if err != nil {
		s.log.Warn("setting ignored", "key", store.ProxyEnabledKey, "error", err)
		return
	}
	s.proxyDisabled.Store(ok && !on)
}

// proxySwitchesRestored applies the switches again after a restore that
// ends in no restart: the setting, and each served Cube's own switch from
// its restored row, on where the restore left it none. cubeMu is taken
// first, as the Cube routes hold it before proxySwitchMu.
func (s *Server) proxySwitchesRestored(ctx context.Context) {
	st := s.opts.Store
	if st == nil {
		return
	}
	s.cubeMu.Lock()
	defer s.cubeMu.Unlock()
	s.proxySwitchMu.Lock()
	defer s.proxySwitchMu.Unlock()
	s.loadProxySwitch(ctx)
	for _, rt := range s.runtimes() {
		sn := rt.cubeSerial()
		if sn == "" || rt.config().Source == store.SourceFlag {
			continue
		}
		off := false // a Cube the restore left no row has no switch off
		if row, ok, err := st.Cube(ctx, sn); err != nil {
			continue
		} else if ok {
			off = row.ProxyOff
		}
		rt.setConfig(func(c *CubeConfig) { c.ProxyOff = off })
	}
	s.applyProxySwitchesQuiet(nil)
	s.proxyAlert(ctx, proxyAlertRestore) // a restore may have made or ended stays too (Gap 16)
}

// proxyEffective reports whether any proxy listener of a Cube is set to
// run: what the setting proxy.enabled's in_effect shows where -proxy
// decides.
func (s *Server) proxyEffective() bool {
	s.proxyMu.Lock()
	defer s.proxyMu.Unlock()
	return len(s.proxies) > 0
}
