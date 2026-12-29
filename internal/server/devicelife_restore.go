// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The restore of a revived or replacing device's predecessor's settings
// (AP Apartments v1.1, Block 2, step 4; docs/api-v1.md, "Device lives"):
// GET and POST …/devices/{rf}/life/restore, a preview with its radio cost
// first and a run of what it showed, through the repairs' preview and run
// and the restore planner's configuration writes. Moved out of
// devicelife_api.go unchanged (AP Apartments v1.2, Block 2a, step 1).

import (
	"context"
	"net/http"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/backup"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// maxRestoreBackups bounds how many of a Cube's stored backups the
// restore of a life's settings reads for the predecessor's, newest
// first.
const maxRestoreBackups = 50

// buildLifeRestore is the restore of a revived or replacing device's
// predecessor's settings, as a repair is built: the comfort, eco and
// other temperatures with the offset, the valve settings and the week
// programme, each radiogram where it differs from the device's own, by
// the restore planner (backup.NewPlan) and sent through the queue as a
// configuration write is. The settings are the predecessor's C line
// where it is still a device of a Cube the server serves, else those of
// the newest stored backup of its Cube from before its end.
func (s *Server) buildLifeRestore(r *http.Request, rt *runtime) (*repairAction, error) {
	c, _, md, err := s.repairDevice(r, rt)
	if err != nil {
		return nil, err
	}
	if !c.Type.IsThermostat() {
		return nil, fail(http.StatusBadRequest, "device %s is a %s and has no settings to restore", c.RFAddress, c.Type)
	}
	_, _, d, err := s.liveDevice(r, rt)
	if err != nil {
		return nil, err
	}
	// Without the device's own settings there is nothing to compare, and
	// an empty plan would claim the settings are there already.
	if c.Thermostat == nil && c.Wall == nil {
		return nil, refuse(http.StatusConflict, codeRestoreUnread, c.RFAddress.String())
	}
	room := c.RoomID
	if room == 0 {
		return nil, refuse(http.StatusConflict, codeDeviceRoomNeeded, c.RFAddress.String())
	}
	src, ok, err := rt.store.LifeSourceOf(r.Context(), d)
	if err != nil {
		return nil, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return nil, refuse(http.StatusConflict, codeRestoreNoSource, c.RFAddress.String())
	}
	want, from, err := s.settingsOf(r.Context(), src)
	if err != nil {
		return nil, err
	}
	if (want.Thermostat != nil) != (c.Thermostat != nil) || (want.Wall != nil) != (c.Wall != nil) {
		return nil, refuse(http.StatusConflict, codeRestoreTypes, c.RFAddress.String(), c.Type.String(), want.Type.String())
	}
	want.RFAddress, want.Type, want.Serial, want.RoomID = c.RFAddress, c.Type, c.Serial, room
	if want.Wall != nil {
		w := *want.Wall
		w.DisplayActual = nil // the display's mode is the device's own
		want.Wall = &w
	}
	f := &backup.File{Rooms: md.Rooms, Devices: []backup.Device{want}}
	plan, err := backup.NewPlan(f, backup.Current{Snapshot: rt.client.Snapshot()},
		backup.PlanOptions{SkipNames: true, SkipClock: true, Hidden: rt.config().Hidden, ShowHidden: rt.showHidden})
	if err != nil {
		return nil, passed(http.StatusBadRequest, err, codeConfigNotEncodable)
	}
	notes := deviceNotes(plan.Notes, c.RFAddress)
	if plan.Empty() {
		return nil, restoreNothing(notes, c.RFAddress)
	}
	from["uuid"], from["revived"] = src.Device.UUID, src.Revived
	// R10: the source Cube's serial and the backup's id are for a holder
	// of backup alone (AP Apartments v1.2, Block 2a, step 9).
	if !principalOf(r).has("backup") {
		delete(from, "cube")
		delete(from, "backup_id")
	}
	a := &repairAction{name: repairLifeRestore, config: true, device: c.RFAddress, rooms: []uint8{room}, reread: []cube.RFAddress{c.RFAddress}, details: from, notes: notes}
	for _, step := range plan.Steps {
		a.steps = append(a.steps, repairCmd{what: step.What, cmd: step.Command})
	}
	return a, nil
}

// deviceNotes are the notes of the restore planner that concern the
// device rf: the planner names it first ("device <rf> …"); its notes of
// the Cube's other devices, which the restore leaves as they are, are
// not the restore's.
func deviceNotes(notes []string, rf cube.RFAddress) []string {
	var out []string
	for _, n := range notes {
		if strings.HasPrefix(n, "device "+rf.String()+" ") {
			out = append(out, n)
		}
	}
	return out
}

// cLineNote is the restore planner's note of a device whose C line it
// has not received, whose settings it did not compare (backup.NewPlan).
const cLineNote = ": no configuration (C line) received yet; settings not compared"

// restoreNothing is the refusal of a restore whose plan has nothing to
// send: the device has its predecessor's settings already
// (life_restore_same), unless the planner noted that the device's C line
// has no settings, which it could not compare then (life_restore_unread,
// S5); any other note of the device leaves the refusal life_restore_same.
func restoreNothing(notes []string, rf cube.RFAddress) error {
	for _, n := range notes {
		if strings.HasSuffix(n, cLineNote) {
			return refuse(http.StatusConflict, codeRestoreUnread, rf.String())
		}
	}
	return refuse(http.StatusConflict, codeRestoreSame, rf.String())
}

// settingsOf finds the settings of a life's source: the C line of the
// predecessor where it is still a device of a served Cube, else the
// newest stored backup of its Cube taken before src.Before that holds a
// thermostat of its serial. It returns them with what the preview says
// of where they came from.
func (s *Server) settingsOf(ctx context.Context, src store.LifeSource) (backup.Device, map[string]any, error) {
	p := src.Device
	// A predecessor still paired, its life ended or not, as one a
	// replacement kept in room 0 (AP Apartments v1.2, Block 2a, step 5).
	if !src.Revived && p.MergedInto == 0 {
		if rt := s.runtimeOfRow(p.CubeID); rt != nil {
			snap := rt.client.Snapshot()
			if rf, ok := snap.BySerial(p.Serial); ok {
				if c := snap.Config(rf); c != nil && (c.Thermostat != nil || c.Wall != nil) {
					return backup.Device{Type: c.Type, Thermostat: c.Thermostat, Wall: c.Wall}, map[string]any{"source": "cube", "cube": rt.cubeSerial()}, nil
				}
			}
		}
	}
	st := s.opts.Store
	list, err := st.Backups(ctx, p.CubeID)
	if err != nil {
		return backup.Device{}, nil, fail(http.StatusInternalServerError, "%v", err)
	}
	read := 0
	for _, b := range list {
		if !src.Before.IsZero() && b.TakenAt.After(src.Before) {
			continue
		}
		if read++; read > maxRestoreBackups {
			break
		}
		body, ok, err := st.BackupBody(ctx, p.CubeID, b.ID)
		if err != nil || !ok {
			s.log.Error("backup not read for a device's settings", "backup", b.ID, "found", ok, "error", err)
			continue
		}
		f, err := backup.Unmarshal(body, b.Format == "yaml")
		if err != nil {
			s.log.Error("backup not read for a device's settings", "backup", b.ID, "error", err)
			continue
		}
		for _, dv := range f.Devices {
			if strings.EqualFold(dv.Serial, p.Serial) && (dv.Thermostat != nil || dv.Wall != nil) {
				return dv, map[string]any{"source": "backup", "backup_id": b.ID, "taken_at": b.TakenAt.UTC().Format(time.RFC3339)}, nil
			}
		}
	}
	return backup.Device{}, nil, refuse(http.StatusConflict, codeRestoreNoSettings, p.UUID)
}
