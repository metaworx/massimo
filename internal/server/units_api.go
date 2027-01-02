// SPDX-License-Identifier: AGPL-3.0-or-later
// Copyright (C) 2026 The Massimo Authors

package server

// The heating units in the API (AP HeatSource v1.3, Block 3;
// docs/api-v1.md, "Units"). Their source, a registered integration, puts a
// unit's description and patches its state with its own key; anyone else
// with units.read reads the units it may see. unitVisible and
// unitItemAllowed are the only places where either is decided (H7): a
// route, and a later stream or command, asks them and checks nothing of its
// own.

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"slices"
	"strings"
	"time"

	"go.metaworx.ch/massimo/internal/store"
	"go.metaworx.ch/massimo/internal/units"
)

// The items of a unit that unitItemAllowed is asked about: a field or an
// action by its key.
const (
	unitFieldItem  = "field:"
	unitActionItem = "action:"
)

// unitRoutes registers the routes of the units. Those that read and command
// are filtered: a scoped principal reaches them and unitVisible narrows what
// it gets to the units of its apartments (AP HeatSource v1.3, Block 9). The
// source's routes and the labels' stay unscoped, so a scoped principal gets
// 404 there; the provider's are for any caller, and the handlers admit the
// source's own key alone (unitSource).
func (s *Server) unitRoutes(api, filtered func(string, string, func(http.ResponseWriter, *http.Request) error)) {
	filtered("GET /api/v1/units", "units.read", s.getUnits)
	// beside /units, not below it, so that no source key or id is mistaken
	// for it (HeatSource.D41-A)
	api("GET /api/v1/unit-source-keys", capAny, s.getUnitSourceKeys)
	filtered("GET /api/v1/units/{id}", "units.read", s.getUnit)
	api("PUT /api/v1/units/{id}", capAny, s.putUnit) // {id}: the source's key
	api("PATCH /api/v1/units/{source_key}/state", capAny, s.patchUnitState)
	api("DELETE /api/v1/units/{id}", capAny, s.deleteUnit) // {id}: the source's key
	s.unitLabelRoutes(api)
	s.unitCommandRoutes(api, filtered)
}

// unitViewer is what unitVisible and unitItemAllowed keep for one
// request: its caller, and what they have read and decided of it, so that
// a list reads the caller's integration and each source once, and decides
// each unit once, however many controls it asks about. It lives no longer
// than the decision it is made for: the units' stream makes one per event.
type unitViewer struct {
	p       *principal
	read    func(context.Context, int64) (store.Integration, bool, error) // an integration by its id
	caller  *store.Integration                                            // of p, once known
	known   bool                                                          // caller is read
	sources map[int64]store.Integration                                   // by id
	visible map[int64]bool                                                // by unit id
}

func (s *Server) newUnitViewer(p *principal) *unitViewer {
	v := &unitViewer{p: p, read: s.opts.unitIntegrationRead, sources: map[int64]store.Integration{}, visible: map[int64]bool{}}
	if v.read == nil {
		v.read = func(ctx context.Context, id int64) (store.Integration, bool, error) {
			return s.opts.Store.IntegrationByID(ctx, id)
		}
	}
	return v
}

// callerIntegration is the integration the caller comes through: the one
// whose key it is, also where it acts for a user, else the one that made
// its user; nil for none. One that cannot be read is an error, never none.
func (v *unitViewer) callerIntegration(ctx context.Context) (*store.Integration, error) {
	if v.known {
		return v.caller, nil
	}
	switch p := v.p; {
	case p.integration != nil:
		v.caller = p.integration
	case p.named() && p.user.IntegrationID != 0:
		i, ok, err := v.read(ctx, p.user.IntegrationID)
		if err != nil {
			return nil, fmt.Errorf("integration %d: %w", p.user.IntegrationID, err)
		}
		if !ok {
			return nil, fmt.Errorf("integration %d of user %s is gone", p.user.IntegrationID, p.user.Name)
		}
		v.caller = &i
	}
	v.known = true
	return v.caller, nil
}

// source is the integration that provides u.
func (v *unitViewer) source(ctx context.Context, u store.Unit) (store.Integration, error) {
	if i, ok := v.sources[u.IntegrationID]; ok {
		return i, nil
	}
	i, ok, err := v.read(ctx, u.IntegrationID)
	if err != nil || !ok {
		return store.Integration{}, fmt.Errorf("unit %s: its integration is not read: %w", u.UUID, errors.Join(err, store.ErrNoIntegration))
	}
	v.sources[u.IntegrationID] = i
	return i, nil
}

