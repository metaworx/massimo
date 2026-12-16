// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The replacement of a device (AP Apartments v1.2, Block 2a, D24, D25,
// R11, R15; docs/api-v1.md, "Device lives"): a link to the predecessor a
// device replaces ends the predecessor's life. An ended predecessor is
// linked as it is; a hidden one, an open life the Cube's visible list
// does not show, is linked and its life ended without a line sent; both
// by POST …/devices/{rf}/life with replaces. An active one, an open,
// answered life in its Cube's visible list, is first taken out of its
// room into room 0 and kept paired, or unpaired from the Cube, a radio
// write with its preview, its cost and its plan: GET and POST
// …/devices/{rf}/life/replace, through the repairs' preview and run. That
// route also gives the new device the predecessor's name and room, for a
// predecessor of any state that may be replaced, and completes a removal
// that stopped after its t:. Each link writes a device_replaces line. The
// predecessor's states and steps are devicelife_predecessor.go.

import (
	"context"
	"errors"
	"net/http"
	"slices"
	"strconv"
	"strings"

	"go.metaworx.ch/massimo/internal/cubeio"
	"go.metaworx.ch/massimo/internal/protocol/cube"
	"go.metaworx.ch/massimo/internal/store"
)

// The refusals of a replacement (AP Apartments v1.2, Block 2a).
var (
	codeReplacesOtherCube   = errorCode("replaces_other_cube_same_device", "device %s cannot replace a life of its own on another cube: the lives of different cubes are kept apart", "device")
	codeReplacesUnanswered  = errorCode("replaces_unanswered", "the predecessor %s is a re-pairing waiting for an answer: answer it first", "uuid")
	codeReplacesActiveOther = errorCode("replaces_active_other_cube", "the predecessor %s is active on cube %s: take it out of its room or remove it there first", "uuid", "cube")
	codeReplacesChoiceNeed  = errorCode("replaces_choice_needed", "the predecessor %s is still in the cube's list: give predecessor as one of %s", "uuid", "choices")
	codeReplacesChoiceUnuse = errorCode("replaces_choice_unused", "the predecessor %s is %s: there is nothing to choose for it, leave predecessor out", "uuid", "state")
	codeReplacesNeedPreview = errorCode("replaces_needs_preview", "the predecessor %s is still in the cube's list: replace it through %s", "uuid", "route")
	codeReplacesUnparkable  = errorCode("replaces_unparkable", "the predecessor %s is a %s, which has no name to be parked under in room 0: remove it from the cube instead", "device", "type")
)

// The choices for an active predecessor (D24.2): out of its room into
// room 0, kept paired; or off the Cube.
var replaceChoices = []string{store.ReplacedRoom0, store.ReplacedRemove}

// replaceRoute is the replacement's route, as replaces_needs_preview
// names it.
const replaceRoute = "GET/POST /api/v1/cubes/{sn}/devices/{rf}/life/replace?replaces=<uuid>&predecessor=room0|remove"

// replacesRefusal is the refusal of a store's error of a replacement:
// rf the replacing device, uuid the predecessor's.
func replacesRefusal(err error, rf cube.RFAddress, uuid string) error {
	switch {
	case errors.Is(err, store.ErrNoPredecessor):
		return refuse(http.StatusNotFound, codeReplacesUnknown, uuid)
	case errors.Is(err, store.ErrReplacesSelf):
		return refuse(http.StatusConflict, codeReplacesSelf, rf.String())
	case errors.Is(err, store.ErrReplacesSameDevice):
		return refuse(http.StatusConflict, codeReplacesSame, rf.String())
	case errors.Is(err, store.ErrReplacesOtherCube):
		return refuse(http.StatusConflict, codeReplacesOtherCube, rf.String())
	case errors.Is(err, store.ErrReplacesOtherType):
		var te *store.ReplacesTypeError
		if errors.As(err, &te) {
			return refuse(http.StatusConflict, codeReplacesOtherType, rf.String(), te.Type, te.Predecessor)
		}
		return refuse(http.StatusConflict, codeReplacesOtherType, rf.String(), "", "")
	case errors.Is(err, store.ErrReplacesLoop):
		return refuse(http.StatusConflict, codeReplacesLoop, rf.String(), uuid)
	case errors.Is(err, store.ErrReplacesTaken):
		return refuse(http.StatusConflict, codeReplacesTaken, uuid)
	case errors.Is(err, store.ErrPredecessorUnanswered):
		return refuse(http.StatusConflict, codeReplacesUnanswered, uuid)
	case errors.Is(err, store.ErrNotLive), errors.Is(err, store.ErrNoDevice):
		return refuse(http.StatusConflict, codeLifeUnknown, rf.String())
	default:
		return fail(http.StatusInternalServerError, "%v", err)
	}
}

