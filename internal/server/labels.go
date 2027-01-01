// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The resolver of names (AP Apartments v1.4, Block 5, D2-B): every answer
// that holds the name of a room, a device, an apartment or a role puts
// the label in place of the stored name, which for a room or a device is
// the Cube's own. Its order, for the caller's language:
//
//  1. the label in the caller's language;
//  2. the label in the empty language, which the API spells "default";
//  3. the stored name;
//  4. for a built-in role, its text in the UI's i18n files, in the
//     caller's language, else in English.
//
// The caller's language is the "lang" of its "ui" preference where that is
// one of the six UI languages; else the first range of its Accept-Language
// header, by q, whose primary subtag is one of the six; else none (the
// empty language). Where the server has no store, or no label is set, the
// stored name stands. The labels are read where a request needs them,
// one query per kind, and never kept between requests: a label written is
// there at the next read, and a restore needs no hook. The streams resolve
// at write time, per subscriber, on a copy of the event (labelEvent).

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"slices"
	"strconv"
	"strings"
	"sync"
	"sync/atomic"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/units"
	"go.metaworx.ch/massimo/internal/view"
)

// labelSet is the labels one request, or one stream, resolves names with:
// the caller's language, and each kind's table read at its first use.
type labelSet struct {
	st  *store.Store
	log *slog.Logger
	// ctx is the request's, which the reads of the language and of the
	// tables run under; the set lives no longer than it.
	ctx    context.Context
	userID int64
	accept string

	mu     sync.Mutex
	seen   uint64 // labelGen when the tables were read
	known  bool   // lang is read
	lang   string
	tables map[store.LabelKind]store.LabelTable
	// unitTable is the owner's labels of the heating units, which are no
	// LabelTable; nil until read.
	unitTable store.UnitLabelTable
}

// labelGen counts the changes to labels and to device lives the server
// makes; a labelSet that read its tables before the last reads them
// again, so that a stream resolves each event with no query of its own
// and still shows a label the moment after it was set.
var labelGen atomic.Uint64

// labelsChanged tells the labelSets that the labels they read are old.
func labelsChanged() { labelGen.Add(1) }

// labelsKey is the context key of a request's labelSet.
type labelsKey struct{}

// newLabels is a labelSet for a caller: its user's id (0 for none) and its
// Accept-Language header.
func (s *Server) newLabels(ctx context.Context, userID int64, accept string) *labelSet {
	return &labelSet{st: s.opts.Store, log: s.log, ctx: ctx, userID: userID, accept: accept}
}

// withLabels puts the request's labelSet into its context, for the
// answers that hold a name and have the context alone.
func (s *Server) withLabels(r *http.Request, p *principal) *http.Request {
	ls := s.newLabels(r.Context(), p.userID(), r.Header.Get("Accept-Language"))
	return r.WithContext(context.WithValue(r.Context(), labelsKey{}, ls))
}

// labelsOf is the request's labelSet; nil, which resolves nothing, where
// it has none.
func labelsOf(ctx context.Context) *labelSet {
	ls, _ := ctx.Value(labelsKey{}).(*labelSet)
	return ls
}

// streamLabels is the labelSet of a stream: the request's own, or, since a
// browser's EventSource sets no header, one of the language ?lang= names,
// which takes the place of Accept-Language.
func (s *Server) streamLabels(r *http.Request, p *principal) *labelSet {
	if lang := r.URL.Query().Get("lang"); lang != "" {
		return s.newLabels(r.Context(), p.userID(), lang)
	}
	return labelsOf(r.Context())
}

// reset forgets the tables read, so that the next resolution reads them
// again: a stream calls it where it starts a replay or a burst and at its
// keep-alive, which bounds what a change the counter did not see leaves old.
func (l *labelSet) reset() {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.tables, l.unitTable = nil, nil
	l.mu.Unlock()
}

// refreshLanguage reads the caller's language again, as a stream does at
// its keep-alive: the user may have changed its preference.
func (l *labelSet) refreshLanguage(userID int64) {
	if l == nil {
		return
	}
	l.mu.Lock()
	l.known, l.userID = false, userID
	l.mu.Unlock()
}

// Language is the caller's language: one of the six, or "".
func (l *labelSet) Language() string {
	if l == nil {
		return ""
	}
	l.mu.Lock()
	defer l.mu.Unlock()
	if !l.known {
		l.lang, l.known = callerLanguage(l.ctx, l.st, l.userID, l.accept, l.log), true
	}
	return l.lang
}

