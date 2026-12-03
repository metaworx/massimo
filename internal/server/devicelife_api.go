// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Device lives in the API (AP Apartments v1.1, Block 2; docs/api-v1.md,
// "Device lives"): a device's life as GET …/devices/{rf} shows it, the
// answer to a re-pairing (POST …/devices/{rf}/life: revive the last
// ended life, keep the new one, or name the device it replaces), and
// the restore of the predecessor's settings to a revived or replacing
// device (GET and POST …/devices/{rf}/life/restore), a preview with its
// radio cost first and a run of what it showed, through the repairs'
// preview and run and the restore planner's configuration writes. A move
// between rooms answered "new" is PUT …/devices/{rf} with "life": "new"
// (config_api.go).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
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

// lifeUUID is the form of a device life's uuid in a request: 32
// lower-case hex digits in the groups 8-4-4-4-12, as the store writes
// them (deviceid.go); a request's own case is lowered first.
var lifeUUID = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// The refusals of the answers to a device's life and of the restore of
// its settings.
var (
	codeLifeUnknown       = errorCode("device_life_unknown", "the store keeps no life of device %s yet", "device")
	codeLifeAnswered      = errorCode("device_life_answered", "the life of device %s is no re-pairing waiting for an answer", "device")
	codeLifeNotRevivable  = errorCode("device_life_not_revivable", "life %d is not the last ended life of device %s", "life", "device")
	codeLifeNewNeedsMove  = errorCode("device_life_new_needs_move", "life new starts a life at a move of device %s to another room; give a room_id other than its room", "device")
	codeLifeUnanswered    = errorCode("device_life_unanswered", "device %s is a re-pairing waiting for an answer: answer it before a move starts a new life", "device")
	codeLifeNotStarted    = errorCode("device_life_not_started", "device %s moved, but its new life was not started: %s", "device", "reason")
	codeRestoreUnread     = errorCode("life_restore_unread", "the configuration of device %s has not been read yet: nothing can be compared", "device")
	codeReplacesUnknown   = errorCode("replaces_unknown", "no device life %s", "uuid")
	codeReplacesSelf      = errorCode("replaces_self", "device %s cannot replace itself", "device")
	codeReplacesSame      = errorCode("replaces_same_device", "device %s cannot replace a life of its own; revive it instead", "device")
	codeReplacesLoop      = errorCode("replaces_loop", "device %s replacing %s would make a loop", "device", "uuid")
	codeReplacesTaken     = errorCode("replaces_taken", "another device replaces %s already", "uuid")
	codeRestoreNoSource   = errorCode("life_restore_no_source", "device %s was neither revived nor replaces another: no settings to restore", "device")
	codeRestoreNoSettings = errorCode("life_restore_no_settings", "no stored backup holds the settings of %s", "uuid")
	codeRestoreTypes      = errorCode("life_restore_types_differ", "device %s is a %s, its predecessor a %s: the settings do not fit", "device", "type", "source_type")
	codeRestoreSame       = errorCode("life_restore_same", "device %s has its predecessor's settings already", "device")
)

// lifeView is a device's life in GET …/devices/{rf}.
type lifeView struct {
	UUID      string `json:"uuid"`
	Life      uint16 `json:"life"`
	StartedAt string `json:"started_at"`
	// Provisional says that the life is a re-pairing not yet answered
	// (POST …/life); Revivable, the ended life it may revive.
	Provisional bool           `json:"provisional,omitempty"`
	Revivable   *revivableView `json:"revivable,omitempty"`
	// Replaces is the uuid of the life of another device it replaces.
	Replaces string `json:"replaces,omitempty"`
}

// revivableView is the ended life a re-paired device may revive: its
// uuid, its number, the name the Cube last held for it and its end.
type revivableView struct {
	UUID    string `json:"uuid"`
	Life    uint16 `json:"life"`
	Name    string `json:"name"`
	EndedAt string `json:"ended_at"`
}

// lifeView reads a device's life from the store; nil without a store, or
// where the store has none.
func (s *Server) lifeView(ctx context.Context, rt *runtime, rf cube.RFAddress) *lifeView {
	st, id := rt.store, rt.storeID.Load()
	if st == nil || id == 0 {
		return nil
	}
	d, ok, err := st.DeviceByRF(ctx, id, rf.String())
	if err != nil {
		s.log.Error("device life not read", "cube", rt.cubeSerial(), "device", rf, "error", err)
		return nil
	}
	if !ok {
		return nil
	}
	return s.lifeOf(ctx, rt, d)
}