// replacesRow is the device_replaces line of a link (R15): the device,
// its new life's uuid, the predecessor's uuid and serial, and how the
// predecessor was replaced.
func (s *Server) replacesRow(r *http.Request, rt *runtime, rf cube.RFAddress, d, pred store.Device, as string) {
	s.log.Info("device replaces another", "cube", rt.cubeSerial(), "device", rf, "replaces", pred.UUID, "predecessor", as, "remote", s.clientIP(r))
	s.emitBy(rt, event{Kind: "device_replaces", Device: rf.String(), Serial: d.Serial, Source: "device", Level: "info", Time: s.now(),
		userID: userIDOf(r), Summary: map[string]any{"uuid": d.UUID, "replaces": pred.UUID, "replaces_serial": pred.Serial, "predecessor": as}})
}

// linkReplaces links the live life d of rf to the predecessor of uuid
// and ends the predecessor's life as end says, under livesMu, reloads
// the caches of both Cubes, and writes the device_replaces line. recheck,
// where given, runs under livesMu just before the link: it refuses, or
// gives the end the link writes in place of end (answerReplaces). It
// returns the life and the predecessor as it was.
func (s *Server) linkReplaces(r *http.Request, rt *runtime, rf cube.RFAddress, d store.Device, uuid string, end store.ReplaceEnd,
	recheck func(context.Context) (store.ReplaceEnd, error)) (store.Device, store.Device, error) {
	ctx := r.Context()
	rt.livesMu.Lock()
	var linked, pred store.Device
	var err error
	if recheck != nil {
		end, err = recheck(ctx)
	}
	if err == nil {
		if linked, pred, err = rt.store.SetReplaces(ctx, d.ID, uuid, end); err == nil {
			labelsChanged()
			// the replacing device's life is a new start: the move the
			// server remembered of it (S2, D49-A) is gone before anything
			// else can take livesMu
			delete(rt.failedMoves, linked.ID)
			s.reloadDevices(ctx, rt)
		} else {
			err = replacesRefusal(err, rf, uuid)
		}
	}
	rt.livesMu.Unlock()
	if err != nil {
		return store.Device{}, store.Device{}, err
	}
	if pred.CubeID != rt.storeID.Load() {
		if prt := s.runtimeOfRow(pred.CubeID); prt != nil {
			prt.livesMu.Lock()
			s.reloadDevices(ctx, prt)
			prt.livesMu.Unlock()
		}
	}
	// a life that was replaced ends: the move the server remembered of it
	// is gone too (pruneMoves does it at the reload, this at once)
	if prt := s.runtimeOfRow(pred.CubeID); prt != nil {
		prt.forgetMove(pred.ID)
	}
	s.replacesRow(r, rt, rf, linked, pred, end.As)
	// The predecessor's Cube's cache follows its ended life; a return
	// comes once the list shows it outside room 0 (devices.go).
	if prt := s.runtimeOfRow(pred.CubeID); prt != nil {
		s.syncDevices(ctx, prt)
	}
	return linked, pred, nil
}

