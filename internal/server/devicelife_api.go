// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// Device lives in the API (AP Apartments v1.1, Block 2; docs/api-v1.md,
// "Device lives"): a device's life as GET …/devices/{rf} shows it, and
// the answer to a re-pairing (POST …/devices/{rf}/life: revive the last
// ended life, keep the new one, or name the device it replaces). The
// restore of the predecessor's settings is devicelife_restore.go, the
// replacement of an active predecessor devicelife_replace.go (AP
// Apartments v1.2, Block 2a). A move between rooms answered "new" is
// PUT …/devices/{rf} with "life": "new" (config_api.go).

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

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
	codeReplacesOtherType = errorCode("replaces_other_type", "device %s is a %s and cannot replace a %s: a device replaces only a device of its own type", "device", "type", "predecessor_type")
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
	// Restorable says that a restore of settings has a source: the
	// predecessor it replaces, or the life it revived (LifeSourceOf).
	Restorable bool `json:"restorable"`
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
	if _, ok, err := rt.store.LifeSourceOf(ctx, d); err != nil {
		s.log.Error("device life not read", "cube", rt.cubeSerial(), "device", d.RFAddress, "error", err)
	} else {
		v.Restorable = ok
	}
	return v
}

// deviceInputs is what the store's SyncDevices takes of the Cube's
// metadata: every device but the Cube itself, each saying whether the
// Cube's visible list leaves it out (hidden: the hidden list and the
// hidden room, view.Hidden), and whether a replacement parked it in room
// 0 (parkedEntry, T2), whose row then keeps the name and the room it had.
func deviceInputs(md *cube.Metadata, hidden map[cube.RFAddress]bool) []store.DeviceInput {
	var in []store.DeviceInput
	for _, d := range md.Devices {
		if d.RFAddress == cube.ZeroAddress {
			continue
		}
		in = append(in, store.DeviceInput{Serial: d.Serial, RFAddress: d.RFAddress.String(), Type: d.Type.String(), Name: d.Name, RoomID: d.RoomID,
			Hidden: hidden[d.RFAddress] || d.RoomID == cube.HiddenRoom, Parked: parkedEntry(d)})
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

// setDevices puts rows into the runtime's cache, by radio address, and
// drops the failed moves of lives that are not among them (pruneMoves);
// the caller holds livesMu, as the sync and every reload do.
func (rt *runtime) setDevices(rows []store.Device) {
	rt.pruneMoves(rows)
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
// needs pair; for an answered life it starts the next life of a move
// answered "new" that went through and whose new life the store refused
// (life_error, reason store), as that move does, which needs structure
// (S2, D49-A); where the server remembers no such move it is
// device_life_answered, for a caller with pair or structure. {"replaces": "<uuid>"} links the life of another device
// it replaces, ended or hidden, ends a hidden one's life, writes a
// device_replaces line and offers its name, labels and room, which
// needs structure; an active predecessor is refused for the
// replacement's route (devicelife_replace.go). It answers the life as
// it is then.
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
	// A {"new": true} needs pair for a re-pairing and structure for the
	// retry of a move, which the life says: it is decided below, once the
	// life is read (no refusal for a missing capability answers where
	// "answered" would).
	switch {
	case req.Replaces != nil:
		if err := s.require(r, "structure"); err != nil {
			return err
		}
	case req.New == nil:
		if err := s.require(r, "pair"); err != nil {
			return err
		}
	}
	if req.Replaces != nil {
		u := strings.ToLower(strings.TrimSpace(*req.Replaces))
		if !lifeUUID.MatchString(u) {
			return fail(http.StatusBadRequest, "replaces: want a device life's uuid")
		}
		req.Replaces = &u
	}
	ctx := r.Context()
	// A {"new": true} on an answered life retries a move: it is serialised
	// with the moves and replacements of the Cube by its structure lock,
	// taken before livesMu as they take it, and only where the server
	// remembers a move of this life; any other answer (409
	// device_life_answered) does not wait for a run that holds the lock.
	// Whether it does is read before, and again under livesMu.
	structured := false
	if req.New != nil {
		if _, _, d0, err := s.liveDevice(r, rt); err == nil && !d0.Provisional && rt.movePending(d0) {
			lctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
			defer cancel()
			unlock, err := rt.lockStructure(lctx)
			if err != nil {
				return err
			}
			defer unlock()
			structured = true
		}
	}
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
		labelsChanged()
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
	case req.New != nil && !d.Provisional:
		// An answered life: a new one starts only where the server
		// remembers a move of this life whose new life was not started
		// (life_error, reason store) and the Cube still lists the device in
		// the room it went into (S2, D49-A); else it is answered, for a
		// caller with pair or structure. The move needed structure, so does
		// this.
		mv, known := rt.failedMoves[d.ID]
		if known && mv.uuid != d.UUID {
			delete(rt.failedMoves, d.ID)
			known = false
		}
		if !known || !structured {
			if p := principalOf(r); !p.has("pair") && !p.has("structure") {
				return s.require(r, "pair")
			}
			return refuse(http.StatusConflict, codeLifeAnswered, rf.String())
		}
		if err := s.require(r, "structure"); err != nil {
			return err
		}
		md := rt.client.Snapshot().Metadata()
		if md == nil {
			return refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
		}
		if !slices.ContainsFunc(md.Devices, func(m cube.DeviceMeta) bool { return m.RFAddress == rf && m.RoomID == mv.room }) {
			// not the Cube's, so no longer so: the device moved again
			delete(rt.failedMoves, d.ID)
			return refuse(http.StatusConflict, codeLifeAnswered, rf.String())
		}
		// the rooms' rows as they are now; a room whose row is not known
		// yet (the Cube's list not read again) is tried again, the move
		// kept
		from, to := rt.roomRow(mv.left), rt.roomRow(mv.room)
		if to == 0 || mv.left != 0 && from == 0 {
			return refuse(http.StatusServiceUnavailable, codeCubeNotConnectedYet)
		}
		started, err := s.newLifeAfterMove(ctx, rt, rf, d, from, to)
		if err != nil {
			return err
		}
		s.log.Info("device life started after a move", "cube", rt.cubeSerial(), "device", rf, "life", started.Life, "remote", s.clientIP(r))
		d = started
	case req.New != nil:
		if err := s.require(r, "pair"); err != nil {
			return err
		}
		answered, err := st.AnswerNewLife(ctx, d.ID)
		labelsChanged()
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
		// An ended or a hidden predecessor; an active one goes through
		// the replacement's route (devicelife_replace.go).
		linked, pred, err := s.answerReplaces(r, rt, rf, d, *req.Replaces)
		if err != nil {
			return err
		}
		answer["offer"] = s.offerOf(ctx, rt, pred)
		d = linked
	}
	answer["life"] = s.lifeOf(ctx, rt, d)
	writeJSON(w, http.StatusOK, answer)
	return nil
}

// failedMove is a move answered "new" whose new life was not started for
// the reason store: the uuid of the life that moved, and the numbers of
// the rooms it left (as the Cube had it before the move) and went into.
// The Cube's list says whether the device is still in the room it went
// into, and the store's rows of the rooms are looked up when the new life
// is started: the store's row of the device lags where the store failed.
type failedMove struct {
	uuid       string
	left, room uint8
}

// movePending says whether the server remembers a move of the life d
// whose new life was not started; the caller does not hold livesMu.
func (rt *runtime) movePending(d store.Device) bool {
	rt.livesMu.Lock()
	defer rt.livesMu.Unlock()
	mv, ok := rt.failedMoves[d.ID]
	return ok && mv.uuid == d.UUID
}

// forgetMove forgets the failed move of the device life id; the caller
// does not hold livesMu.
func (rt *runtime) forgetMove(id int64) {
	rt.livesMu.Lock()
	delete(rt.failedMoves, id)
	rt.livesMu.Unlock()
}

// pruneMoves drops the failed moves of lives that are no longer the live
// rows says: a life ended, replaced or removed, or a row id another life
// has (devices.id is not AUTOINCREMENT, and a restore or a revival
// brings one back), by the life's uuid too. The caller holds livesMu.
func (rt *runtime) pruneMoves(live []store.Device) {
	for id, mv := range rt.failedMoves {
		if !slices.ContainsFunc(live, func(d store.Device) bool { return d.ID == id && d.UUID == mv.uuid }) {
			delete(rt.failedMoves, id)
		}
	}
}

// newLifeAfterMove starts the next life of an answered life d after the
// move the server remembers (S2, D49-A): the life it had ends in the room
// the move left, the new one starts in the room it went into, as a move
// answered "new" does, and the memory of the move goes. A life that
// ended or changed meanwhile is refused as answered (device_life_answered).
// The caller holds livesMu.
func (s *Server) newLifeAfterMove(ctx context.Context, rt *runtime, rf cube.RFAddress, d store.Device, from, to int64) (store.Device, error) {
	nd, err := rt.store.NewLifeOnMove(ctx, d.ID, from, to)
	labelsChanged()
	switch {
	case errors.Is(err, store.ErrNotLive), errors.Is(err, store.ErrNoDevice), errors.Is(err, store.ErrUnanswered):
		delete(rt.failedMoves, d.ID)
		return store.Device{}, refuse(http.StatusConflict, codeLifeAnswered, rf.String())
	case err != nil:
		return store.Device{}, fail(http.StatusInternalServerError, "%v", err)
	}
	delete(rt.failedMoves, d.ID)
	s.reloadDevices(ctx, rt)
	return nd, nil
}

// offerView is what a replacing device is offered of its predecessor:
// its name, its labels (AP Apartments v1.4, Block 5) and its room, where the room is still there, null where not;
// and Applied, the parts a replacement's run applies (D25): the name,
// and the room where there is one; none for POST …/life's link.
type offerView struct {
	UUID    string       `json:"uuid"`
	Name    string       `json:"name"`
	Type    string       `json:"type"`
	Labels  []offerLabel `json:"labels"`
	Room    *offerRoom   `json:"room"`
	Applied []string     `json:"applied"`
}

// offerLabel is one of a predecessor's labels: its language, default for
// none, and its text.
type offerLabel struct {
	Language string `json:"language"`
	Label    string `json:"label"`
}

// offerLabels are a predecessor's labels, by language; none, not null,
// where it has none or the server has no store.
func (s *Server) offerLabels(ctx context.Context, pred store.Device) []offerLabel {
	out := []offerLabel{}
	if s.opts.Store == nil {
		return out
	}
	labels, err := s.opts.Store.Labels(ctx, store.LabelDevice, pred.ID)
	if err != nil {
		s.log.Error("predecessor's labels not read", "error", err)
		return out
	}
	for _, lang := range append([]string{""}, store.LabelLanguages...) {
		if label, ok := labels[lang]; ok {
			out = append(out, offerLabel{Language: languageName(lang), Label: label})
		}
	}
	return out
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
	return offerView{UUID: pred.UUID, Name: pred.CubeName, Type: pred.Type, Labels: s.offerLabels(ctx, pred), Applied: []string{}, Room: s.roomRef(ctx, rt, pred.RoomID)}
}

// roomRef is the room of store row id as a life shows it: its Cube's
// serial, its number and its uid; nil for none, or where the room is
// gone.
func (s *Server) roomRef(ctx context.Context, rt *runtime, id int64) *offerRoom {
	if id == 0 {
		return nil
	}
	room, ok, err := rt.store.RoomByRowID(ctx, id)
	if err != nil {
		s.log.Error("room of a life not read", "cube", rt.cubeSerial(), "error", err)
		return nil
	}
	if !ok {
		return nil
	}
	c, ok, err := rt.store.CubeByID(ctx, room.CubeID)
	if err != nil {
		s.log.Error("cube of a life's room not read", "cube", rt.cubeSerial(), "error", err)
		return nil
	}
	if !ok {
		return nil
	}
	return &offerRoom{Cube: c.Serial, RoomID: room.RoomID, UID: room.UUID}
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
// newRoom says the body has room_name in place of room_id: a move into a
// room made with it.
func lifeOnMove(life *string, roomID *int, newRoom bool) (bool, error) {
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
	if roomID == nil && !newRoom {
		return false, fail(http.StatusBadRequest, "life goes with room_id: it answers a move")
	}
	if newLife && !newRoom && (*roomID < 1 || *roomID > 255) {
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
// once a move answered "new" went through (left, the room the Cube had
// it in before; room, the room it put the device into; 0 where it
// stayed): the life it had keeps its room from
// before, the new one takes the new room. The answer gets the new
// life's uuid as life; where it could not be started, the move having
// gone through, life_error with its code (device_life_not_started), so
// that a client never takes the move for a new life.
func (s *Server) finishLifeOnMove(ctx context.Context, rt *runtime, rf cube.RFAddress, d store.Device, left, room uint8, answer map[string]any) {
	uuid, err := s.newLifeOnMove(ctx, rt, d, room)
	if err != nil {
		s.log.Error("device life not started at a move", "cube", rt.cubeSerial(), "device", rf, "error", err)
		reason := lifeNotStartedReason(err)
		if reason == "store" {
			// The store did not take it: the retry (POST …/life, new) knows
			// the rooms, until the server restarts or the device moves again.
			rt.livesMu.Lock()
			if rt.failedMoves == nil {
				rt.failedMoves = map[int64]failedMove{}
			}
			rt.failedMoves[d.ID] = failedMove{uuid: d.UUID, left: left, room: room}
			rt.livesMu.Unlock()
		}
		why := refuse(http.StatusConflict, codeLifeNotStarted, rf.String(), reason)
		code, params := codeOf(why)
		answer["life_error"] = map[string]any{"code": code, "error": why.Error(), "params": params}
		return
	}
	answer["life"] = uuid
}

// errRoomStayed is a move answered "new" whose room stayed.
var errRoomStayed = errors.New("the device stayed in its room")

// lifeNotStartedReason is why a new life was not started, as a token
// the page says in its words, err.device_life_not_started.<token> (S1):
// stayed, it stayed in its room; ended, its life ended or changed
// meanwhile; unanswered, it is a re-pairing waiting for an answer; store,
// the store did not take it.
func lifeNotStartedReason(err error) string {
	switch {
	case errors.Is(err, errRoomStayed):
		return "stayed"
	case errors.Is(err, store.ErrNotLive), errors.Is(err, store.ErrNoDevice):
		return "ended"
	case errors.Is(err, store.ErrUnanswered):
		return "unanswered"
	default:
		return "store"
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
	nd, err := rt.store.NewLifeOnMove(ctx, d.ID, d.RoomID, rt.roomRow(room))
	labelsChanged()
	if err != nil {
		return "", fmt.Errorf("device %s: new life: %w", d.RFAddress, err)
	}
	s.reloadDevices(ctx, rt)
	s.log.Info("device life started at a move", "cube", rt.cubeSerial(), "device", d.RFAddress, "life", nd.Life, "room", room)
	return nd.UUID, nil
}