// lifeOf is a device life's view, its revivable life and its
// predecessor read from the store.
func (s *Server) lifeOf(ctx context.Context, rt *runtime, d store.Device) *lifeView {
	v := &lifeView{UUID: d.UUID, Life: d.Life, StartedAt: d.StartedAt, Provisional: d.Provisional}
	if last, ok, err := rt.store.RevivableLife(ctx, d); err != nil {
		s.log.Error("device life not read", "cube", rt.cubeSerial(), "device", d.RFAddress, "error", err)
	} else if ok {
		v.Revivable = &revivableView{UUID: last.UUID, Life: last.Life, Name: last.CubeName, EndedAt: last.EndedAt}
	}
	if d.ReplacesID != 0 {
		if pred, ok, err := rt.store.DeviceByID(ctx, d.ReplacesID); err != nil {
			s.log.Error("device life not read", "cube", rt.cubeSerial(), "device", d.RFAddress, "error", err)
		} else if ok {
			v.Replaces = pred.UUID
		}
	}
	return v
}

// deviceInputs is what the store's SyncDevices takes of the Cube's
// metadata: every device but the Cube itself.
func deviceInputs(md *cube.Metadata) []store.DeviceInput {
	var in []store.DeviceInput
	for _, d := range md.Devices {
		if d.RFAddress == cube.ZeroAddress {
			continue
		}
		in = append(in, store.DeviceInput{Serial: d.Serial, RFAddress: d.RFAddress.String(), Type: d.Type.String(), Name: d.Name, RoomID: d.RoomID})
	}
	return in
}

// reloadDevices reads the Cube's live device lives into the runtime's
// cache, after an answer changed them; the caller holds livesMu.
func (s *Server) reloadDevices(ctx context.Context, rt *runtime) {
	rows, err := rt.store.Devices(ctx, rt.storeID.Load())
	if err != nil {
		s.log.Error("device lives not read", "cube", rt.cubeSerial(), "error", err)
		return
	}
	rt.setDevices(rows)
}

// setDevices puts rows into the runtime's cache, by radio address.
func (rt *runtime) setDevices(rows []store.Device) {
	cache := make(map[string]store.Device, len(rows))
	for _, d := range rows {
		cache[d.RFAddress] = d
	}
	rt.devicesMu.Lock()
	rt.devices = cache
	rt.devicesMu.Unlock()
}

// liveDevice is the store's live life of the device a request names, a
// visible device of the Cube; 503 without a store, 409 where the store
// has none yet.
func (s *Server) liveDevice(r *http.Request, rt *runtime) (cube.RFAddress, *cube.DeviceConfig, store.Device, error) {
	if _, ok := virtualOf(rt, r.PathValue("rf")); ok {
		return 0, nil, store.Device{}, fail(http.StatusBadRequest, "a virtual wall thermostat is no device of the cube and has no life")
	}
	rf, c, err := s.visibleDevice(rt, r)
	if err != nil {
		return 0, nil, store.Device{}, err
	}
	st, id := rt.store, rt.storeID.Load()
	if st == nil || id == 0 {
		return 0, nil, store.Device{}, errNoHistory
	}
	d, ok, err := st.DeviceByRF(r.Context(), id, rf.String())
	if err != nil {
		return 0, nil, store.Device{}, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return 0, nil, store.Device{}, refuse(http.StatusConflict, codeLifeUnknown, rf.String())
	}
	return rf, c, d, nil
}

// lifeRequest is the body of POST …/devices/{rf}/life: one of revive,
// new and replaces.
type lifeRequest struct {
	Revive   *int    `json:"revive"`
	New      *bool   `json:"new"`
	Replaces *string `json:"replaces"`
}