// answerReplaces is POST …/life's {"replaces": uuid} (AP Apartments
// v1.2, Block 2a, step 5): an ended predecessor is linked, a hidden one
// linked and its life ended (D24.6); an active one, or an unpaired one,
// is refused, replaces_needs_preview, for the replacement's route, and
// one active on another Cube with replaces_active_other_cube. The caller
// holds livesMu; this releases it for the link, which takes it again and
// classifies the predecessor once more before it (T6).
func (s *Server) answerReplaces(r *http.Request, rt *runtime, rf cube.RFAddress, d store.Device, uuid string) (store.Device, store.Device, error) {
	classify := func(ctx context.Context) (store.ReplaceEnd, error) {
		pred, err := rt.store.CheckReplaces(ctx, d.ID, uuid)
		if err != nil {
			return store.ReplaceEnd{}, replacesRefusal(err, rf, uuid)
		}
		state, prt, err := s.predecessorState(rt, pred)
		if err != nil {
			return store.ReplaceEnd{}, err
		}
		switch state {
		case predActive, predUnpaired, predHiddenInRoom:
			return store.ReplaceEnd{}, refuse(http.StatusConflict, codeReplacesNeedPreview, uuid, replaceRoute)
		case predActiveOther:
			return store.ReplaceEnd{}, refuse(http.StatusConflict, codeReplacesActiveOther, uuid, prt.cubeSerial())
		case predHidden:
			return store.ReplaceEnd{As: store.ReplacedHidden, KeepRoom: true}, nil
		}
		return store.ReplaceEnd{As: store.ReplacedEnded}, nil
	}
	end, err := classify(r.Context())
	if err != nil {
		return store.Device{}, store.Device{}, err
	}
	rt.livesMu.Unlock()
	defer rt.livesMu.Lock()
	// Between the two, without livesMu, the predecessor may be shown
	// again: by a change of the hidden list (applyCube) or by the Cube's
	// own pairing. So it is classified again under livesMu, just before
	// the link, and one that became active, or unpaired, goes through the
	// replacement's route. The structure lock is not taken: livesMu is
	// held here, and a replacement's run takes the structure lock first,
	// then livesMu. What remains is the window between that check and the
	// link, in which no sync runs; the device shown again then is linked
	// as hidden, and the sync after the link, which sees it visible,
	// writes device_returned for it (devices.go), the alert that covers
	// it.
	return s.linkReplaces(r, rt, rf, d, uuid, end, classify)
}

// replaceRequest reads the replacement's query: replaces, the
// predecessor's uuid, and predecessor, the choice for an active one.
func replaceRequest(r *http.Request) (uuid, choice string, err error) {
	q := r.URL.Query()
	uuid = strings.ToLower(strings.TrimSpace(q.Get("replaces")))
	if !lifeUUID.MatchString(uuid) {
		return "", "", fail(http.StatusBadRequest, "replaces: want a device life's uuid")
	}
	choice = q.Get("predecessor")
	if choice != "" && !slices.Contains(replaceChoices, choice) {
		return "", "", fail(http.StatusBadRequest, "predecessor must be %s", strings.Join(replaceChoices, " or "))
	}
	return uuid, choice, nil
}