// unitVisible says whether v's caller p sees the unit u (AP HeatSource
// v1.3, "Who sees a unit"), in this order:
//
//  1. p holds units.read;
//  2. p does not come through the unit's own source: neither its
//     integration nor one of the same installation id (Self);
//  3. p, where it comes through another integration, sees the unit only
//     where the source's units_to_integrations is on (D3-A);
//  4. p, where it is scoped, has the unit in an apartment of its scope that
//     also has a room of the scope (inUnitScope): a user bounded by its
//     maker so sees only a unit its maker holds too (D13-B).
func (s *Server) unitVisible(ctx context.Context, v *unitViewer, u store.Unit) (bool, error) {
	if visible, ok := v.visible[u.ID]; ok {
		return visible, nil
	}
	p := v.p
	if p == nil || !p.has("units.read") {
		return false, nil
	}
	caller, err := v.callerIntegration(ctx)
	if err != nil {
		return false, err
	}
	visible := !p.scoped() || inUnitScope(p.scope, u.UUID)
	if caller != nil {
		source, err := v.source(ctx, u)
		if err != nil {
			return false, err
		}
		self := caller.ID == source.ID || caller.InstanceID != "" && caller.InstanceID == source.InstanceID
		visible = visible && !self && source.UnitsToIntegrations
	}
	v.visible[u.ID] = visible
	return visible, nil
}

// inUnitScope says whether an apartment of the scope has the unit and a room
// of the scope: an apartment with units and no reachable room gives a guest
// nothing (AP HeatSource v1.3, Block 9, D48-A). The scope's apartments are
// those whose stay holds now, and they hold no lost unit.
func inUnitScope(sc *store.Scope, unitUUID string) bool {
	return slices.ContainsFunc(sc.Apartments, func(a store.ScopeApartment) bool { return len(a.Rooms) > 0 && a.HoldsUnit(unitUUID) })
}

// unitItemAllowed says whether v's caller may control an item of the unit
// u: "field:<key>" of a writable field, or "action:<key>". It asks
// units.control and unitVisible; a later filter of single controls (D4-A)
// is a change here alone.
func (s *Server) unitItemAllowed(ctx context.Context, v *unitViewer, u store.Unit, item string) (bool, error) {
	if v.p == nil || !v.p.has("units.control") || u.Deleted {
		return false, nil
	}
	if visible, err := s.unitVisible(ctx, v, u); !visible || err != nil {
		return false, err
	}
	if key, ok := strings.CutPrefix(item, unitFieldItem); ok {
		f, ok := u.Description.Field(key)
		return ok && f.Writable, nil
	}
	if key, ok := strings.CutPrefix(item, unitActionItem); ok {
		for _, a := range u.Description.Actions {
			if a.Key == key {
				return true, nil
			}
		}
	}
	return false, nil
}

// unitOptionView is an option of an enum: its raw value and its name.
type unitOptionView struct {
	Value string `json:"value"`
	Label string `json:"label"`
}

// unitValueView is what a field and an action's parameter share.
type unitValueView struct {
	Key     string           `json:"key"`
	Label   string           `json:"label"`
	Type    string           `json:"type"`
	Unit    string           `json:"unit,omitempty"`
	Min     *float64         `json:"min,omitempty"`
	Max     *float64         `json:"max,omitempty"`
	Step    *float64         `json:"step,omitempty"`
	Options []unitOptionView `json:"options,omitempty"`
}

// unitFieldView is a field; Control says whether the caller may set it.
type unitFieldView struct {
	unitValueView
	Role     string `json:"role,omitempty"`
	Group    string `json:"group,omitempty"`
	Writable bool   `json:"writable"`
	Control  bool   `json:"control"`
}

// unitGroupView is a heading of fields.
type unitGroupView struct {
	Key   string `json:"key"`
	Label string `json:"label"`
}

// unitActionView is an action; Control says whether the caller may run it.
type unitActionView struct {
	Key     string          `json:"key"`
	Label   string          `json:"label"`
	Confirm bool            `json:"confirm"`
	Control bool            `json:"control"`
	Params  []unitValueView `json:"params"`
}