// answerLife handles POST …/devices/{rf}/life. {"revive": <life>}
// continues the last ended life, which needs pair: the provisional row
// is marked merged_into it, a device_revived line is written and no
// line of the log changes. {"new": true} keeps the new life, which
// needs pair. {"replaces": "<uuid>"} links the life of another device
// it replaces and offers its name, labels and room, which needs
// structure. It answers the life as it is then.
func (s *Server) answerLife(w http.ResponseWriter, r *http.Request) error {
	rt, err := s.cube(r)
	if err != nil {
		return err
	}
	var req lifeRequest
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %v (want {\"revive\": <life>}, {\"new\": true} or {\"replaces\": \"<uuid>\"})", err)
	}
	// One JSON value and nothing after it.
	if err := dec.Decode(&struct{}{}); !errors.Is(err, io.EOF) {
		return fail(http.StatusBadRequest, "bad body: one JSON object, and nothing after it")
	}
	n := 0
	for _, set := range []bool{req.Revive != nil, req.New != nil, req.Replaces != nil} {
		if set {
			n++
		}
	}
	if n != 1 || req.New != nil && !*req.New {
		return fail(http.StatusBadRequest, "body must be one of {\"revive\": <life>}, {\"new\": true} and {\"replaces\": \"<uuid>\"}")
	}
	if req.Revive != nil && (*req.Revive < 0 || *req.Revive > store.MaxLife) {
		return fail(http.StatusBadRequest, "revive: a life is 0..%d", store.MaxLife)
	}
	// The route admits pair and structure; the body says which one is
	// needed: a re-pairing's answer is pair, a predecessor structure.
	need := "pair"
	if req.Replaces != nil {
		need = "structure"
	}
	if err := s.require(r, need); err != nil {
		return err
	}
	if req.Replaces != nil {
		u := strings.ToLower(strings.TrimSpace(*req.Replaces))
		if !lifeUUID.MatchString(u) {
			return fail(http.StatusBadRequest, "replaces: want a device life's uuid")
		}
		req.Replaces = &u
	}
	ctx := r.Context()
	rt.livesMu.Lock()
	defer rt.livesMu.Unlock()
	rf, _, d, err := s.liveDevice(r, rt)
	if err != nil {
		return err
	}
	st := rt.store
	answer := map[string]any{"ok": true}
	switch {
	case req.Revive != nil:
		revived, err := st.ReviveLife(ctx, d.ID, uint16(*req.Revive))
		switch {
		case errors.Is(err, store.ErrNotProvisional), errors.Is(err, store.ErrNotLive):
			return refuse(http.StatusConflict, codeLifeAnswered, rf.String())
		case errors.Is(err, store.ErrNotRevivable):
			return refuse(http.StatusConflict, codeLifeNotRevivable, *req.Revive, rf.String())
		case err != nil:
			return fail(http.StatusInternalServerError, "%v", err)
		}
		s.reloadDevices(ctx, rt)
		s.log.Info("device life revived", "cube", rt.cubeSerial(), "device", rf, "life", revived.Life, "remote", s.clientIP(r))
		s.emitBy(rt, event{Kind: "device_revived", Device: rf.String(), Serial: revived.Serial, Source: "device", Level: "info", Time: s.now(),
			userID: userIDOf(r), Summary: map[string]any{"uuid": revived.UUID, "life": revived.Life, "provisional": d.UUID}})
		d = revived
	case req.New != nil:
		answered, err := st.AnswerNewLife(ctx, d.ID)
		switch {
		case errors.Is(err, store.ErrNotProvisional), errors.Is(err, store.ErrNotLive):
			return refuse(http.StatusConflict, codeLifeAnswered, rf.String())
		case err != nil:
			return fail(http.StatusInternalServerError, "%v", err)
		}
		s.reloadDevices(ctx, rt)
		s.log.Info("device life kept as new", "cube", rt.cubeSerial(), "device", rf, "life", answered.Life, "remote", s.clientIP(r))
		d = answered
	default:
		linked, pred, err := st.SetReplaces(ctx, d.ID, *req.Replaces)
		switch {
		case errors.Is(err, store.ErrNoPredecessor):
			return refuse(http.StatusNotFound, codeReplacesUnknown, *req.Replaces)
		case errors.Is(err, store.ErrReplacesSelf):
			return refuse(http.StatusConflict, codeReplacesSelf, rf.String())
		case errors.Is(err, store.ErrReplacesSameDevice):
			return refuse(http.StatusConflict, codeReplacesSame, rf.String())
		case errors.Is(err, store.ErrReplacesLoop):
			return refuse(http.StatusConflict, codeReplacesLoop, rf.String(), *req.Replaces)
		case errors.Is(err, store.ErrReplacesTaken):
			return refuse(http.StatusConflict, codeReplacesTaken, *req.Replaces)
		case errors.Is(err, store.ErrNotLive):
			return refuse(http.StatusConflict, codeLifeUnknown, rf.String())
		case err != nil:
			return fail(http.StatusInternalServerError, "%v", err)
		}
		s.reloadDevices(ctx, rt)
		s.log.Info("device replaces another", "cube", rt.cubeSerial(), "device", rf, "replaces", pred.UUID, "remote", s.clientIP(r))
		answer["offer"] = s.offerOf(ctx, rt, pred)
		d = linked
	}
	answer["life"] = s.lifeOf(ctx, rt, d)
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// offerView is what a replacing device is offered of its predecessor:
// its name, its labels (none until labels exist, AP Apartments v1.1,
// Block 5) and its room, where the room is still there.
type offerView struct {
	UUID   string     `json:"uuid"`
	Name   string     `json:"name"`
	Type   string     `json:"type"`
	Labels []string   `json:"labels"`
	Room   *offerRoom `json:"room,omitempty"`
}

// offerRoom is a predecessor's room: its Cube's serial, its number and
// its uid.
type offerRoom struct {
	Cube   string `json:"cube"`
	RoomID uint8  `json:"room_id"`
	UID    string `json:"room_uid"`
}

// offerOf is the offer of a predecessor's name, labels and room.
func (s *Server) offerOf(ctx context.Context, rt *runtime, pred store.Device) offerView {
	v := offerView{UUID: pred.UUID, Name: pred.CubeName, Type: pred.Type, Labels: []string{}}
	if pred.RoomID == 0 {
		return v
	}
	room, ok, err := rt.store.RoomByRowID(ctx, pred.RoomID)
	if err != nil {
		s.log.Error("predecessor's room not read", "cube", rt.cubeSerial(), "error", err)
		return v
	}
	if !ok {
		return v
	}
	c, ok, err := rt.store.CubeByID(ctx, room.CubeID)
	if err != nil {
		s.log.Error("predecessor's cube not read", "cube", rt.cubeSerial(), "error", err)
		return v
	}
	if !ok {
		return v
	}
	v.Room = &offerRoom{Cube: c.Serial, RoomID: room.RoomID, UID: room.UUID}
	return v
}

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
	a := &repairAction{name: "life_restore", device: c.RFAddress, rooms: []uint8{room}, reread: []cube.RFAddress{c.RFAddress}, details: from, notes: notes}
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

// restoreNothing is the refusal of a restore whose plan has nothing to
// send: the device has its predecessor's settings already
// (life_restore_same), unless the planner noted something of the device,
// which it does where it could not compare its settings
// (life_restore_unread).
func restoreNothing(notes []string, rf cube.RFAddress) error {
	if len(notes) > 0 {
		return refuse(http.StatusConflict, codeRestoreUnread, rf.String())
	}
	return refuse(http.StatusConflict, codeRestoreSame, rf.String())
}

// settingsOf finds the settings of a life's source: the C line of the
// predecessor where it is a live device of a served Cube, else the
// newest stored backup of its Cube taken before src.Before that holds a
// thermostat of its serial. It returns them with what the preview says
// of where they came from.
func (s *Server) settingsOf(ctx context.Context, src store.LifeSource) (backup.Device, map[string]any, error) {
	p := src.Device
	if !src.Revived && p.EndedAt == "" && p.MergedInto == 0 {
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

// runtimeOfRow is the runtime of the Cube of store row id, nil for one
// the server does not serve.
func (s *Server) runtimeOfRow(id int64) *runtime {
	s.mu.RLock()
	defer s.mu.RUnlock()
	for _, rt := range s.cubes {
		if rt.storeID.Load() == id {
			return rt
		}
	}
	return nil
}

// lifeOnMove reads the life of PUT …/devices/{rf}: "keep" (the
// default) or "new", which ends the device's life at the move and
// starts its next one in the new room. life goes with a room_id of a
// room, 1..255: a move. It returns whether the move starts a new life.
func lifeOnMove(life *string, roomID *int) (bool, error) {
	if life == nil {
		return false, nil
	}
	newLife := false
	switch *life {
	case "keep":
	case "new":
		newLife = true
	default:
		return false, fail(http.StatusBadRequest, "life must be \"keep\" or \"new\"")
	}
	if roomID == nil {
		return false, fail(http.StatusBadRequest, "life goes with room_id: it answers a move")
	}
	if newLife && (*roomID < 1 || *roomID > 255) {
		return false, fail(http.StatusBadRequest, "life new needs a room_id of a room, 1..255: the new life starts there")
	}
	return newLife, nil
}

// prepareLifeOnMove checks a move answered "new" before anything is
// sent, under the Cube's structure lock: a move of a device the
// metadata lists, md.Devices[idx], to another room than its own, whose
// life the store keeps, answered (a re-pairing waiting for an answer is
// refused, device_life_unanswered). It returns the life the move ends.
func (s *Server) prepareLifeOnMove(ctx context.Context, rt *runtime, md *cube.Metadata, idx int, rf cube.RFAddress, roomID int) (store.Device, error) {
	if idx < 0 || roomID == int(md.Devices[idx].RoomID) {
		return store.Device{}, refuse(http.StatusConflict, codeLifeNewNeedsMove, rf.String())
	}
	st, id := rt.store, rt.storeID.Load()
	if st == nil || id == 0 {
		return store.Device{}, errNoHistory
	}
	d, ok, err := st.DeviceByRF(ctx, id, rf.String())
	if err != nil {
		return store.Device{}, fail(http.StatusInternalServerError, "%v", err)
	}
	if !ok {
		return store.Device{}, refuse(http.StatusConflict, codeLifeUnknown, rf.String())
	}
	if d.Provisional {
		return store.Device{}, refuse(http.StatusConflict, codeLifeUnanswered, rf.String())
	}
	return d, nil
}

// finishLifeOnMove ends the device's life d and starts its next one
// once a move answered "new" went through (room, the room it put the
// device into; 0 where it stayed): the life it had keeps its room from
// before, the new one takes the new room. The answer gets the new
// life's uuid as life; where it could not be started, the move having
// gone through, life_error with its code (device_life_not_started), so
// that a client never takes the move for a new life.
func (s *Server) finishLifeOnMove(ctx context.Context, rt *runtime, rf cube.RFAddress, d store.Device, room uint8, answer map[string]any) {
	uuid, err := s.newLifeOnMove(ctx, rt, d, room)
	if err != nil {
		s.log.Error("device life not started at a move", "cube", rt.cubeSerial(), "device", rf, "error", err)
		why := refuse(http.StatusConflict, codeLifeNotStarted, rf.String(), lifeNotStartedReason(err))
		code, params := codeOf(why)
		answer["life_error"] = map[string]any{"code": code, "error": why.Error(), "params": params}
		return
	}
	answer["life"] = uuid
}

// errRoomStayed is a move answered "new" whose room stayed.
var errRoomStayed = errors.New("the device stayed in its room")

// lifeNotStartedReason is why a new life was not started, in words.
func lifeNotStartedReason(err error) string {
	switch {
	case errors.Is(err, errRoomStayed):
		return "it stayed in its room"
	case errors.Is(err, store.ErrNotLive), errors.Is(err, store.ErrNoDevice):
		return "its life ended or changed meanwhile"
	case errors.Is(err, store.ErrUnanswered):
		return "it is a re-pairing waiting for an answer"
	default:
		return "the store did not take it"
	}
}

// newLifeOnMove ends the device's life and starts its next one after a
// move answered "new" (PUT …/devices/{rf} with "life": "new"): the life
// it had before keeps its room, before, the new one takes the room the
// move put it into. It returns the new life's uuid.
func (s *Server) newLifeOnMove(ctx context.Context, rt *runtime, d store.Device, room uint8) (string, error) {
	if room == 0 {
		return "", fmt.Errorf("device %s: new life: %w", d.RFAddress, errRoomStayed)
	}
	rt.livesMu.Lock()
	defer rt.livesMu.Unlock()
	nd, err := rt.store.NewLifeOnMove(ctx, d.ID, d.RoomID, rt.roomRowID(room))
	if err != nil {
		return "", fmt.Errorf("device %s: new life: %w", d.RFAddress, err)
	}
	s.reloadDevices(ctx, rt)
	s.log.Info("device life started at a move", "cube", rt.cubeSerial(), "device", d.RFAddress, "life", nd.Life, "room", room)
	return nd.UUID, nil
}