// buildReplace is the replacement of a predecessor by the device the
// route names, as a repair is built (AP Apartments v1.2, Block 2a, step
// 5): for an active predecessor, by the choice, its move into room 0 or
// its removal (predecessorSteps), and for an unpaired one the rest of
// its removal; then the new device's move into the predecessor's room
// where it had one on this Cube (the shared move path, planDeviceMove) and the
// predecessor's name (D24.3), in the one metadata write at the end. Once
// the run's writes went through, the link and the end of the
// predecessor's life are written in one transaction (D24.1). A second
// wall thermostat in the room is refused before anything is sent. The
// plan's hash covers what the run writes to the store and the metadata's
// outcome too (bind, T1), so that a plan holds only for the inputs it was
// shown with, also where nothing is sent.
func (s *Server) buildReplace(r *http.Request, rt *runtime) (*repairAction, error) {
	uuid, choice, err := replaceRequest(r)
	if err != nil {
		return nil, err
	}
	c, listed, md, err := s.repairDevice(r, rt)
	if err != nil {
		return nil, err
	}
	rf := c.RFAddress
	_, _, d, err := s.liveDevice(r, rt)
	if err != nil {
		return nil, err
	}
	ctx := r.Context()
	pred, err := rt.store.CheckReplaces(ctx, d.ID, uuid)
	if err != nil {
		return nil, replacesRefusal(err, rf, uuid)
	}
	state, prt, err := s.predecessorState(rt, pred)
	if err != nil {
		return nil, err
	}
	switch {
	case state == predActiveOther:
		return nil, refuse(http.StatusConflict, codeReplacesActiveOther, uuid, prt.cubeSerial())
	case (state == predActive || state == predHiddenInRoom) && choice == "":
		return nil, refuse(http.StatusBadRequest, codeReplacesChoiceNeed, uuid, replaceChoices)
	case state == predUnpaired && choice != store.ReplacedRemove:
		// Its removal stopped after the t:; only the removal completes it.
		return nil, refuse(http.StatusBadRequest, codeReplacesChoiceNeed, uuid, []string{store.ReplacedRemove})
	case state != predActive && state != predHiddenInRoom && state != predUnpaired && choice != "":
		return nil, refuse(http.StatusBadRequest, codeReplacesChoiceUnuse, uuid, state)
	}
	cp := *md
	cp.Rooms = append([]cube.RoomMeta(nil), md.Rooms...)
	cp.Devices = append([]cube.DeviceMeta(nil), md.Devices...)
	a := &repairAction{name: "replace", device: rf, reread: []cube.RFAddress{rf}, structure: true, afterWhat: "link the predecessor and end its life",
		left: leftUnchanged, details: map[string]any{}}
	end := store.ReplaceEnd{As: state, KeepRoom: true}
	name, room := pred.CubeName, uint8(0) // the predecessor's name, and its room on this Cube
	if state == predActive || state == predHiddenInRoom || state == predUnpaired {
		if name, room, end, err = s.predecessorSteps(ctx, a, rt, pred, choice, &cp); err != nil {
			return nil, err
		}
		a.untested = true
		a.notes = append(a.notes, "not yet run on hardware: the predecessor's step, out of its room into room 0 or off the cube, "+
			"the new device's move into the predecessor's room after it, and the one write of the room and device list with the rooms' masters; "+
			"a run that stops halfway says what it left (cube_changed, predecessor_left), and its preview, asked for again, completes it")
	} else if room, err = s.roomOnCube(ctx, rt, md, pred.RoomID); err != nil {
		return nil, err
	}
	predRoom := room // the predecessor's room, the hidden one too
	if room == cube.HiddenRoom {
		room = 0
	}
	name = strings.TrimSpace(name)
	if err := s.placeReplacing(a, rt, c, listed, &cp, name, room); err != nil {
		return nil, err
	}
	// The room the predecessor left is settled over the room as the one
	// write leaves it: a WT that replaces the room's WT master takes over,
	// and a new device already in that room moves nowhere, so no move
	// settled it. The hidden room is one too: a predecessor that was its
	// master leaves it.
	if predRoom != 0 {
		cubeio.SettleMasters(&cp, predRoom)
	}
	// The name the new device takes is what the metadata gives its entry:
	// the predecessor's, trimmed, or, where that is empty, its own or the
	// default.
	if i := slices.IndexFunc(cp.Devices, func(m cube.DeviceMeta) bool { return m.RFAddress == rf }); i >= 0 {
		name = cp.Devices[i].Name
	}
	a.details["replaces"], a.details["state"], a.details["predecessor"] = pred.UUID, state, state
	if choice != "" {
		a.details["predecessor"] = choice
	}
	a.details["offer"] = s.offerApplied(ctx, rt, pred, name, room)
	// An unpaired predecessor's entry may be one the snapshot forgot
	// already, which the Cube's own list still holds: the list is written
	// in any case.
	if !sameMetadata(md, &cp) || state == predUnpaired {
		a.metadata = &cp
	}
	a.bind = replaceBind(rt, rf, d, pred, state, choice, end, md, &cp)
	a.after = func(ctx context.Context) error {
		// The run applies the predecessor's labels with its name (D25; AP
		// Apartments v1.4, Block 5): store only, no radio.
		end.Labels = true
		_, _, err := s.linkReplaces(r.WithContext(ctx), rt, rf, d, uuid, end, nil)
		return err
	}
	return a, nil
}