// callerLanguage is the language of a caller by the rule above.
func callerLanguage(ctx context.Context, st *store.Store, userID int64, accept string, log *slog.Logger) string {
	if lang := uiLanguage(ctx, st, userID, log); lang != "" {
		return lang
	}
	return acceptedLanguage(accept)
}

// uiLanguage is the "lang" of a user's "ui" preference where it is one of
// the six UI languages; else "".
func uiLanguage(ctx context.Context, st *store.Store, userID int64, log *slog.Logger) string {
	if st != nil && userID != 0 {
		p, ok, err := st.Preference(ctx, userID, "ui")
		if err != nil {
			log.Warn("labels: the ui preference not read", "error", err)
		} else if ok {
			var v struct {
				Lang string `json:"lang"`
			}
			if json.Unmarshal(p.Value, &v) == nil && slices.Contains(store.LabelLanguages, v.Lang) {
				return v.Lang
			}
		}
	}
	return ""
}

// primaryLanguage is a language tag's primary subtag, in lower case.
func primaryLanguage(tag string) string {
	primary, _, _ := strings.Cut(strings.ToLower(strings.TrimSpace(tag)), "-")
	return primary
}

// acceptedLanguage is the first of an Accept-Language header's ranges, by
// q, whose primary subtag is one of the six UI languages; "" for none. A
// range with q=0 is not acceptable, and ranges of one q keep their order.
func acceptedLanguage(header string) string {
	type rng struct {
		lang string
		q    float64
	}
	var list []rng
	for _, part := range strings.Split(header, ",") {
		tag, params, _ := strings.Cut(part, ";")
		q := 1.0
		for _, p := range strings.Split(params, ";") {
			if k, v, ok := strings.Cut(strings.TrimSpace(p), "="); ok && strings.EqualFold(strings.TrimSpace(k), "q") {
				if f, err := strconv.ParseFloat(strings.TrimSpace(v), 64); err == nil {
					q = f
				} else {
					q = 0
				}
			}
		}
		primary := primaryLanguage(tag)
		if q > 0 && slices.Contains(store.LabelLanguages, primary) {
			list = append(list, rng{primary, q})
		}
	}
	slices.SortStableFunc(list, func(a, b rng) int {
		switch {
		case a.q > b.q:
			return -1
		case a.q < b.q:
			return 1
		}
		return 0
	})
	if len(list) == 0 {
		return ""
	}
	return list[0].lang
}

// table is the labels of a kind, read at the first use; empty where the
// server has no store or the read failed, which is logged.
func (l *labelSet) table(kind store.LabelKind) store.LabelTable {
	l.mu.Lock()
	defer l.mu.Unlock()
	if g := labelGen.Load(); g != l.seen {
		l.tables, l.unitTable, l.seen = nil, nil, g // a label or a life changed since: read again
	}
	if t, ok := l.tables[kind]; ok {
		return t
	}
	var t store.LabelTable
	if l.st != nil {
		var err error
		if t, err = l.st.LabelTable(l.ctx, kind); err != nil {
			l.log.Warn("labels: not read", "kind", string(kind), "error", err)
		}
	}
	if l.tables == nil {
		l.tables = map[store.LabelKind]store.LabelTable{}
	}
	l.tables[kind] = t
	return t
}

// pick is steps 1 to 3: the label in lang, the label in the empty
// language, the stored name.
func pick(labels map[string]string, lang, stored string) string {
	if lang != "" && labels[lang] != "" {
		return labels[lang]
	}
	if labels[""] != "" {
		return labels[""]
	}
	return stored
}

// source is the name of an item of a heating unit (AP HeatSource v1.3,
// "Labels"): the source's label in the caller's language, else in own, the
// description's language, else raw, the key or value. The description's
// language is taken by its primary subtag, as the caller's is: a "de-CH"
// description falls back to the "de" label. The owner's labels go in front
// of it (unit).
func (l *labelSet) source(labels units.Labels, own, raw string) string {
	return pick(labels, l.Language(), pick(labels, primaryLanguage(own), raw))
}

// unit is the name of an item of the heating unit of the row id ("" the
// unit itself): the owner's label in the caller's language, else the
// owner's for no language, else source, the name by the source's labels.
func (l *labelSet) unit(id int64, item, source string) string {
	if l == nil {
		return source
	}
	lang := l.Language()
	return pick(l.units()[id][item], lang, source)
}