// unitView is a unit as a consumer reads it: the raw keys and values, each
// with its name in the caller's language.
type unitView struct {
	ID        string           `json:"id"`
	Kind      string           `json:"kind"`
	Label     string           `json:"label"`
	Available bool             `json:"available"`
	Connected bool             `json:"connected"` // the source has a units stream and made a request lately
	UpdatedAt time.Time        `json:"updated_at"`
	Groups    []unitGroupView  `json:"groups"`
	Fields    []unitFieldView  `json:"fields"`
	Actions   []unitActionView `json:"actions"`
	Values    map[string]any   `json:"values"`
}

// viewUnit is u as the caller of the request is told it, connected being
// whether its source is (HeatSource.D40-A): as it is now for a read, and as
// last announced for the units' stream, which tells every change of it.
func (s *Server) viewUnit(ctx context.Context, viewer *unitViewer, u store.Unit, connected bool) (unitView, error) {
	d, names, items := u.Description, labelsOf(ctx), u.Description.Items()
	// name is the source's label of a part, or raw
	name := func(l units.Labels, raw string) string { return names.source(l, d.Lang, raw) }
	// owned puts the owner's label of item in front of it, where the item
	// names one part alone
	owned := func(item string, l units.Labels, raw string) string {
		if items[item] != 1 {
			return name(l, raw)
		}
		return names.unit(u.ID, item, name(l, raw))
	}
	// value is what a field and a parameter share; the owner's labels name
	// no parameter and none of its options
	value := func(v units.Value) unitValueView {
		out := unitValueView{Key: v.Key, Label: name(v.Labels, v.Key), Type: v.Type, Unit: v.Unit, Min: v.Min, Max: v.Max, Step: v.Step}
		for _, o := range v.Options {
			out.Options = append(out.Options, unitOptionView{Value: o.Value, Label: name(o.Labels, o.Value)})
		}
		return out
	}
	out := unitView{ID: u.UUID, Kind: u.Kind, Label: owned("", d.Labels, u.SourceKey), Available: u.Available, Connected: connected, UpdatedAt: u.UpdatedAt,
		Groups: []unitGroupView{}, Fields: []unitFieldView{}, Actions: []unitActionView{}, Values: u.State}
	if out.Values == nil {
		out.Values = map[string]any{}
	}
	for _, g := range d.Groups {
		out.Groups = append(out.Groups, unitGroupView{Key: g.Key, Label: owned(units.ItemGroup+g.Key, g.Labels, g.Key)})
	}
	for _, f := range d.Fields {
		control, err := s.unitItemAllowed(ctx, viewer, u, unitFieldItem+f.Key)
		if err != nil {
			return unitView{}, err
		}
		fv := value(f.Value)
		fv.Label = owned(units.ItemField+f.Key, f.Labels, f.Key)
		for i, o := range f.Options {
			fv.Options[i].Label = owned(units.OptionItem(f.Key, o.Value), o.Labels, o.Value)
		}
		out.Fields = append(out.Fields, unitFieldView{unitValueView: fv, Role: f.Role, Group: f.Group, Writable: f.Writable, Control: control})
	}
	for _, a := range d.Actions {
		control, err := s.unitItemAllowed(ctx, viewer, u, unitActionItem+a.Key)
		if err != nil {
			return unitView{}, err
		}
		av := unitActionView{Key: a.Key, Label: owned(units.ItemAction+a.Key, a.Labels, a.Key), Confirm: a.Confirm, Control: control, Params: []unitValueView{}}
		for _, param := range a.Params {
			av.Params = append(av.Params, value(param))
		}
		out.Actions = append(out.Actions, av)
	}
	return out, nil
}

// getUnits handles GET /api/v1/units: the units the caller sees.
func (s *Server) getUnits(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	list, err := st.Units(r.Context())
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	viewer := s.newUnitViewer(principalOf(r))
	out := []unitView{}
	for _, u := range list {
		visible, err := s.unitVisible(r.Context(), viewer, u)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		if !visible {
			continue
		}
		v, err := s.viewUnit(r.Context(), viewer, u, s.unitCmds.connected(u.IntegrationID, s.clock().Now()))
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		out = append(out, v)
	}
	writeJSON(w, http.StatusOK, out)
	return nil
}

