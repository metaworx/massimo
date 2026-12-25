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

// unitRoutes registers the routes of the units. They are unscoped, so a
// scoped principal gets 404 (H2). The provider's are for any caller, and
// the handlers admit the source's own key alone (unitSource).
func (s *Server) unitRoutes(api func(string, string, func(http.ResponseWriter, *http.Request) error)) {
	api("GET /api/v1/units", "units.read", s.getUnits)
	api("GET /api/v1/units/{id}", "units.read", s.getUnit)
	api("PUT /api/v1/units/{source_key}", capAny, s.putUnit)
	api("PATCH /api/v1/units/{source_key}/state", capAny, s.patchUnitState)
}

// callerIntegration is the integration p comes through: the one whose key
// it is, also where it acts for a user, else the one that made its user;
// nil for none. One that cannot be read is an error, never none.
func (s *Server) callerIntegration(ctx context.Context, p *principal) (*store.Integration, error) {
	if p.integration != nil {
		return p.integration, nil
	}
	if !p.named() || p.user.IntegrationID == 0 {
		return nil, nil
	}
	i, ok, err := s.opts.Store.IntegrationByID(ctx, p.user.IntegrationID)
	if err != nil {
		return nil, fmt.Errorf("integration %d: %w", p.user.IntegrationID, err)
	}
	if !ok {
		return nil, fmt.Errorf("integration %d of user %s is gone", p.user.IntegrationID, p.user.Name)
	}
	return &i, nil
}

// unitVisible says whether p sees the unit u (AP HeatSource v1.3, "Who sees
// a unit"), in this order:
//
//  1. p holds units.read;
//  2. p does not come through the unit's own source: neither its
//     integration nor one of the same installation id (Self);
//  3. p, where it comes through another integration, sees the unit only
//     where the source's units_to_integrations is on (D3-A);
//  4. p is not scoped. A scoped principal sees no unit until the units are
//     in apartments (the plan's Block 9), and so neither does a user
//     bounded by its maker (D13-A), which is scoped: it is to see a unit
//     only through an apartment that also shares a room with the maker.
func (s *Server) unitVisible(ctx context.Context, p *principal, u store.Unit) (bool, error) {
	if p == nil || !p.has("units.read") {
		return false, nil
	}
	caller, err := s.callerIntegration(ctx, p)
	if err != nil {
		return false, err
	}
	if caller != nil {
		source, ok, err := s.opts.Store.IntegrationByID(ctx, u.IntegrationID)
		if err != nil || !ok {
			return false, fmt.Errorf("unit %s: its integration is not read: %w", u.UUID, errors.Join(err, store.ErrNoIntegration))
		}
		if caller.ID == source.ID || caller.InstanceID != "" && caller.InstanceID == source.InstanceID {
			return false, nil
		}
		if !source.UnitsToIntegrations {
			return false, nil
		}
	}
	return !p.scoped(), nil
}