// units is the owner's labels of the heating units, read at the first use;
// empty where the server has no store or the read failed, which is logged.
func (l *labelSet) units() store.UnitLabelTable {
	l.mu.Lock()
	defer l.mu.Unlock()
	if g := labelGen.Load(); g != l.seen {
		l.tables, l.unitTable, l.seen = nil, nil, g
	}
	if l.unitTable != nil || l.st == nil {
		return l.unitTable
	}
	t, err := l.st.UnitLabelTable(l.ctx)
	if err != nil {
		l.log.Warn("labels: not read", "kind", "unit", "error", err)
		t = store.UnitLabelTable{} // read once, as a table of another kind
	}
	l.unitTable = t
	return t
}

// room is a room's name by its uid (view.Room.UID).
func (l *labelSet) room(uid, stored string) string {
	if l == nil || uid == "" {
		return stored
	}
	return pick(l.table(store.LabelRoom).ByKey[uid], l.Language(), stored)
}

// roomRow is a room's name by its row in the store, as a log row names it.
func (l *labelSet) roomRow(id int64, stored string) string {
	if l == nil || id == 0 {
		return stored
	}
	return pick(l.table(store.LabelRoom).ByID[id], l.Language(), stored)
}

// device is a device's name by its life's uuid.
func (l *labelSet) device(uid, stored string) string {
	if l == nil || uid == "" {
		return stored
	}
	return pick(l.table(store.LabelDevice).ByKey[uid], l.Language(), stored)
}

// deviceRow is a device's name by its life's row, as a log row names it.
func (l *labelSet) deviceRow(id int64, stored string) string {
	if l == nil || id == 0 {
		return stored
	}
	return pick(l.table(store.LabelDevice).ByID[id], l.Language(), stored)
}

// apartment is an apartment's name by its uuid.
func (l *labelSet) apartment(uid, stored string) string {
	if l == nil || uid == "" {
		return stored
	}
	return pick(l.table(store.LabelApartment).ByKey[uid], l.Language(), stored)
}

// role is a role's name by its key; a built-in role with no name has the
// text its key has in the UI's files (step 4), which a custom role has not.
func (l *labelSet) role(key, stored string, builtin bool) string {
	var labels map[string]string
	lang := ""
	if l != nil {
		labels, lang = l.table(store.LabelRole).ByKey[key], l.Language()
	}
	if name := pick(labels, lang, stored); name != "" || !builtin {
		return name
	}
	return builtinRoleText(lang, key)
}

// builtinRoles are the texts "role.<key>" of the UI's i18n files, by
// language; the files are embedded (ui.go).
var builtinRoles = sync.OnceValue(func() map[string]map[string]string {
	out := map[string]map[string]string{}
	for _, lang := range append([]string{"en"}, store.LabelLanguages...) {
		raw, err := uiFiles.ReadFile("ui/i18n/" + lang + ".json")
		if err != nil {
			continue
		}
		var all map[string]string
		if json.Unmarshal(raw, &all) != nil {
			continue
		}
		texts := map[string]string{}
		for k, v := range all {
			if key, ok := strings.CutPrefix(k, "role."); ok && v != "" {
				texts[key] = v
			}
		}
		out[lang] = texts
	}
	return out
})

// builtinRoleText is the text of a built-in role in a language, else in
// English, else "".
func builtinRoleText(lang, key string) string {
	if t := builtinRoles()[lang][key]; t != "" {
		return t
	}
	return builtinRoles()["en"][key]
}

// labelRoom resolves the name of a room of rt's view and of its devices.
func (l *labelSet) labelRoom(rt *runtime, r *view.Room) {
	if l == nil {
		return
	}
	r.StoredName = r.Name
	r.Name = l.room(r.UID, r.Name)
	for i := range r.Devices {
		l.labelDevice(rt, &r.Devices[i])
	}
}

// labelRooms resolves a list of rooms.
func (l *labelSet) labelRooms(rt *runtime, rooms []view.Room) {
	for i := range rooms {
		l.labelRoom(rt, &rooms[i])
	}
}

// labelDevice resolves the name of a device of rt's view: a real device's
// by the life of its radio address, a virtual wall thermostat's by its
// room's, which has no row of its own (its name is its room's).
func (l *labelSet) labelDevice(rt *runtime, d *view.Device) {
	if l == nil {
		return
	}
	if d.Virtual {
		d.StoredName = d.Name
		d.Name = l.room(d.RoomUID, d.Name)
		return
	}
	if life, ok := rt.deviceOf(d.RFAddress); ok {
		d.StoredName = d.Name
		d.Name = l.device(life.UUID, d.Name)
	}
}

