// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package core

// The maintenance mode of the phone's server, which the app's App settings
// switch (AP IncidentTools v1.2, Block 12, D27-A). A phone has no command
// line, so these two calls stand where massimo maintenance on and off do
// on a box, with the store alone, while the server runs and while it does
// not (P13). No maintenance key is made: whoever holds the phone switches
// the mode off here, and nobody is let in while it is on. A running server
// reads the mode at each request and closes its proxies on its own tick.

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"time"

	"go.metaworx.ch/massimo/internal/server"
	"go.metaworx.ch/massimo/internal/store"
)

// maintenanceByApp is who a mode switched on here says it was switched on
// by.
const maintenanceByApp = "app"

// maintenanceState is what Maintenance and SetMaintenance answer.
type maintenanceState struct {
	On    bool   `json:"on"`
	Since string `json:"since,omitempty"`
}

// Maintenance is the maintenance mode of dataDir's store as JSON:
// {"on": false}, or {"on": true, "since": "…"}. A store that is not there
// has the mode off, and is not made.
func Maintenance(dataDir string) (string, error) {
	return guardString(std, "Maintenance", func() (string, error) { return std.maintenance(dataDir) })
}

// SetMaintenance switches the maintenance mode of dataDir's store on or
// off and answers what Maintenance answers after it. On makes no
// maintenance key, keeps no proxy open and changes nothing where the mode
// is on already; off ends the mode, and a mode that is off stays so. A
// store that is not there is not made: the answer is the mode off, for on
// as for off.
func SetMaintenance(dataDir string, on bool) (string, error) {
	return guardString(std, "SetMaintenance", func() (string, error) { return std.setMaintenance(dataDir, on) })
}

// maintenance is Maintenance.
func (h *host) maintenance(dataDir string) (_ string, err error) {
	defer h.maintenanceFailed("Maintenance", &err)
	there, err := hasStore(dataDir)
	if err != nil {
		return "", fmt.Errorf("core: %w", err)
	}
	var m store.Maintenance
	if there {
		err = h.withStore(dataDir, func(ctx context.Context, a server.UserAdmin) (err error) {
			m, err = readMaintenance(ctx, a.Store)
			return err
		})
		if err != nil {
			return "", fmt.Errorf("core: %w", err)
		}
	}
	return maintenanceJSON(m)
}

// setMaintenance is SetMaintenance.
func (h *host) setMaintenance(dataDir string, on bool) (_ string, err error) {
	defer h.maintenanceFailed("SetMaintenance", &err)
	there, err := hasStore(dataDir)
	if err != nil {
		return "", fmt.Errorf("core: %w", err)
	}
	var m store.Maintenance
	if there {
		// the answer is the switch's own result: nothing is read after a
		// switch that is done, which a failed read would report as none
		err = h.withStore(dataDir, func(ctx context.Context, a server.UserAdmin) (err error) {
			if on {
				m, err = maintenanceOn(ctx, a)
				return err
			}
			return maintenanceOff(ctx, a)
		})
		if err != nil {
			return "", fmt.Errorf("core: %w", err)
		}
	}
	return maintenanceJSON(m)
}

// readMaintenance is the mode of st. A setting that does not parse is the
// mode on, as the server counts it, so that the app can switch it off.
func readMaintenance(ctx context.Context, st *store.Store) (store.Maintenance, error) {
	m, err := st.Maintenance(ctx)
	if errors.Is(err, store.ErrMaintenanceValue) {
		err = nil
	}
	return m, err
}

// maintenanceOn switches the mode on, without a key, where it is off,
// audits the change and writes the log's warning of the mode, an alert
// until a later line of the mode settles it. It answers the mode as it is
// then.
func maintenanceOn(ctx context.Context, a server.UserAdmin) (store.Maintenance, error) {
	m := store.Maintenance{On: true, Since: time.Now().UTC().Truncate(time.Second), By: maintenanceByApp}
	err := a.Store.SwitchMaintenanceOn(ctx, m)
	if errors.Is(err, store.ErrMaintenanceOn) {
		return readMaintenance(ctx, a.Store)
	}
	a.Audit(ctx, "maintenance.on", "server", map[string]any{"proxies_kept": false}, err)
	if err != nil {
		return store.Maintenance{}, err
	}
	maintenanceLine(ctx, a, server.AppMaintenance(true, m.Since))
	return m, nil
}

// maintenanceOff ends the mode where it is on, audits the change, and
// writes the log's line that the mode is off, which settles its alert.
func maintenanceOff(ctx context.Context, a server.UserAdmin) error {
	was, ended, err := a.Store.ClearMaintenance(ctx)
	if err == nil && !was.On {
		return nil
	}
	a.Audit(ctx, "maintenance.off", "server", map[string]any{"was_on": was.On, "sessions_ended": ended}, err)
	if err != nil {
		return err
	}
	maintenanceLine(ctx, a, server.AppMaintenance(false, time.Time{}))
	return nil
}

// maintenanceLine writes the log's line of a switch, which settles the
// alert of the mode's line before it. A failure is said alone: the switch
// is done.
func maintenanceLine(ctx context.Context, a server.UserAdmin, line store.Event) {
	// the running server's store has the rules already, another has none yet
	if err := server.SettleAlertsIn(ctx, a.Store); err != nil && !errors.Is(err, store.ErrSettlerSet) {
		a.Warn("the maintenance alert stays open", err)
	}
	if err := a.Store.InsertEvent(ctx, line); err != nil {
		a.Warn("log line not written", err)
	}
}

// maintenanceJSON is the answer for the mode m.
func maintenanceJSON(m store.Maintenance) (string, error) {
	s := maintenanceState{On: m.On}
	if m.On && !m.Since.IsZero() {
		s.Since = m.Since.UTC().Format(time.RFC3339)
	}
	b, err := json.Marshal(s)
	if err != nil {
		return "", fmt.Errorf("core: %w", err)
	}
	return string(b), nil
}

// maintenanceFailed logs what a call on the mode failed with, where it
// did, as usersFailed does for a call on the users.
func (h *host) maintenanceFailed(call string, err *error) {
	if *err != nil {
		h.log().Warn("core: a call on the maintenance mode failed", "call", call, "error", *err)
	}
}