// getUnit handles GET /api/v1/units/{id}. A unit the caller does not see
// answers as one that is not there.
func (s *Server) getUnit(w http.ResponseWriter, r *http.Request) error {
	st, err := s.userStore()
	if err != nil {
		return err
	}
	id, viewer := r.PathValue("id"), s.newUnitViewer(principalOf(r))
	u, ok, err := st.UnitByUUID(r.Context(), id)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if ok {
		if ok, err = s.unitVisible(r.Context(), viewer, u); err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
	}
	if !ok {
		return refuse(http.StatusNotFound, codeUnitUnknown, units.Cut(id, units.MaxEcho))
	}
	v, err := s.viewUnit(r.Context(), viewer, u, s.unitCmds.connected(u.IntegrationID, s.clock().Now()))
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	writeJSON(w, http.StatusOK, v)
	return nil
}

// unitSourceKeys is the answer of the source's list of its units.
type unitSourceKeys struct {
	SourceKeys []string `json:"source_keys"`
}

// unitSource is the integration whose own key makes the request: not a call
// for one of its users, and not the key of a user it made, which carries no
// integration of its own. A unit is looked up under that integration, so
// that no other's is ever written.
func unitSource(r *http.Request) (*principal, error) {
	p := principalOf(r)
	if p.integration == nil || p.actsFor != nil {
		return nil, refuse(http.StatusForbidden, codeUnitSourceOnly)
	}
	return p, nil
}

// getUnitSourceKeys handles GET /api/v1/unit-source-keys: the source's own
// keys of the units it has, the oldest first and no deleted one, so that a
// source that lost track of them can remove them (HeatSource.D41-A).
func (s *Server) getUnitSourceKeys(w http.ResponseWriter, r *http.Request) error {
	p, err := unitSource(r)
	if err != nil {
		return err
	}
	st, err := s.userStore()
	if err != nil {
		return err
	}
	list, err := st.HistoryUnits(r.Context(), p.integration.ID)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	keys := []string{}
	for _, u := range list {
		if !u.Deleted {
			keys = append(keys, u.SourceKey)
		}
	}
	writeJSON(w, http.StatusOK, unitSourceKeys{keys})
	return nil
}

// unitBody reads a body of at most units.MaxDescription bytes; a longer one
// is refused and never decoded.
func unitBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, units.MaxDescription))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return nil, refuse(http.StatusRequestEntityTooLarge, codeUnitBodyTooLarge, units.MaxDescription)
	case err != nil:
		return nil, fail(http.StatusBadRequest, "bad body: %v", err)
	}
	return b, nil
}

// unitFail maps the store's errors of a source's write.
func unitFail(err error, sourceKey string) error {
	switch {
	case errors.Is(err, units.ErrInvalid):
		return fail(http.StatusBadRequest, "%v", err)
	case errors.Is(err, store.ErrNoUnit):
		return refuse(http.StatusNotFound, codeUnitUnknown, sourceKey)
	case errors.Is(err, store.ErrNoIntegration):
		return refuse(http.StatusForbidden, codeIntegrationDisabled)
	case errors.Is(err, store.ErrTooManyUnits):
		return refuse(http.StatusConflict, codeUnitLimit, units.MaxUnits)
	}
	if refused := storeRefusal(err, err.Error()); refused != nil {
		return refused
	}
	return fail(http.StatusInternalServerError, "%v", err)
}

// unitWritten is what a source is answered: the unit's id, which the
// server's commands to it name, and whether it reads as available. The
// unit itself is never offered back to its source.
type unitWritten struct {
	ID        string `json:"id"`
	SourceKey string `json:"source_key"`
	Available bool   `json:"available"`
}

// putUnit handles PUT /api/v1/units/{source key}, the {id} of its route: the whole description of
// the source's unit, a new one or the change of the one it has under that
// key.
func (s *Server) putUnit(w http.ResponseWriter, r *http.Request) error {
	p, err := unitSource(r)
	if err != nil {
		return err
	}
	st, err := s.userStore()
	if err != nil {
		return err
	}
	body, err := unitBody(w, r)
	if err != nil {
		return err
	}
	key := r.PathValue("id")
	u, changed, err := st.PutUnit(r.Context(), p.integration.ID, key, body, p.userID())
	if err != nil {
		return unitFail(err, units.Cut(key, units.MaxEcho))
	}
	auditTarget(r, "unit:"+u.UUID)
	auditUnit(r, u.ID)
	auditUnitKey(r, u.IntegrationID, u.SourceKey)
	sum := unitSummary(u, "")
	if changed && u.Version == 1 { // a new unit, which its line words so
		sum["new"] = true
	}
	auditSubject(r, sum)
	if !changed {
		auditUnchanged(r)
	}
	s.announceUnit(r.Context(), u.UUID, false)
	writeJSON(w, http.StatusOK, unitWritten{ID: u.UUID, SourceKey: u.SourceKey, Available: u.Available})
	return nil
}