// labelDevices resolves a list of devices.
func (l *labelSet) labelDevices(rt *runtime, devs []view.Device) {
	for i := range devs {
		l.labelDevice(rt, &devs[i])
	}
}

// labelEvent is the event as a subscriber of a stream is told it: the
// names of a device's state and of a list change resolved. The event is
// the ring's, shared by every subscriber: it is copied where it changes,
// never written to.
func (l *labelSet) labelEvent(rt *runtime, ev event) event {
	if l == nil {
		return ev
	}
	switch st := ev.State.(type) {
	case view.Device:
		l.labelDevice(rt, &st)
		ev.State = st
	case *view.Device:
		if st != nil {
			cp := *st
			l.labelDevice(rt, &cp)
			ev.State = &cp
		}
	}
	if len(ev.ListChanges) > 0 {
		ev.ListChanges = l.labelChanges(rt, ev.ListChanges, 0, 0)
	}
	return ev
}

// scopedNotification is the event with the names its notification carries,
// the Cube's own, resolved to the device's and the room's labels, as a
// scoped caller's stream shows them (AP Apartments v1.5, Block 11, item 5).
// The notification is copied where it changes.
func (l *labelSet) scopedNotification(rt *runtime, ev event) event {
	if l == nil || rt == nil || ev.Notification == nil {
		return ev
	}
	n := *ev.Notification
	if life, ok := rt.deviceOf(n.Device); ok {
		n.DeviceName = l.device(life.UUID, n.DeviceName)
	}
	if n.Room > 0 && n.Room < 256 {
		if info, ok := rt.roomInfo()[uint8(n.Room)]; ok {
			n.RoomName = l.room(info.UID, n.RoomName)
		}
	}
	ev.Notification = &n
	return ev
}

// labelChanges resolves the names a metadata event's list changes carry:
// a room's or a device's own name, except in a rename, whose names are
// the Cube's before and after, and the room names of a move.
func (l *labelSet) labelChanges(rt *runtime, in []listChange, roomID, deviceID int64) []listChange {
	// a live event names the room or the life as it is now; a stored row
	// the ids it was written with, and where it has none, keeps its names
	stream := roomID == 0 && deviceID == 0
	out := slices.Clone(in)
	for i := range out {
		c := &out[i]
		switch c.What {
		case "room_added", "room_deleted":
			id := roomID
			if id == 0 && stream {
				id = rt.roomRow(c.Room)
			}
			if id != 0 {
				c.Name = l.roomRow(id, c.Name)
			}
		case "device_added", "device_moved", "device_left":
			id := deviceID
			if id == 0 && stream {
				if life, ok := rt.deviceOf(c.Device); ok {
					id = life.ID
				}
			}
			if id != 0 {
				c.Name = l.deviceRow(id, c.Name)
			}
		}
	}
	return out
}

// labelLog resolves the names of a stored log row's data: the state's own
// name, by the room or the life the row names (store.Event.RoomID,
// DeviceID); a state of another shape is left as it is. The data is a
// map read from the row, which the page's answer alone holds.
func (l *labelSet) labelLog(rt *runtime, ev *event, roomID, deviceID int64) {
	if l == nil {
		return
	}
	switch st := ev.State.(type) {
	case map[string]any:
		name, ok := st["name"].(string)
		if !ok {
			break
		}
		switch {
		case st["virtual"] == true:
			st["name"] = l.roomRow(roomID, name)
		case st["rf_address"] != nil:
			st["name"] = l.deviceRow(deviceID, name)
		case st["devices"] != nil:
			st["name"] = l.roomRow(roomID, name)
		}
	}
	if len(ev.ListChanges) > 0 && (roomID != 0 || deviceID != 0) {
		ev.ListChanges = l.labelChanges(rt, ev.ListChanges, roomID, deviceID)
	}
}

// labelLanguages are the languages the setting labels.languages lists, in
// store.LabelLanguages' order; nil for none, and for a server without a
// store.
func (s *Server) labelLanguages(ctx context.Context) []string {
	st := s.opts.Store
	if st == nil {
		return nil
	}
	v, err := st.SettingString(ctx, store.LabelLanguagesKey)
	if err != nil {
		s.log.Warn("api: the label languages not read", "error", err)
		return nil
	}
	if v == "" {
		return nil
	}
	return foldLabelLanguages(strings.Split(v, ","))
}