// unitItemAllowed says whether p may control an item of the unit u:
// "field:<key>" of a writable field, or "action:<key>". It asks
// units.control and unitVisible; a later filter of single controls (D4-A)
// is a change here alone.
func (s *Server) unitItemAllowed(ctx context.Context, p *principal, u store.Unit, item string) (bool, error) {
	if p == nil || !p.has("units.control") {
		return false, nil
	}
	if visible, err := s.unitVisible(ctx, p, u); !visible || err != nil {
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
	UpdatedAt time.Time        `json:"updated_at"`
	Groups    []unitGroupView  `json:"groups"`
	Fields    []unitFieldView  `json:"fields"`
	Actions   []unitActionView `json:"actions"`
	Values    map[string]any   `json:"values"`
}

// viewUnit is u as the caller of the request is told it.
func (s *Server) viewUnit(ctx context.Context, p *principal, u store.Unit) (unitView, error) {
	d, names := u.Description, labelsOf(ctx)
	name := func(l units.Labels, raw string) string { return names.source(l, d.Lang, raw) }
	value := func(v units.Value) unitValueView {
		out := unitValueView{Key: v.Key, Label: name(v.Labels, v.Key), Type: v.Type, Unit: v.Unit, Min: v.Min, Max: v.Max, Step: v.Step}
		for _, o := range v.Options {
			out.Options = append(out.Options, unitOptionView{Value: o.Value, Label: name(o.Labels, o.Value)})
		}
		return out
	}
	out := unitView{ID: u.UUID, Kind: u.Kind, Label: name(d.Labels, u.SourceKey), Available: u.Available, UpdatedAt: u.UpdatedAt,
		Groups: []unitGroupView{}, Fields: []unitFieldView{}, Actions: []unitActionView{}, Values: u.State}
	if out.Values == nil {
		out.Values = map[string]any{}
	}
	for _, g := range d.Groups {
		out.Groups = append(out.Groups, unitGroupView{Key: g.Key, Label: name(g.Labels, g.Key)})
	}
	for _, f := range d.Fields {
		control, err := s.unitItemAllowed(ctx, p, u, unitFieldItem+f.Key)
		if err != nil {
			return unitView{}, err
		}
		out.Fields = append(out.Fields, unitFieldView{unitValueView: value(f.Value), Role: f.Role, Group: f.Group, Writable: f.Writable, Control: control})
	}
	for _, a := range d.Actions {
		control, err := s.unitItemAllowed(ctx, p, u, unitActionItem+a.Key)
		if err != nil {
			return unitView{}, err
		}
		av := unitActionView{Key: a.Key, Label: name(a.Labels, a.Key), Confirm: a.Confirm, Control: control, Params: []unitValueView{}}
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
	p := principalOf(r)
	out := []unitView{}
	for _, u := range list {
		visible, err := s.unitVisible(r.Context(), p, u)
		if err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
		if !visible {
			continue
		}
		v, err := s.viewUnit(r.Context(), p, u)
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
	id, p := r.PathValue("id"), principalOf(r)
	u, ok, err := st.UnitByUUID(r.Context(), id)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	if ok {
		if ok, err = s.unitVisible(r.Context(), p, u); err != nil {
			return fail(http.StatusInternalServerError, "%v", err)
		}
	}
	if !ok {
		return refuse(http.StatusNotFound, codeUnitUnknown, units.Cut(id, units.MaxEcho))
	}
	v, err := s.viewUnit(r.Context(), p, u)
	if err != nil {
		return fail(http.StatusInternalServerError, "%v", err)
	}
	writeJSON(w, http.StatusOK, v)
	return nil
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

// unitBody reads a body of at most units.MaxDescription bytes; a longer one
// is refused and never decoded.
func unitBody(w http.ResponseWriter, r *http.Request) ([]byte, error) {
	b, err := io.ReadAll(http.MaxBytesReader(w, r.Body, units.MaxDescription))
	var tooLarge *http.MaxBytesError
	switch {
	case errors.As(err, &tooLarge):
		return nil, fail(http.StatusBadRequest, "a body of more than %d bytes", units.MaxDescription)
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

// putUnit handles PUT /api/v1/units/{source key}: the whole description of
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
	key := r.PathValue("source_key")
	u, err := st.PutUnit(r.Context(), p.integration.ID, key, body, p.userID())
	if err != nil {
		return unitFail(err, units.Cut(key, units.MaxEcho))
	}
	auditTarget(r, "unit:"+u.UUID)
	writeJSON(w, http.StatusOK, unitWritten{ID: u.UUID, SourceKey: u.SourceKey, Available: u.Available})
	return nil
}

// patchUnitState handles PATCH /api/v1/units/{source key}/state:
// {"values": {...}, "available": bool}, the changed values alone. It writes
// no audit row, and so no command row and no log line.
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
	u, err := st.PatchUnitState(r.Context(), p.integration.ID, key, req.Values, req.Available, p.userID())
	if err != nil {
		return unitFail(err, units.Cut(key, units.MaxEcho))
	}
	writeJSON(w, http.StatusOK, unitWritten{ID: u.UUID, SourceKey: u.SourceKey, Available: u.Available})
	return nil
}