// patchUnitState handles PATCH /api/v1/units/{source key}/state:
// {"values": {...}, "available": bool}, the changed values alone, a null
// for a value the source takes back. It writes
// no audit row and no command row; a change of the unit's operating mode is
// a line of its log (logUnitMode).
func (s *Server) patchUnitState(w http.ResponseWriter, r *http.Request) error {
	p, err := unitSource(r)
	if err != nil {
		return err
	}
	st, err := s.userStore()
	if err != nil {
		return err
	}
	key := r.PathValue("source_key")
	if !units.ValidKey(key) {
		return fail(http.StatusBadRequest, "%q is no source key", units.Cut(key, units.MaxEcho))
	}
	body, err := unitBody(w, r)
	if err != nil {
		return err
	}
	var req struct {
		Values    map[string]any `json:"values"`
		Available *bool          `json:"available"`
	}
	dec := json.NewDecoder(bytes.NewReader(body))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&req); err != nil {
		return fail(http.StatusBadRequest, "bad body: %s", units.Cut(err.Error(), 4*units.MaxEcho))
	}
	if _, err := dec.Token(); err != io.EOF {
		return fail(http.StatusBadRequest, "bad body: more than one value")
	}
	u, mode, err := st.PatchUnitState(r.Context(), p.integration.ID, key, req.Values, req.Available, p.userID())
	if err != nil {
		return unitFail(err, units.Cut(key, units.MaxEcho))
	}
	if mode != nil {
		s.logUnitMode(u, *mode, p.userID())
	}
	s.announceUnit(r.Context(), u.UUID, false)
	writeJSON(w, http.StatusOK, unitWritten{ID: u.UUID, SourceKey: u.SourceKey, Available: u.Available})
	return nil
}

// deleteUnit handles DELETE /api/v1/units/{source key}: the source removes
// its unit, which is then in no read and counts no more against
// units.MaxUnits; its row stays for the history that names it
// (store.DeleteUnit). It writes an audit row, no command row, and with the
// delete a line of the unit's log.
// The units' stream sends unit_gone to who saw it (unit_events.go).
func (s *Server) deleteUnit(w http.ResponseWriter, r *http.Request) error {
	p, err := unitSource(r)
	if err != nil {
		return err
	}
	st, err := s.userStore()
	if err != nil {
		return err
	}
	key := r.PathValue("id")
	if !units.ValidKey(key) {
		return fail(http.StatusBadRequest, "%q is no source key", units.Cut(key, units.MaxEcho))
	}
	var line event
	var lineKey unitLineKey
	due := true
	uuid, err := st.DeleteUnit(r.Context(), p.integration.ID, key, p.userID(), func(u store.Unit) (store.Event, error) {
		line = unitDeleteLine(u, p.userID(), p.realUserID())
		lineKey = unitLineKey{u.IntegrationID, u.SourceKey}
		var leftOut int
		if leftOut, due = s.unitBound.take(lineKey, slotUnit, true, s.now()); !due {
			return store.Event{}, nil // left out, as a source's lines are (unit_limit.go)
		}
		line = leftOutLine(line, leftOut)
		return storedEvent(0, line), nil
	})
	if err != nil {
		return unitFail(err, units.Cut(key, units.MaxEcho))
	}
	auditTarget(r, "unit:"+uuid)
	s.announceUnit(r.Context(), uuid, false)
	if due {
		s.sendUnitLine(line) // kept by the delete itself
	} else {
		s.holdUnitLine(lineKey, slotUnit, func(leftOut int) {
			held := leftOutLine(line, leftOut)
			held.Time = time.Now()
			s.logUnitLine(held)
		})
	}
	s.endUnitCommands(r.Context(), line.unitID, nil, http.StatusAccepted, codeUnitDeleted, "unit_deleted")
	writeJSON(w, http.StatusOK, map[string]bool{"ok": true})
	return nil
}