// replaceBind is what a replacement's plan binds beside its lines (T1):
// the Cube, the device and its life, the predecessor's uuid, its state
// and the choice, the end the store step writes, the name, the room and
// the room's master the metadata leaves the device with, and each room
// whose master the write changes (md against cp, in room order), with its
// new master.
func replaceBind(rt *runtime, rf cube.RFAddress, d, pred store.Device, state, choice string, end store.ReplaceEnd, md, cp *cube.Metadata) []string {
	var to cube.DeviceMeta
	if i := slices.IndexFunc(cp.Devices, func(m cube.DeviceMeta) bool { return m.RFAddress == rf }); i >= 0 {
		to = cp.Devices[i]
	}
	bind := []string{rt.cubeSerial(), rf.String(), d.UUID, pred.UUID, state, choice,
		end.As, strconv.FormatInt(end.Room, 10), strconv.FormatBool(end.KeepRoom), end.Name,
		to.Name, strconv.Itoa(int(to.RoomID)), cube.RFAddress(0).String()}
	if i := slices.IndexFunc(cp.Rooms, func(m cube.RoomMeta) bool { return m.ID == to.RoomID }); i >= 0 && to.RoomID != 0 {
		bind[len(bind)-1] = cp.Rooms[i].RFAddress.String()
	}
	for _, r := range cp.Rooms {
		i := slices.IndexFunc(md.Rooms, func(m cube.RoomMeta) bool { return m.ID == r.ID })
		if i < 0 || md.Rooms[i].RFAddress != r.RFAddress {
			bind = append(bind, strconv.Itoa(int(r.ID)), r.RFAddress.String())
		}
	}
	return bind
}

// placeReplacing adds to a the new device's part of a replacement: its
// move into room, the predecessor's room on this Cube (0: none), and its
// entry in cp named name, trimmed, none where it is empty, made where the list
// does not have it. It is the shared move path (planDeviceMove, addSteps,
// AP MoveSplit): a second wall thermostat is refused (room_wall_taken)
// and the masters of the rooms the entry leaves and enters are settled.
// cp is the metadata as the replacement leaves it, the predecessor's
// entry changed already.
func (s *Server) placeReplacing(a *repairAction, rt *runtime, c *cube.DeviceConfig, listed *cube.DeviceMeta, cp *cube.Metadata, name string, room uint8) error {
	from := c.RoomID
	if listed != nil {
		from = listed.RoomID
	}
	to := from
	if room != 0 {
		to = room
	}
	var namePtr *string
	if name != "" {
		namePtr = &name
	}
	m, err := planDeviceMove(rt.client.Snapshot(), rt.hidden(), cp, c, from, to, namePtr)
	if err != nil {
		return err
	}
	m.addSteps(a)
	return nil
}

// sameMetadata reports whether two room and device lists encode the
// same, so that a replacement that changes none writes none.
func sameMetadata(a, b *cube.Metadata) bool {
	ea, errA := cube.WriteMetadataCommands(a)
	eb, errB := cube.WriteMetadataCommands(b)
	if errA != nil || errB != nil || len(ea) != len(eb) {
		return false
	}
	for i := range ea {
		if ea[i] != eb[i] {
			return false
		}
	}
	return true
}

// offerApplied is the offer of a replacement's preview (D25): the
// predecessor's name, its labels and its room on this Cube, null where
// it has none there, with applied, the parts the run applies: the name,
// the labels where it has any, and the room where there is one.
func (s *Server) offerApplied(ctx context.Context, rt *runtime, pred store.Device, name string, room uint8) offerView {
	v := offerView{UUID: pred.UUID, Name: name, Type: pred.Type, Labels: s.offerLabels(ctx, pred), Applied: []string{"name"}}
	if len(v.Labels) > 0 {
		v.Applied = append(v.Applied, "labels")
	}
	if room == 0 {
		return v
	}
	v.Applied = append(v.Applied, "room")
	or := &offerRoom{Cube: rt.cubeSerial(), RoomID: room}
	if rm, ok, err := rt.store.RoomByRowID(ctx, rt.roomRowID(room)); err != nil {
		s.log.Error("predecessor's room not read", "cube", rt.cubeSerial(), "error", err)
	} else if ok {
		or.UID = rm.UUID
	}
	v.Room = or
	return v
}
